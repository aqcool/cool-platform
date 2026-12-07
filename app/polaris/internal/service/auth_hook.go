package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type AuthHookService struct {
	v1.UnimplementedAuthHookServiceServer
	uc *biz.AuthHookUsecase
}

func NewAuthHookService(uc *biz.AuthHookUsecase) *AuthHookService {
	return &AuthHookService{uc: uc}
}

func (s *AuthHookService) ListAuthHooks(ctx context.Context, _ *emptypb.Empty) (*v1.ListAuthHooksResponse, error) {
	return s.uc.ListFromProto(ctx)
}

func (s *AuthHookService) CreateAuthHook(ctx context.Context, req *v1.CreateAuthHookRequest) (*v1.CreateAuthHookResponse, error) {
	return s.uc.CreateFromProto(ctx, req)
}

func (s *AuthHookService) UpdateAuthHook(ctx context.Context, req *v1.UpdateAuthHookRequest) (*v1.AuthHookConfig, error) {
	return s.uc.UpdateFromProto(ctx, req)
}

func (s *AuthHookService) DeleteAuthHook(ctx context.Context, req *v1.DeleteAuthHookRequest) (*emptypb.Empty, error) {
	if err := s.uc.DeleteFromProto(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *AuthHookService) TestAuthHook(ctx context.Context, req *v1.TestAuthHookRequest) (*v1.TestAuthHookResponse, error) {
	return s.uc.TestFromProto(ctx, req.GetId())
}
