package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
)

// AgentService is the agent service.
type AgentService struct {
	v1.UnimplementedAgentServiceServer

	uc  *biz.AgentUsecase
	log *log.Helper
}

// NewAgentService new a AgentService.
func NewAgentService(uc *biz.AgentUsecase, logger log.Logger) *AgentService {
	return &AgentService{uc: uc, log: log.NewHelper(logger)}
}

func (s *AgentService) CreateAgent(ctx context.Context, req *v1.CreateAgentRequest) (*v1.Agent, error) {
	return s.uc.CreateAgent(ctx, req)
}

func (s *AgentService) GetAgent(ctx context.Context, req *v1.GetAgentRequest) (*v1.Agent, error) {
	return s.uc.GetAgent(ctx, req)
}

func (s *AgentService) UpdateAgent(ctx context.Context, req *v1.UpdateAgentRequest) (*v1.Agent, error) {
	return s.uc.UpdateAgent(ctx, req)
}

func (s *AgentService) ListAgents(ctx context.Context, req *v1.ListAgentsRequest) (*v1.ListAgentsResponse, error) {
	return s.uc.ListAgents(ctx, req)
}

func (s *AgentService) DeleteAgent(ctx context.Context, req *v1.DeleteAgentRequest) (*v1.Agent, error) {
	return s.uc.DeleteAgent(ctx, req)
}

func (s *AgentService) CreateAgentVersion(ctx context.Context, req *v1.CreateAgentVersionRequest) (*v1.AgentVersion, error) {
	return s.uc.CreateAgentVersionForService(ctx, req)
}

func (s *AgentService) PublishAgent(ctx context.Context, req *v1.PublishAgentRequest) (*v1.AgentVersion, error) {
	return s.uc.PublishAgentForService(ctx, req)
}

func (s *AgentService) GetAgentVersion(ctx context.Context, req *v1.GetAgentVersionRequest) (*v1.AgentVersion, error) {
	return s.uc.GetAgentVersionForService(ctx, req)
}

func (s *AgentService) ListAgentVersions(ctx context.Context, req *v1.ListAgentVersionsRequest) (*v1.AgentVersionResponse, error) {
	return s.uc.ListAgentVersionsForService(ctx, req)
}

func (s *AgentService) CopyAgent(ctx context.Context, req *v1.CopyAgentRequest) (*v1.Agent, error) {
	return s.uc.CopyAgent(ctx, req)
}

func (s *AgentService) CheckAgentVersionNumber(ctx context.Context, req *v1.CheckAgentVersionNumberRequest) (*v1.CheckAgentVersionNumberResponse, error) {
	return s.uc.CheckAgentVersionNumber(ctx, req)
}

func (s *AgentService) GetPublishRecordList(ctx context.Context, req *v1.GetPublishRecordListRequest) (*v1.PublishRecordResponse, error) {
	return s.uc.GetPublishRecordList(ctx, req)
}

func (s *AgentService) GetPublishRecordDetail(ctx context.Context, req *v1.GetPublishRecordDetailRequest) (*v1.PublishRecord, error) {
	return s.uc.GetPublishRecordDetail(ctx, req)
}

func (s *AgentService) GetPublishConnectorList(ctx context.Context, req *v1.GetPublishConnectorListRequest) (*v1.PublishConnectorListResponse, error) {
	return s.uc.GetPublishConnectorList(ctx, req)
}

func (s *AgentService) GetPublishedConnector(ctx context.Context, req *v1.GetPublishedConnectorRequest) (*v1.PublishConnector, error) {
	return s.uc.GetPublishedConnector(ctx, req)
}

func (s *AgentService) PublishAgentToConnector(ctx context.Context, req *v1.PublishAgentToConnectorRequest) (*v1.PublishConnector, error) {
	return s.uc.PublishAgentToConnector(ctx, req)
}

func (s *AgentService) UnpublishAgentFromConnector(ctx context.Context, req *v1.UnpublishAgentFromConnectorRequest) (*v1.PublishConnector, error) {
	return s.uc.UnpublishAgentFromConnector(ctx, req)
}

func (s *AgentService) GetOnlineAgent(ctx context.Context, req *v1.GetOnlineAgentRequest) (*v1.Agent, error) {
	return s.uc.GetOnlineAgent(ctx, req)
}

func (s *AgentService) GetAgentOnlineInfo(ctx context.Context, req *v1.GetAgentOnlineInfoRequest) (*v1.GetAgentOnlineInfoResponse, error) {
	return s.uc.GetAgentOnlineInfo(ctx, req)
}

func (s *AgentService) GetUserRecentlyEditAgents(ctx context.Context, req *v1.GetUserRecentlyEditAgentsRequest) (*v1.GetUserRecentlyEditAgentsResponse, error) {
	return s.uc.GetUserRecentlyEditAgents(ctx, req)
}

func (s *AgentService) MoveAgentToFolder(ctx context.Context, req *v1.MoveAgentToFolderRequest) (*v1.Agent, error) {
	return s.uc.MoveAgentToFolder(ctx, req)
}

func (s *AgentService) RollbackAgentVersion(ctx context.Context, req *v1.RollbackAgentVersionRequest) (*v1.AgentVersion, error) {
	return s.uc.RollbackAgentVersion(ctx, req)
}

func (s *AgentService) GetAgentInnerTaskList(ctx context.Context, req *v1.GetAgentInnerTaskListRequest) (*v1.GetAgentInnerTaskListResponse, error) {
	return s.uc.GetAgentInnerTaskList(ctx, req)
}

func (s *AgentService) GetOnlineAgentByApp(ctx context.Context, req *v1.GetOnlineAgentByAppRequest) (*v1.Agent, error) {
	return s.uc.GetOnlineAgentByApp(ctx, req)
}

func (s *AgentService) ListAgentTemplates(ctx context.Context, req *v1.ListAgentTemplatesRequest) (*v1.ListAgentTemplatesResponse, error) {
	return s.uc.ListAgentTemplates(ctx, req)
}