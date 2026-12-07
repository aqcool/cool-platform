package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type OAuthClientService struct {
	v1.UnimplementedOAuthClientServiceServer

	uc *biz.OAuthClientUsecase
}

func NewOAuthClientService(uc *biz.OAuthClientUsecase) *OAuthClientService {
	return &OAuthClientService{
		uc: uc,
	}
}

func (s *OAuthClientService) CreateOAuthClient(ctx context.Context, req *v1.CreateOAuthClientRequest) (*v1.CreateOAuthClientResponse, error) {
	return s.uc.CreateOAuthClient(ctx, req)
}

func (s *OAuthClientService) GetOAuthClient(ctx context.Context, req *v1.GetOAuthClientRequest) (*v1.OAuthClient, error) {
	return s.uc.GetOAuthClient(ctx, req)
}

func (s *OAuthClientService) ListOAuthClients(ctx context.Context, req *v1.ListOAuthClientsRequest) (*v1.ListOAuthClientsResponse, error) {
	return s.uc.ListOAuthClients(ctx, req)
}

func (s *OAuthClientService) UpdateOAuthClient(ctx context.Context, req *v1.UpdateOAuthClientRequest) (*v1.UpdateOAuthClientResponse, error) {
	return s.uc.UpdateOAuthClient(ctx, req)
}

func (s *OAuthClientService) DeleteOAuthClient(ctx context.Context, req *v1.DeleteOAuthClientRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteOAuthClient(ctx, req)
}

func (s *OAuthClientService) RegenerateClientSecret(ctx context.Context, req *v1.RegenerateClientSecretRequest) (*v1.RegenerateClientSecretResponse, error) {
	return s.uc.RegenerateClientSecret(ctx, req)
}
