package biz

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/storage/v1"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TenantStorageConfigRepo is a TenantStorageConfig repository interface.
type TenantStorageConfigRepo interface {
	FindByTenantID(ctx context.Context, tenantID int64) (*ent.TenantStorageConfig, error)
	Create(ctx context.Context, config *ent.TenantStorageConfig) (*ent.TenantStorageConfig, error)
	Update(ctx context.Context, config *ent.TenantStorageConfig) (*ent.TenantStorageConfig, error)
	Delete(ctx context.Context, tenantID int64) error
}

// TenantStorageConfigUsecase is a TenantStorageConfig usecase.
type TenantStorageConfigUsecase struct {
	repo TenantStorageConfigRepo
	log  *log.Helper
}

// NewTenantStorageConfigUsecase creates a new TenantStorageConfig usecase.
func NewTenantStorageConfigUsecase(repo TenantStorageConfigRepo, logger log.Logger) *TenantStorageConfigUsecase {
	return &TenantStorageConfigUsecase{
		repo: repo,
		log:  log.NewHelper(log.With(logger, "module", "biz/tenant-storage-config")),
	}
}

// GetTenantStorageConfig retrieves the tenant storage configuration.
func (uc *TenantStorageConfigUsecase) GetTenantStorageConfig(ctx context.Context, tenantID int64) (*ent.TenantStorageConfig, error) {
	config, err := uc.repo.FindByTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	return config, nil
}

// UpdateTenantStorageConfig creates or updates the tenant storage configuration.
func (uc *TenantStorageConfigUsecase) UpdateTenantStorageConfig(ctx context.Context, config *ent.TenantStorageConfig) (*ent.TenantStorageConfig, error) {
	// Validate config
	if config.Endpoint == "" || config.Bucket == "" {
		return nil, ErrInvalidStorageConfig
	}

	// Check if config already exists
	existing, err := uc.repo.FindByTenantID(ctx, config.TenantID)
	if err != nil {
		// Create new config
		config.IsCustom = true
		return uc.repo.Create(ctx, config)
	}

	// Update existing config
	config.ID = existing.ID
	config.IsCustom = true
	return uc.repo.Update(ctx, config)
}

// DeleteTenantStorageConfig deletes the tenant storage configuration.
func (uc *TenantStorageConfigUsecase) DeleteTenantStorageConfig(ctx context.Context, tenantID int64) error {
	return uc.repo.Delete(ctx, tenantID)
}

// GetTenantStorageConfigWithAuth retrieves the tenant storage configuration with auth check.
func (uc *TenantStorageConfigUsecase) GetTenantStorageConfigWithAuth(ctx context.Context, req *v1.GetTenantStorageConfigRequest) (*v1.TenantStorageConfig, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if !a.HasAdminAccess() {
		return nil, auth.ErrForbidden
	}

	config, err := uc.GetTenantStorageConfig(ctx, req.TenantId)
	if err != nil {
		return nil, err
	}

	return convertTenantStorageConfigToProto(config), nil
}

// UpdateTenantStorageConfigWithAuth creates or updates the tenant storage configuration with auth check.
func (uc *TenantStorageConfigUsecase) UpdateTenantStorageConfigWithAuth(ctx context.Context, req *v1.UpdateTenantStorageConfigRequest) (*v1.TenantStorageConfig, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if !a.HasAdminAccess() {
		return nil, auth.ErrForbidden
	}

	config := &ent.TenantStorageConfig{
		TenantID:       req.Config.TenantId,
		Endpoint:       req.Config.Endpoint,
		AccessKey:      req.Config.AccessKey,
		SecretKey:      req.Config.SecretKey,
		Bucket:         req.Config.Bucket,
		Region:         req.Config.Region,
		UseSsl:         req.Config.UseSsl,
		UploadExpire:   req.Config.UploadExpire,
		DownloadExpire: req.Config.DownloadExpire,
		IsCustom:       req.Config.IsCustom,
	}

	updated, err := uc.UpdateTenantStorageConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	return convertTenantStorageConfigToProto(updated), nil
}

// DeleteTenantStorageConfigWithAuth deletes the tenant storage configuration with auth check.
func (uc *TenantStorageConfigUsecase) DeleteTenantStorageConfigWithAuth(ctx context.Context, req *v1.DeleteTenantStorageConfigRequest) (*emptypb.Empty, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if !a.HasAdminAccess() {
		return nil, auth.ErrForbidden
	}

	err := uc.DeleteTenantStorageConfig(ctx, req.TenantId)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// convertTenantStorageConfigToProto converts TenantStorageConfig to v1.TenantStorageConfig.
func convertTenantStorageConfigToProto(config *ent.TenantStorageConfig) *v1.TenantStorageConfig {
	if config == nil {
		return nil
	}

	return &v1.TenantStorageConfig{
		Id:             config.ID,
		TenantId:       config.TenantID,
		Endpoint:       config.Endpoint,
		AccessKey:      maskCredential(config.AccessKey),
		SecretKey:      maskCredential(config.SecretKey),
		Bucket:         config.Bucket,
		Region:         config.Region,
		UseSsl:         config.UseSsl,
		UploadExpire:   config.UploadExpire,
		DownloadExpire: config.DownloadExpire,
		IsCustom:       config.IsCustom,
		CreatedAt:      timestamppb.New(config.CreatedAt),
		UpdatedAt:      timestamppb.New(config.UpdatedAt),
	}
}

// maskCredential masks sensitive credentials for API responses.
func maskCredential(key string) string {
	if len(key) <= 8 {
		return "****"
	}
	return key[:4] + "****" + key[len(key)-4:]
}
