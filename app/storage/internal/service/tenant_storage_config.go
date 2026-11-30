package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/storage/v1"
	"github.com/aqcool/cool-platform/app/storage/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
)

// TenantStorageConfigService is the tenant storage configuration service.
type TenantStorageConfigService struct {
	v1.UnimplementedTenantStorageConfigServiceServer
	uc  *biz.TenantStorageConfigUsecase
	log *log.Helper
}

// NewTenantStorageConfigService creates a new tenant storage config service.
func NewTenantStorageConfigService(uc *biz.TenantStorageConfigUsecase, logger log.Logger) *TenantStorageConfigService {
	return &TenantStorageConfigService{
		uc:  uc,
		log: log.NewHelper(log.With(logger, "module", "service/tenant-storage-config")),
	}
}

// GetTenantStorageConfig retrieves the tenant storage configuration.
func (s *TenantStorageConfigService) GetTenantStorageConfig(ctx context.Context, req *v1.GetTenantStorageConfigRequest) (*v1.TenantStorageConfig, error) {
	return s.uc.GetTenantStorageConfigWithAuth(ctx, req)
}

// UpdateTenantStorageConfig creates or updates the tenant storage configuration.
func (s *TenantStorageConfigService) UpdateTenantStorageConfig(ctx context.Context, req *v1.UpdateTenantStorageConfigRequest) (*v1.TenantStorageConfig, error) {
	return s.uc.UpdateTenantStorageConfigWithAuth(ctx, req)
}

// DeleteTenantStorageConfig deletes the tenant storage configuration.
func (s *TenantStorageConfigService) DeleteTenantStorageConfig(ctx context.Context, req *v1.DeleteTenantStorageConfigRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteTenantStorageConfigWithAuth(ctx, req)
}
