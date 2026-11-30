package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/httpclient"
	pluginopenapi "github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/openapi"
)

type debugHTTPParams struct {
	path   map[string]string
	query  map[string]string
	header map[string]string
	body   string
}

func buildDebugHTTPRequest(method string, target *url.URL, parameters string) (http.Header, io.Reader, error) {
	p := parseDebugParameters(parameters)
	headers := http.Header{}

	path := target.Path
	for name, val := range p.path {
		path = strings.ReplaceAll(path, "{"+name+"}", url.PathEscape(val))
		path = strings.ReplaceAll(path, ":"+name, url.PathEscape(val))
	}
	target.Path = path

	q := target.Query()
	for k, v := range p.query {
		q.Set(k, v)
	}
	target.RawQuery = q.Encode()

	for k, v := range p.header {
		headers.Set(k, v)
	}

	var body io.Reader
	if method != http.MethodGet && method != http.MethodHead && p.body != "" {
		body = strings.NewReader(p.body)
		headers.Set("Content-Type", "application/json")
	}
	return headers, body, nil
}

func parseDebugParameters(raw string) debugHTTPParams {
	empty := debugHTTPParams{
		path:   map[string]string{},
		query:  map[string]string{},
		header: map[string]string{},
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return empty
	}
	var root any
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		empty.body = raw
		return empty
	}
	m, ok := root.(map[string]any)
	if !ok {
		empty.body = raw
		return empty
	}
	out := debugHTTPParams{
		path:   stringMapFromAny(m["path"]),
		query:  stringMapFromAny(m["query"]),
		header: stringMapFromAny(m["header"]),
	}
	if body, ok := m["body"]; ok {
		switch b := body.(type) {
		case string:
			out.body = b
		default:
			bb, err := json.Marshal(b)
			if err == nil {
				out.body = string(bb)
			}
		}
	} else {
		structured := false
		for _, k := range []string{"path", "query", "header", "body"} {
			if _, ok := m[k]; ok {
				structured = true
				break
			}
		}
		if !structured {
			out.query = stringMapFromAny(m)
		}
	}
	if out.path == nil {
		out.path = map[string]string{}
	}
	if out.query == nil {
		out.query = map[string]string{}
	}
	if out.header == nil {
		out.header = map[string]string{}
	}
	return out
}

func buildDebugURL(serverURL, subURL string) (*url.URL, error) {
	base := strings.TrimRight(serverURL, "/")
	path := subURL
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return url.Parse(base + path)
}

func compactJSON(raw []byte) string {
	if len(raw) == 0 {
		return "{}"
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return string(raw)
	}
	b, err := json.Marshal(v)
	if err != nil {
		return string(raw)
	}
	return string(b)
}

func stringMapFromAny(v any) map[string]string {
	if v == nil {
		return map[string]string{}
	}
	m, ok := v.(map[string]any)
	if !ok {
		return map[string]string{}
	}
	out := make(map[string]string, len(m))
	for k, val := range m {
		out[k] = fmt.Sprint(val)
	}
	return out
}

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

// --- merged from plugin_execute.go ---

// ExecuteToolResult mirrors Coze ExecuteToolResponse fields used by DebugAPI.
type ExecuteToolResult struct {
	Success bool
	Resp    string
	RawReq  string
	RawResp string
	Reason  string
}

// ExecutePluginTool runs a draft tool HTTP call (Coze DomainSVC.ExecuteTool, exec_scene=tool_debug).
func (uc *PluginUsecase) ExecutePluginTool(ctx context.Context, plugin *ent.Plugin, tool *ent.Tool, parametersJSON string) (*ExecuteToolResult, error) {
	out := &ExecuteToolResult{Success: false, Resp: "{}", RawResp: "{}", RawReq: parametersJSON}
	if plugin == nil || tool == nil {
		out.Reason = "plugin or tool is nil"
		return out, nil
	}
	if strings.TrimSpace(plugin.ServerURL) == "" {
		out.Reason = "plugin server_url is not configured"
		return out, nil
	}
	target, err := buildDebugURL(plugin.ServerURL, tool.SubURL)
	if err != nil {
		out.Reason = err.Error()
		return out, nil
	}
	method := pluginopenapi.APIEnumToHTTP(v1.APIMethod(tool.Method))
	headers, body, err := buildDebugHTTPRequest(method, target, parametersJSON)
	if err != nil {
		out.Reason = err.Error()
		return out, nil
	}
	applyOperationDefaultParams(tool, target, headers, parametersJSON)

	reqCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(reqCtx, method, target.String(), body)
	if err != nil {
		out.Reason = err.Error()
		return out, nil
	}
	httpReq.Header = headers.Clone()

	rawReq, _ := json.Marshal(map[string]any{
		"method":  httpReq.Method,
		"url":     httpReq.URL.String(),
		"headers": httpReq.Header,
	})
	out.RawReq = string(rawReq)

	oauthToken, err := uc.oauthAccessToken(ctx, plugin)
	if err != nil {
		out.Reason = err.Error()
		return out, nil
	}
	status, rawBody, err := httpclient.Do(reqCtx, httpReq, plugin, oauthToken)
	if err != nil {
		out.Reason = err.Error()
		return out, nil
	}
	out.RawResp = rawBody
	out.Resp = compactJSON([]byte(rawBody))
	out.Success = status >= 200 && status < 300
	if !out.Success {
		out.Reason = fmt.Sprintf("HTTP %d: %s", status, httpclient.Truncate(out.RawResp, 256))
	}
	return out, nil
}

func (uc *PluginUsecase) oauthAccessToken(ctx context.Context, plugin *ent.Plugin) (string, error) {
	if plugin == nil || plugin.AuthType != int32(v1.AuthorizationType_AUTH_TYPE_OAUTH) {
		return "", nil
	}
	if uc.oauth == nil {
		return "", fmt.Errorf("OAuth plugin requires oauth repository")
	}
	token, err := uc.oauth.GetAccessToken(ctx, plugin)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(token) == "" {
		return "", fmt.Errorf("OAuth access token missing; authorize plugin first")
	}
	return token, nil
}

func applyOperationDefaultParams(tool *ent.Tool, target *url.URL, headers http.Header, parametersJSON string) {
	if tool == nil || len(tool.Operation) == 0 {
		return
	}
	p := parseDebugParameters(parametersJSON)
	if len(p.path) == 0 && len(p.query) == 0 && len(p.header) == 0 {
		inferParamsFromOperation(tool.Operation, &p)
	}
	path := target.Path
	for name, val := range p.path {
		path = strings.ReplaceAll(path, "{"+name+"}", url.PathEscape(val))
		path = strings.ReplaceAll(path, ":"+name, url.PathEscape(val))
	}
	target.Path = path
	q := target.Query()
	for k, v := range p.query {
		q.Set(k, v)
	}
	target.RawQuery = q.Encode()
	for k, v := range p.header {
		if headers.Get(k) == "" {
			headers.Set(k, v)
		}
	}
}

func inferParamsFromOperation(op map[string]any, p *debugHTTPParams) {
	if p == nil {
		return
	}
	params, ok := op["parameters"].([]any)
	if !ok {
		return
	}
	for _, item := range params {
		pm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name, _ := pm["name"].(string)
		if name == "" {
			continue
		}
		example := fmt.Sprint(pm["example"])
		if example == "" || example == "<nil>" {
			continue
		}
		in, _ := pm["in"].(string)
		switch in {
		case "path":
			p.path[name] = example
		case "query":
			p.query[name] = example
		case "header":
			p.header[name] = example
		}
	}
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
