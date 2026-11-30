package biz

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/convert"
	pluginopenapi "github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/openapi"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	ErrPluginNotFound        = errors.NotFound("Plugin", "plugin not found")
	ErrPluginVersionNotFound = errors.NotFound("PluginVersion", "plugin version not found")
	ErrToolNotFound          = errors.NotFound("Tool", "tool not found")
	ErrToolVersionNotFound   = errors.NotFound("ToolVersion", "tool version not found")
)

type PluginRepo interface {
	Save(context.Context, *ent.Plugin) (*ent.Plugin, error)
	Update(context.Context, *ent.Plugin) (*ent.Plugin, error)
	FindByID(context.Context, int64) (*ent.Plugin, error)
	List(context.Context, ...ListOption) ([]*ent.Plugin, error)
	Count(context.Context, ListOptions) (int, error)
	Delete(context.Context, int64) error
	// Developer plugins
	ListByDeveloperID(ctx context.Context, developerID int64, opts ...ListOption) ([]*ent.Plugin, error)
	CountByDeveloperID(ctx context.Context, developerID int64, opts ListOptions) (int, error)
	// Tools
	SaveTool(context.Context, *ent.Tool) (*ent.Tool, error)
	FindToolByID(context.Context, int64) (*ent.Tool, error)
	UpdateTool(context.Context, *ent.Tool) (*ent.Tool, error)
	DeleteTool(context.Context, int64) error
	ListTools(context.Context, int64, ...ListOption) ([]*ent.Tool, error)
	CountTools(context.Context, int64, ListOptions) (int, error)
	// Plugin versions
	FindPluginVersionByID(ctx context.Context, id int64) (*ent.PluginVersion, error)
	ListPluginVersionsByPluginID(ctx context.Context, pluginID int64, opts ...ListOption) ([]*ent.PluginVersion, error)
	CountPluginVersionsByPluginID(ctx context.Context, pluginID int64) (int, error)
	CreatePluginVersion(ctx context.Context, version *ent.PluginVersion) (*ent.PluginVersion, error)
	GetPluginLatestVersionNumber(ctx context.Context, pluginID int64) (int, error)
	// Tool versions
	FindToolVersionByID(ctx context.Context, id int64) (*ent.ToolVersion, error)
	ListToolVersionsByToolID(ctx context.Context, toolID int64, opts ...ListOption) ([]*ent.ToolVersion, error)
	CountToolVersionsByToolID(ctx context.Context, toolID int64) (int, error)
	CreateToolVersion(ctx context.Context, version *ent.ToolVersion) (*ent.ToolVersion, error)
	GetToolLatestVersionNumber(ctx context.Context, toolID int64) (int, error)
}

// PluginOAuthRepo persists per-user OAuth tokens for plugins.
type PluginOAuthRepo interface {
	GetAccessToken(ctx context.Context, plugin *ent.Plugin) (string, error)
	HasAuthorization(ctx context.Context, pluginID int64) (bool, error)
	SaveManualTokens(ctx context.Context, pluginID int64, access, refresh string, expiresInSec int64) error
	ExchangeAuthorizationCode(ctx context.Context, plugin *ent.Plugin, code, redirectURI string) error
	Revoke(ctx context.Context, pluginID int64) error
	BuildAuthorizationURL(plugin *ent.Plugin, redirectURI, state string) (string, error)
}

// PluginPublisher publishes draft plugins referenced by an agent during publish.
type PluginPublisher interface {
	PublishAgentPlugins(ctx context.Context, pluginIDs []int64, versionName, versionDesc string) error
}

type PluginUsecase struct {
	repo        PluginRepo
	agentRepo   AgentRepo
	toolPublish AgentToolPublishRepo
	oauth       PluginOAuthRepo
	log         *log.Helper
}

func NewPluginUsecase(repo PluginRepo, agentRepo AgentRepo, toolPublish AgentToolPublishRepo, oauth PluginOAuthRepo, logger log.Logger) *PluginUsecase {
	return &PluginUsecase{
		repo:        repo,
		agentRepo:   agentRepo,
		toolPublish: toolPublish,
		oauth:       oauth,
		log:         log.NewHelper(logger),
	}
}

func (uc *PluginUsecase) CreatePlugin(ctx context.Context, req *v1.RegisterPluginMetaRequest) (*v1.RegisterPluginMetaResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	iconURI := ""
	if req.Icon != nil {
		iconURI = req.Icon.Uri
	}

	po := &ent.Plugin{
		Name:         req.Name,
		Description:  req.Desc,
		IconURI:      iconURI,
		ServerURL:    req.Url,
		TenantID:     actor.TenantID,
		DeveloperID:  actor.UserID,
		Status:       int32(v1.PluginStatus_PLUGIN_STATUS_DRAFT),
		AuthType:     int32(req.AuthType),
		AuthSubType:  req.SubAuthType,
		AuthLocation: int32(req.Location),
		AuthKey:      req.Key,
		AuthToken:    req.ServiceToken,
		OauthInfo:    req.OauthInfo,
	}
	if req.ProjectId > 0 {
		po.ProjectID = fmt.Sprintf("%d", req.ProjectId)
	}

	created, err := uc.repo.Save(ctx, po)
	if err != nil {
		return nil, err
	}
	return &v1.RegisterPluginMetaResponse{PluginId: created.ID}, nil
}

func (uc *PluginUsecase) UpdatePlugin(ctx context.Context, req *v1.UpdatePluginRequest) error {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return auth.ErrUnauthorized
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
		existing.AuthConfigJSON = *req.AuthConfigJson
		applyAuthConfigJSON(existing, *req.AuthConfigJson)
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
	_, ok := auth.FromContext(ctx)
	if !ok {
		return auth.ErrUnauthorized
	}

	_, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return err
	}
	return uc.repo.Delete(ctx, req.Id)
}

func (uc *PluginUsecase) GetPlugin(ctx context.Context, req *v1.GetPluginRequest) (*v1.GetPluginResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	po, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertPluginToProto(po), nil
}

func (uc *PluginUsecase) ListPlugins(ctx context.Context, req *v1.ListPluginsRequest) (*v1.ListPluginsResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}

	opts := []ListOption{
		WithPage(int(page), int(pageSize)),
	}
	if req.Filter != "" {
		opts = append(opts, ListFilterByKeyword(req.Filter))
	}

	pos, err := uc.repo.List(ctx, opts...)
	if err != nil {
		return nil, err
	}

	countOpts := ListOptions{}
	if req.Filter != "" {
		countOpts.Keyword = req.Filter
	}
	total, err := uc.repo.Count(ctx, countOpts)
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
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// 权限校验：开发者只能查看自己的插件
	if req.DevId != actor.UserID {
		return nil, auth.ErrForbidden
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}

	opts := []ListOption{
		WithPage(int(page), int(pageSize)),
	}
	if req.Name != "" {
		opts = append(opts, WithName(req.Name))
	}
	if len(req.Status) > 0 {
		status := int(req.Status[0])
		opts = append(opts, WithStatus(status))
	}

	pos, err := uc.repo.ListByDeveloperID(ctx, req.DevId, opts...)
	if err != nil {
		return nil, err
	}

	countOpts := ListOptions{Name: req.Name}
	if len(req.Status) > 0 {
		status := int(req.Status[0])
		countOpts.Status = &status
	}
	total, err := uc.repo.CountByDeveloperID(ctx, req.DevId, countOpts)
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
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return auth.ErrUnauthorized
	}

	po := &ent.Tool{
		PluginID:      req.PluginId,
		Name:          req.Name,
		Description:   req.Description,
		APISchemaJSON: req.ApiSchemaJson,
		TenantID:      actor.TenantID,
		Status:        1,
	}

	_, err := uc.repo.SaveTool(ctx, po)
	return err
}

func (uc *PluginUsecase) ListTools(ctx context.Context, req *v1.ListToolsRequest) (*v1.ListToolsResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	pos, err := uc.repo.ListTools(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}
	total, err := uc.repo.CountTools(ctx, req.PluginId, ListOptions{})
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
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	po, err := uc.repo.FindToolByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertToolToProto(po), nil
}

func (uc *PluginUsecase) UpdateTool(ctx context.Context, req *v1.UpdateToolRequest) error {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return auth.ErrUnauthorized
	}

	existing, err := uc.repo.FindToolByID(ctx, req.Id)
	if err != nil {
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
	}
	if req.Status != nil {
		existing.Status = int32(*req.Status)
	}

	_, err = uc.repo.UpdateTool(ctx, existing)
	return err
}

func (uc *PluginUsecase) DeleteTool(ctx context.Context, req *v1.DeleteToolRequest) error {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return auth.ErrUnauthorized
	}

	_, err := uc.repo.FindToolByID(ctx, req.Id)
	if err != nil {
		return err
	}
	return uc.repo.DeleteTool(ctx, req.Id)
}

func (uc *PluginUsecase) CreatePluginVersion(ctx context.Context, req *v1.CreatePluginVersionRequest) error {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return auth.ErrUnauthorized
	}

	// Verify plugin exists
	_, err := uc.repo.FindByID(ctx, req.PluginId)
	if err != nil {
		return err
	}

	// Get latest version number
	latestNum, err := uc.repo.GetPluginLatestVersionNumber(ctx, req.PluginId)
	if err != nil {
		latestNum = 0
	}

	version := &ent.PluginVersion{
		PluginID:     req.PluginId,
		Version:      fmt.Sprintf("v%d", latestNum+1),
		ManifestJSON: req.ManifestJson,
		VersionDesc:  req.ChangeLog,
	}

	_, err = uc.repo.CreatePluginVersion(ctx, version)
	return err
}

func (uc *PluginUsecase) GetPluginVersion(ctx context.Context, req *v1.GetPluginVersionRequest) (*v1.PluginVersion, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	version, err := uc.repo.FindPluginVersionByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertPluginVersionToProto(version), nil
}

func (uc *PluginUsecase) ListPluginVersions(ctx context.Context, req *v1.ListPluginVersionsRequest) (*v1.ListPluginVersionsResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if req.Page < 1 {
		req.Page = 1
	}
	opts := []ListOption{
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}

	versions, err := uc.repo.ListPluginVersionsByPluginID(ctx, req.PluginId, opts...)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.PluginVersion, 0, len(versions))
	for _, v := range versions {
		items = append(items, convertPluginVersionToProto(v))
	}
	return &v1.ListPluginVersionsResponse{Items: items, Total: int32(len(items))}, nil
}

func (uc *PluginUsecase) CreateToolVersion(ctx context.Context, req *v1.CreateToolVersionRequest) error {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return auth.ErrUnauthorized
	}

	// Get latest version number
	latestNum, err := uc.repo.GetToolLatestVersionNumber(ctx, req.ToolId)
	if err != nil {
		latestNum = 0
	}

	version := &ent.ToolVersion{
		ToolID:     req.ToolId,
		Version:    fmt.Sprintf("v%d", latestNum+1),
		ConfigJSON: req.ConfigJson,
		ChangeLog:  req.ChangeLog,
	}

	_, err = uc.repo.CreateToolVersion(ctx, version)
	return err
}

func (uc *PluginUsecase) GetToolVersion(ctx context.Context, req *v1.GetToolVersionRequest) (*v1.ToolVersion, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	version, err := uc.repo.FindToolVersionByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertToolVersionToProto(version), nil
}

func (uc *PluginUsecase) ListToolVersions(ctx context.Context, req *v1.ListToolVersionsRequest) (*v1.ListToolVersionsResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if req.Page < 1 {
		req.Page = 1
	}
	opts := []ListOption{
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}

	versions, err := uc.repo.ListToolVersionsByToolID(ctx, req.ToolId, opts...)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.ToolVersion, 0, len(versions))
	for _, v := range versions {
		items = append(items, convertToolVersionToProto(v))
	}
	return &v1.ListToolVersionsResponse{Items: items, Total: int32(len(items))}, nil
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
		VersionTs:      m.VersionTs,
		VersionName:    m.VersionName,
		AuthType:       []v1.AuthorizationType{v1.AuthorizationType(m.AuthType)},
		AuthConfigJson: m.AuthConfigJSON,
		IsOfficial:     m.IsOfficial,
		ProjectId:      m.ProjectID,
		CreatedAt:      timestamppb.New(m.CreatedAt),
		UpdatedAt:      timestamppb.New(m.UpdatedAt),
	}
}

func convertToolToProto(m *ent.Tool) *v1.Tool {
	return &v1.Tool{
		Id:           m.ID,
		PluginId:     m.PluginID,
		Name:         m.Name,
		Desc:         m.Description,
		Path:         m.SubURL,
		Method:       v1.APIMethod(m.Method),
		OnlineStatus: v1.OnlineStatus(m.OnlineStatus),
		DebugStatus:  v1.APIDebugStatus(m.DebugStatus),
		RunMode:      v1.RunMode(m.RunMode),
		FunctionName: m.FunctionName,
		CreatedAt:    timestamppb.New(m.CreatedAt),
		UpdatedAt:    timestamppb.New(m.UpdatedAt),
	}
}

func convertPluginVersionToProto(m *ent.PluginVersion) *v1.PluginVersion {
	// Parse version string (e.g., "v1" -> 1)
	var versionNum int32
	if len(m.Version) > 1 && m.Version[0] == 'v' {
		fmt.Sscanf(m.Version[1:], "%d", &versionNum)
	}

	pv := &v1.PluginVersion{
		Id:            m.ID,
		TenantId:      m.TenantID,
		PluginId:      m.PluginID,
		VersionNumber: versionNum,
		ManifestJson:  m.ManifestJSON,
		ChangeLog:     m.VersionDesc,
		PublishedBy:   m.PublishedBy,
		CreatedAt:     timestamppb.New(m.CreatedAt),
		UpdatedAt:     timestamppb.New(m.UpdatedAt),
	}
	if m.PublishedAt != nil {
		pv.PublishedAt = timestamppb.New(*m.PublishedAt)
	}
	return pv
}

func convertToolVersionToProto(m *ent.ToolVersion) *v1.ToolVersion {
	// Parse version string (e.g., "v1" -> 1)
	var versionNum int32
	if len(m.Version) > 1 && m.Version[0] == 'v' {
		fmt.Sscanf(m.Version[1:], "%d", &versionNum)
	}

	tv := &v1.ToolVersion{
		Id:            m.ID,
		TenantId:      m.TenantID,
		ToolId:        m.ToolID,
		VersionNumber: versionNum,
		ConfigJson:    m.ConfigJSON,
		ChangeLog:     m.ChangeLog,
		PublishedBy:   m.PublishedBy,
		CreatedAt:     timestamppb.New(m.CreatedAt),
		UpdatedAt:     timestamppb.New(m.UpdatedAt),
	}
	if m.PublishedAt != nil {
		tv.PublishedAt = timestamppb.New(*m.PublishedAt)
	}
	return tv
}

// --- merged from plugin_register.go ---

func (uc *PluginUsecase) ensurePlugin(ctx context.Context, pluginID int64) (*ent.Plugin, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	po, err := uc.repo.FindByID(ctx, pluginID)
	if err != nil {
		return nil, err
	}
	if actor.TenantID > 0 && po.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}
	return po, nil
}

// RegisterPlugin creates a plugin from OpenAPI + manifest (Coze RegisterPlugin).
func (uc *PluginUsecase) RegisterPlugin(ctx context.Context, req *v1.RegisterPluginRequest) (*v1.RegisterPluginResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	manifest, err := pluginopenapi.ManifestMapFromJSON(req.AiPlugin)
	if err != nil && strings.TrimSpace(req.AiPlugin) != "" {
		return nil, errors.BadRequest("Plugin", err.Error())
	}
	openapiRaw := strings.TrimSpace(req.Openapi)
	doc, openAPIMap, err := pluginopenapi.ParseDoc(openapiRaw)
	var manifestFromConvert map[string]any
	if err != nil {
		doc, openAPIMap, manifestFromConvert, err = convert.RawInput(ctx, openapiRaw, registerPluginNameHint(req), registerPluginURLHint(req))
		if err != nil {
			return nil, errors.BadRequest("Plugin", "invalid plugin import: "+err.Error())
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
		TenantID:    actor.TenantID,
		DeveloperID: actor.UserID,
		PluginType:  int32(req.PluginType),
		Status:      int32(v1.PluginStatus_PLUGIN_STATUS_DRAFT),
		Manifest:    manifest,
		OpenapiDoc:  openAPIMap,
		AuthToken:   req.ServiceToken,
	}
	if req.ProjectId > 0 {
		po.ProjectID = strconv.FormatInt(req.ProjectId, 10)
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

// GetPluginInfo returns draft plugin meta + code blobs (Coze GetPluginInfo).
func (uc *PluginUsecase) GetPluginInfo(ctx context.Context, req *v1.GetPluginInfoRequest) (*v1.GetPluginInfoResponse, error) {
	po, err := uc.ensurePlugin(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}

	yamlDoc, _ := pluginopenapi.DocToYAML(po.OpenapiDoc)
	resp := &v1.GetPluginInfoResponse{
		MetaInfo:  pluginMetaFromEntity(po),
		AiPlugin:  pluginopenapi.ManifestToJSON(po.Manifest),
		Openapi:   yamlDoc,
		Published: po.Status == int32(v1.PluginStatus_PLUGIN_STATUS_PUBLISHED),
		Creator:   &v1.Creator{Id: strconv.FormatInt(po.DeveloperID, 10), Self: true},
	}
	return resp, nil
}

// Convert2OpenAPI converts third-party API definitions to OpenAPI + manifest (Coze Convert2OpenAPI).
func (uc *PluginUsecase) Convert2OpenAPI(ctx context.Context, req *v1.Convert2OpenAPIRequest) (*v1.Convert2OpenAPIResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	yamlOut, manifestJSON, err := convert.NormalizeImport(req.Data, req.PluginName, req.PluginUrl)
	if err != nil {
		return nil, errors.BadRequest("Plugin", err.Error())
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
	existing, err := uc.repo.ListTools(ctx, plugin.ID)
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
	return &ent.Tool{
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
}

func toolRouteKey(path string, method int32) string {
	return fmt.Sprintf("%s|%d", path, method)
}

func randomToolPathSuffix() string {
	var b [3]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func pluginMetaFromEntity(p *ent.Plugin) *v1.PluginMetaInfo {
	meta := &v1.PluginMetaInfo{
		Name:         p.Name,
		Desc:         p.Description,
		Url:          p.ServerURL,
		Icon:         &v1.PluginIcon{Uri: p.IconURI, Url: p.IconURL},
		Key:          p.AuthKey,
		ServiceToken: p.AuthToken,
		OauthInfo:    p.OauthInfo,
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
		if token, ok := cfg["service_token"].(string); ok {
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

// --- merged from plugin_publish.go ---

// PublishPlugin mirrors coze-studio domain/plugin/service/plugin_release.go + repository/plugin_impl.PublishPlugin.
func (uc *PluginUsecase) PublishPlugin(ctx context.Context, req *v1.PublishPluginRequest) (*v1.PublishPluginResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	if req.PluginId <= 0 {
		return nil, errors.BadRequest("Plugin", "plugin_id is required")
	}

	plugin, err := uc.repo.FindByID(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}
	if actor.TenantID > 0 && plugin.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	tools, err := uc.repo.ListTools(ctx, req.PluginId, ListLimit(500))
	if err != nil {
		return nil, err
	}
	active := filterActiveTools(tools)
	if len(active) == 0 {
		return nil, errors.BadRequest("Plugin", "at least one activated tool is required before publish")
	}
	for _, t := range active {
		if t.DebugStatus != 1 && t.DebugStatus != 0 {
			return nil, errors.BadRequest("Plugin", fmt.Sprintf("tool %q must pass debug before publish", t.Name))
		}
	}

	versionName := strings.TrimSpace(req.VersionName)
	if versionName == "" {
		latest, _ := uc.repo.GetPluginLatestVersionNumber(ctx, req.PluginId)
		versionName = fmt.Sprintf("v%d.0.0", latest+1)
	}

	now := time.Now()
	versionTs := fmt.Sprintf("%d", now.UnixMilli())

	pv := &ent.PluginVersion{
		PluginID:     plugin.ID,
		Version:      versionName,
		VersionDesc:  req.VersionDesc,
		ManifestJSON: pluginManifestJSON(plugin),
		OpenapiJSON:  pluginOpenapiJSON(plugin),
		ChangeLog:    req.VersionDesc,
		PublishedBy:  actor.UserID,
		PublishedAt:  &now,
	}
	if _, err = uc.repo.CreatePluginVersion(ctx, pv); err != nil {
		return nil, err
	}

	for _, tool := range active {
		if err := uc.publishToolSnapshot(ctx, tool, versionName, actor.UserID, &now); err != nil {
			return nil, err
		}
	}

	plugin.Status = int32(v1.PluginStatus_PLUGIN_STATUS_PUBLISHED)
	plugin.VersionTs = versionTs
	plugin.VersionName = versionName
	if req.VersionDesc != "" {
		plugin.VersionDesc = req.VersionDesc
	}
	plugin.Version = versionName
	if _, err = uc.repo.Update(ctx, plugin); err != nil {
		return nil, err
	}

	return &v1.PublishPluginResponse{VersionTs: versionTs}, nil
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

func (uc *PluginUsecase) publishToolSnapshot(ctx context.Context, tool *ent.Tool, pluginVersion string, publisherID int64, publishedAt *time.Time) error {
	latest, err := uc.repo.GetToolLatestVersionNumber(ctx, tool.ID)
	if err != nil {
		latest = 0
	}
	tv := &ent.ToolVersion{
		ToolID:      tool.ID,
		Version:     fmt.Sprintf("%s-tool-v%d", pluginVersion, latest+1),
		ConfigJSON:  toolSnapshotJSON(tool),
		ChangeLog:   "published with plugin " + pluginVersion,
		PublishedBy: publisherID,
		PublishedAt: publishedAt,
	}
	if _, err = uc.repo.CreateToolVersion(ctx, tv); err != nil {
		return err
	}
	tool.OnlineStatus = 1
	tool.Version = pluginVersion
	_, err = uc.repo.UpdateTool(ctx, tool)
	return err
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

// GetPluginNextVersion suggests next semver (Coze GetPluginNextVersion).
func (uc *PluginUsecase) GetPluginNextVersion(ctx context.Context, req *v1.GetPluginNextVersionRequest) (*v1.GetPluginNextVersionResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	const defaultVersion = "v1.0.0"
	plugin, err := uc.repo.FindByID(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}
	if plugin.VersionName == "" {
		return &v1.GetPluginNextVersionResponse{NextVersionName: defaultVersion}, nil
	}
	parts := strings.Split(strings.TrimPrefix(plugin.VersionName, "v"), ".")
	if len(parts) < 3 {
		return &v1.GetPluginNextVersionResponse{NextVersionName: defaultVersion}, nil
	}
	patch, err := parseInt64(parts[2])
	if err != nil {
		return &v1.GetPluginNextVersionResponse{NextVersionName: defaultVersion}, nil
	}
	parts[2] = fmt.Sprintf("%d", patch+1)
	return &v1.GetPluginNextVersionResponse{NextVersionName: "v" + strings.Join(parts, ".")}, nil
}

func parseInt64(s string) (int64, error) {
	var n int64
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}

// --- merged from plugin_agent_publish.go ---

// PublishAgentPlugins publishes draft plugins referenced by an agent (Coze PublishAgentTools subset).
func (uc *PluginUsecase) PublishAgentPlugins(ctx context.Context, pluginIDs []int64, versionName, versionDesc string) error {
	if len(pluginIDs) == 0 {
		return nil
	}
	seen := make(map[int64]struct{}, len(pluginIDs))
	for _, id := range pluginIDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		po, err := uc.repo.FindByID(ctx, id)
		if err != nil {
			return err
		}
		if po.Status == int32(v1.PluginStatus_PLUGIN_STATUS_PUBLISHED) {
			continue
		}
		tools, err := uc.repo.ListTools(ctx, id, ListLimit(500))
		if err != nil {
			return err
		}
		if len(filterActiveTools(tools)) == 0 {
			continue
		}
		_, err = uc.PublishPlugin(ctx, &v1.PublishPluginRequest{
			PluginId:    id,
			VersionName: versionName,
			VersionDesc: versionDesc,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

var _ PluginPublisher = (*PluginUsecase)(nil)
