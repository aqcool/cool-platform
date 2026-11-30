package data

import (
	"context"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/singleagentpublish"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/singleagentversion"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type agentRepo struct {
	data *Data
}

// NewAgentRepo creates a new AgentRepo instance.
func NewAgentRepo(data *Data) biz.AgentRepo {
	return &agentRepo{data: data}
}

func (r *agentRepo) FindByID(ctx context.Context, id int64) (*ent.Agent, error) {
	var po *ent.Agent
	var err error
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		po, err = r.data.db.Agent.Query().
			Where(agent.IDEQ(id), agent.TenantIDEQ(tenantID)).
			Only(ctx)
	} else {
		po, err = r.data.db.Agent.Get(ctx, id)
	}
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAgentNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *agentRepo) ListAgents(ctx context.Context, opts ...biz.ListOption) ([]*ent.Agent, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.Agent{ents.ApplyFilter(o.Filter)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, agent.TenantIDEQ(tenantID))
	}
	return r.data.db.Agent.Query().
		Where(conditions...).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
}

func (r *agentRepo) CountAgents(ctx context.Context, opts biz.ListOptions) (int, error) {
	conditions := []predicate.Agent{ents.ApplyFilter(opts.Filter)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, agent.TenantIDEQ(tenantID))
	}
	return r.data.db.Agent.Query().Where(conditions...).Count(ctx)
}

func (r *agentRepo) ListByFolderID(ctx context.Context, folderID int64, status int, name string, page, pageSize int32, orderBy string) ([]*ent.Agent, error) {
	conditions := []predicate.Agent{
		agent.FolderIDEQ(folderID),
		agent.StatusNEQ(4), // Exclude deleted
	}

	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, agent.TenantIDEQ(tenantID))
	}

	if status > 0 {
		conditions = append(conditions, agent.StatusEQ(status))
	}

	if name != "" {
		conditions = append(conditions, agent.NameContains(name))
	}

	offset := 0
	if page > 0 && pageSize > 0 {
		offset = int((page - 1) * pageSize)
	}

	limit := 20
	if pageSize > 0 {
		limit = int(pageSize)
	}

	return r.data.db.Agent.Query().
		Where(conditions...).
		Order(ent.Desc(agent.FieldCreatedAt)).
		Offset(offset).
		Limit(limit).
		All(ctx)
}

func (r *agentRepo) ListByAppID(ctx context.Context, appID int64, limit int) ([]*ent.Agent, error) {
	if limit <= 0 {
		limit = 20
	}
	conditions := []predicate.Agent{
		agent.AppIDEQ(appID),
		agent.StatusNEQ(4),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, agent.TenantIDEQ(tenantID))
	}
	return r.data.db.Agent.Query().
		Where(conditions...).
		Order(ent.Desc(agent.FieldUpdatedAt)).
		Limit(limit).
		All(ctx)
}

func (r *agentRepo) CreateAgent(ctx context.Context, a *ent.Agent) (*ent.Agent, error) {
	builder := r.data.db.Agent.Create().
		SetID(idgen.NextId()).
		SetName(a.Name).
		SetCreatorID(a.CreatorID).
		SetCreateFrom(a.CreateFrom)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	if a.FolderID != nil {
		builder.SetFolderID(*a.FolderID)
	}
	if a.AppID != nil {
		builder.SetAppID(*a.AppID)
	}
	if a.Description != "" {
		builder.SetDescription(a.Description)
	}
	if a.SystemPrompt != "" {
		builder.SetSystemPrompt(a.SystemPrompt)
	}
	if a.Model != "" {
		builder.SetModel(a.Model)
	}
	if a.ToolsConfig != "" {
		builder.SetToolsConfig(a.ToolsConfig)
	}
	if a.PluginConfig != "" {
		builder.SetPluginConfig(a.PluginConfig)
	}
	if a.DatabaseConfig != "" {
		builder.SetDatabaseConfig(a.DatabaseConfig)
	}
	if a.KnowledgeConfig != "" {
		builder.SetKnowledgeConfig(a.KnowledgeConfig)
	}
	if a.WorkflowID != nil {
		builder.SetWorkflowID(*a.WorkflowID)
	}
	if a.AvatarURI != "" {
		builder.SetAvatarURI(a.AvatarURI)
	}
	if a.OpeningMessage != "" {
		builder.SetOpeningMessage(a.OpeningMessage)
	}
	if a.SuggestedQuestionsJSON != "" {
		builder.SetSuggestedQuestionsJSON(a.SuggestedQuestionsJSON)
	}
	return builder.Save(ctx)
}

func (r *agentRepo) UpdateAgent(ctx context.Context, a *ent.Agent) (*ent.Agent, error) {
	builder := r.data.db.Agent.UpdateOneID(a.ID).
		SetName(a.Name).
		SetStatus(a.Status)
	if a.FolderID != nil {
		builder.SetFolderID(*a.FolderID)
	}
	if a.AppID != nil {
		builder.SetAppID(*a.AppID)
	}
	if a.Description != "" {
		builder.SetDescription(a.Description)
	}
	if a.SystemPrompt != "" {
		builder.SetSystemPrompt(a.SystemPrompt)
	}
	if a.Model != "" {
		builder.SetModel(a.Model)
	}
	if a.ToolsConfig != "" {
		builder.SetToolsConfig(a.ToolsConfig)
	}
	if a.PluginConfig != "" {
		builder.SetPluginConfig(a.PluginConfig)
	}
	if a.DatabaseConfig != "" {
		builder.SetDatabaseConfig(a.DatabaseConfig)
	}
	if a.KnowledgeConfig != "" {
		builder.SetKnowledgeConfig(a.KnowledgeConfig)
	}
	if a.WorkflowID != nil {
		builder.SetWorkflowID(*a.WorkflowID)
	} else {
		builder.ClearWorkflowID()
	}
	if a.AvatarURI != "" {
		builder.SetAvatarURI(a.AvatarURI)
	}
	if a.OpeningMessage != "" {
		builder.SetOpeningMessage(a.OpeningMessage)
	}
	if a.SuggestedQuestionsJSON != "" {
		builder.SetSuggestedQuestionsJSON(a.SuggestedQuestionsJSON)
	}
	return builder.Save(ctx)
}

func (r *agentRepo) DeleteAgent(ctx context.Context, id int64) error {
	return r.data.db.Agent.UpdateOneID(id).SetStatus(4).Exec(ctx)
}

// agentVersionRepo implements biz.AgentVersionRepo.
type agentVersionRepo struct {
	data *Data
}

// NewAgentVersionRepo creates a new AgentVersionRepo instance.
func NewAgentVersionRepo(data *Data) biz.AgentVersionRepo {
	return &agentVersionRepo{data: data}
}

func (r *agentVersionRepo) FindByID(ctx context.Context, id int64) (*ent.SingleAgentVersion, error) {
	po, err := r.data.db.SingleAgentVersion.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAgentVersionNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *agentVersionRepo) ListByAgentID(ctx context.Context, agentID int64, opts ...biz.ListOption) ([]*ent.SingleAgentVersion, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.SingleAgentVersion.Query().
		Where(
			singleagentversion.AgentIDEQ(agentID),
			singleagentversion.ConnectorIDEQ(0),
		).
		Order(ent.Desc(singleagentversion.FieldCreatedAt)).
		Offset(o.Offset).
		Limit(o.Limit)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(singleagentversion.TenantIDEQ(tenantID))
	}
	return query.All(ctx)
}

func (r *agentVersionRepo) CountByAgentID(ctx context.Context, agentID int64) (int, error) {
	query := r.data.db.SingleAgentVersion.Query().Where(
		singleagentversion.AgentIDEQ(agentID),
		singleagentversion.ConnectorIDEQ(0),
	)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(singleagentversion.TenantIDEQ(tenantID))
	}
	return query.Count(ctx)
}

func (r *agentVersionRepo) Create(ctx context.Context, v *ent.SingleAgentVersion) (*ent.SingleAgentVersion, error) {
	builder := r.data.db.SingleAgentVersion.Create().
		SetID(idgen.NextId()).
		SetAgentID(v.AgentID).
		SetVersionNumber(v.VersionNumber).
		SetConfigJSON(v.ConfigJSON).
		SetChangeLog(v.ChangeLog).
		SetStatus(v.Status)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	if v.PublishedBy > 0 {
		builder.SetPublishedBy(v.PublishedBy)
	}
	return builder.Save(ctx)
}

func (r *agentVersionRepo) GetLatestVersionNumber(ctx context.Context, agentID int64) (int, error) {
	query := r.data.db.SingleAgentVersion.Query().
		Where(
			singleagentversion.AgentIDEQ(agentID),
			singleagentversion.ConnectorIDEQ(0),
		).
		Order(ent.Desc(singleagentversion.FieldVersionNumber)).
		Limit(1)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(singleagentversion.TenantIDEQ(tenantID))
	}
	po, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	return po.VersionNumber, nil
}

func (r *agentVersionRepo) Update(ctx context.Context, v *ent.SingleAgentVersion) (*ent.SingleAgentVersion, error) {
	builder := r.data.db.SingleAgentVersion.UpdateOneID(v.ID).
		SetStatus(v.Status).
		SetConfigJSON(v.ConfigJSON).
		SetChangeLog(v.ChangeLog)
	if v.VersionName != "" {
		builder.SetVersionName(v.VersionName)
	}
	if v.PublishedBy > 0 {
		builder.SetPublishedBy(v.PublishedBy)
	}
	return builder.Save(ctx)
}

func (r *agentVersionRepo) FindLatestPublishedByAgentID(ctx context.Context, agentID int64) (*ent.SingleAgentVersion, error) {
	query := r.data.db.SingleAgentVersion.Query().
		Where(
			singleagentversion.AgentIDEQ(agentID),
			singleagentversion.ConnectorIDEQ(0),
			singleagentversion.StatusEQ(2),
		).
		Order(ent.Desc(singleagentversion.FieldPublishedAt)).
		Limit(1)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(singleagentversion.TenantIDEQ(tenantID))
	}
	po, err := query.First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAgentVersionNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *agentVersionRepo) FindByAgentIDAndVersionName(ctx context.Context, agentID int64, versionName string) (*ent.SingleAgentVersion, error) {
	query := r.data.db.SingleAgentVersion.Query().
		Where(
			singleagentversion.AgentIDEQ(agentID),
			singleagentversion.ConnectorIDEQ(0),
			singleagentversion.VersionNameEQ(versionName),
		)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(singleagentversion.TenantIDEQ(tenantID))
	}
	po, err := query.First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAgentVersionNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *agentVersionRepo) FindByAgentConnectorAndVersionName(ctx context.Context, agentID, connectorID int64, versionName string) (*ent.SingleAgentVersion, error) {
	query := r.data.db.SingleAgentVersion.Query().
		Where(
			singleagentversion.AgentIDEQ(agentID),
			singleagentversion.ConnectorIDEQ(connectorID),
			singleagentversion.VersionNameEQ(versionName),
			singleagentversion.StatusEQ(2),
		)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(singleagentversion.TenantIDEQ(tenantID))
	}
	po, err := query.First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAgentVersionNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *agentVersionRepo) FindLatestPublishedByConnector(ctx context.Context, agentID, connectorID int64) (*ent.SingleAgentVersion, error) {
	query := r.data.db.SingleAgentVersion.Query().
		Where(
			singleagentversion.AgentIDEQ(agentID),
			singleagentversion.ConnectorIDEQ(connectorID),
			singleagentversion.StatusEQ(2),
		).
		Order(ent.Desc(singleagentversion.FieldPublishedAt)).
		Limit(1)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(singleagentversion.TenantIDEQ(tenantID))
	}
	po, err := query.First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAgentVersionNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *agentVersionRepo) UpsertConnectorPublishedVersion(ctx context.Context, agentID, connectorID int64, versionKey string, source *ent.SingleAgentVersion) (*ent.SingleAgentVersion, error) {
	if source == nil {
		return nil, biz.ErrAgentVersionNotFound
	}
	if versionKey == "" {
		if source.VersionName != "" {
			versionKey = source.VersionName
		} else {
			versionKey = fmt.Sprintf("%d", source.VersionNumber)
		}
	}
	existing, err := r.data.db.SingleAgentVersion.Query().
		Where(
			singleagentversion.AgentIDEQ(agentID),
			singleagentversion.ConnectorIDEQ(connectorID),
		).
		First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, err
	}
	now := time.Now()
	if existing != nil {
		return r.data.db.SingleAgentVersion.UpdateOneID(existing.ID).
			SetConfigJSON(source.ConfigJSON).
			SetChangeLog(source.ChangeLog).
			SetStatus(2).
			SetPublishedBy(source.PublishedBy).
			SetVersionNumber(source.VersionNumber).
			SetVersionName(versionKey).
			Save(ctx)
	}
	builder := r.data.db.SingleAgentVersion.Create().
		SetID(idgen.NextId()).
		SetAgentID(agentID).
		SetConnectorID(connectorID).
		SetVersionNumber(source.VersionNumber).
		SetVersionName(versionKey).
		SetConfigJSON(source.ConfigJSON).
		SetChangeLog(source.ChangeLog).
		SetStatus(2).
		SetPublishedBy(source.PublishedBy).
		SetPublishedAt(now)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	} else if source.TenantID > 0 {
		builder.SetTenantID(source.TenantID)
	}
	return builder.Save(ctx)
}

// agentPublishRepo implements biz.AgentPublishRepo.
type agentPublishRepo struct {
	data *Data
}

// NewAgentPublishRepo creates a new AgentPublishRepo instance.
func NewAgentPublishRepo(data *Data) biz.AgentPublishRepo {
	return &agentPublishRepo{data: data}
}

func (r *agentPublishRepo) FindByID(ctx context.Context, id int64) (*ent.SingleAgentPublish, error) {
	po, err := r.data.db.SingleAgentPublish.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAgentPublishNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *agentPublishRepo) ListByAgentID(ctx context.Context, agentID int64, opts ...biz.ListOption) ([]*ent.SingleAgentPublish, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.SingleAgentPublish.Query().
		Where(singleagentpublish.AgentIDEQ(agentID)).
		Order(ent.Desc(singleagentpublish.FieldPublishedAt)).
		Offset(o.Offset).
		Limit(o.Limit)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(singleagentpublish.TenantIDEQ(tenantID))
	}
	return query.All(ctx)
}

func (r *agentPublishRepo) CountByAgentID(ctx context.Context, agentID int64) (int, error) {
	query := r.data.db.SingleAgentPublish.Query().Where(singleagentpublish.AgentIDEQ(agentID))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(singleagentpublish.TenantIDEQ(tenantID))
	}
	return query.Count(ctx)
}

func (r *agentPublishRepo) Create(ctx context.Context, p *ent.SingleAgentPublish) (*ent.SingleAgentPublish, error) {
	builder := r.data.db.SingleAgentPublish.Create().
		SetID(idgen.NextId()).
		SetAgentID(p.AgentID).
		SetVersionID(p.VersionID).
		SetPublishedBy(p.PublishedBy).
		SetStatus(p.Status)
	if !p.PublishedAt.IsZero() {
		builder.SetPublishedAt(p.PublishedAt)
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	return builder.Save(ctx)
}