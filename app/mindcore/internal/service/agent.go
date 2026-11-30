package service

import (
	"context"
	"encoding/json"
	"log/slog"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	agentbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/agent"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"
)

// AgentService is the agent service.
type AgentService struct {
	v1.UnimplementedAgentServiceServer

	uc  *agentbiz.AgentUsecase
	run *agentbiz.AgentRunUsecase
	log *slog.Logger
}

// NewAgentService new a AgentService.
func NewAgentService(uc *agentbiz.AgentUsecase, run *agentbiz.AgentRunUsecase, logger *slog.Logger) *AgentService {
	return &AgentService{uc: uc, run: run, log: logger}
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

func (s *AgentService) PublishAgent(ctx context.Context, req *v1.PublishAgentRequest) (*v1.Agent, error) {
	return s.uc.PublishAgent(ctx, req)
}

func (s *AgentService) UnpublishAgent(ctx context.Context, req *v1.UnpublishAgentRequest) (*v1.Agent, error) {
	return s.uc.UnpublishAgent(ctx, req)
}

func (s *AgentService) RunAgent(ctx context.Context, req *v1.RunAgentRequest) (*v1.RunAgentResponse, error) {
	return s.run.RunAgent(ctx, req)
}

func (s *AgentService) RunAgentChat(req *v1.RunAgentRequest, stream v1.AgentService_RunAgentChatServer) error {
	errorEmitted := false
	err := s.run.RunAgentChat(stream.Context(), req, func(event *agentbiz.AgentChatEvent) error {
		if event == nil {
			return nil
		}
		if event.Event == "chat.error" {
			errorEmitted = true
		}
		data, err := mapToStructPB(event.Data)
		if err != nil {
			return err
		}
		return stream.Send(&v1.AgentChatEvent{
			Event:               event.Event,
			AgentRunId:          event.AgentRunID,
			WorkflowExecutionId: event.WorkflowExecutionID,
			SessionId:           event.SessionID,
			NodeId:              event.NodeID,
			Content:             event.Content,
			Data:                data,
		})
	})
	// 业务层已下发 chat.error 事件时不再向上返回错误，避免 Kratos SSE Close 追加重复的 error 帧。
	if err != nil && errorEmitted {
		return nil
	}
	return err
}

// mapToStructPB 通过 JSON 往返将任意可序列化 map 转为 structpb.Struct，
// 避免 structpb.NewStruct 拒绝自定义结构体或具名枚举类型。
func mapToStructPB(data map[string]any) (*structpb.Struct, error) {
	if len(data) == 0 {
		return nil, nil
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	st := &structpb.Struct{}
	if err := protojson.Unmarshal(raw, st); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *AgentService) GetAgentRun(ctx context.Context, req *v1.GetAgentRunRequest) (*v1.AgentRun, error) {
	return s.run.GetAgentRun(ctx, req)
}

func (s *AgentService) ListAgentRuns(ctx context.Context, req *v1.ListAgentRunsRequest) (*v1.ListAgentRunsResponse, error) {
	return s.run.ListAgentRuns(ctx, req)
}

func (s *AgentService) GetUserRecentlyEditAgents(ctx context.Context, req *v1.GetUserRecentlyEditAgentsRequest) (*v1.GetUserRecentlyEditAgentsResponse, error) {
	return s.uc.GetUserRecentlyEditAgents(ctx, req)
}
