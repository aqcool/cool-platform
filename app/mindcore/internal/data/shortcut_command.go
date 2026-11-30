package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/shortcutcommand"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type shortcutCommandRepo struct {
	data *Data
}

func NewShortcutCommandRepo(data *Data) biz.ShortcutCommandRepo {
	return &shortcutCommandRepo{data: data}
}

func (r *shortcutCommandRepo) ListDraftByAgentID(ctx context.Context, agentID int64) ([]*ent.ShortcutCommand, error) {
	q := r.data.db.ShortcutCommand.Query().
		Where(
			shortcutcommand.AgentIDEQ(agentID),
			shortcutcommand.IsOnlineEQ(0),
		)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(shortcutcommand.TenantIDEQ(tenantID))
	}
	return q.All(ctx)
}

func (r *shortcutCommandRepo) ListDraftByObjectAndCommandIDs(ctx context.Context, objectID int64, commandIDs []int64) ([]*ent.ShortcutCommand, error) {
	if len(commandIDs) == 0 {
		return nil, nil
	}
	q := r.data.db.ShortcutCommand.Query().
		Where(
			shortcutcommand.ObjectIDEQ(objectID),
			shortcutcommand.CommandIDIn(commandIDs...),
			shortcutcommand.IsOnlineEQ(0),
		)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(shortcutcommand.TenantIDEQ(tenantID))
	}
	return q.All(ctx)
}

func (r *shortcutCommandRepo) PublishCommands(ctx context.Context, objectID int64, commandIDs []int64) error {
	var drafts []*ent.ShortcutCommand
	var err error
	if len(commandIDs) > 0 {
		drafts, err = r.ListDraftByObjectAndCommandIDs(ctx, objectID, commandIDs)
	} else {
		drafts, err = r.data.db.ShortcutCommand.Query().
			Where(shortcutcommand.ObjectIDEQ(objectID), shortcutcommand.IsOnlineEQ(0)).
			All(ctx)
	}
	if err != nil {
		return err
	}
	if len(drafts) == 0 {
		return nil
	}

	online, err := r.data.db.ShortcutCommand.Query().
		Where(
			shortcutcommand.ObjectIDEQ(objectID),
			shortcutcommand.IsOnlineEQ(1),
		).
		All(ctx)
	if err != nil {
		return err
	}
	onlineByCmd := make(map[int64]*ent.ShortcutCommand, len(online))
	for _, row := range online {
		onlineByCmd[row.CommandID] = row
	}

	for _, draft := range drafts {
		if existing, ok := onlineByCmd[draft.CommandID]; ok {
			_, err = r.data.db.ShortcutCommand.UpdateOneID(existing.ID).
				SetCommandName(draft.CommandName).
				SetShortcutCommand(draft.ShortcutCommand).
				SetDescription(draft.Description).
				SetSendType(draft.SendType).
				SetToolType(draft.ToolType).
				SetWorkFlowID(draft.WorkFlowID).
				SetPluginID(draft.PluginID).
				SetPluginToolName(draft.PluginToolName).
				SetTemplateQuery(draft.TemplateQuery).
				SetComponents(draft.Components).
				SetCardSchema(draft.CardSchema).
				SetToolInfo(draft.ToolInfo).
				SetStatus(draft.Status).
				SetShortcutIcon(draft.ShortcutIcon).
				SetPluginToolID(draft.PluginToolID).
				SetSource(draft.Source).
				SetTriggerKeywords(draft.TriggerKeywords).
				SetCommandJSON(draft.CommandJSON).
				SetAgentID(draft.AgentID).
				Save(ctx)
			if err != nil {
				return err
			}
			continue
		}
		builder := r.data.db.ShortcutCommand.Create().
			SetID(idgen.NextId()).
			SetObjectID(draft.ObjectID).
			SetCommandID(draft.CommandID).
			SetCommandName(draft.CommandName).
			SetShortcutCommand(draft.ShortcutCommand).
			SetDescription(draft.Description).
			SetSendType(draft.SendType).
			SetToolType(draft.ToolType).
			SetWorkFlowID(draft.WorkFlowID).
			SetPluginID(draft.PluginID).
			SetPluginToolName(draft.PluginToolName).
			SetAgentID(draft.AgentID).
			SetIsOnline(1).
			SetStatus(draft.Status).
			SetCreatorID(draft.CreatorID).
			SetPluginToolID(draft.PluginToolID).
			SetSource(draft.Source)
		if draft.TemplateQuery != "" {
			builder.SetTemplateQuery(draft.TemplateQuery)
		}
		if draft.Components != "" {
			builder.SetComponents(draft.Components)
		}
		if draft.CardSchema != "" {
			builder.SetCardSchema(draft.CardSchema)
		}
		if draft.ToolInfo != "" {
			builder.SetToolInfo(draft.ToolInfo)
		}
		if draft.ShortcutIcon != "" {
			builder.SetShortcutIcon(draft.ShortcutIcon)
		}
		if draft.TriggerKeywords != "" {
			builder.SetTriggerKeywords(draft.TriggerKeywords)
		}
		if draft.CommandJSON != "" {
			builder.SetCommandJSON(draft.CommandJSON)
		}
		if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			builder.SetTenantID(tenantID)
		}
		if _, err = builder.Save(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (r *shortcutCommandRepo) Create(ctx context.Context, cmd *ent.ShortcutCommand) (*ent.ShortcutCommand, error) {
	if cmd.CommandID == 0 {
		cmd.CommandID = idgen.NextId()
	}
	builder := r.data.db.ShortcutCommand.Create().
		SetID(idgen.NextId()).
		SetObjectID(cmd.ObjectID).
		SetCommandID(cmd.CommandID).
		SetCommandName(cmd.CommandName).
		SetShortcutCommand(cmd.ShortcutCommand).
		SetDescription(cmd.Description).
		SetSendType(cmd.SendType).
		SetToolType(cmd.ToolType).
		SetWorkFlowID(cmd.WorkFlowID).
		SetPluginID(cmd.PluginID).
		SetPluginToolName(cmd.PluginToolName).
		SetAgentID(cmd.AgentID).
		SetIsOnline(cmd.IsOnline).
		SetStatus(cmd.Status).
		SetCreatorID(cmd.CreatorID).
		SetPluginToolID(cmd.PluginToolID).
		SetSource(cmd.Source)
	if cmd.TemplateQuery != "" {
		builder.SetTemplateQuery(cmd.TemplateQuery)
	}
	if cmd.Components != "" {
		builder.SetComponents(cmd.Components)
	}
	if cmd.CardSchema != "" {
		builder.SetCardSchema(cmd.CardSchema)
	}
	if cmd.ToolInfo != "" {
		builder.SetToolInfo(cmd.ToolInfo)
	}
	if cmd.ShortcutIcon != "" {
		builder.SetShortcutIcon(cmd.ShortcutIcon)
	}
	if cmd.TriggerKeywords != "" {
		builder.SetTriggerKeywords(cmd.TriggerKeywords)
	}
	if cmd.CommandJSON != "" {
		builder.SetCommandJSON(cmd.CommandJSON)
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	} else if cmd.TenantID > 0 {
		builder.SetTenantID(cmd.TenantID)
	}
	return builder.Save(ctx)
}

func (r *shortcutCommandRepo) Update(ctx context.Context, cmd *ent.ShortcutCommand) (*ent.ShortcutCommand, error) {
	builder := r.data.db.ShortcutCommand.UpdateOneID(cmd.ID).
		SetCommandName(cmd.CommandName).
		SetShortcutCommand(cmd.ShortcutCommand).
		SetDescription(cmd.Description).
		SetSendType(cmd.SendType).
		SetToolType(cmd.ToolType).
		SetWorkFlowID(cmd.WorkFlowID).
		SetPluginID(cmd.PluginID).
		SetPluginToolName(cmd.PluginToolName).
		SetTemplateQuery(cmd.TemplateQuery).
		SetComponents(cmd.Components).
		SetCardSchema(cmd.CardSchema).
		SetToolInfo(cmd.ToolInfo).
		SetStatus(cmd.Status).
		SetShortcutIcon(cmd.ShortcutIcon).
		SetPluginToolID(cmd.PluginToolID).
		SetSource(cmd.Source).
		SetTriggerKeywords(cmd.TriggerKeywords).
		SetCommandJSON(cmd.CommandJSON)
	return builder.Save(ctx)
}

func (r *shortcutCommandRepo) FindByID(ctx context.Context, id int64) (*ent.ShortcutCommand, error) {
	q := r.data.db.ShortcutCommand.Query().Where(shortcutcommand.IDEQ(id))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(shortcutcommand.TenantIDEQ(tenantID))
	}
	po, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("ShortcutCommand", "shortcut command not found")
		}
		return nil, err
	}
	return po, nil
}

func (r *shortcutCommandRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.ShortcutCommand.DeleteOneID(id).Exec(ctx)
}

func (r *shortcutCommandRepo) ListByAgentID(ctx context.Context, agentID int64, isOnline int32, opts ...biz.ListOption) ([]*ent.ShortcutCommand, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	q := r.data.db.ShortcutCommand.Query().Where(shortcutcommand.AgentIDEQ(agentID))
	if isOnline >= 0 {
		q = q.Where(shortcutcommand.IsOnlineEQ(int(isOnline)))
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(shortcutcommand.TenantIDEQ(tenantID))
	}
	return q.Order(ent.Desc(shortcutcommand.FieldCreatedAt)).Offset(o.Offset).Limit(o.Limit).All(ctx)
}

func (r *shortcutCommandRepo) CountByAgentID(ctx context.Context, agentID int64, isOnline int32) (int, error) {
	q := r.data.db.ShortcutCommand.Query().Where(shortcutcommand.AgentIDEQ(agentID))
	if isOnline >= 0 {
		q = q.Where(shortcutcommand.IsOnlineEQ(int(isOnline)))
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(shortcutcommand.TenantIDEQ(tenantID))
	}
	return q.Count(ctx)
}

func (r *shortcutCommandRepo) FindByCommandID(ctx context.Context, commandID int64) (*ent.ShortcutCommand, error) {
	q := r.data.db.ShortcutCommand.Query().Where(shortcutcommand.CommandIDEQ(commandID))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(shortcutcommand.TenantIDEQ(tenantID))
	}
	po, err := q.First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("ShortcutCommand", "shortcut command not found")
		}
		return nil, err
	}
	return po, nil
}

func (r *shortcutCommandRepo) BindDraftCommandsToAgent(ctx context.Context, agentID int64, commandIDs []int64) error {
	if agentID <= 0 || len(commandIDs) == 0 {
		return nil
	}
	seen := make(map[int64]struct{})
	for _, cmdID := range commandIDs {
		if cmdID <= 0 {
			continue
		}
		if _, dup := seen[cmdID]; dup {
			continue
		}
		seen[cmdID] = struct{}{}

		draftQ := r.data.db.ShortcutCommand.Query().Where(
			shortcutcommand.AgentIDEQ(agentID),
			shortcutcommand.CommandIDEQ(cmdID),
			shortcutcommand.IsOnlineEQ(0),
		)
		if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			draftQ = draftQ.Where(shortcutcommand.TenantIDEQ(tenantID))
		}
		if existing, err := draftQ.Only(ctx); err == nil && existing != nil {
			if existing.ObjectID != agentID {
				_, err = r.data.db.ShortcutCommand.UpdateOneID(existing.ID).SetObjectID(agentID).Save(ctx)
			}
			continue
		} else if err != nil && !ent.IsNotFound(err) {
			return err
		}

		src, err := r.FindByCommandID(ctx, cmdID)
		if err != nil {
			if errors.IsNotFound(err) {
				continue
			}
			return err
		}
		if src.IsOnline == 0 && src.AgentID == agentID {
			continue
		}
		clone := *src
		clone.AgentID = agentID
		clone.ObjectID = agentID // Coze PublishCMDs keys object_id = agent id
		clone.IsOnline = 0
		clone.CreatorID = src.CreatorID
		if _, err = r.Create(ctx, &clone); err != nil {
			return err
		}
	}
	return nil
}
