package plugin

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/convert"
	pluginopenapi "github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/openapi"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-kratos/kratos/v3/errors"
)

// CreateAPI creates a plugin tool row under a runtime plugin asset.
func (uc *PluginUsecase) CreateAPI(ctx context.Context, req *v1.CreateAPIRequest) (*v1.CreateAPIResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	if _, err := uc.repo.FindByID(ctx, req.PluginId); err != nil {
		return nil, err
	}
	path := req.Path
	if path == "" {
		suffix, err := randomToolPathSuffix()
		if err != nil {
			return nil, err
		}
		path = "/" + suffix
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
		TenantID:      tenantID,
		Status:        1,
	}
	syncToolParamsFromSchema(po)
	created, err := uc.repo.SaveTool(ctx, po)
	if err != nil {
		return nil, err
	}
	return &v1.CreateAPIResponse{ApiId: fmt.Sprintf("%d", created.ID)}, nil
}

func randomToolPathSuffix() (string, error) {
	var value [3]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate plugin tool path: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

// GetPluginAPIs lists tools under a runtime plugin asset.
func (uc *PluginUsecase) GetPluginAPIs(ctx context.Context, req *v1.GetPluginAPIsRequest) (*v1.GetPluginAPIsResponse, error) {
	if _, err := uc.ensurePlugin(ctx, req.PluginId); err != nil {
		return nil, err
	}
	tools, _, err := uc.repo.ListTools(ctx, req.PluginId)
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

// BatchCreateAPI imports tool contracts from OpenAPI on an existing plugin.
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
			return nil, errors.BadRequest("Plugin", "OpenAPI 文档无效")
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

// UpdateAPI updates a runtime tool contract.
func (uc *PluginUsecase) UpdateAPI(ctx context.Context, req *v1.UpdateAPIRequest) error {
	if _, err := uc.ensurePlugin(ctx, req.PluginId); err != nil {
		return err
	}
	tool, err := uc.repo.FindToolByID(ctx, req.ApiId)
	if err != nil {
		return err
	}
	if tool.PluginID != req.PluginId {
		return errors.BadRequest("Tool", "工具不属于该插件")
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
		syncToolParamsFromSchema(tool)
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

// DeleteAPI removes a tool from a plugin asset.
func (uc *PluginUsecase) DeleteAPI(ctx context.Context, req *v1.DeleteAPIRequest) error {
	if _, err := uc.ensurePlugin(ctx, req.PluginId); err != nil {
		return err
	}
	tool, err := uc.repo.FindToolByID(ctx, req.ApiId)
	if err != nil {
		return err
	}
	if tool.PluginID != req.PluginId {
		return errors.BadRequest("Tool", "工具不属于该插件")
	}
	return uc.repo.DeleteTool(ctx, req.ApiId)
}

// DebugAPI executes a tool contract for runtime validation.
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
		return nil, errors.BadRequest("Tool", "工具不属于该插件")
	}

	started := time.Now()
	execRes, err := uc.ExecutePluginTool(ctx, plugin, tool, req.Parameters)
	executionID := uc.recordPluginDebugCall(ctx, plugin, tool, req.Parameters, execRes, err, time.Since(started))
	if err != nil {
		return nil, err
	}
	resp := &v1.DebugAPIResponse{
		Success:     execRes.Success,
		Resp:        execRes.Resp,
		RawResp:     execRes.RawResp,
		RawReq:      execRes.RawReq,
		Reason:      execRes.Reason,
		ExecutionId: executionID,
	}
	if resp.Success {
		tool.DebugStatus = 1
		if req.Operation == v1.DebugOperation_DEBUG_OPERATION_PARSE {
			if err := uc.mergeParseResponseIntoTool(ctx, tool, execRes.RawResp); err != nil {
				if uc.log != nil {
					uc.log.Error("persist parsed plugin debug response", "plugin_id", plugin.ID, "tool_id", tool.ID, "err", err)
				}
			}
		} else {
			if _, err := uc.repo.UpdateTool(ctx, tool); err != nil {
				if uc.log != nil {
					uc.log.Error("persist plugin debug status", "plugin_id", plugin.ID, "tool_id", tool.ID, "err", err)
				}
			}
		}
	}
	return resp, nil
}

func (uc *PluginUsecase) recordPluginDebugCall(ctx context.Context, plugin *ent.Plugin, tool *ent.Tool, requestJSON string, res *ExecuteToolResult, callErr error, duration time.Duration) int64 {
	if uc == nil || uc.toolRecorder == nil || plugin == nil || tool == nil {
		return 0
	}
	status := 1
	responseJSON := ""
	errMessage := ""
	if res != nil {
		responseJSON = res.RawResp
		if strings.TrimSpace(responseJSON) == "" {
			responseJSON = res.Resp
		}
		if !res.Success {
			status = 2
			errMessage = res.Reason
			if strings.TrimSpace(responseJSON) == "" {
				responseJSON = res.Reason
			}
		}
	}
	if callErr != nil {
		status = 2
		errMessage = callErr.Error()
	}
	if strings.TrimSpace(responseJSON) == "" {
		responseJSON = "{}"
	}
	executionID, err := uc.toolRecorder.RecordPluginToolCall(ctx, &PluginToolCallRecord{
		PluginID:     plugin.ID,
		ToolID:       tool.ID,
		ToolName:     strings.TrimSpace(tool.Name),
		RequestJSON:  requestJSON,
		ResponseJSON: responseJSON,
		Status:       status,
		ErrorMessage: errMessage,
		DurationMs:   int64(duration.Milliseconds()),
	})
	if err != nil {
		if uc.log != nil {
			uc.log.Warn("record plugin debug call failed", "plugin_id", plugin.ID, "tool_id", tool.ID, "error", err)
		}
		return 0
	}
	return executionID
}

// PluginAPIParametersFromTool projects the persisted tool contract for runtime adapters.
func PluginAPIParametersFromTool(tool *ent.Tool) ([]*v1.PluginAPIParameter, []*v1.PluginAPIParameter) {
	if tool == nil {
		return nil, nil
	}
	if tool.APISchemaJSON != "" {
		var schema map[string]any
		if json.Unmarshal([]byte(tool.APISchemaJSON), &schema) == nil {
			var req, resp []*v1.PluginAPIParameter
			if rp, ok := schema["request_params"].([]any); ok {
				req = decodeAPIParamsList(rp)
			}
			if rp, ok := schema["response_params"].([]any); ok {
				resp = decodeAPIParamsList(rp)
			}
			if len(req) > 0 || len(resp) > 0 {
				return req, resp
			}
			if op, ok := schema["operation"].(map[string]any); ok {
				return parametersFromOperationMap(op)
			}
			if op := operationFromSchemaPaths(schema); op != nil {
				return parametersFromOperationMap(op)
			}
		}
	}
	return parametersFromOperationMap(tool.Operation)
}

func operationFromSchemaPaths(schema map[string]any) map[string]any {
	_, _, op := operationRouteFromSchemaPaths(schema)
	return op
}

func operationRouteFromSchemaPaths(schema map[string]any) (string, v1.APIMethod, map[string]any) {
	paths, ok := schema["paths"].(map[string]any)
	if !ok {
		return "", v1.APIMethod_API_METHOD_UNSPECIFIED, nil
	}
	for path, rawPath := range paths {
		methods, ok := rawPath.(map[string]any)
		if !ok {
			continue
		}
		for _, method := range []string{"post", "get", "put", "patch", "delete"} {
			if op, ok := methods[method].(map[string]any); ok {
				return path, apiMethodFromOpenAPI(method), op
			}
		}
	}
	return "", v1.APIMethod_API_METHOD_UNSPECIFIED, nil
}

func apiMethodFromOpenAPI(method string) v1.APIMethod {
	switch strings.ToLower(method) {
	case "post":
		return v1.APIMethod_API_METHOD_POST
	case "put":
		return v1.APIMethod_API_METHOD_PUT
	case "delete":
		return v1.APIMethod_API_METHOD_DELETE
	case "patch":
		return v1.APIMethod_API_METHOD_PATCH
	case "get":
		return v1.APIMethod_API_METHOD_GET
	default:
		return v1.APIMethod_API_METHOD_UNSPECIFIED
	}
}

func syncToolParamsFromSchema(tool *ent.Tool) {
	if tool == nil {
		return
	}
	if strings.TrimSpace(tool.APISchemaJSON) != "" {
		var schema map[string]any
		if json.Unmarshal([]byte(tool.APISchemaJSON), &schema) == nil {
			if path, method, op := operationRouteFromSchemaPaths(schema); op != nil {
				if strings.TrimSpace(path) != "" {
					tool.SubURL = path
				}
				if method != v1.APIMethod_API_METHOD_UNSPECIFIED {
					tool.Method = int32(method)
				}
				if operationID, _ := op["operationId"].(string); strings.TrimSpace(operationID) != "" {
					tool.FunctionName = strings.TrimSpace(operationID)
				}
			} else if op, ok := schema["operation"].(map[string]any); ok {
				if operationID, _ := op["operationId"].(string); strings.TrimSpace(operationID) != "" {
					tool.FunctionName = strings.TrimSpace(operationID)
				}
			}
		}
	}
	req, resp := PluginAPIParametersFromTool(tool)
	tool.RequestParams = toolParamProjection(req)
	tool.ResponseParams = toolParamProjection(resp)
}

func toolParamProjection(params []*v1.PluginAPIParameter) map[string]any {
	items := make([]any, 0, len(params))
	for _, p := range params {
		if p == nil || strings.TrimSpace(p.Name) == "" {
			continue
		}
		items = append(items, map[string]any{
			"name":        p.Name,
			"description": p.Desc,
			"required":    p.IsRequired,
			"in":          paramLocationToOpenAPI(p.Location),
			"location":    int32(p.Location),
			"type":        pluginParamTypeToJSONType(p.Type),
		})
	}
	return map[string]any{"parameters": items}
}

func pluginParamTypeToJSONType(t v1.PluginParamType) string {
	switch t {
	case v1.PluginParamType_PLUGIN_PARAM_TYPE_BOOL:
		return "boolean"
	case v1.PluginParamType_PLUGIN_PARAM_TYPE_INTEGER,
		v1.PluginParamType_PLUGIN_PARAM_TYPE_NUMBER:
		return "number"
	case v1.PluginParamType_PLUGIN_PARAM_TYPE_ARRAY:
		return "array"
	case v1.PluginParamType_PLUGIN_PARAM_TYPE_OBJECT:
		return "object"
	default:
		return "string"
	}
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
	req = append(req, requestBodyParamsFromOperation(&o)...)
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

func requestBodyParamsFromOperation(o *openapi3.Operation) []*v1.PluginAPIParameter {
	if o == nil || o.RequestBody == nil || o.RequestBody.Value == nil {
		return nil
	}
	body := o.RequestBody.Value
	if body.Content == nil {
		return nil
	}
	for _, media := range body.Content {
		if media == nil || media.Schema == nil || media.Schema.Value == nil {
			continue
		}
		schema := media.Schema.Value
		params := inferSchemaParams(schema, "body")
		if len(params) > 0 {
			required := map[string]struct{}{}
			for _, name := range schema.Required {
				required[name] = struct{}{}
			}
			for _, p := range params {
				if _, ok := required[p.Name]; ok {
					p.IsRequired = true
				}
			}
			return params
		}
		return []*v1.PluginAPIParameter{{
			Name:       "body",
			Desc:       body.Description,
			Type:       pluginParamTypeFromJSONType(schema.Type.Slice()),
			Location:   v1.PluginParamLocation_PLUGIN_PARAM_LOCATION_BODY,
			IsRequired: body.Required,
		}}
	}
	return nil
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
		Type:       pluginParamTypeFromOpenAPIParam(p),
		Location:   loc,
		IsRequired: p.Required,
	}
}

func pluginParamTypeFromOpenAPIParam(p *openapi3.Parameter) v1.PluginParamType {
	if p == nil || p.Schema == nil || p.Schema.Value == nil {
		return v1.PluginParamType_PLUGIN_PARAM_TYPE_STRING
	}
	return pluginParamTypeFromJSONType(p.Schema.Value.Type.Slice())
}

func pluginParamTypeFromJSONType(types []string) v1.PluginParamType {
	for _, t := range types {
		switch t {
		case "boolean":
			return v1.PluginParamType_PLUGIN_PARAM_TYPE_BOOL
		case "integer":
			return v1.PluginParamType_PLUGIN_PARAM_TYPE_INTEGER
		case "number":
			return v1.PluginParamType_PLUGIN_PARAM_TYPE_NUMBER
		case "array":
			return v1.PluginParamType_PLUGIN_PARAM_TYPE_ARRAY
		case "object":
			return v1.PluginParamType_PLUGIN_PARAM_TYPE_OBJECT
		case "string":
			return v1.PluginParamType_PLUGIN_PARAM_TYPE_STRING
		}
	}
	return v1.PluginParamType_PLUGIN_PARAM_TYPE_STRING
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
