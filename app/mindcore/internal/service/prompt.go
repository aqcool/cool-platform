package service

import (
	"context"

	pb "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type PromptService struct {
	pb.UnimplementedPromptServer
	uc *biz.PromptUsecase
}

func NewPromptService(uc *biz.PromptUsecase) *PromptService {
	return &PromptService{uc: uc}
}

func (s *PromptService) CreatePrompt(ctx context.Context, req *pb.CreatePromptRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.CreatePrompt(ctx, req)
}

func (s *PromptService) GetPrompt(ctx context.Context, req *pb.GetPromptRequest) (*pb.GetPromptResponse, error) {
	return s.uc.GetPrompt(ctx, req)
}

func (s *PromptService) UpdatePrompt(ctx context.Context, req *pb.UpdatePromptRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.UpdatePrompt(ctx, req)
}

func (s *PromptService) ListPrompts(ctx context.Context, req *pb.ListPromptsRequest) (*pb.ListPromptsResponse, error) {
	return s.uc.ListPrompts(ctx, req)
}

func (s *PromptService) DeletePrompt(ctx context.Context, req *pb.DeletePromptRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DeletePrompt(ctx, req)
}
