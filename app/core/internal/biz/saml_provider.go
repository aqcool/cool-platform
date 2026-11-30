package biz

import (
	"context"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/infra/saml"
	"github.com/go-kratos/kratos/v2/log"
)

// SAMLProviderRepo SAML Provider 仓库接口
type SAMLProviderRepo interface {
	Create(ctx context.Context, provider *ent.SAMLProvider) (*ent.SAMLProvider, error)
	Update(ctx context.Context, provider *ent.SAMLProvider) (*ent.SAMLProvider, error)
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*ent.SAMLProvider, error)
	FindByEntityID(ctx context.Context, entityID string) (*ent.SAMLProvider, error)
	ListAll(ctx context.Context, tenantID int64) ([]*ent.SAMLProvider, error)
	ParseMetadata(ctx context.Context, id int64, metadataXML string) (*ent.SAMLProvider, error)
}

// SAMLProviderUsecase SAML Provider 业务逻辑
type SAMLProviderUsecase struct {
	repo SAMLProviderRepo
	log  *log.Helper
}

// NewSAMLProviderUsecase 创建 SAML Provider 业务逻辑
func NewSAMLProviderUsecase(repo SAMLProviderRepo, logger log.Logger) *SAMLProviderUsecase {
	return &SAMLProviderUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

// Create 创建 SAML Provider
func (uc *SAMLProviderUsecase) Create(ctx context.Context, provider *ent.SAMLProvider) (*ent.SAMLProvider, error) {
	// 设置默认值
	if provider.Status == 0 {
		provider.Status = 1
	}
	if provider.NameIDFormat == "" {
		provider.NameIDFormat = "urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress"
	}
	if provider.WantSignedAssertion == false {
		provider.WantSignedAssertion = true
	}
	if provider.WantSignedResponse == false {
		provider.WantSignedResponse = true
	}

	return uc.repo.Create(ctx, provider)
}

// Update 更新 SAML Provider
func (uc *SAMLProviderUsecase) Update(ctx context.Context, provider *ent.SAMLProvider) (*ent.SAMLProvider, error) {
	return uc.repo.Update(ctx, provider)
}

// Delete 删除 SAML Provider
func (uc *SAMLProviderUsecase) Delete(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}

// Get 获取 SAML Provider
func (uc *SAMLProviderUsecase) Get(ctx context.Context, id int64) (*ent.SAMLProvider, error) {
	return uc.repo.FindByID(ctx, id)
}

// GetByEntityID 根据 EntityID 获取 SAML Provider
func (uc *SAMLProviderUsecase) GetByEntityID(ctx context.Context, entityID string) (*ent.SAMLProvider, error) {
	return uc.repo.FindByEntityID(ctx, entityID)
}

// ListAll 列出所有启用的 SAML Provider
func (uc *SAMLProviderUsecase) ListAll(ctx context.Context, tenantID int64) ([]*ent.SAMLProvider, error) {
	return uc.repo.ListAll(ctx, tenantID)
}

// ParseAndSaveMetadata 解析并保存元数据
func (uc *SAMLProviderUsecase) ParseAndSaveMetadata(ctx context.Context, id int64, metadataXML string) (*ent.SAMLProvider, error) {
	// 先验证元数据是否有效
	_, err := saml.ParseIdPMetadata(metadataXML)
	if err != nil {
		return nil, err
	}

	return uc.repo.ParseMetadata(ctx, id, metadataXML)
}

// ValidateProvider 验证 Provider 配置
func (uc *SAMLProviderUsecase) ValidateProvider(provider *ent.SAMLProvider) error {
	if provider.EntityID == "" {
		return saml.ErrSAMLConfigInvalid
	}
	if provider.SSOURL == "" {
		return saml.ErrSAMLConfigInvalid
	}
	if provider.Certificate == "" {
		return saml.ErrSAMLConfigInvalid
	}
	return nil
}