package biz

import (
	"context"
	"encoding/json"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/go-kratos/kratos/v2/log"
)

// OAuthProviderRepo OAuth Provider 仓库接口
type OAuthProviderRepo interface {
	Create(ctx context.Context, provider *ent.OAuthProvider) (*ent.OAuthProvider, error)
	Update(ctx context.Context, provider *ent.OAuthProvider) (*ent.OAuthProvider, error)
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*ent.OAuthProvider, error)
	FindByName(ctx context.Context, name string) (*ent.OAuthProvider, error)
	ListAll(ctx context.Context, tenantID int64) ([]*ent.OAuthProvider, error)
}

// OAuthProviderUsecase OAuth Provider 业务逻辑
type OAuthProviderUsecase struct {
	repo OAuthProviderRepo
	log  *log.Helper
}

// NewOAuthProviderUsecase 创建 OAuth Provider 业务逻辑
func NewOAuthProviderUsecase(repo OAuthProviderRepo, logger log.Logger) *OAuthProviderUsecase {
	return &OAuthProviderUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

// Create 创建 OAuth Provider
func (uc *OAuthProviderUsecase) Create(ctx context.Context, provider *ent.OAuthProvider) (*ent.OAuthProvider, error) {
	// 设置默认值
	if provider.Status == 0 {
		provider.Status = 1
	}

	return uc.repo.Create(ctx, provider)
}

// Update 更新 OAuth Provider
func (uc *OAuthProviderUsecase) Update(ctx context.Context, provider *ent.OAuthProvider) (*ent.OAuthProvider, error) {
	return uc.repo.Update(ctx, provider)
}

// Delete 删除 OAuth Provider
func (uc *OAuthProviderUsecase) Delete(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}

// Get 获取 OAuth Provider
func (uc *OAuthProviderUsecase) Get(ctx context.Context, id int64) (*ent.OAuthProvider, error) {
	return uc.repo.FindByID(ctx, id)
}

// GetByName 根据名称获取 OAuth Provider
func (uc *OAuthProviderUsecase) GetByName(ctx context.Context, name string) (*ent.OAuthProvider, error) {
	return uc.repo.FindByName(ctx, name)
}

// ListAll 列出所有启用的 OAuth Provider
func (uc *OAuthProviderUsecase) ListAll(ctx context.Context, tenantID int64) ([]*ent.OAuthProvider, error) {
	return uc.repo.ListAll(ctx, tenantID)
}

// ParseExtraConfig 解析额外配置
func ParseExtraConfig(extraConfig string) (map[string]string, error) {
	if extraConfig == "" {
		return make(map[string]string), nil
	}

	var config map[string]string
	err := json.Unmarshal([]byte(extraConfig), &config)
	if err != nil {
		return nil, err
	}

	return config, nil
}
