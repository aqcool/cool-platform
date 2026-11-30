package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
)

// --- merged from plugin_debug_parse.go ---

func inferResponseParamsFromBody(raw string) []*v1.PluginAPIParameter {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var top map[string]any
	if err := json.Unmarshal([]byte(raw), &top); err != nil {
		return nil
	}
	var out []*v1.PluginAPIParameter
	for name, val := range top {
		p := &v1.PluginAPIParameter{
			Name:     name,
			Location: v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_BODY,
			Type:     jsonValueToParamType(val),
		}
		out = append(out, p)
	}
	return out
}

func jsonValueToParamType(v any) v1.PluginParamType {
	switch v.(type) {
	case bool:
		return v1.PluginParamType_PLUGIN_PARAM_TYPE_BOOL
	case float64:
		return v1.PluginParamType_PLUGIN_PARAM_TYPE_NUMBER
	case []any:
		return v1.PluginParamType_PLUGIN_PARAM_TYPE_ARRAY
	case map[string]any:
		return v1.PluginParamType_PLUGIN_PARAM_TYPE_OBJECT
	default:
		return v1.PluginParamType_PLUGIN_PARAM_TYPE_STRING
	}
}

func (uc *PluginUsecase) mergeParseResponseIntoTool(ctx context.Context, tool *ent.Tool, rawResp string) error {
	respParams := inferResponseParamsFromBody(rawResp)
	if len(respParams) == 0 {
		return nil
	}
	op := tool.Operation
	if op == nil {
		op = map[string]any{}
	}
	merged, err := mergeAPIParamsIntoOperation(op, nil, respParams)
	if err != nil {
		return err
	}
	tool.Operation = merged
	tool.APISchemaJSON = apiSchemaFromOperation(merged)
	tool.DebugStatus = 1
	_, err = uc.repo.UpdateTool(ctx, tool)
	return err
}

// --- merged from plugin_workflowruntime.go ---

// ExecuteToolResult is the tool validation response returned by DebugAPI.
type ExecuteToolResult struct {
	Success bool
	Resp    string
	RawReq  string
	RawResp string
	Reason  string
}

// ExecutePluginTool runs a plugin tool HTTP call for validation and workflow reuse.
func (uc *PluginUsecase) ExecutePluginTool(ctx context.Context, plugin *ent.Plugin, tool *ent.Tool, parametersJSON string) (*ExecuteToolResult, error) {
	out := &ExecuteToolResult{Success: false, Resp: "{}", RawResp: "{}", RawReq: parametersJSON}
	if plugin == nil || tool == nil {
		out.Reason = "plugin or tool is nil"
		return out, nil
	}
	if plugin.Status != int32(v1.PluginStatus_PLUGIN_STATUS_ACTIVE) {
		out.Reason = fmt.Sprintf("plugin %d is disabled for runtime calls", plugin.ID)
		return out, nil
	}
	if tool.Status != 1 || tool.ActivatedStatus != 0 {
		out.Reason = fmt.Sprintf("tool %d is disabled for runtime calls", tool.ID)
		return out, nil
	}
	if strings.TrimSpace(plugin.ServerURL) == "" {
		out.Reason = "plugin server_url is not configured"
		return out, nil
	}
	if uc.executor == nil {
		return nil, fmt.Errorf("plugin tool executor is not configured")
	}
	return uc.executor.ExecutePluginTool(ctx, plugin, tool, parametersJSON)
}

// ParametersMapToJSON wraps flat workflow params as debug JSON body.
func ParametersMapToJSON(params map[string]string) string {
	if len(params) == 0 {
		return "{}"
	}
	if raw := params["parameters"]; raw != "" {
		return raw
	}
	if raw := params["values_json"]; raw != "" {
		return raw
	}
	b, err := json.Marshal(map[string]any{"body": params})
	if err != nil {
		return "{}"
	}
	return string(b)
}
