package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

// RoleService is a role service.
type RoleService struct {
	v1.UnimplementedRoleServiceServer

	uc *biz.RoleUsecase
}

// NewRoleService creates a new role service.
func NewRoleService(uc *biz.RoleUsecase) *RoleService {
	return &RoleService{uc: uc}
}

// ListRoles returns a list of roles.
func (s *RoleService) ListRoles(ctx context.Context, req *v1.ListRolesRequest) (*v1.ListRolesResponse, error) {
	return s.uc.ListRolesWithAuth(ctx, req)
}

// GetRole retrieves a role by ID.
func (s *RoleService) GetRole(ctx context.Context, req *v1.GetRoleRequest) (*v1.Role, error) {
	return s.uc.GetRoleWithAuth(ctx, req)
}

// CreateRole creates a new role.
func (s *RoleService) CreateRole(ctx context.Context, req *v1.Role) (*v1.Role, error) {
	return s.uc.CreateRoleWithAuth(ctx, req)
}

// UpdateRole updates an existing role.
func (s *RoleService) UpdateRole(ctx context.Context, req *v1.Role) (*v1.Role, error) {
	return s.uc.UpdateRoleWithAuth(ctx, req)
}

// DeleteRole deletes a role by ID.
func (s *RoleService) DeleteRole(ctx context.Context, req *v1.DeleteRoleRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteRoleWithAuth(ctx, req)
}

// MoveRole moves a role to a new parent.
func (s *RoleService) MoveRole(ctx context.Context, req *v1.MoveRoleRequest) (*v1.Role, error) {
	return s.uc.MoveRoleWithAuth(ctx, req)
}

// GetRoleTree returns the role tree.
func (s *RoleService) GetRoleTree(ctx context.Context, req *v1.GetRoleTreeRequest) (*v1.RoleTree, error) {
	return s.uc.GetRoleTreeWithAuth(ctx, req)
}

// AssignMenus assigns menus to a role.
func (s *RoleService) AssignMenus(ctx context.Context, req *v1.AssignMenusRequest) (*emptypb.Empty, error) {
	return s.uc.AssignMenusWithAuth(ctx, req)
}

// GetRoleMenus retrieves menus assigned to a role.
func (s *RoleService) GetRoleMenus(ctx context.Context, req *v1.GetRoleMenusRequest) (*v1.ListMenusResponse, error) {
	return s.uc.GetRoleMenusWithAuth(ctx, req)
}

// AssignRoleToUser assigns a role to users.
func (s *RoleService) AssignRoleToUser(ctx context.Context, req *v1.AssignRoleToUserRequest) (*emptypb.Empty, error) {
	return s.uc.AssignRoleToUserWithAuth(ctx, req)
}

// RevokeRoleFromUser revokes a role from a user.
func (s *RoleService) RevokeRoleFromUser(ctx context.Context, req *v1.RevokeRoleFromUserRequest) (*emptypb.Empty, error) {
	return s.uc.RevokeRoleFromUserWithAuth(ctx, req)
}

// GetRoleUsers retrieves users assigned to a role.
func (s *RoleService) GetRoleUsers(ctx context.Context, req *v1.GetRoleUsersRequest) (*v1.GetRoleUsersResponse, error) {
	return s.uc.GetRoleUsersWithAuth(ctx, req)
}

// AssignPermissions assigns action permissions to a role.
func (s *RoleService) AssignPermissions(ctx context.Context, req *v1.AssignPermissionsRequest) (*emptypb.Empty, error) {
	return s.uc.AssignPermissionsWithAuth(ctx, req)
}

// GetRolePermissions retrieves action permissions assigned to a role.
func (s *RoleService) GetRolePermissions(ctx context.Context, req *v1.GetRolePermissionsRequest) (*v1.GetRolePermissionsResponse, error) {
	return s.uc.GetRolePermissionsWithAuth(ctx, req)
}
