package data

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	agentbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/agent"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agentdatabase"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agenttool"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agentworkflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/databasesource"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/databasetable"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/plugin"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/tool"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflow"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type agentRepo struct {
	data *Data
}

func NewAgentRepo(data *Data) agentbiz.AgentRepo {
	return &agentRepo{data: data}
}

func (r *agentRepo) FindByID(ctx context.Context, id int64) (*ent.Agent, error) {
	query := r.data.db.Agent.Query().Where(agent.IDEQ(id), agent.StatusNEQ(3), agent.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query.Where(agent.TenantIDEQ(tenantID))
	}
	po, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, agentbiz.ErrAgentNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *agentRepo) ListAgents(ctx context.Context, opts ...querybiz.ListOption) ([]*ent.Agent, int, error) {
	o := querybiz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.Agent{ents.ApplyFilter(o.Filter), agent.StatusNEQ(3), agent.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, agent.TenantIDEQ(tenantID))
	}
	if o.Status != nil {
		conditions = append(conditions, agent.StatusEQ(*o.Status))
	}
	if o.PublishedOnly {
		conditions = append(conditions, agent.PublishedEQ(true))
	}
	if o.DefaultOnly {
		conditions = append(conditions, agent.IsDefaultEQ(true))
	}
	if keyword := strings.TrimSpace(o.Keyword); keyword != "" {
		conditions = append(conditions, agent.Or(
			agent.NameContainsFold(keyword),
			agent.DescriptionContainsFold(keyword),
		))
	}
	if name := strings.TrimSpace(o.Name); name != "" {
		conditions = append(conditions, agent.NameContainsFold(name))
	}
	switch strings.TrimSpace(o.BotMode) {
	case "single_agent":
		conditions = append(conditions, agent.Not(agent.BotExtInfoContains(`"bot_mode":"multi_agent"`)))
	case "multi_agent":
		conditions = append(conditions, agent.BotExtInfoContains(`"bot_mode":"multi_agent"`))
	}
	query := r.data.db.Agent.Query().Where(conditions...)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := query.Order(ents.ApplyOrderBy(o.OrderBy)).Offset(o.Offset).Limit(o.Limit).All(ctx)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *agentRepo) CreateAgent(ctx context.Context, a *ent.Agent) (*ent.Agent, error) {
	builder := r.data.db.Agent.Create().
		SetID(idgen.NextId()).
		SetCreatorID(a.CreatorID).
		SetName(a.Name).
		SetDescription(a.Description).
		SetSystemPrompt(a.SystemPrompt).
		SetModel(a.Model).
		SetModelConfig(a.ModelConfig).
		SetAvatarURI(a.AvatarURI).
		SetOpeningMessage(a.OpeningMessage).
		SetSuggestedQuestionsJSON(a.SuggestedQuestionsJSON).
		SetBotExtInfo(a.BotExtInfo).
		SetStatus(a.Status).
		SetIsDefault(false)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	return builder.Save(ctx)
}

func (r *agentRepo) UpdateAgent(ctx context.Context, a *ent.Agent, updateDefault bool) (*ent.Agent, error) {
	if !updateDefault {
		return r.updateAgent(ctx, r.data.db.Agent.UpdateOneID(a.ID), a, false)
	}
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, err
	}
	if a.IsDefault {
		conditions := []predicate.Agent{
			agent.TenantIDEQ(a.TenantID),
			agent.IsDefaultEQ(true),
			agent.DeletedAtIsNil(),
		}
		if _, err := tx.Agent.Update().Where(conditions...).SetIsDefault(false).Save(ctx); err != nil {
			_ = tx.Rollback()
			return nil, err
		}
	}
	if _, err := r.updateAgent(ctx, tx.Agent.UpdateOneID(a.ID), a, true); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.FindByID(ctx, a.ID)
}

func (r *agentRepo) updateAgent(ctx context.Context, builder *ent.AgentUpdateOne, a *ent.Agent, updateDefault bool) (*ent.Agent, error) {
	builder = builder.
		Where(agent.IDEQ(a.ID)).
		Where(agent.StatusNEQ(3), agent.DeletedAtIsNil()).
		SetName(a.Name).
		SetDescription(a.Description).
		SetSystemPrompt(a.SystemPrompt).
		SetModel(a.Model).
		SetModelConfig(a.ModelConfig).
		SetAvatarURI(a.AvatarURI).
		SetOpeningMessage(a.OpeningMessage).
		SetSuggestedQuestionsJSON(a.SuggestedQuestionsJSON).
		SetBotExtInfo(a.BotExtInfo).
		SetStatus(a.Status)
	if updateDefault {
		builder.SetIsDefault(a.IsDefault)
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.Where(agent.TenantIDEQ(tenantID))
	}
	po, err := builder.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, agentbiz.ErrAgentNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *agentRepo) SetPublished(ctx context.Context, id int64, published bool) (*ent.Agent, error) {
	builder := r.data.db.Agent.UpdateOneID(id).
		Where(agent.IDEQ(id), agent.StatusNEQ(3), agent.DeletedAtIsNil()).
		SetPublished(published)
	if published {
		builder.SetPublishedAt(time.Now())
	} else {
		builder.ClearPublishedAt().SetIsDefault(false)
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.Where(agent.TenantIDEQ(tenantID))
	}
	po, err := builder.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, agentbiz.ErrAgentNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *agentRepo) DeleteAgent(ctx context.Context, id int64) error {
	if _, err := r.FindByID(ctx, id); err != nil {
		return err
	}
	conditions := []predicate.Agent{agent.IDEQ(id), agent.StatusNEQ(3), agent.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, agent.TenantIDEQ(tenantID))
	}
	_, err := r.data.db.Agent.Update().Where(conditions...).SetStatus(3).SetIsDefault(false).Save(ctx)
	return err
}

func (r *agentRepo) ReplaceAgentBindings(ctx context.Context, agentID int64, bindings agentbiz.AgentBindings) error {
	po, err := r.FindByID(ctx, agentID)
	if err != nil {
		return err
	}
	tenantID := TenantIDFromCtx(ctx)
	if tenantID == 0 {
		tenantID = po.TenantID
	}
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	if _, err = tx.AgentTool.Delete().Where(agenttool.AgentIDEQ(agentID)).Exec(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err = tx.AgentDatabase.Delete().Where(agentdatabase.AgentIDEQ(agentID)).Exec(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err = tx.AgentWorkflow.Delete().Where(agentworkflow.AgentIDEQ(agentID)).Exec(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	for _, b := range bindings.Tools {
		if b.ToolID <= 0 {
			continue
		}
		if _, err = tx.AgentTool.Create().
			SetID(idgen.NextId()).
			SetTenantID(tenantID).
			SetAgentID(agentID).
			SetToolID(b.ToolID).
			SetEnabled(true).
			SetConfigJSON(b.ConfigJSON).
			Save(ctx); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	knowledgeConfig := make([]map[string]any, 0, len(bindings.Knowledge))
	for _, binding := range bindings.Knowledge {
		if binding.KnowledgeID <= 0 {
			continue
		}
		knowledgeConfig = append(knowledgeConfig, map[string]any{
			"knowledge_id":                binding.KnowledgeID,
			"query_mode":                  binding.QueryMode,
			"vector_top_k":                binding.VectorTopK,
			"entity_top_k":                binding.EntityTopK,
			"relation_top_k":              binding.RelationTopK,
			"chunk_top_k":                 binding.ChunkTopK,
			"score_threshold":             binding.ScoreThreshold,
			"rerank_enabled":              binding.RerankEnabled,
			"rerank_model_ref":            binding.RerankModelRef,
			"visual_verification_enabled": binding.VisualVerificationEnabled,
			"visual_verification_top_k":   binding.VisualVerificationTopK,
			"graph_hops":                  binding.GraphHops,
			"metadata_filter":             binding.MetadataFilter,
			"max_entity_tokens":           binding.MaxEntityTokens,
			"max_relation_tokens":         binding.MaxRelationTokens,
			"max_chunk_tokens":            binding.MaxChunkTokens,
			"max_total_tokens":            binding.MaxTotalTokens,
		})
	}
	update := tx.Agent.UpdateOneID(agentID).SetKnowledgeConfig(knowledgeConfig)
	if tenantID > 0 {
		update.Where(agent.TenantIDEQ(tenantID))
	}
	if err = update.Exec(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	for _, b := range bindings.Databases {
		builder := tx.AgentDatabase.Create().
			SetID(idgen.NextId()).
			SetTenantID(tenantID).
			SetAgentID(agentID).
			SetAccessMode(b.AccessMode).
			SetEnabled(true).
			SetConfigJSON(b.ConfigJSON)
		if b.SourceID > 0 {
			builder.SetSourceID(b.SourceID)
		}
		if b.TableID > 0 {
			builder.SetTableID(b.TableID)
		}
		if _, err = builder.Save(ctx); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	for _, b := range bindings.Workflows {
		if b.WorkflowID <= 0 {
			continue
		}
		if _, err = tx.AgentWorkflow.Create().
			SetID(idgen.NextId()).
			SetTenantID(tenantID).
			SetAgentID(agentID).
			SetWorkflowID(b.WorkflowID).
			SetRole(b.Role).
			SetEnabled(true).
			SetConfigJSON(b.ConfigJSON).
			Save(ctx); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (r *agentRepo) GetAgentBindings(ctx context.Context, agentID int64) (agentbiz.AgentBindings, error) {
	var out agentbiz.AgentBindings
	po, err := r.FindByID(ctx, agentID)
	if err != nil {
		return out, err
	}
	tenantID := TenantIDFromCtx(ctx)
	toolConditions := []predicate.AgentTool{agenttool.AgentIDEQ(agentID), agenttool.EnabledEQ(true)}
	if tenantID > 0 {
		toolConditions = append(toolConditions, agenttool.TenantIDEQ(tenantID))
	}
	tools, err := r.data.db.AgentTool.Query().Where(toolConditions...).All(ctx)
	if err != nil {
		return out, err
	}
	for _, row := range tools {
		out.Tools = append(out.Tools, agentbiz.AgentToolBinding{ToolID: row.ToolID, ConfigJSON: row.ConfigJSON})
	}
	for _, config := range po.KnowledgeConfig {
		knowledgeID := jsonInt64(config["knowledge_id"])
		if knowledgeID <= 0 {
			continue
		}
		out.Knowledge = append(out.Knowledge, agentbiz.AgentKnowledgeBinding{
			KnowledgeID:               knowledgeID,
			QueryMode:                 jsonString(config["query_mode"]),
			VectorTopK:                int32(jsonInt64(config["vector_top_k"])),
			EntityTopK:                int32(jsonInt64(config["entity_top_k"])),
			RelationTopK:              int32(jsonInt64(config["relation_top_k"])),
			ChunkTopK:                 int32(jsonInt64(config["chunk_top_k"])),
			ScoreThreshold:            jsonFloat64(config["score_threshold"]),
			RerankEnabled:             jsonBool(config["rerank_enabled"]),
			RerankModelRef:            jsonString(config["rerank_model_ref"]),
			VisualVerificationEnabled: jsonBool(config["visual_verification_enabled"]),
			VisualVerificationTopK:    int32(jsonInt64(config["visual_verification_top_k"])),
			GraphHops:                 int32(jsonInt64(config["graph_hops"])),
			MetadataFilter:            jsonMap(config["metadata_filter"]),
			MaxEntityTokens:           int32(jsonInt64(config["max_entity_tokens"])),
			MaxRelationTokens:         int32(jsonInt64(config["max_relation_tokens"])),
			MaxChunkTokens:            int32(jsonInt64(config["max_chunk_tokens"])),
			MaxTotalTokens:            int32(jsonInt64(config["max_total_tokens"])),
		})
	}
	databaseConditions := []predicate.AgentDatabase{agentdatabase.AgentIDEQ(agentID), agentdatabase.EnabledEQ(true)}
	if tenantID > 0 {
		databaseConditions = append(databaseConditions, agentdatabase.TenantIDEQ(tenantID))
	}
	databases, err := r.data.db.AgentDatabase.Query().Where(databaseConditions...).All(ctx)
	if err != nil {
		return out, err
	}
	for _, row := range databases {
		b := agentbiz.AgentDatabaseBinding{AccessMode: row.AccessMode, ConfigJSON: row.ConfigJSON}
		if row.SourceID != nil {
			b.SourceID = *row.SourceID
		}
		if row.TableID != nil {
			b.TableID = *row.TableID
		}
		out.Databases = append(out.Databases, b)
	}
	workflowConditions := []predicate.AgentWorkflow{agentworkflow.AgentIDEQ(agentID), agentworkflow.EnabledEQ(true)}
	if tenantID > 0 {
		workflowConditions = append(workflowConditions, agentworkflow.TenantIDEQ(tenantID))
	}
	workflows, err := r.data.db.AgentWorkflow.Query().Where(workflowConditions...).All(ctx)
	if err != nil {
		return out, err
	}
	for _, row := range workflows {
		out.Workflows = append(out.Workflows, agentbiz.AgentWorkflowBinding{WorkflowID: row.WorkflowID, Role: row.Role, ConfigJSON: row.ConfigJSON})
	}
	out.PluginJSON = agentToolBindingsJSON(out.Tools)
	out.KnowledgeJSON = knowledgeBindingsJSON(out.Knowledge)
	out.DatabaseJSON = agentDatabaseBindingsJSON(out.Databases)
	out.WorkflowJSON = agentWorkflowBindingsJSON(out.Workflows)
	return out, nil
}

func (r *agentRepo) EnsureTool(ctx context.Context, id int64) error {
	query := r.data.db.Tool.Query().Where(tool.IDEQ(id), tool.StatusNEQ(3), tool.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query.Where(tool.TenantIDEQ(tenantID))
	}
	t, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return pluginbiz.ErrToolNotFound
		}
		return err
	}
	if t.Status != 1 || t.ActivatedStatus != 0 {
		return pluginbiz.ErrToolNotRunnable
	}
	pluginQuery := r.data.db.Plugin.Query().Where(plugin.IDEQ(t.PluginID), plugin.StatusNEQ(3), plugin.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		pluginQuery.Where(plugin.TenantIDEQ(tenantID))
	}
	p, err := pluginQuery.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return pluginbiz.ErrToolNotFound
		}
		return err
	}
	if p.Status != 1 {
		return pluginbiz.ErrToolNotRunnable
	}
	return nil
}

func (r *agentRepo) EnsureKnowledge(ctx context.Context, id int64) error {
	query := r.data.db.Knowledge.Query().Where(knowledge.IDEQ(id), knowledge.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query.Where(knowledge.TenantIDEQ(tenantID))
	}
	k, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return knowledgebiz.ErrKnowledgeNotFound
		}
		return err
	}
	if k.Status != knowledge.StatusActive {
		return knowledgebiz.ErrKnowledgeNotRunnable
	}
	return nil
}

func (r *agentRepo) EnsureDatabase(ctx context.Context, sourceID, tableID int64, accessMode string) error {
	if sourceID > 0 {
		sourceQuery := r.data.db.DatabaseSource.Query().Where(databasesource.IDEQ(sourceID), databasesource.StatusNEQ(3), databasesource.DeletedAtIsNil())
		if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			sourceQuery.Where(databasesource.TenantIDEQ(tenantID))
		}
		source, err := sourceQuery.Only(ctx)
		if err != nil {
			if ent.IsNotFound(err) {
				return biz.ErrResourceNotFound
			}
			return err
		}
		if source.Status != 1 {
			return biz.ErrDatabaseNotRunnable
		}
	}
	if tableID > 0 || sourceID > 0 {
		tablePreds := []predicate.DatabaseTable{databasetable.StatusNEQ(3), databasetable.DeletedAtIsNil()}
		if tableID > 0 {
			tablePreds = append(tablePreds, databasetable.IDEQ(tableID))
		}
		if sourceID > 0 {
			tablePreds = append(tablePreds, databasetable.SourceIDEQ(sourceID))
		}
		if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			tablePreds = append(tablePreds, databasetable.TenantIDEQ(tenantID))
		}
		table, err := r.data.db.DatabaseTable.Query().Where(tablePreds...).First(ctx)
		if err != nil {
			if ent.IsNotFound(err) {
				return biz.ErrResourceNotFound
			}
			return err
		}
		if table.Status != 1 || table.RuntimeAccessDisabled {
			return biz.ErrDatabaseNotRunnable
		}
		if strings.EqualFold(accessMode, "write") && table.RwMode == 2 {
			return biz.ErrDatabaseNotRunnable
		}
	}
	return nil
}

func (r *agentRepo) EnsureWorkflow(ctx context.Context, id int64) error {
	query := r.data.db.Workflow.Query().Where(workflow.IDEQ(id), workflow.StatusNEQ(3), workflow.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query.Where(workflow.TenantIDEQ(tenantID))
	}
	w, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return workflowbiz.ErrWorkflowNotFound
		}
		return err
	}
	if w.Status != 1 {
		return workflowbiz.ErrWorkflowNotRunnable
	}
	return nil
}

func agentToolBindingsJSON(items []agentbiz.AgentToolBinding) string {
	type toolItem struct {
		ToolID   int64  `json:"tool_id"`
		ToolName string `json:"tool_name,omitempty"`
	}
	type pluginItem struct {
		PluginID   int64      `json:"plugin_id"`
		PluginName string     `json:"plugin_name,omitempty"`
		Tools      []toolItem `json:"tools"`
	}
	grouped := make([]pluginItem, 0)
	index := map[int64]int{}
	for _, item := range items {
		var config map[string]any
		if err := json.Unmarshal([]byte(item.ConfigJSON), &config); err != nil {
			continue
		}
		pluginID := jsonInt64(config["plugin_id"])
		if pluginID <= 0 || item.ToolID <= 0 {
			continue
		}
		pos, ok := index[pluginID]
		if !ok {
			pos = len(grouped)
			index[pluginID] = pos
			grouped = append(grouped, pluginItem{
				PluginID:   pluginID,
				PluginName: jsonString(config["plugin_name"]),
				Tools:      []toolItem{},
			})
		}
		grouped[pos].Tools = append(grouped[pos].Tools, toolItem{
			ToolID:   item.ToolID,
			ToolName: jsonString(config["tool_name"]),
		})
	}
	return jsonArray(grouped)
}

func knowledgeBindingsJSON(items []agentbiz.AgentKnowledgeBinding) string {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if item.KnowledgeID <= 0 {
			continue
		}
		out = append(out, map[string]any{
			"knowledge_id":                item.KnowledgeID,
			"query_mode":                  item.QueryMode,
			"vector_top_k":                item.VectorTopK,
			"entity_top_k":                item.EntityTopK,
			"relation_top_k":              item.RelationTopK,
			"chunk_top_k":                 item.ChunkTopK,
			"score_threshold":             item.ScoreThreshold,
			"rerank_enabled":              item.RerankEnabled,
			"rerank_model_ref":            item.RerankModelRef,
			"visual_verification_enabled": item.VisualVerificationEnabled,
			"visual_verification_top_k":   item.VisualVerificationTopK,
			"graph_hops":                  item.GraphHops,
			"metadata_filter":             item.MetadataFilter,
			"max_entity_tokens":           item.MaxEntityTokens,
			"max_relation_tokens":         item.MaxRelationTokens,
			"max_chunk_tokens":            item.MaxChunkTokens,
			"max_total_tokens":            item.MaxTotalTokens,
		})
	}
	return jsonArray(out)
}

func jsonObject(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

func jsonFloat64(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case json.Number:
		result, _ := v.Float64()
		return result
	default:
		return 0
	}
}

func jsonBool(value any) bool {
	result, _ := value.(bool)
	return result
}

func jsonMap(value any) map[string]any {
	result, _ := value.(map[string]any)
	if result == nil {
		return map[string]any{}
	}
	return result
}

func agentDatabaseBindingsJSON(items []agentbiz.AgentDatabaseBinding) string {
	type databaseItem struct {
		SourceID   int64  `json:"source_id,omitempty"`
		TableID    int64  `json:"table_id,omitempty"`
		AccessMode string `json:"access_mode"`
	}
	out := make([]databaseItem, 0, len(items))
	for _, item := range items {
		if item.SourceID <= 0 && item.TableID <= 0 {
			continue
		}
		mode := item.AccessMode
		if mode != "write" {
			mode = "read"
		}
		out = append(out, databaseItem{SourceID: item.SourceID, TableID: item.TableID, AccessMode: mode})
	}
	return jsonArray(out)
}

func agentWorkflowBindingsJSON(items []agentbiz.AgentWorkflowBinding) string {
	type workflowItem struct {
		WorkflowID int64  `json:"workflow_id"`
		Role       string `json:"role"`
	}
	out := make([]workflowItem, 0, len(items))
	for _, item := range items {
		if item.WorkflowID <= 0 {
			continue
		}
		role := item.Role
		if role != "entry" && role != "tool" {
			continue
		}
		out = append(out, workflowItem{WorkflowID: item.WorkflowID, Role: role})
	}
	return jsonArray(out)
}

func jsonArray(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return "[]"
	}
	return string(data)
}

func jsonInt64(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	case int64:
		return n
	case int:
		return int64(n)
	case string:
		i, _ := strconv.ParseInt(n, 10, 64)
		return i
	default:
		return 0
	}
}

func jsonString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
