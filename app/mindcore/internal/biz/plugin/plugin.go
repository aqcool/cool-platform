package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/convert"
	pluginopenapi "github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/openapi"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	ErrToolNotRunnable = errors.BadRequest("TOOL_NOT_RUNNABLE", "工具不可运行")

	ErrPluginNotFound = errors.NotFound("Plugin", "插件不存在")
	ErrToolNotFound   = errors.NotFound("Tool", "工具不存在")
)

type PluginRepo interface {
	Save(context.Context, *ent.Plugin) (*ent.Plugin, error)
	Update(context.Context, *ent.Plugin) (*ent.Plugin, error)
	FindByID(context.Context, int64) (*ent.Plugin, error)
	List(context.Context, ...querybiz.ListOption) ([]*ent.Plugin, int, error)
	Delete(context.Context, int64) error
	// Developer plugins
	ListByDeveloperID(ctx context.Context, developerID int64, opts ...querybiz.ListOption) ([]*ent.Plugin, int, error)
	// Tools
	SaveTool(context.Context, *ent.Tool) (*ent.Tool, error)
	FindToolByID(context.Context, int64) (*ent.Tool, error)
	UpdateTool(context.Context, *ent.Tool) (*ent.Tool, error)
	DeleteTool(context.Context, int64) error
	ListTools(context.Context, int64, ...querybiz.ListOption) ([]*ent.Tool, int, error)
	FindAgentBoundTool(ctx context.Context, agentID, pluginID int64, apiName string) (*ent.Tool, error)
	ListOAuthPluginsByAgentID(ctx context.Context, agentID int64, opts ...querybiz.ListOption) ([]*ent.Plugin, error)
}

// OAuthStatePayload 保存 OAuth 授权发起方上下文，用于回调校验防 CSRF。
type OAuthStatePayload struct {
	UserID   int64 `json:"user_id"`
	TenantID int64 `json:"tenant_id"`
	PluginID int64 `json:"plugin_id"`
}

// OAuthConfirmPending 保存回调阶段换取的临时授权码，待用户确认后换取 Token。
type OAuthConfirmPending struct {
	State    OAuthStatePayload `json:"state"`
	AuthCode string            `json:"auth_code"`
}

// PluginOAuthRepo persists per-user OAuth tokens and transient OAuth flow state for plugins.
type PluginOAuthRepo interface {
	GetAccessToken(ctx context.Context, plugin *ent.Plugin) (string, error)
	HasAuthorization(ctx context.Context, pluginID int64) (bool, error)
	SaveManualTokens(ctx context.Context, pluginID int64, access, refresh string, expiresInSec int64) error
	ExchangeAuthorizationCode(ctx context.Context, plugin *ent.Plugin, code, redirectURI string) error
	Revoke(ctx context.Context, pluginID int64) error
	BuildAuthorizationURL(plugin *ent.Plugin, redirectURI, state string) (string, error)
	SaveOAuthState(ctx context.Context, state string, payload OAuthStatePayload, ttl time.Duration) error
	TakeOAuthState(ctx context.Context, state string) (OAuthStatePayload, error)
	SaveOAuthConfirm(ctx context.Context, code string, pending OAuthConfirmPending, ttl time.Duration) error
	PeekOAuthConfirm(ctx context.Context, code string) (*OAuthConfirmPending, error)
	TakeOAuthConfirm(ctx context.Context, code string) (*OAuthConfirmPending, error)
}

type PluginUsecase struct {
	repo         PluginRepo
	oauth        PluginOAuthRepo
	executor     PluginToolExecutor
	toolRecorder PluginToolCallRecorder
	log          *slog.Logger
}

type PluginToolCallRecord struct {
	ID           int64
	PluginID     int64
	ToolID       int64
	ToolName     string
	RequestJSON  string
	ResponseJSON string
	Status       int
	ErrorMessage string
	DurationMs   int64
}

type PluginToolCallRecorder interface {
	RecordPluginToolCall(context.Context, *PluginToolCallRecord) (int64, error)
}

type PluginToolExecutor interface {
	ExecutePluginTool(context.Context, *ent.Plugin, *ent.Tool, string) (*ExecuteToolResult, error)
}

func NewPluginUsecase(repo PluginRepo, oauth PluginOAuthRepo, executor PluginToolExecutor, logger *slog.Logger) *PluginUsecase {
	return &PluginUsecase{
		repo:     repo,
		oauth:    oauth,
		executor: executor,
		log:      logger,
	}
}

func (uc *PluginUsecase) WithToolRecorder(recorder PluginToolCallRecorder) *PluginUsecase {
	if uc != nil {
		uc.toolRecorder = recorder
	}
	return uc
}

func (uc *PluginUsecase) CreatePlugin(ctx context.Context, req *v1.RegisterPluginMetaRequest) (*v1.RegisterPluginMetaResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID
	tenantID := claims.TenantID

	iconURI := ""
	if req.Icon != nil {
		iconURI = req.Icon.Uri
	}

	po := &ent.Plugin{
		Name:         req.Name,
		Description:  req.Desc,
		IconURI:      iconURI,
		ServerURL:    req.Url,
		TenantID:     tenantID,
		DeveloperID:  userID,
		Status:       1,
		AuthType:     int32(req.AuthType),
		AuthSubType:  req.SubAuthType,
		AuthLocation: int32(req.Location),
		AuthKey:      req.Key,
		AuthToken:    req.ServiceToken,
		OauthInfo:    req.OauthInfo,
	}
	created, err := uc.repo.Save(ctx, po)
	if err != nil {
		return nil, err
	}
	return &v1.RegisterPluginMetaResponse{PluginId: created.ID}, nil
}

func (uc *PluginUsecase) UpdatePlugin(ctx context.Context, req *v1.UpdatePluginRequest) error {
	_, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}

	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return err
	}
	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.Icon != nil {
		existing.IconURI = req.Icon.Uri
		existing.IconURL = req.Icon.Url
	}
	if req.Status != nil {
		existing.Status = int32(*req.Status)
	}
	if req.AuthConfigJson != nil {
		merged := mergePluginAuthConfigJSON(existing, *req.AuthConfigJson)
		existing.AuthConfigJSON = merged
		applyAuthConfigJSON(existing, merged)
	}
	if req.AiPlugin != nil {
		if m, err := pluginopenapi.ManifestMapFromJSON(*req.AiPlugin); err == nil {
			existing.Manifest = m
		}
	}
	if req.Openapi != nil {
		if _, m, err := pluginopenapi.ParseDoc(*req.Openapi); err == nil {
			existing.OpenapiDoc = m
			if existing.ServerURL == "" {
				existing.ServerURL = pluginopenapi.ServerURLFromOpenAPI(nil, existing.Manifest)
			}
		}
	}

	_, err = uc.repo.Update(ctx, existing)
	return err
}

func (uc *PluginUsecase) DeletePlugin(ctx context.Context, req *v1.DeletePluginRequest) error {
	_, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}

	_, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return err
	}
	return uc.repo.Delete(ctx, req.Id)
}

func (uc *PluginUsecase) GetPlugin(ctx context.Context, req *v1.GetPluginRequest) (*v1.GetPluginResponse, error) {
	_, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	po, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertPluginToProto(po), nil
}

func (uc *PluginUsecase) ListPlugins(ctx context.Context, req *v1.ListPluginsRequest) (*v1.ListPluginsResponse, error) {
	_, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}

	opts := []querybiz.ListOption{
		querybiz.WithPage(int(page), int(pageSize)),
	}
	if req.Filter != "" {
		opts = append(opts, querybiz.ListFilterByKeyword(req.Filter))
	}

	pos, total, err := uc.repo.List(ctx, opts...)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.GetPluginResponse, 0, len(pos))
	for _, po := range pos {
		items = append(items, convertPluginToProto(po))
	}
	return &v1.ListPluginsResponse{Items: items, Total: int32(total)}, nil
}

func (uc *PluginUsecase) GetDevPluginList(ctx context.Context, req *v1.GetDevPluginListRequest) (*v1.GetDevPluginListResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	// 权限校验：开发者只能查看自己的插件
	if req.DevId != userID {
		return nil, authz.ErrForbidden
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}

	opts := []querybiz.ListOption{
		querybiz.WithPage(int(page), int(pageSize)),
	}
	if req.Name != "" {
		opts = append(opts, querybiz.WithName(req.Name))
	}

	pos, total, err := uc.repo.ListByDeveloperID(ctx, req.DevId, opts...)
	if err != nil {
		return nil, err
	}

	plugins := make([]*v1.GetPluginResponse, 0, len(pos))
	for _, po := range pos {
		plugins = append(plugins, convertPluginToProto(po))
	}
	return &v1.GetDevPluginListResponse{Plugins: plugins, Total: int64(total)}, nil
}

func (uc *PluginUsecase) CreateTool(ctx context.Context, req *v1.CreateToolRequest) error {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	if _, err := uc.ensurePlugin(ctx, req.PluginId); err != nil {
		return err
	}

	po := &ent.Tool{
		PluginID:      req.PluginId,
		Name:          req.Name,
		Description:   req.Description,
		APISchemaJSON: req.ApiSchemaJson,
		TenantID:      tenantID,
		Status:        1,
	}
	syncToolParamsFromSchema(po)

	_, err := uc.repo.SaveTool(ctx, po)
	return err
}

func (uc *PluginUsecase) ListTools(ctx context.Context, req *v1.ListToolsRequest) (*v1.ListToolsResponse, error) {
	if _, err := uc.ensurePlugin(ctx, req.PluginId); err != nil {
		return nil, err
	}

	pos, total, err := uc.repo.ListTools(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Tool, 0, len(pos))
	for _, po := range pos {
		items = append(items, convertToolToProto(po))
	}
	return &v1.ListToolsResponse{Items: items, Total: int32(total)}, nil
}

func (uc *PluginUsecase) GetTool(ctx context.Context, req *v1.GetToolRequest) (*v1.Tool, error) {
	_, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	po, err := uc.repo.FindToolByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if _, err := uc.ensurePlugin(ctx, po.PluginID); err != nil {
		return nil, err
	}
	return convertToolToProto(po), nil
}

func (uc *PluginUsecase) UpdateTool(ctx context.Context, req *v1.UpdateToolRequest) error {
	_, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}

	existing, err := uc.repo.FindToolByID(ctx, req.Id)
	if err != nil {
		return err
	}
	if _, err := uc.ensurePlugin(ctx, existing.PluginID); err != nil {
		return err
	}
	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.ApiSchemaJson != nil {
		existing.APISchemaJSON = *req.ApiSchemaJson
		syncToolParamsFromSchema(existing)
	}

	_, err = uc.repo.UpdateTool(ctx, existing)
	return err
}

func (uc *PluginUsecase) DeleteTool(ctx context.Context, req *v1.DeleteToolRequest) error {
	_, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}

	existing, err := uc.repo.FindToolByID(ctx, req.Id)
	if err != nil {
		return err
	}
	if _, err := uc.ensurePlugin(ctx, existing.PluginID); err != nil {
		return err
	}
	return uc.repo.DeleteTool(ctx, req.Id)
}

// Type conversion functions

func convertPluginToProto(m *ent.Plugin) *v1.GetPluginResponse {
	return &v1.GetPluginResponse{
		Id:             m.ID,
		TenantId:       m.TenantID,
		Name:           m.Name,
		Description:    m.Description,
		Icon:           &v1.PluginIcon{Uri: m.IconURI, Url: m.IconURL},
		PluginType:     v1.PluginCategoryType(m.PluginType),
		Status:         v1.PluginStatus(m.Status),
		AuthType:       []v1.AuthorizationType{v1.AuthorizationType(m.AuthType)},
		AuthConfigJson: maskPluginSensitiveJSON(m.AuthConfigJSON),
		CreatedAt:      timestamppb.New(m.CreatedAt),
		UpdatedAt:      timestamppb.New(m.UpdatedAt),
	}
}

func convertToolToProto(m *ent.Tool) *v1.Tool {
	reqParams, respParams := PluginAPIParametersFromTool(m)
	return &v1.Tool{
		Id:             m.ID,
		PluginId:       m.PluginID,
		Name:           m.Name,
		Desc:           m.Description,
		Path:           m.SubURL,
		Method:         v1.APIMethod(m.Method),
		RequestParams:  reqParams,
		ResponseParams: respParams,
		DebugStatus:    v1.APIDebugStatus(m.DebugStatus),
		RunMode:        v1.RunMode(m.RunMode),
		FunctionName:   m.FunctionName,
		CreatedAt:      timestamppb.New(m.CreatedAt),
		UpdatedAt:      timestamppb.New(m.UpdatedAt),
		ApiSchemaJson:  m.APISchemaJSON,
	}
}

// --- merged from plugin_register.go ---

func (uc *PluginUsecase) ensurePlugin(ctx context.Context, pluginID int64) (*ent.Plugin, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	po, err := uc.repo.FindByID(ctx, pluginID)
	if err != nil {
		return nil, err
	}
	if tenantID > 0 && po.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}
	return po, nil
}

// RegisterPlugin creates a runtime plugin from OpenAPI plus manifest metadata.
func (uc *PluginUsecase) RegisterPlugin(ctx context.Context, req *v1.RegisterPluginRequest) (*v1.RegisterPluginResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID
	tenantID := claims.TenantID

	manifest, err := pluginopenapi.ManifestMapFromJSON(req.AiPlugin)
	if err != nil && strings.TrimSpace(req.AiPlugin) != "" {
		return nil, errors.BadRequest("Plugin", "插件清单无效")
	}
	openapiRaw := strings.TrimSpace(req.Openapi)
	doc, openAPIMap, err := pluginopenapi.ParseDoc(openapiRaw)
	var manifestFromConvert map[string]any
	if err != nil {
		doc, openAPIMap, manifestFromConvert, err = convert.RawInput(ctx, openapiRaw, registerPluginNameHint(req), registerPluginURLHint(req))
		if err != nil {
			return nil, errors.BadRequest("Plugin", "插件导入内容无效")
		}
	}
	if len(manifest) == 0 && len(manifestFromConvert) > 0 {
		manifest = manifestFromConvert
	}

	name := pluginopenapi.PluginNameFromManifest(manifest, doc, "plugin")
	desc := pluginopenapi.PluginDescFromManifest(manifest, doc)
	serverURL := pluginopenapi.ServerURLFromOpenAPI(doc, manifest)

	po := &ent.Plugin{
		Name:        name,
		Description: desc,
		ServerURL:   serverURL,
		TenantID:    tenantID,
		DeveloperID: userID,
		PluginType:  int32(req.PluginType),
		Status:      1,
		Manifest:    manifest,
		OpenapiDoc:  openAPIMap,
		AuthToken:   req.ServiceToken,
	}
	if req.ClientId != "" || req.ClientSecret != "" {
		po.OauthInfo = fmt.Sprintf(`{"client_id":%q,"client_secret":%q}`, req.ClientId, req.ClientSecret)
		po.AuthType = int32(v1.AuthorizationType_AUTH_TYPE_OAUTH)
	}

	created, err := uc.repo.Save(ctx, po)
	if err != nil {
		return nil, err
	}
	if _, _, err = uc.syncToolsFromOpenAPI(ctx, created, doc, false); err != nil {
		return nil, err
	}
	return &v1.RegisterPluginResponse{PluginId: created.ID, Openapi: req.Openapi}, nil
}

// GetPluginInfo returns the import metadata and OpenAPI blobs for a MindCore plugin.
func (uc *PluginUsecase) GetPluginInfo(ctx context.Context, req *v1.GetPluginInfoRequest) (*v1.GetPluginInfoResponse, error) {
	po, err := uc.ensurePlugin(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}

	yamlDoc, _ := pluginopenapi.DocToYAML(po.OpenapiDoc)
	resp := &v1.GetPluginInfoResponse{
		MetaInfo: pluginMetaFromEntity(po),
		AiPlugin: pluginopenapi.ManifestToJSON(po.Manifest),
		Openapi:  yamlDoc,
		Creator:  &v1.Creator{Id: strconv.FormatInt(po.DeveloperID, 10), Self: true},
	}
	return resp, nil
}

// Convert2OpenAPI normalizes third-party API definitions into OpenAPI plus manifest metadata.
func (uc *PluginUsecase) Convert2OpenAPI(ctx context.Context, req *v1.Convert2OpenAPIRequest) (*v1.Convert2OpenAPIResponse, error) {
	_, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	yamlOut, manifestJSON, err := convert.NormalizeImport(req.Data, req.PluginName, req.PluginUrl)
	if err != nil {
		return nil, errors.BadRequest("Plugin", "插件导入内容无效")
	}
	return &v1.Convert2OpenAPIResponse{
		Openapi:  yamlOut,
		AiPlugin: manifestJSON,
	}, nil
}

func registerPluginNameHint(req *v1.RegisterPluginRequest) string {
	if req == nil {
		return "plugin"
	}
	return "plugin"
}

func registerPluginURLHint(req *v1.RegisterPluginRequest) string {
	if req == nil {
		return ""
	}
	return ""
}

func (uc *PluginUsecase) syncToolsFromOpenAPI(ctx context.Context, plugin *ent.Plugin, doc *openapi3.T, replaceSamePaths bool) (created, duplicated []*ent.Tool, err error) {
	if plugin == nil || doc == nil {
		return nil, nil, nil
	}
	specs := pluginopenapi.ToolsFromDoc(doc)
	existing, _, err := uc.repo.ListTools(ctx, plugin.ID)
	if err != nil {
		return nil, nil, err
	}
	byRoute := make(map[string]*ent.Tool, len(existing))
	for _, t := range existing {
		byRoute[toolRouteKey(t.SubURL, t.Method)] = t
	}

	for _, spec := range specs {
		key := toolRouteKey(spec.Path, int32(spec.Method))
		if prev, ok := byRoute[key]; ok {
			if !replaceSamePaths {
				duplicated = append(duplicated, prev)
				continue
			}
			if err := uc.repo.DeleteTool(ctx, prev.ID); err != nil {
				return nil, nil, err
			}
		}
		tool := toolEntityFromSpec(plugin.ID, plugin.TenantID, spec)
		saved, saveErr := uc.repo.SaveTool(ctx, tool)
		if saveErr != nil {
			return nil, nil, saveErr
		}
		created = append(created, saved)
		byRoute[key] = saved
	}
	return created, duplicated, nil
}

// --- merged from plugin_openapi.go ---

func toolEntityFromSpec(pluginID, tenantID int64, spec pluginopenapi.ToolSpec) *ent.Tool {
	schema := map[string]any{}
	if len(spec.Operation) > 0 {
		schema["operation"] = spec.Operation
	}
	schemaJSON := "{}"
	if b, err := json.Marshal(schema); err == nil {
		schemaJSON = string(b)
	}
	tool := &ent.Tool{
		PluginID:      pluginID,
		TenantID:      tenantID,
		Name:          spec.Name,
		Description:   spec.Description,
		SubURL:        spec.Path,
		Method:        int32(spec.Method),
		APISchemaJSON: schemaJSON,
		Operation:     spec.Operation,
		Status:        1,
		DebugStatus:   0,
	}
	syncToolParamsFromSchema(tool)
	return tool
}

func toolRouteKey(path string, method int32) string {
	return fmt.Sprintf("%s|%d", path, method)
}

func pluginMetaFromEntity(p *ent.Plugin) *v1.PluginMetaInfo {
	meta := &v1.PluginMetaInfo{
		Name:         p.Name,
		Desc:         p.Description,
		Url:          p.ServerURL,
		Icon:         &v1.PluginIcon{Uri: p.IconURI, Url: p.IconURL},
		Key:          p.AuthKey,
		ServiceToken: maskPluginSecret(p.AuthToken),
		OauthInfo:    maskPluginSensitiveJSON(p.OauthInfo),
		SubAuthType:  p.AuthSubType,
	}
	if p.AuthType > 0 {
		meta.AuthType = []v1.AuthorizationType{v1.AuthorizationType(p.AuthType)}
	}
	if p.AuthLocation > 0 {
		meta.Location = v1.AuthorizationServiceLocation(p.AuthLocation)
	}
	return meta
}

// --- merged from plugin_auth_config.go ---

const pluginMaskedSecret = "********"

var pluginSensitiveJSONKeys = map[string]struct{}{
	"service_token":       {},
	"client_secret":       {},
	"oauth_client_secret": {},
	"api_key":             {},
	"secret":              {},
	"token":               {},
	"access_token":        {},
	"refresh_token":       {},
	"password":            {},
}

func maskPluginSecret(val string) string {
	if strings.TrimSpace(val) == "" {
		return ""
	}
	return pluginMaskedSecret
}

func maskPluginSensitiveJSON(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
		return pluginMaskedSecret
	}
	maskPluginSecretMap(payload)
	b, err := json.Marshal(payload)
	if err != nil {
		return pluginMaskedSecret
	}
	return string(b)
}

func maskPluginSecretMap(m map[string]any) {
	for k, v := range m {
		switch val := v.(type) {
		case map[string]any:
			maskPluginSecretMap(val)
		case string:
			if _, sensitive := pluginSensitiveJSONKeys[strings.ToLower(strings.TrimSpace(k))]; sensitive && strings.TrimSpace(val) != "" {
				m[k] = pluginMaskedSecret
			}
		}
	}
}

func isBlankOrMaskedSecret(val string) bool {
	trimmed := strings.TrimSpace(val)
	return trimmed == "" || trimmed == pluginMaskedSecret
}

// mergePluginAuthConfigJSON 在更新插件认证配置时，若敏感字段留空或为脱敏占位符，则保留库中原值。
func mergePluginAuthConfigJSON(existing *ent.Plugin, incomingRaw string) string {
	trimmed := strings.TrimSpace(incomingRaw)
	if existing == nil || trimmed == "" {
		return incomingRaw
	}
	var incoming map[string]any
	if err := json.Unmarshal([]byte(trimmed), &incoming); err != nil {
		return incomingRaw
	}
	prev := map[string]any{}
	if strings.TrimSpace(existing.OauthInfo) != "" {
		_ = json.Unmarshal([]byte(existing.OauthInfo), &prev)
	}
	if strings.TrimSpace(existing.AuthConfigJSON) != "" {
		var prevCfg map[string]any
		if err := json.Unmarshal([]byte(existing.AuthConfigJSON), &prevCfg); err == nil {
			for k, v := range prevCfg {
				prev[k] = v
			}
		}
	}
	if strings.TrimSpace(existing.AuthToken) != "" {
		if _, ok := prev["service_token"]; !ok {
			prev["service_token"] = existing.AuthToken
		}
	}
	preservePluginSecretMap(incoming, prev)
	b, err := json.Marshal(incoming)
	if err != nil {
		return incomingRaw
	}
	return string(b)
}

func preservePluginSecretMap(incoming, prev map[string]any) {
	for k, v := range incoming {
		switch val := v.(type) {
		case map[string]any:
			if prevNested, ok := prev[k].(map[string]any); ok {
				preservePluginSecretMap(val, prevNested)
			}
		case string:
			if _, sensitive := pluginSensitiveJSONKeys[strings.ToLower(strings.TrimSpace(k))]; !sensitive {
				continue
			}
			if isBlankOrMaskedSecret(val) {
				if oldVal, ok := prev[k].(string); ok && !isBlankOrMaskedSecret(oldVal) {
					incoming[k] = oldVal
				}
			}
		}
	}
	for k, oldAny := range prev {
		if _, sensitive := pluginSensitiveJSONKeys[strings.ToLower(strings.TrimSpace(k))]; !sensitive {
			continue
		}
		if _, present := incoming[k]; !present {
			if oldVal, ok := oldAny.(string); ok && !isBlankOrMaskedSecret(oldVal) {
				incoming[k] = oldVal
			}
		}
	}
}

func applyAuthConfigJSON(p *ent.Plugin, raw string) {
	raw = strings.TrimSpace(raw)
	if p == nil || raw == "" {
		return
	}
	var cfg map[string]any
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return
	}
	authType, _ := cfg["auth_type"].(string)
	switch authType {
	case "oauth":
		p.AuthType = int32(v1.AuthorizationType_AUTH_TYPE_OAUTH)
		p.OauthInfo = raw
	case "service":
		p.AuthType = int32(v1.AuthorizationType_AUTH_TYPE_SERVICE)
		if key, ok := cfg["key"].(string); ok {
			p.AuthKey = key
		}
		if token, ok := cfg["service_token"].(string); ok && !isBlankOrMaskedSecret(token) {
			p.AuthToken = token
		}
		if loc, ok := cfg["location"].(string); ok && loc == "query" {
			p.AuthLocation = int32(v1.AuthorizationServiceLocation_AUTH_LOCATION_QUERY)
		} else {
			p.AuthLocation = int32(v1.AuthorizationServiceLocation_AUTH_LOCATION_HEADER)
		}
	default:
		p.AuthType = int32(v1.AuthorizationType_AUTH_TYPE_NONE)
	}
}

func filterActiveTools(tools []*ent.Tool) []*ent.Tool {
	out := make([]*ent.Tool, 0, len(tools))
	for _, t := range tools {
		if t == nil || t.Status == 2 || t.Status == 3 {
			continue
		}
		if t.ActivatedStatus == 1 {
			continue
		}
		out = append(out, t)
	}
	return out
}

func pluginManifestJSON(p *ent.Plugin) string {
	if len(p.Manifest) > 0 {
		b, err := json.Marshal(p.Manifest)
		if err == nil {
			return string(b)
		}
	}
	return "{}"
}

func pluginOpenapiJSON(p *ent.Plugin) string {
	if len(p.OpenapiDoc) > 0 {
		b, err := json.Marshal(p.OpenapiDoc)
		if err == nil {
			return string(b)
		}
	}
	return "{}"
}

func toolSnapshotJSON(t *ent.Tool) string {
	snap := map[string]any{
		"id":              t.ID,
		"plugin_id":       t.PluginID,
		"name":            t.Name,
		"description":     t.Description,
		"sub_url":         t.SubURL,
		"method":          t.Method,
		"api_schema_json": t.APISchemaJSON,
		"function_name":   t.FunctionName,
		"run_mode":        t.RunMode,
	}
	if len(t.RequestParams) > 0 {
		snap["request_params"] = t.RequestParams
	}
	if len(t.ResponseParams) > 0 {
		snap["response_params"] = t.ResponseParams
	}
	if len(t.Operation) > 0 {
		snap["operation"] = t.Operation
	}
	b, err := json.Marshal(snap)
	if err != nil {
		return "{}"
	}
	return string(b)
}
