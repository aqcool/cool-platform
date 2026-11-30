package data

import (
	"context"
	"strconv"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agenttooldraft"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agenttoolversion"
	"github.com/yitter/idgenerator-go/idgen"
)

type agentToolPublishRepo struct {
	data *Data
}

func NewAgentToolPublishRepo(data *Data) biz.AgentToolPublishRepo {
	return &agentToolPublishRepo{data: data}
}

func (r *agentToolPublishRepo) ReplaceToolDrafts(ctx context.Context, agentID int64, bindings []biz.AgentToolBinding) error {
	del := r.data.db.AgentToolDraft.Delete().Where(agenttooldraft.AgentIDEQ(agentID))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		del = del.Where(agenttooldraft.TenantIDEQ(tenantID))
	}
	if _, err := del.Exec(ctx); err != nil {
		return err
	}
	seen := make(map[int64]struct{})
	for _, b := range bindings {
		if b.ToolID <= 0 || b.PluginID <= 0 {
			continue
		}
		if _, ok := seen[b.ToolID]; ok {
			continue
		}
		seen[b.ToolID] = struct{}{}

		toolRow, err := r.data.db.Tool.Get(ctx, b.ToolID)
		if err != nil {
			if ent.IsNotFound(err) {
				continue
			}
			return err
		}
		toolName := b.ToolName
		if toolName == "" {
			toolName = toolRow.Name
		}
		toolVer := toolRow.Version
		if toolVer == "" {
			toolVer = "v1"
		}
		builder := r.data.db.AgentToolDraft.Create().
			SetID(idgen.NextId()).
			SetAgentID(agentID).
			SetPluginID(b.PluginID).
			SetToolID(b.ToolID).
			SetToolName(toolName).
			SetToolVersion(toolVer).
			SetSubURL(toolRow.SubURL).
			SetMethod(strconv.FormatInt(int64(toolRow.Method), 10))
		if len(toolRow.Operation) > 0 {
			builder.SetOperation(toolRow.Operation)
		}
		if toolRow.APISchemaJSON != "" {
			builder.SetConfigJSON(toolRow.APISchemaJSON)
		}
		if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			builder.SetTenantID(tenantID)
		}
		if _, err := builder.Save(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (r *agentToolPublishRepo) ListDraftsByAgentID(ctx context.Context, agentID int64) ([]*ent.AgentToolDraft, error) {
	q := r.data.db.AgentToolDraft.Query().Where(agenttooldraft.AgentIDEQ(agentID))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(agenttooldraft.TenantIDEQ(tenantID))
	}
	return q.All(ctx)
}

func (r *agentToolPublishRepo) BatchCreateVersions(ctx context.Context, agentID int64, agentVersion string, drafts []*ent.AgentToolDraft) error {
	if len(drafts) == 0 {
		return nil
	}
	for _, d := range drafts {
		builder := r.data.db.AgentToolVersion.Create().
			SetID(idgen.NextId()).
			SetAgentID(agentID).
			SetPluginID(d.PluginID).
			SetToolID(d.ToolID).
			SetAgentVersion(agentVersion).
			SetToolName(d.ToolName).
			SetToolVersion(d.ToolVersion).
			SetSubURL(d.SubURL).
			SetMethod(d.Method).
			SetSource(d.Source).
			SetSort(d.Sort)
		if d.Operation != nil {
			builder.SetOperation(d.Operation)
		}
		if d.ConfigJSON != "" {
			builder.SetConfigJSON(d.ConfigJSON)
		}
		if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			builder.SetTenantID(tenantID)
		}
		if _, err := builder.Save(ctx); err != nil {
			if ent.IsConstraintError(err) {
				existing, qerr := r.data.db.AgentToolVersion.Query().
					Where(
						agenttoolversion.AgentIDEQ(agentID),
						agenttoolversion.ToolIDEQ(d.ToolID),
						agenttoolversion.AgentVersionEQ(agentVersion),
					).
					Only(ctx)
				if qerr != nil {
					return err
				}
				upd := r.data.db.AgentToolVersion.UpdateOneID(existing.ID).
					SetPluginID(d.PluginID).
					SetToolName(d.ToolName).
					SetToolVersion(d.ToolVersion).
					SetSubURL(d.SubURL).
					SetMethod(d.Method).
					SetSource(d.Source).
					SetSort(d.Sort)
				if d.Operation != nil {
					upd.SetOperation(d.Operation)
				}
				if d.ConfigJSON != "" {
					upd.SetConfigJSON(d.ConfigJSON)
				}
				if _, err = upd.Save(ctx); err != nil {
					return err
				}
				continue
			}
			return err
		}
	}
	return nil
}
