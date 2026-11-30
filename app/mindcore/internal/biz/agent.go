package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// AgentVersionConfig holds the agent configuration for versioning.
type AgentVersionConfig struct {
	SystemPrompt           string `json:"system_prompt"`
	Model                  string `json:"model"`
	ToolsConfig            string `json:"tools_config"`
	PluginConfig           string `json:"plugin_config"`
	DatabaseConfig         string `json:"database_config"`
	KnowledgeConfig        string `json:"knowledge_config"`
	WorkflowID             *int64 `json:"workflow_id,omitempty"`
	AvatarURI              string `json:"avatar_uri,omitempty"`
	OpeningMessage         string `json:"opening_message,omitempty"`
	SuggestedQuestionsJSON string `json:"suggested_questions_json,omitempty"`
}

// AgentRepo is a Agent repo.
type AgentRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Agent, error)
	ListAgents(ctx context.Context, opts ...ListOption) ([]*ent.Agent, error)
	CountAgents(ctx context.Context, opts ListOptions) (int, error)
	CreateAgent(ctx context.Context, agent *ent.Agent) (*ent.Agent, error)
	UpdateAgent(ctx context.Context, agent *ent.Agent) (*ent.Agent, error)
	DeleteAgent(ctx context.Context, id int64) error
	ListByFolderID(ctx context.Context, folderID int64, status int, name string, page, pageSize int32, orderBy string) ([]*ent.Agent, error)
	ListByAppID(ctx context.Context, appID int64, limit int) ([]*ent.Agent, error)
}

// AgentVersionRepo is a AgentVersion repo.
type AgentVersionRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.SingleAgentVersion, error)
	ListByAgentID(ctx context.Context, agentID int64, opts ...ListOption) ([]*ent.SingleAgentVersion, error)
	CountByAgentID(ctx context.Context, agentID int64) (int, error)
	Create(ctx context.Context, version *ent.SingleAgentVersion) (*ent.SingleAgentVersion, error)
	Update(ctx context.Context, version *ent.SingleAgentVersion) (*ent.SingleAgentVersion, error)
	GetLatestVersionNumber(ctx context.Context, agentID int64) (int, error)
	FindLatestPublishedByAgentID(ctx context.Context, agentID int64) (*ent.SingleAgentVersion, error)
	FindByAgentIDAndVersionName(ctx context.Context, agentID int64, versionName string) (*ent.SingleAgentVersion, error)
	FindByAgentConnectorAndVersionName(ctx context.Context, agentID, connectorID int64, versionName string) (*ent.SingleAgentVersion, error)
	FindLatestPublishedByConnector(ctx context.Context, agentID, connectorID int64) (*ent.SingleAgentVersion, error)
	UpsertConnectorPublishedVersion(ctx context.Context, agentID, connectorID int64, versionKey string, source *ent.SingleAgentVersion) (*ent.SingleAgentVersion, error)
}

// AgentPublishRepo is a Agent publish record repo.
type AgentPublishRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.SingleAgentPublish, error)
	ListByAgentID(ctx context.Context, agentID int64, opts ...ListOption) ([]*ent.SingleAgentPublish, error)
	CountByAgentID(ctx context.Context, agentID int64) (int, error)
	Create(ctx context.Context, publish *ent.SingleAgentPublish) (*ent.SingleAgentPublish, error)
}

// AgentUsecase is a Agent usecase.
type AgentUsecase struct {
	repo        AgentRepo
	versionRepo AgentVersionRepo
	publishRepo AgentPublishRepo
	publishOrch *AgentPublishOrchestrator
	log         *log.Helper
}

// NewAgentUsecase new a Agent usecase.
func NewAgentUsecase(
	repo AgentRepo,
	versionRepo AgentVersionRepo,
	publishRepo AgentPublishRepo,
	publishOrch *AgentPublishOrchestrator,
	logger log.Logger,
) *AgentUsecase {
	return &AgentUsecase{
		repo:        repo,
		versionRepo: versionRepo,
		publishRepo: publishRepo,
		publishOrch: publishOrch,
		log:         log.NewHelper(logger),
	}
}

// CreateAgentVersion creates a new version of the agent.
func (uc *AgentUsecase) CreateAgentVersion(ctx context.Context, agentID int64, changeLog string) (*ent.SingleAgentVersion, error) {
	agent, err := uc.repo.FindByID(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if uc.publishOrch != nil {
		if syncErr := uc.publishOrch.SyncResourceDrafts(ctx, agentID, agentConfigFromEntity(agent)); syncErr != nil {
			return nil, syncErr
		}
	}

	latestNum, err := uc.versionRepo.GetLatestVersionNumber(ctx, agentID)
	if err != nil {
		latestNum = 0
	}

	config := AgentVersionConfig{
		SystemPrompt:           agent.SystemPrompt,
		Model:                  agent.Model,
		ToolsConfig:            agent.ToolsConfig,
		PluginConfig:           agent.PluginConfig,
		DatabaseConfig:         agent.DatabaseConfig,
		KnowledgeConfig:        agent.KnowledgeConfig,
		WorkflowID:             agent.WorkflowID,
		AvatarURI:              agent.AvatarURI,
		OpeningMessage:         agent.OpeningMessage,
		SuggestedQuestionsJSON: agent.SuggestedQuestionsJSON,
	}
	configJSON, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	version := &ent.SingleAgentVersion{
		AgentID:       agentID,
		VersionNumber: latestNum + 1,
		ConfigJSON:    string(configJSON),
		ChangeLog:     changeLog,
		Status:        1, // 草稿
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	return uc.versionRepo.Create(ctx, version)
}

// PublishAgent publishes an agent version with full resource cascade.
func (uc *AgentUsecase) PublishAgent(ctx context.Context, agentID int64, versionID int64, publisherID int64, tenantID int64, connectorIDs []int64) (*ent.SingleAgentVersion, error) {
	if uc.publishOrch == nil {
		return nil, errors.InternalServer("Agent", "publish orchestrator is not configured")
	}
	result, err := uc.publishOrch.Publish(ctx, AgentPublishRequest{
		AgentID:      agentID,
		VersionID:    versionID,
		PublisherID:  publisherID,
		TenantID:     tenantID,
		ConnectorIDs: connectorIDs,
	})
	if err != nil {
		return nil, err
	}
	return result.Version, nil
}

// GetAgentVersion gets an agent version by ID.
func (uc *AgentUsecase) GetAgentVersion(ctx context.Context, id int64) (*ent.SingleAgentVersion, error) {
	return uc.versionRepo.FindByID(ctx, id)
}

// ListAgentVersions lists versions of an agent.
func (uc *AgentUsecase) ListAgentVersions(ctx context.Context, agentID int64, opts ...ListOption) ([]*ent.SingleAgentVersion, error) {
	return uc.versionRepo.ListByAgentID(ctx, agentID, opts...)
}

// Service layer methods

func (uc *AgentUsecase) CreateAgent(ctx context.Context, req *v1.CreateAgentRequest) (*v1.Agent, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	agent := &ent.Agent{
		Name:       req.Name,
		TenantID:   actor.TenantID,
		CreatorID:  actor.UserID,
		CreateFrom: "scratch",
	}
	if req.FolderId > 0 {
		fid := req.FolderId
		agent.FolderID = &fid
	}
	if req.AppId > 0 {
		aid := req.AppId
		agent.AppID = &aid
	}
	if req.Description != "" {
		agent.Description = req.Description
	}
	if req.PromptInfo != "" {
		agent.SystemPrompt = req.PromptInfo
	}
	if req.ModelInfo != "" {
		agent.Model = req.ModelInfo
	}
	if req.PluginInfoList != "" {
		agent.PluginConfig = req.PluginInfoList
	}
	if req.WorkflowInfoList != "" {
		if wfID := workflowIDFromInfoList(req.WorkflowInfoList); wfID > 0 {
			agent.WorkflowID = &wfID
		}
	}
	if req.TaskInfo != "" {
		agent.ToolsConfig = req.TaskInfo
	}
	if req.DatabaseList != "" {
		agent.DatabaseConfig = req.DatabaseList
	}
	if req.Knowledge != "" {
		agent.KnowledgeConfig = req.Knowledge
	}
	if req.IconUri != "" {
		agent.AvatarURI = req.IconUri
	}
	if req.OnboardingInfo != "" {
		agent.OpeningMessage = req.OnboardingInfo
	}
	if req.SuggestReplyInfo != "" {
		agent.SuggestedQuestionsJSON = req.SuggestReplyInfo
	}
	if req.VariableList != "" {
		agent.ToolsConfig = req.VariableList
	} else if req.TaskInfo != "" {
		agent.ToolsConfig = req.TaskInfo
	}

	created, err := uc.repo.CreateAgent(ctx, agent)
	if err != nil {
		return nil, err
	}
	if uc.publishOrch != nil {
		if syncErr := uc.publishOrch.SyncResourceDrafts(ctx, created.ID, agentConfigFromEntity(created)); syncErr != nil {
			return nil, syncErr
		}
	}
	return convertAgentToProto(created), nil
}

func (uc *AgentUsecase) GetAgent(ctx context.Context, req *v1.GetAgentRequest) (*v1.Agent, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	agent, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertAgentToProto(agent), nil
}

func (uc *AgentUsecase) UpdateAgent(ctx context.Context, req *v1.UpdateAgentRequest) (*v1.Agent, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.PromptInfo != nil {
		existing.SystemPrompt = *req.PromptInfo
	}
	if req.ModelInfo != nil {
		existing.Model = *req.ModelInfo
	}
	if req.PluginInfoList != nil {
		existing.PluginConfig = *req.PluginInfoList
	}
	if req.WorkflowInfoList != nil {
		if wfID := workflowIDFromInfoList(*req.WorkflowInfoList); wfID > 0 {
			existing.WorkflowID = &wfID
		}
	}
	if req.TaskInfo != nil {
		existing.ToolsConfig = *req.TaskInfo
	}
	if req.DatabaseList != nil {
		existing.DatabaseConfig = *req.DatabaseList
	}
	if req.Knowledge != nil {
		existing.KnowledgeConfig = *req.Knowledge
	}
	if req.IconUri != nil {
		existing.AvatarURI = *req.IconUri
	}
	if req.OnboardingInfo != nil {
		existing.OpeningMessage = *req.OnboardingInfo
	}
	if req.SuggestReplyInfo != nil {
		existing.SuggestedQuestionsJSON = *req.SuggestReplyInfo
	}
	if req.VariableList != nil {
		existing.ToolsConfig = *req.VariableList
	} else if req.TaskInfo != nil {
		existing.ToolsConfig = *req.TaskInfo
	}

	updated, err := uc.repo.UpdateAgent(ctx, existing)
	if err != nil {
		return nil, err
	}
	if uc.publishOrch != nil {
		if syncErr := uc.publishOrch.SyncResourceDrafts(ctx, updated.ID, agentConfigFromEntity(updated)); syncErr != nil {
			return nil, syncErr
		}
	}
	return convertAgentToProto(updated), nil
}

func (uc *AgentUsecase) ListAgents(ctx context.Context, req *v1.ListAgentsRequest) (*v1.ListAgentsResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if req.Page < 1 {
		req.Page = 1
	}
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("app_id", filtering.TypeInt),
	)
	if err != nil {
		return nil, err
	}
	filter, err := filtering.ParseFilter(req, declarations)
	if err != nil {
		return nil, err
	}
	orderBy, err := ordering.ParseOrderBy(req)
	if err != nil {
		return nil, err
	}
	opts := []ListOption{
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}

	agents, err := uc.repo.ListAgents(ctx, opts...)
	if err != nil {
		return nil, err
	}
	total, err := uc.repo.CountAgents(ctx, ListOptions{})
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Agent, 0, len(agents))
	for _, a := range agents {
		items = append(items, convertAgentToProto(a))
	}
	return &v1.ListAgentsResponse{Items: items, Total: int32(total)}, nil
}

func (uc *AgentUsecase) DeleteAgent(ctx context.Context, req *v1.DeleteAgentRequest) (*v1.Agent, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	agent, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.DeleteAgent(ctx, req.Id); err != nil {
		return nil, err
	}
	agent.Status = 4 // deleted
	return convertAgentToProto(agent), nil
}

func (uc *AgentUsecase) CreateAgentVersionForService(ctx context.Context, req *v1.CreateAgentVersionRequest) (*v1.AgentVersion, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	version, err := uc.CreateAgentVersion(ctx, req.AgentId, req.ChangeLog)
	if err != nil {
		return nil, err
	}
	return convertAgentVersionToProto(version), nil
}

func (uc *AgentUsecase) PublishAgentForService(ctx context.Context, req *v1.PublishAgentRequest) (*v1.AgentVersion, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	publisherID := actor.UserID
	version, err := uc.PublishAgent(ctx, req.AgentId, req.VersionId, publisherID, actor.TenantID, req.ConnectorIds)
	if err != nil {
		return nil, err
	}
	return convertAgentVersionToProto(version), nil
}

func (uc *AgentUsecase) GetAgentVersionForService(ctx context.Context, req *v1.GetAgentVersionRequest) (*v1.AgentVersion, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	version, err := uc.GetAgentVersion(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertAgentVersionToProto(version), nil
}

func (uc *AgentUsecase) ListAgentVersionsForService(ctx context.Context, req *v1.ListAgentVersionsRequest) (*v1.AgentVersionResponse, error) {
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

	versions, err := uc.ListAgentVersions(ctx, req.AgentId, opts...)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.AgentVersion, 0, len(versions))
	for _, v := range versions {
		items = append(items, convertAgentVersionToProto(v))
	}
	return &v1.AgentVersionResponse{Items: items, Total: int32(len(items))}, nil
}

// CopyAgent copies an agent.
func (uc *AgentUsecase) CopyAgent(ctx context.Context, req *v1.CopyAgentRequest) (*v1.Agent, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	original, err := uc.repo.FindByID(ctx, req.AgentId)
	if err != nil {
		return nil, err
	}

	if original.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	newAgent := &ent.Agent{
		Name:       req.Name,
		TenantID:   actor.TenantID,
		CreatorID:  actor.UserID,
		CreateFrom: "duplicate",
	}
	if req.TargetFolderId > 0 {
		newAgent.FolderID = &req.TargetFolderId
	} else if original.FolderID != nil {
		newAgent.FolderID = original.FolderID
	}
	if original.AppID != nil {
		newAgent.AppID = original.AppID
	}
	newAgent.Description = original.Description
	newAgent.SystemPrompt = original.SystemPrompt
	newAgent.Model = original.Model
	newAgent.ToolsConfig = original.ToolsConfig
	newAgent.PluginConfig = original.PluginConfig
	newAgent.DatabaseConfig = original.DatabaseConfig
	newAgent.KnowledgeConfig = original.KnowledgeConfig
	if original.WorkflowID != nil {
		newAgent.WorkflowID = original.WorkflowID
	}
	if req.IconUri != "" {
		newAgent.AvatarURI = req.IconUri
	} else {
		newAgent.AvatarURI = original.AvatarURI
	}
	newAgent.OpeningMessage = original.OpeningMessage
	newAgent.SuggestedQuestionsJSON = original.SuggestedQuestionsJSON

	created, err := uc.repo.CreateAgent(ctx, newAgent)
	if err != nil {
		return nil, err
	}
	return convertAgentToProto(created), nil
}

// CheckAgentVersionNumber checks if version name is available.
func (uc *AgentUsecase) CheckAgentVersionNumber(ctx context.Context, req *v1.CheckAgentVersionNumberRequest) (*v1.CheckAgentVersionNumberResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	existing, err := uc.versionRepo.FindByAgentIDAndVersionName(ctx, req.AgentId, req.VersionName)
	if err != nil && !ent.IsNotFound(err) {
		return nil, err
	}

	if existing != nil {
		return &v1.CheckAgentVersionNumberResponse{
			Available: false,
			Message:   "version name already exists",
		}, nil
	}
	return &v1.CheckAgentVersionNumberResponse{
		Available: true,
		Message:   "version name is available",
	}, nil
}

// GetPublishRecordList gets publish records for an agent.
func (uc *AgentUsecase) GetPublishRecordList(ctx context.Context, req *v1.GetPublishRecordListRequest) (*v1.PublishRecordResponse, error) {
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

	records, err := uc.publishRepo.ListByAgentID(ctx, req.AgentId, opts...)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.PublishRecord, 0, len(records))
	for _, r := range records {
		var ver *ent.SingleAgentVersion
		if uc.versionRepo != nil {
			ver, _ = uc.versionRepo.FindByID(ctx, r.VersionID)
		}
		items = append(items, convertAgentPublishToProtoWithVersion(r, ver))
	}
	return &v1.PublishRecordResponse{Items: items, Total: int32(len(items))}, nil
}

// GetPublishRecordDetail gets a single publish record.
func (uc *AgentUsecase) GetPublishRecordDetail(ctx context.Context, req *v1.GetPublishRecordDetailRequest) (*v1.PublishRecord, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	record, err := uc.publishRepo.FindByID(ctx, req.RecordId)
	if err != nil {
		return nil, err
	}
	ver, _ := uc.versionRepo.FindByID(ctx, record.VersionID)
	return convertAgentPublishToProtoWithVersion(record, ver), nil
}

// GetPublishConnectorList gets publish connectors for an agent.
func (uc *AgentUsecase) GetPublishConnectorList(ctx context.Context, req *v1.GetPublishConnectorListRequest) (*v1.PublishConnectorListResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if uc.publishOrch == nil {
		return nil, errors.InternalServer("Agent", "publish orchestrator is not configured")
	}
	items, err := uc.publishOrch.ListPublishConnectors(ctx, req.AgentId)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.PublishConnector, 0, len(items))
	for _, c := range items {
		out = append(out, &v1.PublishConnector{
			ConnectorType:    c.ConnectorType,
			ConnectorName:    c.ConnectorName,
			ConnectorIcon:    c.ConnectorIcon,
			IsPublished:      c.IsPublished,
			PublishedAt:      c.PublishedAt,
			PublishedVersion: c.PublishedVersion,
			Config:           c.Config,
		})
	}
	return &v1.PublishConnectorListResponse{Items: out}, nil
}

// GetPublishedConnector gets a specific publish connector.
func (uc *AgentUsecase) GetPublishedConnector(ctx context.Context, req *v1.GetPublishedConnectorRequest) (*v1.PublishConnector, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if uc.publishOrch == nil {
		return nil, errors.InternalServer("Agent", "publish orchestrator is not configured")
	}
	item, err := uc.publishOrch.GetPublishedConnector(ctx, req.AgentId, req.ConnectorType)
	if err != nil {
		return nil, err
	}
	return &v1.PublishConnector{
		ConnectorType:    item.ConnectorType,
		ConnectorName:    item.ConnectorName,
		ConnectorIcon:    item.ConnectorIcon,
		IsPublished:      item.IsPublished,
		PublishedAt:      item.PublishedAt,
		PublishedVersion: item.PublishedVersion,
		Config:           item.Config,
	}, nil
}

// GetOnlineAgent gets the online version of an agent.
func (uc *AgentUsecase) GetOnlineAgent(ctx context.Context, req *v1.GetOnlineAgentRequest) (*v1.Agent, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	agent, err := uc.repo.FindByID(ctx, req.AgentId)
	if err != nil {
		return nil, err
	}

	if uc.publishOrch != nil && uc.versionRepo != nil {
		v, err := uc.publishOrch.ResolveOnlineVersion(ctx, req.AgentId, req.ConnectorType, req.Version)
		if err == nil && v != nil {
			out := agentProtoFromVersionSnapshot(agent, v)
			if req.ConnectorType != "" {
				if id, ok := connectorIDByType(req.ConnectorType); ok {
					out.ConnectorId = id
				}
				out.Version = publishVersionKey(v)
			}
			return out, nil
		}
		if req.ConnectorType != "" {
			if err != nil {
				return nil, err
			}
		}
	}
	if req.Version != "" && uc.versionRepo != nil {
		if v, err := uc.versionRepo.FindByAgentIDAndVersionName(ctx, req.AgentId, req.Version); err == nil && v != nil {
			return agentProtoFromVersionSnapshot(agent, v), nil
		}
	}
	if agent.Status == 2 && uc.versionRepo != nil {
		if v, err := uc.versionRepo.FindLatestPublishedByAgentID(ctx, req.AgentId); err == nil && v != nil {
			return agentProtoFromVersionSnapshot(agent, v), nil
		}
	}
	return convertAgentToProto(agent), nil
}

// GetAgentOnlineInfo returns online agent snapshot for a connector channel.
func (uc *AgentUsecase) GetAgentOnlineInfo(ctx context.Context, req *v1.GetAgentOnlineInfoRequest) (*v1.GetAgentOnlineInfoResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	connectorType := req.ConnectorId
	if connectorType == "" {
		connectorType = "api"
	}
	agent, err := uc.GetOnlineAgent(ctx, &v1.GetOnlineAgentRequest{
		AgentId:       req.AgentId,
		Version:       req.Version,
		ConnectorType: connectorType,
	})
	if err != nil {
		return nil, err
	}
	return &v1.GetAgentOnlineInfoResponse{Data: agent}, nil
}

func agentProtoFromVersionSnapshot(agent *ent.Agent, version *ent.SingleAgentVersion) *v1.Agent {
	out := convertAgentToProto(agent)
	if version == nil {
		return out
	}
	cfg, err := decodeAgentVersionConfig(version.ConfigJSON)
	if err != nil || cfg == nil {
		return out
	}
	out.PromptInfo = cfg.SystemPrompt
	out.ModelInfo = cfg.Model
	out.PluginInfoList = cfg.PluginConfig
	out.DatabaseList = cfg.DatabaseConfig
	out.Knowledge = cfg.KnowledgeConfig
	if cfg.AvatarURI != "" {
		out.IconUri = cfg.AvatarURI
	}
	if cfg.OpeningMessage != "" {
		out.OnboardingInfo = cfg.OpeningMessage
	}
	if cfg.SuggestedQuestionsJSON != "" {
		out.SuggestReplyInfo = cfg.SuggestedQuestionsJSON
	}
	if cfg.WorkflowID != nil && *cfg.WorkflowID > 0 {
		if b, err := json.Marshal([]map[string]any{{"workflow_id": *cfg.WorkflowID}}); err == nil {
			out.WorkflowInfoList = string(b)
		}
	}
	if cfg.ToolsConfig != "" {
		out.VariableList = cfg.ToolsConfig
	}
	return out
}

// GetUserRecentlyEditAgents gets user's recently edited agents.
func (uc *AgentUsecase) GetUserRecentlyEditAgents(ctx context.Context, req *v1.GetUserRecentlyEditAgentsRequest) (*v1.GetUserRecentlyEditAgentsResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}

	opts := []ListOption{
		ListLimit(int(limit)),
	}

	agents, err := uc.repo.ListAgents(ctx, opts...)
	if err != nil {
		return nil, err
	}

	filtered := make([]*ent.Agent, 0)
	for _, a := range agents {
		if a.CreatorID == actor.UserID {
			filtered = append(filtered, a)
		}
	}

	items := make([]*v1.Agent, 0, len(filtered))
	for _, a := range filtered {
		items = append(items, convertAgentToProto(a))
	}
	return &v1.GetUserRecentlyEditAgentsResponse{Items: items}, nil
}

// Type conversion functions

func convertAgentToProto(m *ent.Agent) *v1.Agent {
	a := &v1.Agent{
		Id:                m.ID,
		TenantId:          m.TenantID,
		CreatorId:         m.CreatorID,
		Name:              m.Name,
		Description:       m.Description,
		ModelInfo:         m.Model,
		PromptInfo:        m.SystemPrompt,
		PluginInfoList:    m.PluginConfig,
		DatabaseList:      m.DatabaseConfig,
		Knowledge:         m.KnowledgeConfig,
		IconUri:           m.AvatarURI,
		OnboardingInfo:    m.OpeningMessage,
		SuggestReplyInfo:  m.SuggestedQuestionsJSON,
		Status:            int32(m.Status),
		CreatedAt:         timestamppb.New(m.CreatedAt),
		UpdatedAt:         timestamppb.New(m.UpdatedAt),
	}
	if m.FolderID != nil {
		a.FolderId = *m.FolderID
	}
	if m.AppID != nil {
		a.AppId = *m.AppID
	}
	if m.WorkflowID != nil && *m.WorkflowID > 0 {
		if b, err := json.Marshal([]map[string]any{{"workflow_id": *m.WorkflowID}}); err == nil {
			a.WorkflowInfoList = string(b)
		}
	}
	if m.ToolsConfig != "" {
		a.VariableList = m.ToolsConfig
	}
	return a
}

func convertAgentVersionToProto(m *ent.SingleAgentVersion) *v1.AgentVersion {
	return &v1.AgentVersion{
		Id:            m.ID,
		TenantId:      m.TenantID,
		AgentId:       m.AgentID,
		VersionNumber: int32(m.VersionNumber),
		VersionName:   m.VersionName,
		Config:        m.ConfigJSON,
		ChangeLog:     m.ChangeLog,
		PublishedBy:   m.PublishedBy,
		PublishedAt:   timestamppb.New(m.PublishedAt),
		Status:        int32(m.Status),
		CreatedAt:     timestamppb.New(m.CreatedAt),
		UpdatedAt:     timestamppb.New(m.UpdatedAt),
	}
}

func (uc *AgentUsecase) PublishAgentToConnector(ctx context.Context, req *v1.PublishAgentToConnectorRequest) (*v1.PublishConnector, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	if uc.publishOrch == nil {
		return nil, errors.InternalServer("Agent", "publish orchestrator is not configured")
	}
	if err := uc.publishOrch.PublishConnector(ctx, req.AgentId, req.ConnectorType, req.Version); err != nil {
		return nil, err
	}
	return uc.GetPublishedConnector(ctx, &v1.GetPublishedConnectorRequest{
		AgentId:       req.AgentId,
		ConnectorType: req.ConnectorType,
	})
}

func (uc *AgentUsecase) UnpublishAgentFromConnector(ctx context.Context, req *v1.UnpublishAgentFromConnectorRequest) (*v1.PublishConnector, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	if uc.publishOrch == nil {
		return nil, errors.InternalServer("Agent", "publish orchestrator is not configured")
	}
	if err := uc.publishOrch.UnpublishConnector(ctx, req.AgentId, req.ConnectorType); err != nil {
		return nil, err
	}
	return uc.GetPublishedConnector(ctx, &v1.GetPublishedConnectorRequest{
		AgentId:       req.AgentId,
		ConnectorType: req.ConnectorType,
	})
}

func convertAgentPublishToProto(m *ent.SingleAgentPublish) *v1.PublishRecord {
	return &v1.PublishRecord{
		Id:            m.ID,
		TenantId:      m.TenantID,
		AgentId:       m.AgentID,
		VersionId:     m.VersionID,
		VersionNumber: 0,
		VersionName:   "",
		PublishedBy:   m.PublishedBy,
		PublishedAt:   timestamppb.New(m.PublishedAt),
		Status:        int32(m.Status),
	}
}

func convertAgentPublishToProtoWithVersion(m *ent.SingleAgentPublish, v *ent.SingleAgentVersion) *v1.PublishRecord {
	out := convertAgentPublishToProto(m)
	if v != nil {
		out.VersionNumber = int32(v.VersionNumber)
		out.VersionName = v.VersionName
		out.ChangeLog = v.ChangeLog
	}
	return out
}

// --- merged from agent_capabilities.go ---

// MoveAgentToFolder moves an agent into a resource folder (Coze library move).
func (uc *AgentUsecase) MoveAgentToFolder(ctx context.Context, req *v1.MoveAgentToFolderRequest) (*v1.Agent, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	agent, err := uc.repo.FindByID(ctx, req.AgentId)
	if err != nil {
		return nil, err
	}
	if actor.TenantID > 0 && agent.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}
	fid := req.TargetFolderId
	agent.FolderID = &fid
	updated, err := uc.repo.UpdateAgent(ctx, agent)
	if err != nil {
		return nil, err
	}
	return convertAgentToProto(updated), nil
}

// RollbackAgentVersion restores draft from a published version snapshot (Coze version rollback).
func (uc *AgentUsecase) RollbackAgentVersion(ctx context.Context, req *v1.RollbackAgentVersionRequest) (*v1.AgentVersion, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	version, err := uc.versionRepo.FindByID(ctx, req.VersionId)
	if err != nil {
		return nil, err
	}
	if version.AgentID != req.AgentId {
		return nil, errors.BadRequest("Agent", "version does not belong to agent")
	}
	if version.Status != 2 {
		return nil, errors.BadRequest("Agent", "only published versions can be rolled back to")
	}
	agent, err := uc.repo.FindByID(ctx, req.AgentId)
	if err != nil {
		return nil, err
	}
	if actor.TenantID > 0 && agent.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}
	cfg, err := decodeAgentVersionConfig(version.ConfigJSON)
	if err != nil {
		return nil, errors.BadRequest("Agent", "invalid version config")
	}
	applyAgentVersionConfigToEntity(agent, cfg)
	agent.Status = 1
	if _, err := uc.repo.UpdateAgent(ctx, agent); err != nil {
		return nil, err
	}
	if uc.publishOrch != nil {
		_ = uc.publishOrch.SyncResourceDrafts(ctx, req.AgentId, cfg)
	}
	nextNum, err := uc.versionRepo.GetLatestVersionNumber(ctx, req.AgentId)
	if err != nil {
		return nil, err
	}
	draft, err := uc.versionRepo.Create(ctx, &ent.SingleAgentVersion{
		AgentID:       req.AgentId,
		TenantID:      agent.TenantID,
		VersionNumber: nextNum + 1,
		VersionName:   fmt.Sprintf("rollback-%s", version.VersionName),
		ConfigJSON:    version.ConfigJSON,
		ChangeLog:     fmt.Sprintf("rollback from %s", version.VersionName),
		Status:        1,
	})
	if err != nil {
		return nil, err
	}
	return convertAgentVersionToProto(draft), nil
}

// GetAgentInnerTaskList lists workflows/plugins referenced as inner tasks (Coze DraftProjectInnerTaskList subset).
func (uc *AgentUsecase) GetAgentInnerTaskList(ctx context.Context, req *v1.GetAgentInnerTaskListRequest) (*v1.GetAgentInnerTaskListResponse, error) {
	if _, ok := auth.FromContext(ctx); !ok {
		return nil, auth.ErrUnauthorized
	}
	agent, err := uc.repo.FindByID(ctx, req.AgentId)
	if err != nil {
		return nil, err
	}
	var items []*v1.AgentTask
	items = append(items, parseWorkflowTasks(agent)...)
	items = append(items, parsePluginTasks(agent)...)
	return &v1.GetAgentInnerTaskListResponse{Items: items}, nil
}

func parseWorkflowTasks(agent *ent.Agent) []*v1.AgentTask {
	var out []*v1.AgentTask
	if agent.WorkflowID != nil && *agent.WorkflowID > 0 {
		out = append(out, &v1.AgentTask{
			Id: *agent.WorkflowID, Name: "default_workflow", Description: "primary workflow", Status: 1,
		})
	}
	for _, raw := range []string{agent.DatabaseConfig, agent.KnowledgeConfig} {
		out = append(out, parseIDListTasks(raw, "resource")...)
	}
	return out
}

func parseIDListTasks(raw, kind string) []*v1.AgentTask {
	if raw == "" {
		return nil
	}
	var list []map[string]any
	if json.Unmarshal([]byte(raw), &list) != nil {
		return nil
	}
	var out []*v1.AgentTask
	for _, item := range list {
		id := int64FromAny(item["database_id"])
		if id <= 0 {
			id = int64FromAny(item["knowledge_id"])
		}
		if id <= 0 {
			id = int64FromAny(item["id"])
		}
		if id <= 0 {
			continue
		}
		name, _ := item["name"].(string)
		if name == "" {
			name = fmt.Sprintf("%s-%d", kind, id)
		}
		out = append(out, &v1.AgentTask{Id: id, Name: name, Status: 1})
	}
	return out
}

func parsePluginTasks(agent *ent.Agent) []*v1.AgentTask {
	raw := agent.PluginConfig
	if raw == "" {
		return nil
	}
	var list []map[string]any
	if json.Unmarshal([]byte(raw), &list) != nil {
		return nil
	}
	var out []*v1.AgentTask
	for _, item := range list {
		id := int64FromAny(item["plugin_id"])
		if id <= 0 {
			id = int64FromAny(item["id"])
		}
		if id <= 0 {
			continue
		}
		name, _ := item["name"].(string)
		if name == "" {
			name = fmt.Sprintf("plugin-%d", id)
		}
		out = append(out, &v1.AgentTask{Id: id, Name: name, Description: "plugin tool", Status: 1})
	}
	return out
}

func int64FromAny(v any) int64 {
	switch t := v.(type) {
	case float64:
		return int64(t)
	case int64:
		return t
	case int:
		return int64(t)
	case string:
		var n int64
		fmt.Sscanf(t, "%d", &n)
		return n
	default:
		return 0
	}
}

// GetOnlineAgentByApp returns the primary published agent for an app (Coze app runtime bot).
func (uc *AgentUsecase) GetOnlineAgentByApp(ctx context.Context, req *v1.GetOnlineAgentByAppRequest) (*v1.Agent, error) {
	if _, ok := auth.FromContext(ctx); !ok {
		return nil, auth.ErrUnauthorized
	}
	agents, err := uc.repo.ListByAppID(ctx, req.AppId, 20)
	if err != nil {
		return nil, err
	}
	connectorType := req.ConnectorType
	if connectorType == "" {
		connectorType = "api"
	}
	for _, ag := range agents {
		online, err := uc.GetOnlineAgent(ctx, &v1.GetOnlineAgentRequest{
			AgentId:       ag.ID,
			Version:       req.Version,
			ConnectorType: connectorType,
		})
		if err == nil && online != nil && online.Status == 2 {
			return online, nil
		}
	}
	return nil, errors.NotFound("App", "no published agent found for app")
}

// ListAgentTemplates returns built-in templates (Coze template market subset).
func (uc *AgentUsecase) ListAgentTemplates(ctx context.Context, req *v1.ListAgentTemplatesRequest) (*v1.ListAgentTemplatesResponse, error) {
	if _, ok := auth.FromContext(ctx); !ok {
		return nil, auth.ErrUnauthorized
	}
	all := builtinAgentTemplates()
	if cat := strings.TrimSpace(req.Category); cat != "" {
		filtered := make([]*v1.AgentTemplate, 0)
		for _, t := range all {
			if t.Category == cat {
				filtered = append(filtered, t)
			}
		}
		all = filtered
	}
	return &v1.ListAgentTemplatesResponse{Items: all, Total: int32(len(all))}, nil
}

// --- merged from agent_builtin_templates.go ---

// Builtin agent templates (Coze playground templates subset).
func builtinAgentTemplates() []*v1.AgentTemplate {
	now := timestamppb.Now()
	return []*v1.AgentTemplate{
		{
			Id: 1, Name: "客服助手", Description: "解答常见问题，友好专业",
			Category: "customer_service", IsPublic: true, CreatedAt: now, UpdatedAt: now,
			Config: `{"bot_mode":"single_agent","prompt_info":"你是专业客服，简洁准确回答用户问题。"}`,
		},
		{
			Id: 2, Name: "知识库问答", Description: "基于知识库检索回答",
			Category: "knowledge", IsPublic: true, CreatedAt: now, UpdatedAt: now,
			Config: `{"bot_mode":"single_agent","prompt_info":"根据知识库内容回答，无依据时说明不知道。"}`,
		},
		{
			Id: 3, Name: "工作流驱动", Description: "通过工作流处理复杂任务",
			Category: "workflow", IsPublic: true, CreatedAt: now, UpdatedAt: now,
			Config: `{"bot_mode":"single_agent","workflow_info_list":"[]"}`,
		},
	}
}

// --- merged from agent_bindings.go ---

// applyAgentVersionConfigToEntity copies a version snapshot onto the agent row (post-publish alignment).
func applyAgentVersionConfigToEntity(agent *ent.Agent, cfg *AgentVersionConfig) {
	if agent == nil || cfg == nil {
		return
	}
	agent.SystemPrompt = cfg.SystemPrompt
	agent.Model = cfg.Model
	agent.ToolsConfig = cfg.ToolsConfig
	agent.PluginConfig = cfg.PluginConfig
	agent.DatabaseConfig = cfg.DatabaseConfig
	agent.KnowledgeConfig = cfg.KnowledgeConfig
	agent.WorkflowID = cfg.WorkflowID
	agent.AvatarURI = cfg.AvatarURI
	agent.OpeningMessage = cfg.OpeningMessage
	agent.SuggestedQuestionsJSON = cfg.SuggestedQuestionsJSON
}

// agentConfigFromEntity builds version config shape from a persisted agent row.
func agentConfigFromEntity(agent *ent.Agent) *AgentVersionConfig {
	if agent == nil {
		return &AgentVersionConfig{}
	}
	return &AgentVersionConfig{
		SystemPrompt:           agent.SystemPrompt,
		Model:                  agent.Model,
		ToolsConfig:            agent.ToolsConfig,
		PluginConfig:           agent.PluginConfig,
		DatabaseConfig:         agent.DatabaseConfig,
		KnowledgeConfig:        agent.KnowledgeConfig,
		WorkflowID:             agent.WorkflowID,
		AvatarURI:              agent.AvatarURI,
		OpeningMessage:         agent.OpeningMessage,
		SuggestedQuestionsJSON: agent.SuggestedQuestionsJSON,
	}
}

// SyncResourceDrafts mirrors agent JSON bindings into publish draft tables (Coze draft → online on publish).
func (o *AgentPublishOrchestrator) SyncResourceDrafts(ctx context.Context, agentID int64, cfg *AgentVersionConfig) error {
	if cfg == nil {
		return nil
	}
	refs := parseAgentResourceRefs(cfg)
	if o.dbPublish != nil {
		if err := o.dbPublish.ReplaceDraftBindings(ctx, agentID, refs.DatabaseIDs); err != nil {
			return err
		}
	}
	if o.toolPublish != nil {
		bindings := parsePluginToolBindings(cfg.PluginConfig)
		if err := o.toolPublish.ReplaceToolDrafts(ctx, agentID, bindings); err != nil {
			return err
		}
	}
	if o.shortcutRepo != nil {
		refs := parseAgentResourceRefs(cfg)
		if err := o.shortcutRepo.BindDraftCommandsToAgent(ctx, agentID, refs.ShortcutCommandIDs); err != nil {
			return err
		}
	}
	return nil
}

func parsePluginToolBindings(raw string) []AgentToolBinding {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "[]" {
		return nil
	}
	var generic any
	if err := json.Unmarshal([]byte(raw), &generic); err != nil {
		return nil
	}
	list, ok := generic.([]any)
	if !ok {
		return nil
	}
	var out []AgentToolBinding
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		pluginID := toInt64(m["plugin_id"])
		if pluginID <= 0 {
			continue
		}
		if tools, ok := m["tools"].([]any); ok && len(tools) > 0 {
			for _, t := range tools {
				tm, ok := t.(map[string]any)
				if !ok {
					continue
				}
				toolID := toInt64(tm["tool_id"])
				if toolID <= 0 {
					continue
				}
				name, _ := tm["tool_name"].(string)
				out = append(out, AgentToolBinding{PluginID: pluginID, ToolID: toolID, ToolName: name})
			}
			continue
		}
		toolID := toInt64(m["tool_id"])
		if toolID > 0 {
			name, _ := m["tool_name"].(string)
			out = append(out, AgentToolBinding{PluginID: pluginID, ToolID: toolID, ToolName: name})
		}
	}
	return out
}

// --- merged from agent_refs.go ---

// AgentResourceRefs holds IDs referenced by agent configuration blobs.
type AgentResourceRefs struct {
	PluginIDs          []int64
	ToolIDs            []int64
	DatabaseIDs        []int64
	KnowledgeIDs       []int64
	WorkflowID         int64
	VariablesMetaID    int64
	ShortcutCommandIDs []int64
}

func parseAgentResourceRefs(agent *AgentVersionConfig) AgentResourceRefs {
	var refs AgentResourceRefs
	if agent == nil {
		return refs
	}
	if agent.WorkflowID != nil && *agent.WorkflowID > 0 {
		refs.WorkflowID = *agent.WorkflowID
	}
	refs.PluginIDs = appendUniqueInt64(refs.PluginIDs, extractInt64IDs(agent.PluginConfig, "plugin_id", "plugin_ids")...)
	// Do not scan ToolsConfig without field names — variables_meta_id would be mistaken for tool_id.
	refs.ToolIDs = appendUniqueInt64(refs.ToolIDs, extractInt64IDs(agent.ToolsConfig, "tool_id", "tool_ids")...)
	refs.ToolIDs = appendUniqueInt64(refs.ToolIDs, extractInt64IDs(agent.PluginConfig, "tool_id", "tool_ids")...)
	refs.DatabaseIDs = appendUniqueInt64(refs.DatabaseIDs, extractInt64IDs(agent.DatabaseConfig, "database_id", "database_ids")...)
	refs.KnowledgeIDs = appendUniqueInt64(refs.KnowledgeIDs, extractInt64IDs(agent.KnowledgeConfig, "knowledge_id", "knowledge_base_ids")...)
	refs.VariablesMetaID = firstPositiveID(extractInt64IDs(agent.ToolsConfig, "variables_meta_id", "variable_meta_id")...)
	refs.ShortcutCommandIDs = appendUniqueInt64(refs.ShortcutCommandIDs, extractInt64IDs(agent.ToolsConfig, "shortcut_command", "shortcut_commands", "command_ids")...)
	refs.ShortcutCommandIDs = appendUniqueInt64(refs.ShortcutCommandIDs, parseShortcutCommandIDList(agent.ToolsConfig)...)
	return refs
}

// parseShortcutCommandIDList supports Coze draft agent shortcut_command: JSON array of command id strings.
func parseShortcutCommandIDList(raw string) []int64 {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "[]" {
		return nil
	}
	var arr []any
	if err := json.Unmarshal([]byte(raw), &arr); err != nil {
		return nil
	}
	var ids []int64
	for _, item := range arr {
		switch v := item.(type) {
		case string:
			if id := toInt64(v); id > 0 {
				ids = append(ids, id)
			}
		case float64:
			if id := int64(v); id > 0 {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

func extractInt64IDs(raw string, fieldNames ...string) []int64 {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "[]" || raw == "{}" {
		return nil
	}
	var generic any
	if err := json.Unmarshal([]byte(raw), &generic); err != nil {
		return nil
	}
	ids := collectInt64IDs(generic, fieldNames...)
	return ids
}

func collectInt64IDs(v any, fieldNames ...string) []int64 {
	switch t := v.(type) {
	case []any:
		var out []int64
		for _, item := range t {
			out = append(out, collectInt64IDs(item, fieldNames...)...)
		}
		return out
	case map[string]any:
		var out []int64
		for _, name := range fieldNames {
			if val, ok := t[name]; ok {
				out = append(out, collectInt64IDs(val, fieldNames...)...)
			}
		}
		if len(fieldNames) > 0 {
			return out
		}
		for _, key := range []string{"id", "plugin_id", "tool_id", "database_id", "knowledge_id", "workflow_id", "variables_meta_id", "variable_meta_id", "command_id"} {
			if val, ok := t[key]; ok {
				if id := toInt64(val); id > 0 {
					out = append(out, id)
				}
			}
		}
		return out
	default:
		if id := toInt64(v); id > 0 {
			return []int64{id}
		}
	}
	return nil
}

func toInt64(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	case string:
		s := strings.TrimSpace(n)
		if s == "" {
			return 0
		}
		i, err := strconv.ParseInt(s, 10, 64)
		if err == nil {
			return i
		}
	}
	return 0
}

func firstPositiveID(ids ...int64) int64 {
	for _, id := range ids {
		if id > 0 {
			return id
		}
	}
	return 0
}

func appendUniqueInt64(base []int64, more ...int64) []int64 {
	seen := make(map[int64]struct{}, len(base))
	for _, id := range base {
		seen[id] = struct{}{}
	}
	for _, id := range more {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		base = append(base, id)
	}
	return base
}

func formatMissingRef(kind string, id int64) string {
	return fmt.Sprintf("%s %d not found", kind, id)
}

// workflowIDFromInfoList reads workflow_id from workflow_info_list JSON (Coze WorkflowInfoList).
func workflowIDFromInfoList(raw string) int64 {
	return firstPositiveID(extractInt64IDs(raw, "workflow_id")...)
}

// --- merged from agent_resource_validator.go ---

// AgentResourceValidatorImpl validates publish-time resource references.
type AgentResourceValidatorImpl struct {
	agentRepo     AgentRepo
	pluginRepo    PluginRepo
	databaseRepo  DatabaseRepo
	knowledgeRepo KnowledgeRepo
	workflowRepo  WorkflowRepo
	varsMetaRepo  VariablesMetaRepo
	shortcutRepo  ShortcutCommandRepo
}

func NewAgentResourceValidator(
	agentRepo AgentRepo,
	pluginRepo PluginRepo,
	databaseRepo DatabaseRepo,
	knowledgeRepo KnowledgeRepo,
	workflowRepo WorkflowRepo,
	varsMetaRepo VariablesMetaRepo,
	shortcutRepo ShortcutCommandRepo,
) AgentResourceValidator {
	return &AgentResourceValidatorImpl{
		agentRepo:     agentRepo,
		pluginRepo:    pluginRepo,
		databaseRepo:  databaseRepo,
		knowledgeRepo: knowledgeRepo,
		workflowRepo:  workflowRepo,
		varsMetaRepo:  varsMetaRepo,
		shortcutRepo:  shortcutRepo,
	}
}

func (v *AgentResourceValidatorImpl) ValidateAgentResourceRefs(ctx context.Context, tenantID int64, refs AgentResourceRefs) error {
	for _, id := range refs.PluginIDs {
		p, err := v.pluginRepo.FindByID(ctx, id)
		if err != nil {
			return errors.BadRequest("Agent", formatMissingRef("plugin", id))
		}
		if tenantID > 0 && p.TenantID != tenantID {
			return auth.ErrForbidden
		}
	}
	for _, id := range refs.ToolIDs {
		t, err := v.pluginRepo.FindToolByID(ctx, id)
		if err != nil {
			return errors.BadRequest("Agent", formatMissingRef("tool", id))
		}
		if tenantID > 0 && t.TenantID != tenantID {
			return auth.ErrForbidden
		}
	}
	for _, id := range refs.DatabaseIDs {
		db, err := v.databaseRepo.FindByID(ctx, id)
		if err != nil {
			return errors.BadRequest("Agent", formatMissingRef("database", id))
		}
		if tenantID > 0 && db.TenantID != tenantID {
			return auth.ErrForbidden
		}
	}
	for _, id := range refs.KnowledgeIDs {
		k, err := v.knowledgeRepo.FindByID(ctx, id)
		if err != nil {
			return errors.BadRequest("Agent", formatMissingRef("knowledge", id))
		}
		if tenantID > 0 && k.TenantID != tenantID {
			return auth.ErrForbidden
		}
	}
	if refs.WorkflowID > 0 {
		wf, err := v.workflowRepo.FindByID(ctx, refs.WorkflowID)
		if err != nil {
			return errors.BadRequest("Agent", formatMissingRef("workflow", refs.WorkflowID))
		}
		if tenantID > 0 && wf.TenantID != tenantID {
			return auth.ErrForbidden
		}
	}
	if refs.VariablesMetaID > 0 {
		meta, err := v.varsMetaRepo.FindByID(ctx, refs.VariablesMetaID)
		if err != nil {
			return errors.BadRequest("Agent", formatMissingRef("variables_meta", refs.VariablesMetaID))
		}
		if tenantID > 0 && meta.TenantID != tenantID {
			return auth.ErrForbidden
		}
	}
	if v.shortcutRepo != nil {
		for _, id := range refs.ShortcutCommandIDs {
			sc, err := v.shortcutRepo.FindByCommandID(ctx, id)
			if err != nil {
				return errors.BadRequest("Agent", formatMissingRef("shortcut_command", id))
			}
			if tenantID > 0 && sc.TenantID != tenantID {
				return auth.ErrForbidden
			}
		}
	}
	return nil
}

// --- merged from agent_publish_deps.go ---

// AgentToolPublishRepo copies agent_tool_draft rows to agent_tool_version on publish.
type AgentToolPublishRepo interface {
	ListDraftsByAgentID(ctx context.Context, agentID int64) ([]*ent.AgentToolDraft, error)
	ReplaceToolDrafts(ctx context.Context, agentID int64, bindings []AgentToolBinding) error
	BatchCreateVersions(ctx context.Context, agentID int64, agentVersion string, drafts []*ent.AgentToolDraft) error
}

// AgentToolBinding is one plugin tool attached to an agent draft.
type AgentToolBinding struct {
	PluginID int64
	ToolID   int64
	ToolName string
}

// ShortcutCommandRepo supports shortcut command CRUD and publish.
type ShortcutCommandRepo interface {
	ListDraftByAgentID(ctx context.Context, agentID int64) ([]*ent.ShortcutCommand, error)
	ListDraftByObjectAndCommandIDs(ctx context.Context, objectID int64, commandIDs []int64) ([]*ent.ShortcutCommand, error)
	PublishCommands(ctx context.Context, objectID int64, commandIDs []int64) error
	Create(ctx context.Context, cmd *ent.ShortcutCommand) (*ent.ShortcutCommand, error)
	Update(ctx context.Context, cmd *ent.ShortcutCommand) (*ent.ShortcutCommand, error)
	FindByID(ctx context.Context, id int64) (*ent.ShortcutCommand, error)
	Delete(ctx context.Context, id int64) error
	ListByAgentID(ctx context.Context, agentID int64, isOnline int32, opts ...ListOption) ([]*ent.ShortcutCommand, error)
	CountByAgentID(ctx context.Context, agentID int64, isOnline int32) (int, error)
	FindByCommandID(ctx context.Context, commandID int64) (*ent.ShortcutCommand, error)
	BindDraftCommandsToAgent(ctx context.Context, agentID int64, commandIDs []int64) error
}

// AgentDatabasePublishRepo publishes draft database bindings to online_databases.
type AgentDatabasePublishRepo interface {
	ListDraftRelationsByAgentID(ctx context.Context, agentID int64) ([]*ent.AgentToDatabase, error)
	ReplaceDraftBindings(ctx context.Context, agentID int64, databaseIDs []int64) error
	PublishDatabasesForAgent(ctx context.Context, agentID int64) ([]*ent.OnlineDatabase, error)
}

// AgentPublishInfoRepo stores connector publish metadata (Coze kvstore PublishInfo).
type AgentPublishInfoRepo interface {
	Get(ctx context.Context, agentID int64) (*AgentPublishInfo, error)
	Save(ctx context.Context, info *AgentPublishInfo) error
}

// ConnectorCatalogRepo resolves connector metadata (no crossdomain).
type ConnectorCatalogRepo interface {
	ListPublishConnectors(ctx context.Context) ([]PublishConnectorCatalogEntry, error)
}

// AgentResourceValidator checks referenced resource IDs for an agent publish.
type AgentResourceValidator interface {
	ValidateAgentResourceRefs(ctx context.Context, tenantID int64, refs AgentResourceRefs) error
}

// VariablesMetaPublisher publishes draft variables meta to a versioned snapshot.
type VariablesMetaPublisher interface {
	PublishMeta(ctx context.Context, variableMetaID int64, version string) (int64, error)
}
