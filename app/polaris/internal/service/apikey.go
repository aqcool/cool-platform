package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type APIKeyService struct {
	v1.UnimplementedAPIKeyServiceServer
	uc *biz.APIKeyUsecase
}

func NewAPIKeyService(uc *biz.APIKeyUsecase) *APIKeyService {
	return &APIKeyService{uc: uc}
}

func (s *APIKeyService) CreateAPIKey(ctx context.Context, req *v1.CreateAPIKeyRequest) (*v1.CreateAPIKeyResponse, error) {
	return s.uc.CreateAPIKey(ctx, req)
}

func (s *APIKeyService) GetAPIKey(ctx context.Context, req *v1.GetAPIKeyRequest) (*v1.APIKey, error) {
	return s.uc.GetAPIKey(ctx, req)
}

func (s *APIKeyService) ListAPIKeys(ctx context.Context, req *v1.ListAPIKeysRequest) (*v1.ListAPIKeysResponse, error) {
	return s.uc.ListAPIKeys(ctx, req)
}

func (s *APIKeyService) UpdateAPIKey(ctx context.Context, req *v1.UpdateAPIKeyRequest) (*v1.APIKey, error) {
	return s.uc.UpdateAPIKey(ctx, req)
}

func (s *APIKeyService) DeleteAPIKey(ctx context.Context, req *v1.DeleteAPIKeyRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteAPIKey(ctx, req)
}

func (s *APIKeyService) RegenerateSecret(ctx context.Context, req *v1.RegenerateSecretRequest) (*v1.RegenerateSecretResponse, error) {
	return s.uc.RegenerateSecret(ctx, req)
}

func (s *APIKeyService) ValidateAPIKey(ctx context.Context, req *v1.ValidateAPIKeyRequest) (*v1.ValidateAPIKeyResponse, error) {
	return s.uc.ValidateAPIKey(ctx, req)
}
