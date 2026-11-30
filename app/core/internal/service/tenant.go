package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

// TenantService 租户服务
type TenantService struct {
	v1.UnimplementedTenantServiceServer
	uc *biz.TenantUsecase
}

// NewTenantService 创建租户服务
func NewTenantService(uc *biz.TenantUsecase) *TenantService {
	return &TenantService{uc: uc}
}

// CreateTenant 创建租户
func (s *TenantService) CreateTenant(ctx context.Context, req *v1.CreateTenantRequest) (*v1.Tenant, error) {
	return s.uc.CreateTenantWithAuth(ctx, req)
}

// CreateDedicatedTenant 创建独立数据库租户
func (s *TenantService) CreateDedicatedTenant(ctx context.Context, req *v1.CreateDedicatedTenantRequest) (*v1.Tenant, error) {
	return s.uc.CreateDedicatedTenantWithAuth(ctx, req)
}

// GetTenant 获取租户
func (s *TenantService) GetTenant(ctx context.Context, req *v1.GetTenantRequest) (*v1.Tenant, error) {
	return s.uc.GetTenantWithAuth(ctx, req)
}

// GetTenantBySlug 通过 Slug 获取租户
func (s *TenantService) GetTenantBySlug(ctx context.Context, req *v1.GetTenantBySlugRequest) (*v1.Tenant, error) {
	return s.uc.GetTenantBySlugWithAuth(ctx, req)
}

// ListTenants 列出租户
func (s *TenantService) ListTenants(ctx context.Context, req *v1.ListTenantsRequest) (*v1.ListTenantsResponse, error) {
	return s.uc.ListTenantsWithAuth(ctx, req)
}

// UpdateTenant 更新租户
func (s *TenantService) UpdateTenant(ctx context.Context, req *v1.UpdateTenantRequest) (*v1.Tenant, error) {
	return s.uc.UpdateTenantWithAuth(ctx, req)
}

// UpdateTenantStatus 更新租户状态
func (s *TenantService) UpdateTenantStatus(ctx context.Context, req *v1.UpdateTenantStatusRequest) (*v1.Tenant, error) {
	return s.uc.UpdateTenantStatusWithAuth(ctx, req)
}

// UpdateTenantDatabase 更新租户数据库配置
func (s *TenantService) UpdateTenantDatabase(ctx context.Context, req *v1.UpdateTenantDatabaseRequest) (*v1.Tenant, error) {
	return s.uc.UpdateTenantDatabaseWithAuth(ctx, req)
}

// MigrateToDedicated 迁移到独立数据库
func (s *TenantService) MigrateToDedicated(ctx context.Context, req *v1.MigrateToDedicatedRequest) (*v1.MigrateToDedicatedResponse, error) {
	return s.uc.MigrateToDedicatedWithAuth(ctx, req)
}

// DeleteTenant 删除租户
func (s *TenantService) DeleteTenant(ctx context.Context, req *v1.DeleteTenantRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteTenantWithAuth(ctx, req)
}
