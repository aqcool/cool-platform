package biz

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
)

// APIKeyRepo API Key 仓库接口
type APIKeyRepo interface {
	Create(ctx context.Context, key *ent.Apikey) (*ent.Apikey, string, error)
	Update(ctx context.Context, key *ent.Apikey) (*ent.Apikey, error)
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*ent.Apikey, error)
	FindByKey(ctx context.Context, key string) (*ent.Apikey, error)
	List(ctx context.Context, tenantID int64, page, pageSize int) ([]*ent.Apikey, int, error)
	RecordUsage(ctx context.Context, id int64) error
	RegenerateSecret(ctx context.Context, id int64) (string, error)
	LoadByKey(ctx context.Context, key string) (*ent.Apikey, error)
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
	logger *log.Helper
}

// NewAPIKeyUsecase 创建 API Key 业务逻辑
func NewAPIKeyUsecase(repo APIKeyRepo, logger log.Logger) *APIKeyUsecase {
	return &APIKeyUsecase{
		repo:   repo,
		logger: log.NewHelper(logger),
	}
}

// Create 创建 API Key
func (uc *APIKeyUsecase) Create(ctx context.Context, key *ent.Apikey) (*ent.Apikey, string, error) {
	// 设置默认值
	if key.RateLimit <= 0 {
		key.RateLimit = 100
	}

	key.Status = 1 // 默认启
	return uc.repo.Create(ctx, key)
}

// Update 更新 API Key
func (uc *APIKeyUsecase) Update(ctx context.Context, key *ent.Apikey) (*ent.Apikey, error) {
	// 验证 API Key 是否存在
	existing, err := uc.repo.FindByID(ctx, key.ID)
	if err != nil {
		return nil, err
	}

	// 验证租户 ID 是否匹配
	if existing.TenantID != key.TenantID {
		return nil, errors.Forbidden("APIKEY_TENANT_MISMATCH", "tenant id mismatch")
	}
	return uc.repo.Update(ctx, key)
}

// Delete 删除 API Key
func (uc *APIKeyUsecase) Delete(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}

// Get 获取 API Key
func (uc *APIKeyUsecase) Get(ctx context.Context, id int64) (*ent.Apikey, error) {
	return uc.repo.FindByID(ctx, id)
}

// List 列出 API Key
func (uc *APIKeyUsecase) List(ctx context.Context, tenantID int64, page, pageSize int) ([]*ent.Apikey, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	return uc.repo.List(ctx, tenantID, page, pageSize)
}

// RegenerateSecret 重新生成 Secret
func (uc *APIKeyUsecase) RegenerateSecret(ctx context.Context, id int64) (string, error) {
	return uc.repo.RegenerateSecret(ctx, id)
}

// Validate 验证 API Key（内部使用）
func (uc *APIKeyUsecase) Validate(ctx context.Context, key string) (*ent.Apikey, error) {
	apiKey, err := uc.repo.FindByKey(ctx, key)
	if err != nil {
		return nil, err
	}

	// 验证状态
	if !IsAPIKeyEnabled(apiKey) {
		return nil, ErrAPIKeyDisabled
	}

	// 验证过期时间
	if IsAPIKeyExpired(apiKey) {
		return nil, ErrAPIKeyExpired
	}

	return apiKey, nil
}

// RecordUsage 记录使用
func (uc *APIKeyUsecase) RecordUsage(ctx context.Context, id int64) error {
	return uc.repo.RecordUsage(ctx, id)
}

// LoadByKey 加载 API Key（用于中间件）
func (uc *APIKeyUsecase) LoadByKey(ctx context.Context, key string) (*ent.Apikey, error) {
	return uc.repo.LoadByKey(ctx, key)
}
