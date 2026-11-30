package service

import (
	"context"
	"encoding/json"

	pb "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
)

type PlaygroundService struct {
	pb.UnimplementedPlaygroundServiceServer
	agent *biz.AgentUsecase
}

func NewPlaygroundService(agent *biz.AgentUsecase) *PlaygroundService {
	return &PlaygroundService{agent: agent}
}

func (s *PlaygroundService) GetDraftBotInfo(ctx context.Context, req *pb.GetDraftBotInfoRequest) (*pb.GetDraftBotInfoResponse, error) {
	agent, err := s.agent.GetAgent(ctx, &pb.GetAgentRequest{Id: req.BotId})
	if err != nil {
		return nil, err
	}
	return &pb.GetDraftBotInfoResponse{Data: agentToDraftBot(agent)}, nil
}

func (s *PlaygroundService) UpdateDraftBotInfo(ctx context.Context, req *pb.UpdateDraftBotInfoRequest) (*pb.UpdateDraftBotInfoResponse, error) {
	if req.BotInfo == nil || req.BotInfo.BotId <= 0 {
		return nil, biz.ErrAgentNotFound
	}
	bi := req.BotInfo
	up := &pb.UpdateAgentRequest{Id: bi.BotId}
	if bi.Name != "" {
		up.Name = &bi.Name
	}
	if bi.Description != "" {
		up.Description = &bi.Description
	}
	if bi.IconUri != "" {
		up.IconUri = &bi.IconUri
	}
	if bi.ModelInfo != "" {
		up.ModelInfo = &bi.ModelInfo
	}
	if bi.PromptInfo != "" {
		up.PromptInfo = &bi.PromptInfo
	}
	if bi.PluginInfoList != "" {
		up.PluginInfoList = &bi.PluginInfoList
	}
	if bi.WorkflowInfoList != "" {
		up.WorkflowInfoList = &bi.WorkflowInfoList
	}
	if bi.OnboardingInfo != "" {
		up.OnboardingInfo = &bi.OnboardingInfo
	}
	if bi.Knowledge != "" {
		up.Knowledge = &bi.Knowledge
	}
	if bi.VariableList != "" {
		up.VariableList = &bi.VariableList
	}
	if bi.DatabaseList != "" {
		up.DatabaseList = &bi.DatabaseList
	}
	if bi.SuggestReplyInfo != "" {
		up.SuggestReplyInfo = &bi.SuggestReplyInfo
	}
	agent, err := s.agent.UpdateAgent(ctx, up)
	if err != nil {
		return nil, err
	}
	return &pb.UpdateDraftBotInfoResponse{Data: agentToDraftBot(agent)}, nil
}

func (s *PlaygroundService) GetOnboarding(ctx context.Context, req *pb.GetOnboardingRequest) (*pb.GetOnboardingResponse, error) {
	agent, err := s.agent.GetAgent(ctx, &pb.GetAgentRequest{Id: req.BotId})
	if err != nil {
		return nil, err
	}
	out := &pb.OnboardingContent{}
	raw := agent.GetOnboardingInfo()
	if raw == "" {
		return &pb.GetOnboardingResponse{Data: out}, nil
	}
	var parsed struct {
		Prologue           string   `json:"prologue"`
		SuggestedQuestions []string `json:"suggested_questions"`
	}
	if json.Unmarshal([]byte(raw), &parsed) == nil {
		out.Prologue = parsed.Prologue
		out.SuggestedQuestions = parsed.SuggestedQuestions
	} else {
		out.Prologue = raw
	}
	return &pb.GetOnboardingResponse{Data: out}, nil
}

func agentToDraftBot(a *pb.Agent) *pb.DraftBotInfo {
	if a == nil {
		return &pb.DraftBotInfo{}
	}
	return &pb.DraftBotInfo{
		BotId:            a.Id,
		Name:             a.Name,
		Description:      a.Description,
		IconUri:          a.IconUri,
		ModelInfo:        a.ModelInfo,
		PromptInfo:       a.PromptInfo,
		PluginInfoList:   a.PluginInfoList,
		WorkflowInfoList: a.WorkflowInfoList,
		OnboardingInfo:   a.OnboardingInfo,
		Knowledge:        a.Knowledge,
		VariableList:     a.VariableList,
		DatabaseList:     a.DatabaseList,
		SuggestReplyInfo: a.SuggestReplyInfo,
		Status:           a.Status,
	}
}
