package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type TenantService struct {
	v1.UnimplementedTenantServiceServer
	uc *biz.TenantUsecase
}

func NewTenantService(uc *biz.TenantUsecase) *TenantService {
	return &TenantService{uc: uc}
}

func (s *TenantService) CreateTenant(ctx context.Context, req *v1.CreateTenantRequest) (*v1.Tenant, error) {
	return s.uc.CreateTenant(ctx, req)
}

func (s *TenantService) GetTenant(ctx context.Context, req *v1.GetTenantRequest) (*v1.Tenant, error) {
	return s.uc.GetTenant(ctx, req)
}

func (s *TenantService) GetTenantBySlug(ctx context.Context, req *v1.GetTenantBySlugRequest) (*v1.Tenant, error) {
	return s.uc.GetTenantBySlug(ctx, req)
}

func (s *TenantService) ListTenants(ctx context.Context, req *v1.ListTenantsRequest) (*v1.ListTenantsResponse, error) {
	return s.uc.ListTenants(ctx, req)
}

func (s *TenantService) UpdateTenant(ctx context.Context, req *v1.UpdateTenantRequest) (*v1.Tenant, error) {
	return s.uc.UpdateTenant(ctx, req)
}

func (s *TenantService) UpdateTenantStatus(ctx context.Context, req *v1.UpdateTenantStatusRequest) (*v1.Tenant, error) {
	return s.uc.UpdateTenantStatus(ctx, req)
}

func (s *TenantService) DeleteTenant(ctx context.Context, req *v1.DeleteTenantRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteTenant(ctx, req)
}
