package biz

import (
	"context"
	"testing"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
)

type stubTenantRepo struct {
	tenants map[int64]*ent.Tenant
}

func (r *stubTenantRepo) Create(_ context.Context, t *ent.Tenant) (*ent.Tenant, error) {
	t.ID = 10
	r.tenants[t.ID] = t
	return t, nil
}
func (r *stubTenantRepo) GetByID(_ context.Context, id int64) (*ent.Tenant, error) {
	t, ok := r.tenants[id]
	if !ok {
		return nil, ErrTenantNotFound
	}
	return t, nil
}
func (r *stubTenantRepo) GetBySlug(_ context.Context, slug string) (*ent.Tenant, error) {
	for _, t := range r.tenants {
		if t.Slug == slug {
			return t, nil
		}
	}
	return nil, ErrTenantNotFound
}
func (r *stubTenantRepo) List(_ context.Context, _ ...ListOption) ([]*ent.Tenant, int64, error) {
	res := make([]*ent.Tenant, 0, len(r.tenants))
	for _, t := range r.tenants {
		res = append(res, t)
	}
	return res, int64(len(res)), nil
}
func (r *stubTenantRepo) Update(_ context.Context, t *ent.Tenant) (*ent.Tenant, error) {
	r.tenants[t.ID] = t
	return t, nil
}
func (r *stubTenantRepo) UpdateStatus(_ context.Context, id int64, status int32) error {
	r.tenants[id].Status = int(status)
	return nil
}
func (r *stubTenantRepo) Delete(_ context.Context, id int64) error {
	delete(r.tenants, id)
	return nil
}
func (r *stubTenantRepo) Count(_ context.Context, _ ...ListOption) (int64, error) {
	return int64(len(r.tenants)), nil
}
func (r *stubTenantRepo) ResolveBySlug(ctx context.Context, slug string) (int64, int, error) {
	t, err := r.GetBySlug(ctx, slug)
	if err != nil {
		return 0, 0, err
	}
	return t.ID, t.Status, nil
}
func (r *stubTenantRepo) GetTenant(ctx context.Context, tenantID int64) (*ent.Tenant, error) {
	return r.GetByID(ctx, tenantID)
}

func TestTenantManagementRequiresSuperAdmin(t *testing.T) {
	repo := &stubTenantRepo{
		tenants: map[int64]*ent.Tenant{
			1: {ID: 1, Name: "Default", Slug: "default", Status: 1},
		},
	}
	uc := NewTenantUsecase(repo)

	tenantAdminCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "20",
		UserID:      20,
		TenantID:    1,
		IsSuper:     false,
	})
	superAdminCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "1",
		UserID:      1,
		TenantID:    1,
		IsSuper:     true,
	})

	// 非超管调用所有租户管理写/查接口均被硬拦截
	if _, err := uc.CreateTenant(tenantAdminCtx, &v1.CreateTenantRequest{Name: "New", Slug: "new"}); !errors.IsForbidden(err) {
		t.Fatalf("CreateTenant: expected Forbidden, got %v", err)
	}
	if _, err := uc.GetTenant(tenantAdminCtx, &v1.GetTenantRequest{Id: 1}); !errors.IsForbidden(err) {
		t.Fatalf("GetTenant: expected Forbidden, got %v", err)
	}
	if _, err := uc.ListTenants(tenantAdminCtx, &v1.ListTenantsRequest{}); !errors.IsForbidden(err) {
		t.Fatalf("ListTenants: expected Forbidden, got %v", err)
	}
	if _, err := uc.UpdateTenant(tenantAdminCtx, &v1.UpdateTenantRequest{Id: 1, Name: "Hack"}); !errors.IsForbidden(err) {
		t.Fatalf("UpdateTenant: expected Forbidden, got %v", err)
	}
	if _, err := uc.UpdateTenantStatus(tenantAdminCtx, &v1.UpdateTenantStatusRequest{Id: 1, Status: 2}); !errors.IsForbidden(err) {
		t.Fatalf("UpdateTenantStatus: expected Forbidden, got %v", err)
	}
	if _, err := uc.DeleteTenant(tenantAdminCtx, &v1.DeleteTenantRequest{Id: 1}); !errors.IsForbidden(err) {
		t.Fatalf("DeleteTenant: expected Forbidden, got %v", err)
	}

	// 超管可正常调用
	if _, err := uc.CreateTenant(superAdminCtx, &v1.CreateTenantRequest{Name: "Acme", Slug: "acme"}); err != nil {
		t.Fatalf("super CreateTenant failed: %v", err)
	}
	if _, err := uc.GetTenant(superAdminCtx, &v1.GetTenantRequest{Id: 10}); err != nil {
		t.Fatalf("super GetTenant failed: %v", err)
	}
	if _, err := uc.ListTenants(superAdminCtx, &v1.ListTenantsRequest{}); err != nil {
		t.Fatalf("super ListTenants failed: %v", err)
	}
	if _, err := uc.UpdateTenant(superAdminCtx, &v1.UpdateTenantRequest{Id: 10, Name: "Acme2"}); err != nil {
		t.Fatalf("super UpdateTenant failed: %v", err)
	}
	if _, err := uc.UpdateTenantStatus(superAdminCtx, &v1.UpdateTenantStatusRequest{Id: 10, Status: 2}); err != nil {
		t.Fatalf("super UpdateTenantStatus failed: %v", err)
	}
	if _, err := uc.DeleteTenant(superAdminCtx, &v1.DeleteTenantRequest{Id: 10}); err != nil {
		t.Fatalf("super DeleteTenant failed: %v", err)
	}
}
