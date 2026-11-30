package biz

import (
	"context"
	"time"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ShortcutCommandUsecase manages shortcut command CRUD.
type ShortcutCommandUsecase struct {
	repo ShortcutCommandRepo
	log  *log.Helper
}

// NewShortcutCommandUsecase creates a ShortcutCommandUsecase.
func NewShortcutCommandUsecase(repo ShortcutCommandRepo, logger log.Logger) *ShortcutCommandUsecase {
	return &ShortcutCommandUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

func (uc *ShortcutCommandUsecase) CreateShortcutCommand(ctx context.Context, req *v1.CreateShortcutCommandRequest) (*v1.ShortcutCommand, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	if req.AgentId <= 0 {
		return nil, errors.BadRequest("ShortcutCommand", "agent_id is required")
	}
	objectID := req.ObjectId
	if objectID == 0 {
		objectID = req.AgentId
	}
	cmd := &ent.ShortcutCommand{
		ObjectID:        objectID,
		CommandID:       req.CommandId,
		CommandName:     req.CommandName,
		ShortcutCommand: req.ShortcutCommand,
		Description:     req.Description,
		SendType:        int(req.SendType),
		ToolType:        int(req.ToolType),
		WorkFlowID:      req.WorkFlowId,
		PluginID:        req.PluginId,
		PluginToolName:  req.PluginToolName,
		TemplateQuery:   req.TemplateQuery,
		Components:      req.Components,
		CardSchema:      req.CardSchema,
		ToolInfo:        req.ToolInfo,
		AgentID:         req.AgentId,
		ShortcutIcon:    req.ShortcutIcon,
		PluginToolID:    req.PluginToolId,
		Source:          int(req.Source),
		TriggerKeywords: req.TriggerKeywords,
		CommandJSON:     req.CommandJson,
		Status:          1,
		IsOnline:        0,
		CreatorID:       actor.UserID,
		TenantID:        actor.TenantID,
	}
	created, err := uc.repo.Create(ctx, cmd)
	if err != nil {
		return nil, err
	}
	return convertShortcutCommandToProto(created), nil
}

func (uc *ShortcutCommandUsecase) UpdateShortcutCommand(ctx context.Context, req *v1.UpdateShortcutCommandRequest) (*v1.ShortcutCommand, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if req.CommandName != "" {
		existing.CommandName = req.CommandName
	}
	if req.ShortcutCommand != "" {
		existing.ShortcutCommand = req.ShortcutCommand
	}
	if req.Description != "" {
		existing.Description = req.Description
	}
	if req.SendType != 0 {
		existing.SendType = int(req.SendType)
	}
	if req.ToolType != 0 {
		existing.ToolType = int(req.ToolType)
	}
	if req.WorkFlowId != 0 {
		existing.WorkFlowID = req.WorkFlowId
	}
	if req.PluginId != 0 {
		existing.PluginID = req.PluginId
	}
	if req.PluginToolName != "" {
		existing.PluginToolName = req.PluginToolName
	}
	if req.TemplateQuery != "" {
		existing.TemplateQuery = req.TemplateQuery
	}
	if req.Components != "" {
		existing.Components = req.Components
	}
	if req.CardSchema != "" {
		existing.CardSchema = req.CardSchema
	}
	if req.ToolInfo != "" {
		existing.ToolInfo = req.ToolInfo
	}
	if req.Status != 0 {
		existing.Status = int(req.Status)
	}
	if req.ShortcutIcon != "" {
		existing.ShortcutIcon = req.ShortcutIcon
	}
	if req.PluginToolId != 0 {
		existing.PluginToolID = req.PluginToolId
	}
	if req.Source != 0 {
		existing.Source = int(req.Source)
	}
	if req.TriggerKeywords != "" {
		existing.TriggerKeywords = req.TriggerKeywords
	}
	if req.CommandJson != "" {
		existing.CommandJSON = req.CommandJson
	}
	existing.UpdatedAt = time.Now()
	updated, err := uc.repo.Update(ctx, existing)
	if err != nil {
		return nil, err
	}
	return convertShortcutCommandToProto(updated), nil
}

func (uc *ShortcutCommandUsecase) GetShortcutCommand(ctx context.Context, req *v1.GetShortcutCommandRequest) (*v1.ShortcutCommand, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	cmd, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertShortcutCommandToProto(cmd), nil
}

func (uc *ShortcutCommandUsecase) DeleteShortcutCommand(ctx context.Context, req *v1.DeleteShortcutCommandRequest) (*v1.ShortcutCommand, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	cmd, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return convertShortcutCommandToProto(cmd), nil
}

func (uc *ShortcutCommandUsecase) ListShortcutCommands(ctx context.Context, req *v1.ListShortcutCommandsRequest) (*v1.ListShortcutCommandsResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	opts := []ListOption{
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}
	items, err := uc.repo.ListByAgentID(ctx, req.AgentId, req.IsOnline, opts...)
	if err != nil {
		return nil, err
	}
	total, err := uc.repo.CountByAgentID(ctx, req.AgentId, req.IsOnline)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.ShortcutCommand, 0, len(items))
	for _, item := range items {
		out = append(out, convertShortcutCommandToProto(item))
	}
	return &v1.ListShortcutCommandsResponse{Items: out, Total: int32(total)}, nil
}

func convertShortcutCommandToProto(cmd *ent.ShortcutCommand) *v1.ShortcutCommand {
	if cmd == nil {
		return nil
	}
	return &v1.ShortcutCommand{
		Id:              cmd.ID,
		ObjectId:        cmd.ObjectID,
		CommandId:       cmd.CommandID,
		CommandName:     cmd.CommandName,
		ShortcutCommand: cmd.ShortcutCommand,
		Description:     cmd.Description,
		SendType:        int32(cmd.SendType),
		ToolType:        int32(cmd.ToolType),
		WorkFlowId:      cmd.WorkFlowID,
		PluginId:        cmd.PluginID,
		PluginToolName:  cmd.PluginToolName,
		TemplateQuery:   cmd.TemplateQuery,
		Components:      cmd.Components,
		CardSchema:      cmd.CardSchema,
		ToolInfo:        cmd.ToolInfo,
		Status:          int32(cmd.Status),
		CreatorId:       cmd.CreatorID,
		IsOnline:        int32(cmd.IsOnline),
		AgentId:         cmd.AgentID,
		ShortcutIcon:    cmd.ShortcutIcon,
		PluginToolId:    cmd.PluginToolID,
		Source:          int32(cmd.Source),
		TriggerKeywords: cmd.TriggerKeywords,
		CommandJson:     cmd.CommandJSON,
		TenantId:        cmd.TenantID,
		CreatedAt:       timestamppb.New(cmd.CreatedAt),
		UpdatedAt:       timestamppb.New(cmd.UpdatedAt),
	}
}
