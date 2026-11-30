package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/convert"
	pluginopenapi "github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/openapi"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-kratos/kratos/v2/errors"
)

// CreateAPI creates a plugin tool row (Coze CreateAPI → Tool).
func (uc *PluginUsecase) CreateAPI(ctx context.Context, req *v1.CreateAPIRequest) (*v1.CreateAPIResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	if _, err := uc.repo.FindByID(ctx, req.PluginId); err != nil {
		return nil, err
	}
	path := req.Path
	if path == "" {
		path = "/" + randomToolPathSuffix()
	}
	method := req.Method
	if method == v1.APIMethod_API_METHOD_UNSPECIFIED {
		method = v1.APIMethod_API_METHOD_GET
	}
	schema := apiSchemaFromCreateAPI(req)
	po := &ent.Tool{
		PluginID:      req.PluginId,
		Name:          req.Name,
		Description:   req.Desc,
		SubURL:        path,
		Method:        int32(method),
		APISchemaJSON: schema,
		TenantID:      actor.TenantID,
		Status:        1,
	}
	created, err := uc.repo.SaveTool(ctx, po)
	if err != nil {
		return nil, err
	}
	return &v1.CreateAPIResponse{ApiId: fmt.Sprintf("%d", created.ID)}, nil
}

// GetPluginAPIs lists tools under a plugin (Coze GetPluginAPIs).
func (uc *PluginUsecase) GetPluginAPIs(ctx context.Context, req *v1.GetPluginAPIsRequest) (*v1.GetPluginAPIsResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	tools, err := uc.repo.ListTools(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}
	items := make([]*v1.Tool, 0, len(tools))
	for _, po := range tools {
		items = append(items, convertToolToProto(po))
	}
	return &v1.GetPluginAPIsResponse{Tools: items, Total: int32(len(items))}, nil
}

func apiSchemaFromCreateAPI(req *v1.CreateAPIRequest) string {
	if len(req.RequestParams) == 0 && len(req.ResponseParams) == 0 && req.ApiExtend == nil {
		return "{}"
	}
	payload := map[string]any{}
	if len(req.RequestParams) > 0 {
		payload["request_params"] = req.RequestParams
	}
	if len(req.ResponseParams) > 0 {
		payload["response_params"] = req.ResponseParams
	}
	if req.ApiExtend != nil {
		payload["api_extend"] = req.ApiExtend
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// --- merged from plugin_api_ops.go ---

// BatchCreateAPI imports tools from OpenAPI on an existing plugin (Coze BatchCreateAPI).
func (uc *PluginUsecase) BatchCreateAPI(ctx context.Context, req *v1.BatchCreateAPIRequest) (*v1.BatchCreateAPIResponse, error) {
	plugin, err := uc.ensurePlugin(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(req.AiPlugin) != "" {
		if m, mErr := pluginopenapi.ManifestMapFromJSON(req.AiPlugin); mErr == nil {
			plugin.Manifest = m
		}
	}
	openapiRaw := strings.TrimSpace(req.Openapi)
	doc, openAPIMap, err := pluginopenapi.ParseDoc(openapiRaw)
	if err != nil {
		doc, openAPIMap, _, err = convert.RawInput(ctx, openapiRaw, plugin.Name, plugin.ServerURL)
		if err != nil {
			return nil, errors.BadRequest("Plugin", "invalid openapi: "+err.Error())
		}
	}
	plugin.OpenapiDoc = openAPIMap
	if plugin.ServerURL == "" {
		plugin.ServerURL = pluginopenapi.ServerURLFromOpenAPI(doc, plugin.Manifest)
	}
	if _, err = uc.repo.Update(ctx, plugin); err != nil {
		return nil, err
	}

	created, duplicated, err := uc.syncToolsFromOpenAPI(ctx, plugin, doc, req.ReplaceSamePaths)
	if err != nil {
		return nil, err
	}
	resp := &v1.BatchCreateAPIResponse{
		PathsCreated:    make([]*v1.Tool, 0, len(created)),
		PathsDuplicated: make([]*v1.Tool, 0, len(duplicated)),
	}
	for _, t := range created {
		resp.PathsCreated = append(resp.PathsCreated, convertToolToProto(t))
	}
	for _, t := range duplicated {
		resp.PathsDuplicated = append(resp.PathsDuplicated, convertToolToProto(t))
	}
	return resp, nil
}

// UpdateAPI updates a draft tool (Coze UpdateAPI).
func (uc *PluginUsecase) UpdateAPI(ctx context.Context, req *v1.UpdateAPIRequest) error {
	if _, err := uc.ensurePlugin(ctx, req.PluginId); err != nil {
		return err
	}
	tool, err := uc.repo.FindToolByID(ctx, req.ApiId)
	if err != nil {
		return err
	}
	if tool.PluginID != req.PluginId {
		return errors.BadRequest("Tool", "tool does not belong to plugin")
	}
	if req.Name != "" {
		tool.Name = req.Name
	}
	if req.Desc != "" {
		tool.Description = req.Desc
	}
	if req.Path != "" {
		tool.SubURL = req.Path
	}
	if req.Method != v1.APIMethod_API_METHOD_UNSPECIFIED {
		tool.Method = int32(req.Method)
	}
	if len(req.RequestParams) > 0 || len(req.ResponseParams) > 0 || req.ApiExtend != nil {
		tool.APISchemaJSON = apiSchemaFromUpdateAPI(req)
	}
	if req.SaveExample && req.DebugExample != nil {
		tool.DebugExample = map[string]any{
			"req_example":  req.DebugExample.ReqExample,
			"resp_example": req.DebugExample.RespExample,
		}
	}
	_, err = uc.repo.UpdateTool(ctx, tool)
	return err
}

func apiSchemaFromUpdateAPI(req *v1.UpdateAPIRequest) string {
	payload := map[string]any{}
	if len(req.RequestParams) > 0 {
		payload["request_params"] = req.RequestParams
	}
	if len(req.ResponseParams) > 0 {
		payload["response_params"] = req.ResponseParams
	}
	if req.ApiExtend != nil {
		payload["api_extend"] = req.ApiExtend
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// DeleteAPI removes a draft tool (Coze DeleteAPI).
func (uc *PluginUsecase) DeleteAPI(ctx context.Context, req *v1.DeleteAPIRequest) error {
	if _, err := uc.ensurePlugin(ctx, req.PluginId); err != nil {
		return err
	}
	tool, err := uc.repo.FindToolByID(ctx, req.ApiId)
	if err != nil {
		return err
	}
	if tool.PluginID != req.PluginId {
		return errors.BadRequest("Tool", "tool does not belong to plugin")
	}
	return uc.repo.DeleteTool(ctx, req.ApiId)
}

// DebugAPI executes a draft tool via ExecutePluginTool (Coze DomainSVC.ExecuteTool).
func (uc *PluginUsecase) DebugAPI(ctx context.Context, req *v1.DebugAPIRequest) (*v1.DebugAPIResponse, error) {
	plugin, err := uc.ensurePlugin(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}
	tool, err := uc.repo.FindToolByID(ctx, req.ApiId)
	if err != nil {
		return nil, err
	}
	if tool.PluginID != req.PluginId {
		return nil, errors.BadRequest("Tool", "tool does not belong to plugin")
	}

	execRes, err := uc.ExecutePluginTool(ctx, plugin, tool, req.Parameters)
	if err != nil {
		return nil, err
	}
	resp := &v1.DebugAPIResponse{
		Success: execRes.Success,
		Resp:    execRes.Resp,
		RawResp: execRes.RawResp,
		RawReq:  execRes.RawReq,
		Reason:  execRes.Reason,
	}
	if resp.Success {
		tool.DebugStatus = 1
		if req.Operation == v1.DebugOperation_DEBUG_OPERATION_PARSE {
			_ = uc.mergeParseResponseIntoTool(ctx, tool, execRes.RawResp)
		} else {
			_, _ = uc.repo.UpdateTool(ctx, tool)
		}
	}
	return resp, nil
}


// --- merged from plugin_api_params.go ---

// GetBotDefaultParams returns agent-bound tool default parameters (Coze GetBotDefaultParams).
func (uc *PluginUsecase) GetBotDefaultParams(ctx context.Context, req *v1.GetBotDefaultParamsRequest) (*v1.GetBotDefaultParamsResponse, error) {
	if _, ok := auth.FromContext(ctx); !ok {
		return nil, auth.ErrUnauthorized
	}
	tool, err := uc.findAgentBoundTool(ctx, req.BotId, req.PluginId, req.ApiName)
	if err != nil {
		return nil, err
	}
	reqParams, respParams := apiParametersFromTool(tool)
	return &v1.GetBotDefaultParamsResponse{
		RequestParams:  reqParams,
		ResponseParams: respParams,
	}, nil
}

// UpdateBotDefaultParams updates draft tool OpenAPI operation parameters (Coze UpdateBotDefaultParams).
func (uc *PluginUsecase) UpdateBotDefaultParams(ctx context.Context, req *v1.UpdateBotDefaultParamsRequest) (*v1.UpdateBotDefaultParamsResponse, error) {
	if _, ok := auth.FromContext(ctx); !ok {
		return nil, auth.ErrUnauthorized
	}
	tool, err := uc.repo.FindToolByID(ctx, req.ApiId)
	if err != nil {
		return nil, err
	}
	if tool.PluginID != req.PluginId {
		return nil, errors.BadRequest("Tool", "tool does not belong to plugin")
	}
	op := tool.Operation
	if op == nil {
		op = map[string]any{}
	}
	if len(req.RequestParams) > 0 || len(req.ResponseParams) > 0 {
		op, err = mergeAPIParamsIntoOperation(op, req.RequestParams, req.ResponseParams)
		if err != nil {
			return nil, errors.BadRequest("Tool", err.Error())
		}
	}
	tool.Operation = op
	tool.APISchemaJSON = apiSchemaFromOperation(op)
	_, err = uc.repo.UpdateTool(ctx, tool)
	if err != nil {
		return nil, err
	}
	if uc.toolPublish != nil && req.BotId > 0 {
		_ = uc.toolPublish.ReplaceToolDrafts(ctx, req.BotId, []AgentToolBinding{{
			PluginID: req.PluginId,
			ToolID:   tool.ID,
			ToolName: tool.Name,
		}})
	}
	return &v1.UpdateBotDefaultParamsResponse{}, nil
}

func (uc *PluginUsecase) findAgentBoundTool(ctx context.Context, agentID, pluginID int64, apiName string) (*ent.Tool, error) {
	apiName = strings.TrimSpace(apiName)
	if agentID > 0 && uc.toolPublish != nil {
		drafts, err := uc.toolPublish.ListDraftsByAgentID(ctx, agentID)
		if err == nil {
			for _, d := range drafts {
				if d.PluginID == pluginID && (apiName == "" || strings.EqualFold(d.ToolName, apiName)) {
					tool, err := uc.repo.FindToolByID(ctx, d.ToolID)
					if err == nil {
						return tool, nil
					}
				}
			}
		}
	}
	tools, err := uc.repo.ListTools(ctx, pluginID, ListLimit(200))
	if err != nil {
		return nil, err
	}
	for _, t := range tools {
		if apiName == "" || strings.EqualFold(t.Name, apiName) {
			return t, nil
		}
	}
	return nil, errors.NotFound("Tool", fmt.Sprintf("tool %q not found for plugin %d", apiName, pluginID))
}

func apiParametersFromTool(tool *ent.Tool) ([]*v1.PluginAPIParameter, []*v1.PluginAPIParameter) {
	if tool == nil {
		return nil, nil
	}
	if tool.APISchemaJSON != "" {
		var schema map[string]any
		if json.Unmarshal([]byte(tool.APISchemaJSON), &schema) == nil {
			if rp, ok := schema["request_params"].([]any); ok {
				if resp, ok2 := schema["response_params"].([]any); ok2 {
					return decodeAPIParamsList(rp), decodeAPIParamsList(resp)
				}
			}
		}
	}
	return parametersFromOperationMap(tool.Operation)
}

func parametersFromOperationMap(op map[string]any) ([]*v1.PluginAPIParameter, []*v1.PluginAPIParameter) {
	if len(op) == 0 {
		return nil, nil
	}
	b, err := json.Marshal(op)
	if err != nil {
		return nil, nil
	}
	var o openapi3.Operation
	if err := json.Unmarshal(b, &o); err != nil {
		return nil, nil
	}
	var req []*v1.PluginAPIParameter
	for _, p := range o.Parameters {
		if p == nil || p.Value == nil {
			continue
		}
		req = append(req, openapiParameterToProto(p.Value))
	}
	var resp []*v1.PluginAPIParameter
	if o.Responses != nil {
		if ref := o.Responses.Status(200); ref != nil && ref.Value != nil && ref.Value.Content != nil {
			for mt, media := range ref.Value.Content {
				if media != nil && media.Schema != nil && media.Schema.Value != nil {
					resp = inferSchemaParams(media.Schema.Value, "body")
					_ = mt
					break
				}
			}
		}
	}
	return req, resp
}

func openapiParameterToProto(p *openapi3.Parameter) *v1.PluginAPIParameter {
	if p == nil {
		return nil
	}
	loc := v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_QUERY
	switch p.In {
	case "path":
		loc = v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_PATH
	case "header":
		loc = v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_HEADER
	case "body":
		loc = v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_BODY
	}
	return &v1.PluginAPIParameter{
		Name:       p.Name,
		Desc:       p.Description,
		Type:       v1.PluginParamType_PLUGIN_PARAM_TYPE_STRING,
		Location:   loc,
		IsRequired: p.Required,
	}
}

func inferSchemaParams(schema *openapi3.Schema, locName string) []*v1.PluginAPIParameter {
	if schema == nil || len(schema.Properties) == 0 {
		return nil
	}
	loc := v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_BODY
	if locName == "header" {
		loc = v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_HEADER
	}
	var out []*v1.PluginAPIParameter
	for name, prop := range schema.Properties {
		if prop == nil || prop.Value == nil {
			continue
		}
		out = append(out, &v1.PluginAPIParameter{
			Name:     name,
			Type:     v1.PluginParamType_PLUGIN_PARAM_TYPE_STRING,
			Location: loc,
		})
	}
	return out
}

func decodeAPIParamsList(raw []any) []*v1.PluginAPIParameter {
	out := make([]*v1.PluginAPIParameter, 0, len(raw))
	for _, item := range raw {
		b, err := json.Marshal(item)
		if err != nil {
			continue
		}
		var p v1.PluginAPIParameter
		if json.Unmarshal(b, &p) == nil {
			out = append(out, &p)
		}
	}
	return out
}

func mergeAPIParamsIntoOperation(op map[string]any, reqParams, respParams []*v1.PluginAPIParameter) (map[string]any, error) {
	if op == nil {
		op = map[string]any{}
	}
	b, _ := json.Marshal(op)
	var o openapi3.Operation
	if err := json.Unmarshal(b, &o); err != nil {
		o = openapi3.Operation{Responses: &openapi3.Responses{}}
	}
	if o.Responses == nil {
		o.Responses = &openapi3.Responses{}
	}
	o.Parameters = nil
	for _, p := range reqParams {
		if p == nil || p.Name == "" {
			continue
		}
		param := &openapi3.Parameter{
			Name:        p.Name,
			In:          paramLocationToOpenAPI(p.Location),
			Description: p.Desc,
			Required:    p.IsRequired,
			Schema:      openapi3.NewStringSchema().NewRef(),
		}
		o.Parameters = append(o.Parameters, &openapi3.ParameterRef{Value: param})
	}
	if len(respParams) > 0 {
		props := make(map[string]*openapi3.Schema)
		for _, p := range respParams {
			if p == nil || p.Name == "" {
				continue
			}
			props[p.Name] = openapi3.NewStringSchema()
		}
		schema := openapi3.NewObjectSchema().WithProperties(props)
		if o.Responses == nil {
			o.Responses = &openapi3.Responses{}
		}
		desc := "OK"
		o.Responses.Set("200", &openapi3.ResponseRef{Value: &openapi3.Response{
			Description: &desc,
			Content: openapi3.Content{
				"application/json": {Schema: schema.NewRef()},
			},
		}})
	}
	out, err := json.Marshal(&o)
	if err != nil {
		return op, err
	}
	var merged map[string]any
	if err := json.Unmarshal(out, &merged); err != nil {
		return op, err
	}
	return merged, nil
}

func paramLocationToOpenAPI(loc v1.PluginParamLocation) string {
	switch loc {
	case v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_PATH:
		return "path"
	case v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_HEADER:
		return "header"
	case v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_BODY:
		return "body"
	default:
		return "query"
	}
}

func apiSchemaFromOperation(op map[string]any) string {
	req, resp := parametersFromOperationMap(op)
	payload := map[string]any{}
	if len(req) > 0 {
		payload["request_params"] = req
	}
	if len(resp) > 0 {
		payload["response_params"] = resp
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "{}"
	}
	return string(b)
}
