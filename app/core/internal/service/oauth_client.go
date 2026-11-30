package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
)

// OAuthClientService OAuth 客户端服务
type OAuthClientService struct {
	v1.UnimplementedOAuthClientServiceServer

	uc  *biz.OAuthClientUsecase
	log *log.Helper
}

// NewOAuthClientService 创建 OAuth 客户端服务
func NewOAuthClientService(uc *biz.OAuthClientUsecase, logger log.Logger) *OAuthClientService {
	return &OAuthClientService{
		uc:  uc,
		log: log.NewHelper(logger),
	}
}

// CreateOAuthClient 创建 OAuth 客户端
func (s *OAuthClientService) CreateOAuthClient(ctx context.Context, req *v1.CreateOAuthClientRequest) (*v1.CreateOAuthClientResponse, error) {
	return s.uc.CreateOAuthClientWithAuth(ctx, req)
}

// GetOAuthClient 获取 OAuth 客户端
func (s *OAuthClientService) GetOAuthClient(ctx context.Context, req *v1.GetOAuthClientRequest) (*v1.OAuthClient, error) {
	return s.uc.GetOAuthClientWithAuth(ctx, req)
}

// ListOAuthClients 列出 OAuth 客户端
func (s *OAuthClientService) ListOAuthClients(ctx context.Context, req *v1.ListOAuthClientsRequest) (*v1.ListOAuthClientsResponse, error) {
	return s.uc.ListOAuthClientsWithAuth(ctx, req)
}

// UpdateOAuthClient 更新 OAuth 客户端
func (s *OAuthClientService) UpdateOAuthClient(ctx context.Context, req *v1.UpdateOAuthClientRequest) (*v1.UpdateOAuthClientResponse, error) {
	return s.uc.UpdateOAuthClientWithAuth(ctx, req)
}

// DeleteOAuthClient 删除 OAuth 客户端
func (s *OAuthClientService) DeleteOAuthClient(ctx context.Context, req *v1.DeleteOAuthClientRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteOAuthClientWithAuth(ctx, req)
}

// RegenerateClientSecret 重新生成客户端密钥
func (s *OAuthClientService) RegenerateClientSecret(ctx context.Context, req *v1.RegenerateClientSecretRequest) (*v1.RegenerateClientSecretResponse, error) {
	return s.uc.RegenerateClientSecretWithAuth(ctx, req)
}
