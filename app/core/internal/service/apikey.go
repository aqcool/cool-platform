package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// APIKeyService API Key 服务
type APIKeyService struct {
	v1.UnimplementedAPIKeyServiceServer

	uc  *biz.APIKeyUsecase
	log *log.Helper
}

// NewAPIKeyService 创建 API Key 服务
func NewAPIKeyService(uc *biz.APIKeyUsecase, logger log.Logger) *APIKeyService {
	return &APIKeyService{
		uc:  uc,
		log: log.NewHelper(logger),
	}
}

// CreateAPIKey 创建 API Key
func (s *APIKeyService) CreateAPIKey(ctx context.Context, req *v1.CreateAPIKeyRequest) (*v1.CreateAPIKeyResponse, error) {
	// 构建 ent 模型
	key := &ent.Apikey{
		TenantID:       req.TenantId,
		Name:           req.Name,
		Scopes:         req.Scopes,
		RateLimit:      int(req.RateLimit),
		AllowedIps:     req.AllowedIps,
		AllowedOrigins: req.AllowedOrigins,
	}

	// 转换过期时间
	if req.ExpiresAt != nil {
		expiresAt := req.ExpiresAt.AsTime()
		key.ExpiresAt = &expiresAt
	}

	// 创建 API Key
	apiKey, secret, err := s.uc.Create(ctx, key)
	if err != nil {
		return nil, err
	}

	return &v1.CreateAPIKeyResponse{
		ApiKey: convertAPIKeyToProto(apiKey),
		Secret: secret,
	}, nil
}

// GetAPIKey 获取 API Key
func (s *APIKeyService) GetAPIKey(ctx context.Context, req *v1.GetAPIKeyRequest) (*v1.APIKey, error) {
	apiKey, err := s.uc.Get(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return convertAPIKeyToProto(apiKey), nil
}

// ListAPIKeys 列出 API Key
func (s *APIKeyService) ListAPIKeys(ctx context.Context, req *v1.ListAPIKeysRequest) (*v1.ListAPIKeysResponse, error) {
	keys, total, err := s.uc.List(ctx, req.TenantId, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, err
	}

	// 转换为 Proto
	protoKeys := make([]*v1.APIKey, len(keys))
	for i, key := range keys {
		protoKeys[i] = convertAPIKeyToProto(key)
	}

	return &v1.ListAPIKeysResponse{
		Items:   protoKeys,
		Total:   int32(total),
	}, nil
}

// UpdateAPIKey 更新 API Key
func (s *APIKeyService) UpdateAPIKey(ctx context.Context, req *v1.UpdateAPIKeyRequest) (*v1.APIKey, error) {
	// 构建 ent 模型
	key := &ent.Apikey{
		ID:             req.Id,
		Name:           req.Name,
		Scopes:         req.Scopes,
		RateLimit:      int(req.RateLimit),
		AllowedIps:     req.AllowedIps,
		AllowedOrigins: req.AllowedOrigins,
		Status:         int(req.Status),
	}

	// 转换过期时间
	if req.ExpiresAt != nil {
		expiresAt := req.ExpiresAt.AsTime()
		key.ExpiresAt = &expiresAt
	}

	// 更新 API Key
	apiKey, err := s.uc.Update(ctx, key)
	if err != nil {
		return nil, err
	}

	return convertAPIKeyToProto(apiKey), nil
}

// DeleteAPIKey 删除 API Key
func (s *APIKeyService) DeleteAPIKey(ctx context.Context, req *v1.DeleteAPIKeyRequest) (*emptypb.Empty, error) {
	err := s.uc.Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// RegenerateSecret 重新生成 Secret
func (s *APIKeyService) RegenerateSecret(ctx context.Context, req *v1.RegenerateSecretRequest) (*v1.RegenerateSecretResponse, error) {
	secret, err := s.uc.RegenerateSecret(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &v1.RegenerateSecretResponse{
		Secret: secret,
	}, nil
}

// ValidateAPIKey 验证 API Key（内部使用）
func (s *APIKeyService) ValidateAPIKey(ctx context.Context, req *v1.ValidateAPIKeyRequest) (*v1.ValidateAPIKeyResponse, error) {
	apiKey, err := s.uc.Validate(ctx, req.Key)
	if err != nil {
		return &v1.ValidateAPIKeyResponse{
			Valid: false,
			Error: err.Error(),
		}, nil
	}

	return &v1.ValidateAPIKeyResponse{
		Valid:    true,
		TenantId: apiKey.TenantID,
		Scopes:   apiKey.Scopes,
	}, nil
}

// convertAPIKeyToProto 转换为 Proto 消息
func convertAPIKeyToProto(key *ent.Apikey) *v1.APIKey {
	proto := &v1.APIKey{
		Id:             key.ID,
		TenantId:       key.TenantID,
		Key:            key.Key,
		Name:           key.Name,
		Scopes:         key.Scopes,
		RateLimit:      int32(key.RateLimit),
		AllowedIps:     key.AllowedIps,
		AllowedOrigins: key.AllowedOrigins,
		Status:         int32(key.Status),
		CreatedAt:      timestamppb.New(key.CreatedAt),
		UpdatedAt:      timestamppb.New(key.UpdatedAt),
	}

	if key.LastUsedAt != nil {
		proto.LastUsedAt = timestamppb.New(*key.LastUsedAt)
	}

	if key.ExpiresAt != nil {
		proto.ExpiresAt = timestamppb.New(*key.ExpiresAt)
	}

	return proto
}