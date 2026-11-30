package data

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agenttool"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/plugin"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/tool"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type pluginRepo struct {
	data *Data
	log  *slog.Logger
}

const pluginAuthTypeOAuth = 3

func NewPluginRepo(data *Data, logger *slog.Logger) pluginbiz.PluginRepo {
	return &pluginRepo{data: data, log: logger}
}

func (r *pluginRepo) encryptPluginSecrets(p *ent.Plugin) (authToken, oauthInfo, authConfigJSON string, err error) {
	authToken, err = encryptSecretValue(p.AuthToken, r.data.encryptionKey)
	if err != nil {
		return "", "", "", fmt.Errorf("encrypt plugin auth_token: %w", err)
	}
	oauthInfo, err = encryptJSONSecrets(p.OauthInfo, r.data.encryptionKey)
	if err != nil {
		return "", "", "", fmt.Errorf("encrypt plugin oauth_info: %w", err)
	}
	authConfigJSON, err = encryptJSONSecrets(p.AuthConfigJSON, r.data.encryptionKey)
	if err != nil {
		return "", "", "", fmt.Errorf("encrypt plugin auth_config_json: %w", err)
	}
	return authToken, oauthInfo, authConfigJSON, nil
}

func (r *pluginRepo) decryptPluginSecrets(p *ent.Plugin) (*ent.Plugin, error) {
	if p == nil {
		return nil, nil
	}
	authToken, err := decryptSecretValue(p.AuthToken, r.data.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("decrypt plugin %d auth_token: %w", p.ID, err)
	}
	oauthInfo, err := decryptJSONSecrets(p.OauthInfo, r.data.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("decrypt plugin %d oauth_info: %w", p.ID, err)
	}
	authConfigJSON, err := decryptJSONSecrets(p.AuthConfigJSON, r.data.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("decrypt plugin %d auth_config_json: %w", p.ID, err)
	}
	p.AuthToken = authToken
	p.OauthInfo = oauthInfo
	p.AuthConfigJSON = authConfigJSON
	return p, nil
}

func (r *pluginRepo) decryptPluginSlice(items []*ent.Plugin) ([]*ent.Plugin, error) {
	for _, item := range items {
		if _, err := r.decryptPluginSecrets(item); err != nil {
			return nil, err
		}
	}
	return items, nil
}

func (r *pluginRepo) Save(ctx context.Context, p *ent.Plugin) (*ent.Plugin, error) {
	authToken, oauthInfo, authConfigJSON, err := r.encryptPluginSecrets(p)
	if err != nil {
		return nil, err
	}
	builder := r.data.db.Plugin.Create().
		SetID(idgen.NextId()).
		SetTenantID(p.TenantID).
		SetDeveloperID(p.DeveloperID).
		SetName(p.Name).
		SetDescription(p.Description).
		SetIconURI(p.IconURI).
		SetIconURL(p.IconURL).
		SetServerURL(p.ServerURL).
		SetPluginType(p.PluginType).
		SetStatus(p.Status).
		SetAuthType(p.AuthType).
		SetAuthSubType(p.AuthSubType).
		SetAuthLocation(p.AuthLocation).
		SetAuthKey(p.AuthKey).
		SetAuthToken(authToken).
		SetOauthInfo(oauthInfo).
		SetAuthConfigJSON(authConfigJSON)
	if len(p.Manifest) > 0 {
		builder.SetManifest(p.Manifest)
	}
	if len(p.OpenapiDoc) > 0 {
		builder.SetOpenapiDoc(p.OpenapiDoc)
	}
	if len(p.CommonParams) > 0 {
		builder.SetCommonParams(p.CommonParams)
	}
	saved, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.decryptPluginSecrets(saved)
}

func (r *pluginRepo) Update(ctx context.Context, p *ent.Plugin) (*ent.Plugin, error) {
	authToken, oauthInfo, authConfigJSON, err := r.encryptPluginSecrets(p)
	if err != nil {
		return nil, err
	}
	builder := r.data.db.Plugin.UpdateOneID(p.ID).
		Where(plugin.IDEQ(p.ID), plugin.StatusNEQ(3), plugin.DeletedAtIsNil()).
		SetName(p.Name).
		SetDescription(p.Description).
		SetIconURI(p.IconURI).
		SetIconURL(p.IconURL).
		SetServerURL(p.ServerURL).
		SetPluginType(p.PluginType).
		SetStatus(p.Status).
		SetAuthType(p.AuthType).
		SetAuthSubType(p.AuthSubType).
		SetAuthLocation(p.AuthLocation).
		SetAuthKey(p.AuthKey).
		SetAuthToken(authToken).
		SetOauthInfo(oauthInfo).
		SetAuthConfigJSON(authConfigJSON)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.Where(plugin.TenantIDEQ(tenantID))
	}
	if len(p.Manifest) > 0 {
		builder.SetManifest(p.Manifest)
	}
	if len(p.OpenapiDoc) > 0 {
		builder.SetOpenapiDoc(p.OpenapiDoc)
	}
	if len(p.CommonParams) > 0 {
		builder.SetCommonParams(p.CommonParams)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, pluginbiz.ErrPluginNotFound
		}
		return nil, err
	}
	return r.decryptPluginSecrets(po)
}

func (r *pluginRepo) FindByID(ctx context.Context, id int64) (*ent.Plugin, error) {
	query := r.data.db.Plugin.Query().Where(plugin.IDEQ(id), plugin.StatusNEQ(3), plugin.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query.Where(plugin.TenantIDEQ(tenantID))
	}
	p, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, pluginbiz.ErrPluginNotFound
		}
		return nil, err
	}
	return r.decryptPluginSecrets(p)
}

func (r *pluginRepo) List(ctx context.Context, opts ...querybiz.ListOption) ([]*ent.Plugin, int, error) {
	o := querybiz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}

	conditions := []predicate.Plugin{ents.ApplyFilter(o.Filter), plugin.StatusNEQ(3), plugin.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, plugin.TenantIDEQ(tenantID))
	}
	if o.Name != "" {
		conditions = append(conditions, plugin.NameContains(o.Name))
	}
	if o.Status != nil {
		conditions = append(conditions, plugin.StatusEQ(int32(*o.Status)))
	}

	query := r.data.db.Plugin.Query().Where(conditions...)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := query.Order(ents.ApplyOrderBy(o.OrderBy)).Offset(o.Offset).Limit(o.Limit).All(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err = r.decryptPluginSlice(items)
	return items, total, err
}

func (r *pluginRepo) Delete(ctx context.Context, id int64) error {
	builder := r.data.db.Plugin.UpdateOneID(id).
		Where(plugin.IDEQ(id), plugin.StatusNEQ(3), plugin.DeletedAtIsNil()).
		SetStatus(3).
		SetDeletedAt(time.Now())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.Where(plugin.TenantIDEQ(tenantID))
	}
	if err := builder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return pluginbiz.ErrPluginNotFound
		}
		return err
	}
	return nil
}

func (r *pluginRepo) ListByDeveloperID(ctx context.Context, developerID int64, opts ...querybiz.ListOption) ([]*ent.Plugin, int, error) {
	opts = append(opts, func(o *querybiz.ListOptions) {
		if o.Limit == 0 {
			o.Limit = 20
		}
	})
	o := querybiz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}

	conditions := []predicate.Plugin{
		plugin.DeveloperIDEQ(developerID),
		plugin.StatusNEQ(3),
		plugin.DeletedAtIsNil(),
		ents.ApplyFilter(o.Filter),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, plugin.TenantIDEQ(tenantID))
	}
	if o.Name != "" {
		conditions = append(conditions, plugin.NameContains(o.Name))
	}
	if o.Status != nil {
		conditions = append(conditions, plugin.StatusEQ(int32(*o.Status)))
	}

	query := r.data.db.Plugin.Query().Where(conditions...)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := query.Order(ents.ApplyOrderBy(o.OrderBy)).Offset(o.Offset).Limit(o.Limit).All(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err = r.decryptPluginSlice(items)
	return items, total, err
}

func (r *pluginRepo) SaveTool(ctx context.Context, t *ent.Tool) (*ent.Tool, error) {
	builder := r.data.db.Tool.Create().
		SetID(idgen.NextId()).
		SetTenantID(t.TenantID).
		SetPluginID(t.PluginID).
		SetName(t.Name).
		SetDescription(t.Description).
		SetSubURL(t.SubURL).
		SetMethod(t.Method).
		SetAPISchemaJSON(t.APISchemaJSON).
		SetDebugStatus(t.DebugStatus).
		SetActivatedStatus(t.ActivatedStatus).
		SetStatus(t.Status).
		SetAuthMode(t.AuthMode).
		SetRunMode(t.RunMode).
		SetFunctionName(t.FunctionName)
	if len(t.RequestParams) > 0 {
		builder.SetRequestParams(t.RequestParams)
	}
	if len(t.ResponseParams) > 0 {
		builder.SetResponseParams(t.ResponseParams)
	}
	if len(t.Operation) > 0 {
		builder.SetOperation(t.Operation)
	}
	if len(t.DebugExample) > 0 {
		builder.SetDebugExample(t.DebugExample)
	}
	return builder.Save(ctx)
}

func (r *pluginRepo) ListTools(ctx context.Context, pluginID int64, opts ...querybiz.ListOption) ([]*ent.Tool, int, error) {
	o := querybiz.ListOptions{Limit: 100}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.Tool{tool.PluginIDEQ(pluginID), tool.StatusNEQ(3), tool.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, tool.TenantIDEQ(tenantID))
	}
	query := r.data.db.Tool.Query().Where(conditions...)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := query.Order(ents.ApplyOrderBy(o.OrderBy)).Offset(o.Offset).Limit(o.Limit).All(ctx)
	return items, total, err
}

func (r *pluginRepo) FindAgentBoundTool(ctx context.Context, agentID, pluginID int64, apiName string) (*ent.Tool, error) {
	agentToolConditions := []predicate.AgentTool{agenttool.AgentIDEQ(agentID), agenttool.EnabledEQ(true)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		agentToolConditions = append(agentToolConditions, agenttool.TenantIDEQ(tenantID))
	}
	bindings, err := r.data.db.AgentTool.Query().
		Where(agentToolConditions...).
		All(ctx)
	if err != nil {
		return nil, err
	}
	if len(bindings) == 0 {
		return nil, pluginbiz.ErrToolNotFound
	}
	toolIDs := make([]int64, 0, len(bindings))
	for _, binding := range bindings {
		toolIDs = append(toolIDs, binding.ToolID)
	}
	conditions := []predicate.Tool{
		tool.IDIn(toolIDs...),
		tool.PluginIDEQ(pluginID),
		tool.StatusNEQ(3),
		tool.DeletedAtIsNil(),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, tool.TenantIDEQ(tenantID))
	}
	if apiName != "" {
		conditions = append(conditions, tool.NameEqualFold(apiName))
	}
	po, err := r.data.db.Tool.Query().Where(conditions...).First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, pluginbiz.ErrToolNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *pluginRepo) ListOAuthPluginsByAgentID(ctx context.Context, agentID int64, opts ...querybiz.ListOption) ([]*ent.Plugin, error) {
	agentToolConditions := []predicate.AgentTool{agenttool.AgentIDEQ(agentID), agenttool.EnabledEQ(true)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		agentToolConditions = append(agentToolConditions, agenttool.TenantIDEQ(tenantID))
	}
	bindings, err := r.data.db.AgentTool.Query().
		Where(agentToolConditions...).
		All(ctx)
	if err != nil {
		return nil, err
	}
	if len(bindings) == 0 {
		return nil, nil
	}
	toolIDs := make([]int64, 0, len(bindings))
	for _, binding := range bindings {
		toolIDs = append(toolIDs, binding.ToolID)
	}
	toolConditions := []predicate.Tool{tool.IDIn(toolIDs...), tool.StatusNEQ(3), tool.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		toolConditions = append(toolConditions, tool.TenantIDEQ(tenantID))
	}
	tools, err := r.data.db.Tool.Query().
		Where(toolConditions...).
		All(ctx)
	if err != nil {
		return nil, err
	}
	pluginIDs := make([]int64, 0, len(tools))
	seen := map[int64]struct{}{}
	for _, t := range tools {
		if _, ok := seen[t.PluginID]; ok {
			continue
		}
		seen[t.PluginID] = struct{}{}
		pluginIDs = append(pluginIDs, t.PluginID)
	}
	if len(pluginIDs) == 0 {
		return nil, nil
	}
	conditions := []predicate.Plugin{
		plugin.IDIn(pluginIDs...),
		plugin.AuthTypeEQ(pluginAuthTypeOAuth),
		plugin.StatusNEQ(3),
		plugin.DeletedAtIsNil(),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, plugin.TenantIDEQ(tenantID))
	}
	items, err := r.data.db.Plugin.Query().Where(conditions...).All(ctx)
	if err != nil {
		return nil, err
	}
	return r.decryptPluginSlice(items)
}

func (r *pluginRepo) FindToolByID(ctx context.Context, id int64) (*ent.Tool, error) {
	query := r.data.db.Tool.Query().Where(tool.IDEQ(id), tool.StatusNEQ(3), tool.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query.Where(tool.TenantIDEQ(tenantID))
	}
	t, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, pluginbiz.ErrToolNotFound
		}
		return nil, err
	}
	return t, nil
}

func (r *pluginRepo) UpdateTool(ctx context.Context, t *ent.Tool) (*ent.Tool, error) {
	builder := r.data.db.Tool.UpdateOneID(t.ID).
		Where(tool.IDEQ(t.ID), tool.StatusNEQ(3), tool.DeletedAtIsNil()).
		SetName(t.Name).
		SetDescription(t.Description).
		SetSubURL(t.SubURL).
		SetMethod(t.Method).
		SetAPISchemaJSON(t.APISchemaJSON).
		SetDebugStatus(t.DebugStatus).
		SetActivatedStatus(t.ActivatedStatus).
		SetStatus(t.Status).
		SetAuthMode(t.AuthMode).
		SetRunMode(t.RunMode).
		SetFunctionName(t.FunctionName)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.Where(tool.TenantIDEQ(tenantID))
	}
	if len(t.RequestParams) > 0 {
		builder.SetRequestParams(t.RequestParams)
	}
	if len(t.ResponseParams) > 0 {
		builder.SetResponseParams(t.ResponseParams)
	}
	if len(t.Operation) > 0 {
		builder.SetOperation(t.Operation)
	}
	if len(t.DebugExample) > 0 {
		builder.SetDebugExample(t.DebugExample)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, pluginbiz.ErrToolNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *pluginRepo) DeleteTool(ctx context.Context, id int64) error {
	builder := r.data.db.Tool.UpdateOneID(id).
		Where(tool.IDEQ(id), tool.StatusNEQ(3), tool.DeletedAtIsNil()).
		SetStatus(3).
		SetDeletedAt(time.Now())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.Where(tool.TenantIDEQ(tenantID))
	}
	if err := builder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return pluginbiz.ErrToolNotFound
		}
		return err
	}
	return nil
}
