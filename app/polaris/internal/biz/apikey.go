package biz

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// APIKeyRepo API Key 仓库接口
type APIKeyRepo interface {
	Create(ctx context.Context, key *ent.Apikey) (*ent.Apikey, string, error)
	Update(ctx context.Context, tenantID int64, key *ent.Apikey) (*ent.Apikey, error)
	Delete(ctx context.Context, tenantID, id int64) error
	FindByID(ctx context.Context, tenantID, id int64) (*ent.Apikey, error)
	FindByKey(ctx context.Context, key string) (*ent.Apikey, error)
	List(ctx context.Context, tenantID int64, opts ...ListOption) ([]*ent.Apikey, int, error)
	RegenerateSecret(ctx context.Context, tenantID, id int64) (string, error)
	SyncSessions(ctx context.Context) (int, error)
}

// IsAPIKeyExpired 检查 API Key 是否过期
func IsAPIKeyExpired(key *ent.Apikey) bool {
	return key.ExpiresAt != nil && time.Now().After(*key.ExpiresAt)
}

// IsAPIKeyEnabled 检查 API Key 是否启用
func IsAPIKeyEnabled(key *ent.Apikey) bool {
	return key.Status == 1
}

// APIKeyUsecase API Key 业务逻辑
type APIKeyUsecase struct {
	repo   APIKeyRepo
	authz  AuthorizationService
	logger *slog.Logger
}

// NewAPIKeyUsecase 创建 API Key 业务逻辑
func NewAPIKeyUsecase(repo APIKeyRepo, authz AuthorizationService, logger *slog.Logger) *APIKeyUsecase {
	return &APIKeyUsecase{
		repo:   repo,
		authz:  authz,
		logger: logger,
	}
}

// ensureAPIKeyScopesAllowed 防止非超管通过签发/修改 API Key 垂直提权。
func (uc *APIKeyUsecase) ensureAPIKeyScopesAllowed(ctx context.Context, claims authn.Claims, scopes []string) error {
	if claims.IsSuper || len(scopes) == 0 {
		return nil
	}
	for _, raw := range scopes {
		scope := strings.TrimSpace(raw)
		if scope == "*" || strings.HasSuffix(scope, ":*") || strings.HasSuffix(scope, ".*") {
			return errors.Forbidden("APIKEY_WILDCARD_SCOPE_FORBIDDEN", "非平台超管禁止签发通配符权限范围的 API Key")
		}
		if isPlatformOnlyPermissionCode(scope) {
			return errors.Forbidden("APIKEY_PLATFORM_SCOPE_FORBIDDEN", fmt.Sprintf("非平台超管禁止签发平台级权限范围: %s", scope))
		}
	}
	callerSet := make(map[string]struct{})
	if claims.SubjectType == authn.SubjectAPIKey {
		for _, s := range claims.Scopes {
			callerSet[s] = struct{}{}
		}
	} else if uc.authz != nil && claims.UserID > 0 {
		callerCodes, err := uc.authz.GetUserActions(ctx, claims.UserID)
		if err != nil {
			return err
		}
		for _, c := range callerCodes {
			callerSet[c] = struct{}{}
		}
	}
	for _, raw := range scopes {
		scope := strings.TrimSpace(raw)
		if _, ok := callerSet[scope]; !ok {
			return errors.Forbidden("APIKEY_SCOPE_ESCALATION_FORBIDDEN", fmt.Sprintf("不能签发超出自身权限范围的 API Key 权限: %s", scope))
		}
	}
	return nil
}

// CreateAPIKey 创建 API Key
func (uc *APIKeyUsecase) CreateAPIKey(ctx context.Context, req *v1.CreateAPIKeyRequest) (*v1.CreateAPIKeyResponse, error) {
	if err := authn.ValidateScopes(req.Scopes); err != nil {
		return nil, errors.BadRequest("APIKEY_INVALID_SCOPE", "API Key 权限范围格式无效")
	}
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	if err := uc.ensureAPIKeyScopesAllowed(ctx, claims, req.Scopes); err != nil {
		return nil, err
	}
	// 构建 ent 模型
	key := &ent.Apikey{
		TenantID:       claims.TenantID,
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

	// 设置默认值
	if key.RateLimit <= 0 {
		key.RateLimit = 100
	}
	key.Status = 1 // 默认启用

	created, secret, err := uc.repo.Create(ctx, key)
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      created.TenantID,
		EventType:     "apikey.created",
		OperationType: AdminOperationCreate,
		ResourceType:  AdminResourceAPIKey,
		TargetType:    "apikey",
		TargetID:      auditID(created.ID),
		TargetName:    created.Name,
		Summary:       fmt.Sprintf("创建 API Key %s", created.Name),
		Representation: map[string]any{
			"name":       created.Name,
			"scopes":     created.Scopes,
			"rate_limit": created.RateLimit,
			"status":     created.Status,
		},
	})

	return &v1.CreateAPIKeyResponse{
		ApiKey: convertAPIKeyToProto(created),
		Secret: secret,
	}, nil
}

// GetAPIKey 获取 API Key
func (uc *APIKeyUsecase) GetAPIKey(ctx context.Context, req *v1.GetAPIKeyRequest) (*v1.APIKey, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	key, err := uc.repo.FindByID(ctx, claims.TenantID, req.Id)
	if err != nil {
		return nil, err
	}
	return convertAPIKeyToProto(key), nil
}

// ListAPIKeys 列出 API Key
func (uc *APIKeyUsecase) ListAPIKeys(ctx context.Context, req *v1.ListAPIKeysRequest) (*v1.ListAPIKeysResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	keys, total, err := uc.repo.List(ctx, claims.TenantID, ListPage(req.Page), ListPageSize(req.PageSize))
	if err != nil {
		return nil, err
	}

	protoKeys := make([]*v1.APIKey, len(keys))
	for i, key := range keys {
		protoKeys[i] = convertAPIKeyToProto(key)
	}

	return &v1.ListAPIKeysResponse{
		Items: protoKeys,
		Total: int32(total),
	}, nil
}

// UpdateAPIKey 更新 API Key
func (uc *APIKeyUsecase) UpdateAPIKey(ctx context.Context, req *v1.UpdateAPIKeyRequest) (*v1.APIKey, error) {
	if err := authn.ValidateScopes(req.Scopes); err != nil {
		return nil, errors.BadRequest("APIKEY_INVALID_SCOPE", "API Key 权限范围格式无效")
	}
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	if err := uc.ensureAPIKeyScopesAllowed(ctx, claims, req.Scopes); err != nil {
		return nil, err
	}
	// 验证 API Key 是否存在
	existing, err := uc.repo.FindByID(ctx, claims.TenantID, req.Id)
	if err != nil {
		return nil, err
	}

	// 构建 ent 模型
	key := &ent.Apikey{
		ID:             req.Id,
		TenantID:       existing.TenantID,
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

	updated, err := uc.repo.Update(ctx, claims.TenantID, key)
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      updated.TenantID,
		EventType:     "apikey.updated",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceAPIKey,
		TargetType:    "apikey",
		TargetID:      auditID(updated.ID),
		TargetName:    updated.Name,
		Summary:       fmt.Sprintf("更新 API Key %s", updated.Name),
		Representation: map[string]any{
			"name":       updated.Name,
			"scopes":     updated.Scopes,
			"rate_limit": updated.RateLimit,
			"status":     updated.Status,
		},
	})

	return convertAPIKeyToProto(updated), nil
}

// DeleteAPIKey 删除 API Key
func (uc *APIKeyUsecase) DeleteAPIKey(ctx context.Context, req *v1.DeleteAPIKeyRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	err := uc.repo.Delete(ctx, claims.TenantID, req.Id)
	if err != nil {
		return nil, err
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      claims.TenantID,
		EventType:     "apikey.deleted",
		OperationType: AdminOperationDelete,
		ResourceType:  AdminResourceAPIKey,
		TargetType:    "apikey",
		TargetID:      auditID(req.Id),
		Summary:       fmt.Sprintf("删除 API Key #%d", req.Id),
	})
	return &emptypb.Empty{}, nil
}

// RegenerateSecret 重新生成 Secret
func (uc *APIKeyUsecase) RegenerateSecret(ctx context.Context, req *v1.RegenerateSecretRequest) (*v1.RegenerateSecretResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	secret, err := uc.repo.RegenerateSecret(ctx, claims.TenantID, req.Id)
	if err != nil {
		return nil, err
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      claims.TenantID,
		EventType:     "apikey.secret.regenerated",
		OperationType: AdminOperationAction,
		ResourceType:  AdminResourceAPIKey,
		TargetType:    "apikey",
		TargetID:      auditID(req.Id),
		Summary:       fmt.Sprintf("重置 API Key #%d 的密钥", req.Id),
	})
	return &v1.RegenerateSecretResponse{
		Secret: secret,
	}, nil
}

// ValidateAPIKey 验证 API Key（内部使用）
func (uc *APIKeyUsecase) ValidateAPIKey(ctx context.Context, req *v1.ValidateAPIKeyRequest) (*v1.ValidateAPIKeyResponse, error) {
	apiKey, err := uc.repo.FindByKey(ctx, req.Key)
	if err != nil {
		return &v1.ValidateAPIKeyResponse{
			Valid: false,
			Error: err.Error(),
		}, nil
	}

	// 验证状态
	if !IsAPIKeyEnabled(apiKey) {
		return &v1.ValidateAPIKeyResponse{
			Valid: false,
			Error: ErrAPIKeyDisabled.Error(),
		}, nil
	}

	// 验证过期时间
	if IsAPIKeyExpired(apiKey) {
		return &v1.ValidateAPIKeyResponse{
			Valid: false,
			Error: ErrAPIKeyExpired.Error(),
		}, nil
	}

	return &v1.ValidateAPIKeyResponse{
		Valid:    true,
		TenantId: apiKey.TenantID,
		Scopes:   apiKey.Scopes,
	}, nil
}

// SyncRuntimeSessions 在服务启动前同步 Gateway 所需的 API Key Session。
func (uc *APIKeyUsecase) SyncRuntimeSessions(ctx context.Context) error {
	count, err := uc.repo.SyncSessions(ctx)
	if err != nil {
		return err
	}
	uc.logger.Info("API key runtime sessions synchronized", "count", count)
	return nil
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
