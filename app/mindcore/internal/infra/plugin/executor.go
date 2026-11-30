package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/httpclient"
	pluginopenapi "github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/openapi"
	workflowruntime "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

const toolExecutionTimeout = 60 * time.Second

type toolExecutor struct {
	oauth pluginbiz.PluginOAuthRepo
}

// NewToolExecutor creates the single plugin HTTP execution adapter used by
// API debugging, Workflow nodes and Agent tools.
func NewToolExecutor(oauth pluginbiz.PluginOAuthRepo) pluginbiz.PluginToolExecutor {
	return &toolExecutor{oauth: oauth}
}

func (e *toolExecutor) ExecutePluginTool(ctx context.Context, plugin *ent.Plugin, tool *ent.Tool, parametersJSON string) (*pluginbiz.ExecuteToolResult, error) {
	out := &pluginbiz.ExecuteToolResult{Success: false, Resp: "{}", RawResp: "{}", RawReq: parametersJSON}
	target, err := buildToolURL(plugin.ServerURL, tool.SubURL)
	if err != nil {
		out.Reason = err.Error()
		return out, nil
	}
	method := pluginopenapi.APIEnumToHTTP(v1.APIMethod(tool.Method))
	requestParams, _ := pluginbiz.PluginAPIParametersFromTool(tool)
	normalizedParameters := normalizeToolParameters(requestParams, parametersJSON)
	headers, body, err := buildToolHTTPRequest(method, target, normalizedParameters)
	if err != nil {
		out.Reason = err.Error()
		return out, nil
	}
	applyOperationDefaultParams(tool, target, headers, normalizedParameters)

	requestCtx, cancel := context.WithTimeout(ctx, toolExecutionTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(requestCtx, method, target.String(), body)
	if err != nil {
		out.Reason = err.Error()
		return out, nil
	}
	request.Header = headers.Clone()
	if request.Header.Get("Idempotency-Key") == "" {
		if metadata, ok := workflowruntime.CallMetadataFromContext(ctx); ok && metadata.IdempotencyKey != "" {
			request.Header.Set("Idempotency-Key", metadata.IdempotencyKey)
		}
	}
	otel.GetTextMapPropagator().Inject(request.Context(), propagation.HeaderCarrier(request.Header))

	rawRequest, err := json.Marshal(map[string]any{
		"method":  request.Method,
		"url":     request.URL.String(),
		"headers": request.Header,
	})
	if err != nil {
		return nil, fmt.Errorf("encode plugin request audit: %w", err)
	}
	out.RawReq = string(rawRequest)

	oauthToken, err := e.oauthAccessToken(ctx, plugin)
	if err != nil {
		out.Reason = err.Error()
		return out, nil
	}
	status, rawBody, err := httpclient.Do(requestCtx, request, plugin, oauthToken)
	if err != nil {
		out.Reason = err.Error()
		return out, nil
	}
	out.RawResp = rawBody
	out.Resp = compactJSON([]byte(rawBody))
	out.Success = status >= http.StatusOK && status < http.StatusMultipleChoices
	if !out.Success {
		out.Reason = fmt.Sprintf("HTTP %d: %s", status, httpclient.Truncate(out.RawResp, 256))
	}
	return out, nil
}

type toolHTTPParams struct {
	path   map[string]string
	query  map[string]string
	header map[string]string
	body   string
}

func buildToolHTTPRequest(method string, target *url.URL, parameters string) (http.Header, io.Reader, error) {
	params := parseToolParameters(parameters)
	headers := http.Header{}
	path := target.Path
	for name, value := range params.path {
		path = strings.ReplaceAll(path, "{"+name+"}", url.PathEscape(value))
		path = strings.ReplaceAll(path, ":"+name, url.PathEscape(value))
	}
	target.Path = path
	query := target.Query()
	for key, value := range params.query {
		query.Set(key, value)
	}
	target.RawQuery = query.Encode()
	for key, value := range params.header {
		headers.Set(key, value)
	}
	var body io.Reader
	if method != http.MethodGet && method != http.MethodHead && params.body != "" {
		body = strings.NewReader(params.body)
		headers.Set("Content-Type", "application/json")
	}
	return headers, body, nil
}

func parseToolParameters(raw string) toolHTTPParams {
	empty := toolHTTPParams{path: map[string]string{}, query: map[string]string{}, header: map[string]string{}}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return empty
	}
	var root any
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		empty.body = raw
		return empty
	}
	values, ok := root.(map[string]any)
	if !ok {
		empty.body = raw
		return empty
	}
	params := toolHTTPParams{
		path:   stringMap(values["path"]),
		query:  stringMap(values["query"]),
		header: stringMap(values["header"]),
	}
	if body, exists := values["body"]; exists {
		switch value := body.(type) {
		case string:
			params.body = value
		default:
			encoded, err := json.Marshal(value)
			if err != nil {
				return empty
			}
			params.body = string(encoded)
		}
	} else if !hasStructuredParameters(values) {
		params.query = stringMap(values)
	}
	return params
}

func buildToolURL(serverURL, subURL string) (*url.URL, error) {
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
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return string(raw)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return string(raw)
	}
	return string(encoded)
}

func stringMap(value any) map[string]string {
	values, ok := value.(map[string]any)
	if !ok {
		return map[string]string{}
	}
	result := make(map[string]string, len(values))
	for key, item := range values {
		result[key] = fmt.Sprint(item)
	}
	return result
}

func normalizeToolParameters(requestParams []*v1.PluginAPIParameter, parametersJSON string) string {
	raw := strings.TrimSpace(parametersJSON)
	if raw == "" {
		return "{}"
	}
	var root map[string]any
	if err := json.Unmarshal([]byte(raw), &root); err != nil || hasStructuredParameters(root) || len(requestParams) == 0 {
		return parametersJSON
	}
	structured := map[string]any{
		"path": map[string]any{}, "query": map[string]any{}, "header": map[string]any{}, "body": map[string]any{},
	}
	for _, parameter := range requestParams {
		if parameter == nil || strings.TrimSpace(parameter.Name) == "" {
			continue
		}
		value, exists := root[parameter.Name]
		if !exists {
			continue
		}
		switch parameter.Location {
		case v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_PATH:
			structured["path"].(map[string]any)[parameter.Name] = value
		case v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_HEADER:
			structured["header"].(map[string]any)[parameter.Name] = value
		case v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_BODY:
			structured["body"].(map[string]any)[parameter.Name] = value
		default:
			structured["query"].(map[string]any)[parameter.Name] = value
		}
	}
	for key, value := range root {
		if parameterDeclared(requestParams, key) {
			continue
		}
		structured["query"].(map[string]any)[key] = value
	}
	for _, key := range []string{"path", "query", "header", "body"} {
		if len(structured[key].(map[string]any)) == 0 {
			delete(structured, key)
		}
	}
	encoded, err := json.Marshal(structured)
	if err != nil {
		return parametersJSON
	}
	return string(encoded)
}

func hasStructuredParameters(root map[string]any) bool {
	for _, key := range []string{"path", "query", "header", "body"} {
		if _, exists := root[key]; exists {
			return true
		}
	}
	return false
}

func parameterDeclared(parameters []*v1.PluginAPIParameter, name string) bool {
	for _, parameter := range parameters {
		if parameter != nil && parameter.Name == name {
			return true
		}
	}
	return false
}

func (e *toolExecutor) oauthAccessToken(ctx context.Context, plugin *ent.Plugin) (string, error) {
	if plugin == nil || plugin.AuthType != int32(v1.AuthorizationType_AUTH_TYPE_OAUTH) {
		return "", nil
	}
	if e.oauth == nil {
		return "", fmt.Errorf("OAuth plugin requires oauth repository")
	}
	token, err := e.oauth.GetAccessToken(ctx, plugin)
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
	params := parseToolParameters(parametersJSON)
	if len(params.path) == 0 && len(params.query) == 0 && len(params.header) == 0 {
		inferParamsFromOperation(tool.Operation, &params)
	}
	path := target.Path
	for name, value := range params.path {
		path = strings.ReplaceAll(path, "{"+name+"}", url.PathEscape(value))
		path = strings.ReplaceAll(path, ":"+name, url.PathEscape(value))
	}
	target.Path = path
	query := target.Query()
	for key, value := range params.query {
		query.Set(key, value)
	}
	target.RawQuery = query.Encode()
	for key, value := range params.header {
		if headers.Get(key) == "" {
			headers.Set(key, value)
		}
	}
}

func inferParamsFromOperation(operation map[string]any, params *toolHTTPParams) {
	items, ok := operation["parameters"].([]any)
	if !ok {
		return
	}
	for _, item := range items {
		parameter, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name, _ := parameter["name"].(string)
		example := fmt.Sprint(parameter["example"])
		if name == "" || example == "" || example == "<nil>" {
			continue
		}
		switch parameter["in"] {
		case "path":
			params.path[name] = example
		case "query":
			params.query[name] = example
		case "header":
			params.header[name] = example
		}
	}
}
