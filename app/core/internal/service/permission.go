package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

// PermissionService is a permission service.
type PermissionService struct {
	v1.UnimplementedPermissionServiceServer
	uc    *biz.PermissionUsecase
	group *biz.PermissionGroupUsecase
}

// NewPermissionService creates a new permission service.
func NewPermissionService(uc *biz.PermissionUsecase, group *biz.PermissionGroupUsecase) *PermissionService {
	return &PermissionService{uc: uc, group: group}
}

// CreatePermission creates a new permission.
func (s *PermissionService) CreatePermission(ctx context.Context, req *v1.CreatePermissionRequest) (*v1.Permission, error) {
	return s.uc.CreatePermissionWithAuth(ctx, req)
}

// UpdatePermission updates an existing permission.
func (s *PermissionService) UpdatePermission(ctx context.Context, req *v1.UpdatePermissionRequest) (*v1.Permission, error) {
	return s.uc.UpdatePermissionWithAuth(ctx, req)
}

// DeletePermission deletes a permission by ID.
func (s *PermissionService) DeletePermission(ctx context.Context, req *v1.DeletePermissionRequest) (*emptypb.Empty, error) {
	return s.uc.DeletePermissionWithAuth(ctx, req)
}

// GetPermission retrieves a permission by ID.
func (s *PermissionService) GetPermission(ctx context.Context, req *v1.GetPermissionRequest) (*v1.Permission, error) {
	return s.uc.GetPermissionWithAuth(ctx, req)
}

// ListPermissions returns a list of permissions.
func (s *PermissionService) ListPermissions(ctx context.Context, req *v1.ListPermissionsRequest) (*v1.ListPermissionsResponse, error) {
	return s.uc.ListPermissionsWithAuth(ctx, req)
}

// CreatePermissionGroup creates a new permission group.
func (s *PermissionService) CreatePermissionGroup(ctx context.Context, req *v1.CreatePermissionGroupRequest) (*v1.PermissionGroup, error) {
	return s.group.CreatePermissionGroupWithAuth(ctx, req)
}

// UpdatePermissionGroup updates an existing permission group.
func (s *PermissionService) UpdatePermissionGroup(ctx context.Context, req *v1.UpdatePermissionGroupRequest) (*v1.PermissionGroup, error) {
	return s.group.UpdatePermissionGroupWithAuth(ctx, req)
}

// DeletePermissionGroup deletes a permission group by ID.
func (s *PermissionService) DeletePermissionGroup(ctx context.Context, req *v1.DeletePermissionGroupRequest) (*emptypb.Empty, error) {
	return s.group.DeletePermissionGroupWithAuth(ctx, req)
}

// GetPermissionGroup retrieves a permission group by ID.
func (s *PermissionService) GetPermissionGroup(ctx context.Context, req *v1.GetPermissionGroupRequest) (*v1.PermissionGroup, error) {
	return s.group.GetPermissionGroupWithAuth(ctx, req)
}

// ListPermissionGroups returns a list of permission groups.
func (s *PermissionService) ListPermissionGroups(ctx context.Context, req *v1.ListPermissionGroupsRequest) (*v1.ListPermissionGroupsResponse, error) {
	return s.group.ListPermissionGroupsWithAuth(ctx, req)
}
