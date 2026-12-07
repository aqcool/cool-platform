package biz

import (
	"context"
	"testing"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
)

type stubRoleRepo struct {
	RoleRepo
	roles map[int64]*ent.Role
}

func (r *stubRoleRepo) FindByID(_ context.Context, id int64) (*ent.Role, error) {
	role, ok := r.roles[id]
	if !ok {
		return nil, ErrRoleNotFound
	}
	return role, nil
}

type stubPermissionRepo struct {
	PermissionRepo
	perms map[string]*ent.Permission
}

func (r *stubPermissionRepo) FindByCodes(_ context.Context, codes []string) ([]*ent.Permission, error) {
	res := make([]*ent.Permission, 0, len(codes))
	for _, code := range codes {
		if p, ok := r.perms[code]; ok {
			res = append(res, p)
		}
	}
	return res, nil
}

type stubAuthzService struct {
	AuthorizationService
	userActions map[int64][]string
	roleActions map[int64][]string
	lastWrites  []string
	lastDeletes []string
}

func (s *stubAuthzService) GetUserActions(_ context.Context, userID int64) ([]string, error) {
	return s.userActions[userID], nil
}

func (s *stubAuthzService) GetRoleActions(_ context.Context, roleID int64) ([]string, error) {
	return s.roleActions[roleID], nil
}

func (s *stubAuthzService) BatchWriteActionPermissions(_ context.Context, roleID, _ int64, writes, deletes []string) error {
	s.lastWrites = writes
	s.lastDeletes = deletes
	return nil
}

func TestAssignPermissionsSecurityBoundaries(t *testing.T) {
	roleRepo := &stubRoleRepo{
		roles: map[int64]*ent.Role{
			10: {ID: 10, TenantID: 2, Name: "Ops", Key: "ops"},
		},
	}
	permRepo := &stubPermissionRepo{
		perms: map[string]*ent.Permission{
			"account:view":                      {ID: 1, Code: "account:view", Resource: "account"},
			"account:delete":                    {ID: 2, Code: "account:delete", Resource: "account"},
			"tenant:create":                     {ID: 3, Code: "tenant:create", Resource: "tenant"},
			"core.tenant.create_tenant":         {ID: 4, Code: "core.tenant.create_tenant", Resource: "core.tenant"},
			"core.audit.delete_audit_logs":      {ID: 9, Code: "core.audit.delete_audit_logs", Resource: "core.audit"},
			"core.permission.create_permission": {ID: 5, Code: "core.permission.create_permission", Resource: "core.permission"},
			"permission:add":                    {ID: 6, Code: "permission:add", Resource: "permission"},
			"audit:delete":                      {ID: 7, Code: "audit:delete", Resource: "audit"},
			"custom:manage":                     {ID: 8, Code: "custom:manage", Resource: "tenant"},
		},
	}
	authzSvc := &stubAuthzService{
		userActions: map[int64][]string{
			// 租户管理员拥有 account:view 以及（即使误授予）tenant:create
			200: {"account:view", "tenant:create"},
		},
		roleActions: map[int64][]string{},
	}
	uc := NewRoleUsecase(roleRepo, permRepo, authzSvc, nil)

	tenantAdminCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "200",
		UserID:      200,
		TenantID:    2,
		IsSuper:     false,
	})
	superAdminCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "1",
		UserID:      1,
		TenantID:    2,
		IsSuper:     true,
	})

	// 1. 禁止非超管分配平台级权限（按前缀、audit:delete 及 resource）
	for _, code := range []string{"tenant:create", "core.tenant.create_tenant", "core.audit.delete_audit_logs", "core.permission.create_permission", "permission:add", "audit:delete", "custom:manage"} {
		_, err := uc.AssignPermissions(tenantAdminCtx, &v1.AssignPermissionsRequest{
			RoleId: 10,
			Codes:  []string{code},
		})
		if err == nil || !errors.IsForbidden(err) {
			t.Fatalf("code=%s: expected Forbidden, got %v", code, err)
		}
	}

	// 2. 禁止非超管分配自身未拥有的权限（防提权）
	_, err := uc.AssignPermissions(tenantAdminCtx, &v1.AssignPermissionsRequest{
		RoleId: 10,
		Codes:  []string{"account:view", "account:delete"},
	})
	if err == nil || !errors.IsForbidden(err) {
		t.Fatalf("expected Forbidden for privilege escalation, got %v", err)
	}

	// 3. 非超管分配自身拥有的非平台权限子集：成功
	if _, err := uc.AssignPermissions(tenantAdminCtx, &v1.AssignPermissionsRequest{
		RoleId: 10,
		Codes:  []string{"account:view"},
	}); err != nil {
		t.Fatalf("expected tenant admin subset assignment to succeed, got %v", err)
	}
	if len(authzSvc.lastWrites) != 1 || authzSvc.lastWrites[0] != "account:view" {
		t.Fatalf("unexpected writes: %v", authzSvc.lastWrites)
	}

	// 4. 平台超管允许分配平台级权限
	if _, err := uc.AssignPermissions(superAdminCtx, &v1.AssignPermissionsRequest{
		RoleId: 10,
		Codes:  []string{"tenant:create", "audit:delete"},
	}); err != nil {
		t.Fatalf("expected super admin assignment to succeed, got %v", err)
	}
}

// 账号与用户组入口共用的角色授予校验：非超管不能授予包含自身未拥有权限的角色。
func TestEnsureCallerCanGrantRoles(t *testing.T) {
	authzSvc := &stubAuthzService{
		userActions: map[int64][]string{200: {"account:view"}},
		roleActions: map[int64][]string{
			20: {"account:view", "account:delete"},
			21: {"account:view"},
		},
	}
	ctx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "200",
		UserID:      200,
		TenantID:    2,
	})
	if err := ensureCallerCanGrantRoles(ctx, nil, nil, authzSvc, []int64{20}); err == nil || !errors.IsForbidden(err) {
		t.Fatalf("expected Forbidden when granting role beyond caller permissions, got %v", err)
	}
	if err := ensureCallerCanGrantRoles(ctx, nil, nil, authzSvc, []int64{21}); err != nil {
		t.Fatalf("expected grant within caller permissions to succeed, got %v", err)
	}
}
