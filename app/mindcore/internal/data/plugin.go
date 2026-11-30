package data

import (
	"context"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/plugin"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/pluginversion"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/tool"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/toolversion"
	"github.com/go-kratos/aip-go/ents"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

type pluginRepo struct {
	data *Data
	log  *log.Helper
}

func NewPluginRepo(data *Data, logger log.Logger) biz.PluginRepo {
	return &pluginRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *pluginRepo) Save(ctx context.Context, g *ent.Plugin) (*ent.Plugin, error) {
	builder := r.data.db.Plugin.Create().
		SetID(idgen.NextId()).
		SetTenantID(g.TenantID).
		SetDeveloperID(g.DeveloperID).
		SetName(g.Name).
		SetDescription(g.Description).
		SetIconURI(g.IconURI).
		SetVersion(g.Version)
	if g.ServerURL != "" {
		builder.SetServerURL(g.ServerURL)
	}
	if g.PluginType > 0 {
		builder.SetPluginType(g.PluginType)
	}
	if g.ProjectID != "" {
		builder.SetProjectID(g.ProjectID)
	}
	if g.Status > 0 {
		builder.SetStatus(g.Status)
	}
	if g.AuthType > 0 {
		builder.SetAuthType(g.AuthType)
	}
	if g.AuthSubType > 0 {
		builder.SetAuthSubType(g.AuthSubType)
	}
	if g.AuthLocation > 0 {
		builder.SetAuthLocation(g.AuthLocation)
	}
	if g.AuthKey != "" {
		builder.SetAuthKey(g.AuthKey)
	}
	if g.AuthToken != "" {
		builder.SetAuthToken(g.AuthToken)
	}
	if g.OauthInfo != "" {
		builder.SetOauthInfo(g.OauthInfo)
	}
	if g.AuthConfigJSON != "" {
		builder.SetAuthConfigJSON(g.AuthConfigJSON)
	}
	if len(g.Manifest) > 0 {
		builder.SetManifest(g.Manifest)
	}
	if len(g.OpenapiDoc) > 0 {
		builder.SetOpenapiDoc(g.OpenapiDoc)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *pluginRepo) Update(ctx context.Context, g *ent.Plugin) (*ent.Plugin, error) {
	builder := r.data.db.Plugin.UpdateOneID(g.ID).
		SetName(g.Name).
		SetDescription(g.Description).
		SetIconURI(g.IconURI).
		SetVersion(g.Version).
		SetStatus(g.Status).
		SetVersionTs(g.VersionTs).
		SetVersionName(g.VersionName).
		SetVersionDesc(g.VersionDesc)
	if g.ServerURL != "" {
		builder.SetServerURL(g.ServerURL)
	}
	if len(g.Manifest) > 0 {
		builder.SetManifest(g.Manifest)
	}
	if len(g.OpenapiDoc) > 0 {
		builder.SetOpenapiDoc(g.OpenapiDoc)
	}
	if g.AuthConfigJSON != "" {
		builder.SetAuthConfigJSON(g.AuthConfigJSON)
	} else {
		builder.ClearAuthConfigJSON()
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *pluginRepo) FindByID(ctx context.Context, id int64) (*ent.Plugin, error) {
	po, err := r.data.db.Plugin.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPluginNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *pluginRepo) List(ctx context.Context, opts ...biz.ListOption) ([]*ent.Plugin, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}

	conditions := []predicate.Plugin{ents.ApplyFilter(o.Filter)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, plugin.TenantIDEQ(tenantID))
	}

	return r.data.db.Plugin.Query().
		Where(conditions...).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
}

func (r *pluginRepo) Count(ctx context.Context, opts biz.ListOptions) (int, error) {
	conditions := []predicate.Plugin{ents.ApplyFilter(opts.Filter)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, plugin.TenantIDEQ(tenantID))
	}
	return r.data.db.Plugin.Query().Where(conditions...).Count(ctx)
}

func (r *pluginRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.Plugin.UpdateOneID(id).
		SetStatus(3).
		SetDeletedAt(time.Now()).
		Exec(ctx)
}

func (r *pluginRepo) ListByDeveloperID(ctx context.Context, developerID int64, opts ...biz.ListOption) ([]*ent.Plugin, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}

	conditions := []predicate.Plugin{
		plugin.DeveloperIDEQ(developerID),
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

	return r.data.db.Plugin.Query().
		Where(conditions...).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
}

func (r *pluginRepo) CountByDeveloperID(ctx context.Context, developerID int64, opts biz.ListOptions) (int, error) {
	conditions := []predicate.Plugin{
		plugin.DeveloperIDEQ(developerID),
		ents.ApplyFilter(opts.Filter),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, plugin.TenantIDEQ(tenantID))
	}
	if opts.Name != "" {
		conditions = append(conditions, plugin.NameContains(opts.Name))
	}
	if opts.Status != nil {
		conditions = append(conditions, plugin.StatusEQ(int32(*opts.Status)))
	}
	return r.data.db.Plugin.Query().Where(conditions...).Count(ctx)
}

func (r *pluginRepo) SaveTool(ctx context.Context, g *ent.Tool) (*ent.Tool, error) {
	builder := r.data.db.Tool.Create().
		SetID(idgen.NextId()).
		SetTenantID(g.TenantID).
		SetPluginID(g.PluginID).
		SetName(g.Name).
		SetDescription(g.Description).
		SetAPISchemaJSON(g.APISchemaJSON).
		SetStatus(g.Status).
		SetSubURL(g.SubURL).
		SetMethod(g.Method)
	if g.OnlineStatus > 0 {
		builder.SetOnlineStatus(g.OnlineStatus)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *pluginRepo) ListTools(ctx context.Context, pluginID int64, opts ...biz.ListOption) ([]*ent.Tool, error) {
	pos, err := r.data.db.Tool.Query().Where(tool.PluginID(pluginID)).All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *pluginRepo) CountTools(ctx context.Context, pluginID int64, opts biz.ListOptions) (int, error) {
	return r.data.db.Tool.Query().Where(tool.PluginID(pluginID)).Count(ctx)
}

func (r *pluginRepo) FindToolByID(ctx context.Context, id int64) (*ent.Tool, error) {
	po, err := r.data.db.Tool.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrToolNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *pluginRepo) UpdateTool(ctx context.Context, g *ent.Tool) (*ent.Tool, error) {
	po, err := r.data.db.Tool.UpdateOneID(g.ID).
		SetName(g.Name).
		SetDescription(g.Description).
		SetAPISchemaJSON(g.APISchemaJSON).
		SetStatus(g.Status).
		SetSubURL(g.SubURL).
		SetMethod(g.Method).
		SetDebugStatus(g.DebugStatus).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *pluginRepo) DeleteTool(ctx context.Context, id int64) error {
	return r.data.db.Tool.UpdateOneID(id).
		SetDeletedAt(time.Now()).
		Exec(ctx)
}

// PluginVersion methods

func (r *pluginRepo) FindPluginVersionByID(ctx context.Context, id int64) (*ent.PluginVersion, error) {
	po, err := r.data.db.PluginVersion.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPluginVersionNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *pluginRepo) ListPluginVersionsByPluginID(ctx context.Context, pluginID int64, opts ...biz.ListOption) ([]*ent.PluginVersion, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.PluginVersion.Query().
		Where(pluginversion.PluginIDEQ(pluginID)).
		Order(ent.Desc(pluginversion.FieldCreatedAt)).
		Offset(o.Offset).
		Limit(o.Limit)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(pluginversion.TenantIDEQ(tenantID))
	}
	pos, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *pluginRepo) CountPluginVersionsByPluginID(ctx context.Context, pluginID int64) (int, error) {
	query := r.data.db.PluginVersion.Query().Where(pluginversion.PluginIDEQ(pluginID))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(pluginversion.TenantIDEQ(tenantID))
	}
	return query.Count(ctx)
}

func (r *pluginRepo) CreatePluginVersion(ctx context.Context, v *ent.PluginVersion) (*ent.PluginVersion, error) {
	plugin, err := r.FindByID(ctx, v.PluginID)
	if err != nil {
		return nil, err
	}
	manifest := v.ManifestJSON
	if manifest == "" {
		manifest = "{}"
	}
	openapi := v.OpenapiJSON
	if openapi == "" {
		openapi = "{}"
	}
	appID := int64(0)
	if plugin.AppID != nil {
		appID = *plugin.AppID
	}
	builder := r.data.db.PluginVersion.Create().
		SetID(idgen.NextId()).
		SetPluginID(v.PluginID).
		SetDeveloperID(plugin.DeveloperID).
		SetAppID(appID).
		SetIconURI(plugin.IconURI).
		SetServerURL(plugin.ServerURL).
		SetPluginType(plugin.PluginType).
		SetVersion(v.Version).
		SetVersionDesc(v.VersionDesc).
		SetManifestJSON(manifest).
		SetOpenapiJSON(openapi).
		SetChangeLog(v.ChangeLog)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	} else if plugin.TenantID > 0 {
		builder.SetTenantID(plugin.TenantID)
	}
	if v.PublishedBy > 0 {
		builder.SetPublishedBy(v.PublishedBy)
	}
	if v.PublishedAt != nil {
		builder.SetPublishedAt(*v.PublishedAt)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *pluginRepo) GetPluginLatestVersionNumber(ctx context.Context, pluginID int64) (int, error) {
	query := r.data.db.PluginVersion.Query().
		Where(pluginversion.PluginIDEQ(pluginID)).
		Order(ent.Desc(pluginversion.FieldVersion)).
		Limit(1)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(pluginversion.TenantIDEQ(tenantID))
	}
	po, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	return parseVersionNumber(po.Version), nil
}

// ToolVersion methods

func (r *pluginRepo) FindToolVersionByID(ctx context.Context, id int64) (*ent.ToolVersion, error) {
	po, err := r.data.db.ToolVersion.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrToolVersionNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *pluginRepo) ListToolVersionsByToolID(ctx context.Context, toolID int64, opts ...biz.ListOption) ([]*ent.ToolVersion, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.ToolVersion.Query().
		Where(toolversion.ToolIDEQ(toolID)).
		Order(ent.Desc(toolversion.FieldCreatedAt)).
		Offset(o.Offset).
		Limit(o.Limit)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(toolversion.TenantIDEQ(tenantID))
	}
	pos, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *pluginRepo) CountToolVersionsByToolID(ctx context.Context, toolID int64) (int, error) {
	query := r.data.db.ToolVersion.Query().Where(toolversion.ToolIDEQ(toolID))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(toolversion.TenantIDEQ(tenantID))
	}
	return query.Count(ctx)
}

func (r *pluginRepo) CreateToolVersion(ctx context.Context, v *ent.ToolVersion) (*ent.ToolVersion, error) {
	builder := r.data.db.ToolVersion.Create().
		SetID(idgen.NextId()).
		SetToolID(v.ToolID).
		SetVersion(v.Version).
		SetConfigJSON(v.ConfigJSON).
		SetChangeLog(v.ChangeLog)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	if v.PublishedBy > 0 {
		builder.SetPublishedBy(v.PublishedBy)
	}
	if v.PublishedAt != nil {
		builder.SetPublishedAt(*v.PublishedAt)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *pluginRepo) GetToolLatestVersionNumber(ctx context.Context, toolID int64) (int, error) {
	query := r.data.db.ToolVersion.Query().
		Where(toolversion.ToolIDEQ(toolID)).
		Order(ent.Desc(toolversion.FieldVersion)).
		Limit(1)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(toolversion.TenantIDEQ(tenantID))
	}
	po, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	return parseVersionNumber(po.Version), nil
}

// parseVersionNumber parses version string (e.g., "v1") to int.
func parseVersionNumber(version string) int {
	if len(version) > 1 && version[0] == 'v' {
		var num int
		fmt.Sscanf(version[1:], "%d", &num)
		return num
	}
	return 0
}
