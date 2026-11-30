package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
)

// ShortcutCommandService implements ShortcutCommandService API.
type ShortcutCommandService struct {
	v1.UnimplementedShortcutCommandServiceServer

	uc  *biz.ShortcutCommandUsecase
	log *log.Helper
}

// NewShortcutCommandService creates ShortcutCommandService.
func NewShortcutCommandService(uc *biz.ShortcutCommandUsecase, logger log.Logger) *ShortcutCommandService {
	return &ShortcutCommandService{uc: uc, log: log.NewHelper(logger)}
}

func (s *ShortcutCommandService) CreateShortcutCommand(ctx context.Context, req *v1.CreateShortcutCommandRequest) (*v1.ShortcutCommand, error) {
	return s.uc.CreateShortcutCommand(ctx, req)
}

func (s *ShortcutCommandService) UpdateShortcutCommand(ctx context.Context, req *v1.UpdateShortcutCommandRequest) (*v1.ShortcutCommand, error) {
	return s.uc.UpdateShortcutCommand(ctx, req)
}

func (s *ShortcutCommandService) GetShortcutCommand(ctx context.Context, req *v1.GetShortcutCommandRequest) (*v1.ShortcutCommand, error) {
	return s.uc.GetShortcutCommand(ctx, req)
}

func (s *ShortcutCommandService) DeleteShortcutCommand(ctx context.Context, req *v1.DeleteShortcutCommandRequest) (*v1.ShortcutCommand, error) {
	return s.uc.DeleteShortcutCommand(ctx, req)
}

func (s *ShortcutCommandService) ListShortcutCommands(ctx context.Context, req *v1.ListShortcutCommandsRequest) (*v1.ListShortcutCommandsResponse, error) {
	return s.uc.ListShortcutCommands(ctx, req)
}
