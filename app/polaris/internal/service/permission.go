package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type PermissionService struct {
	v1.UnimplementedPermissionServiceServer
	uc    *biz.PermissionUsecase
	group *biz.PermissionGroupUsecase
}

func NewPermissionService(uc *biz.PermissionUsecase, group *biz.PermissionGroupUsecase) *PermissionService {
	return &PermissionService{uc: uc, group: group}
}

func (s *PermissionService) CreatePermission(ctx context.Context, req *v1.CreatePermissionRequest) (*v1.Permission, error) {
	return s.uc.CreatePermission(ctx, req)
}

func (s *PermissionService) UpdatePermission(ctx context.Context, req *v1.UpdatePermissionRequest) (*v1.Permission, error) {
	return s.uc.UpdatePermission(ctx, req)
}

func (s *PermissionService) DeletePermission(ctx context.Context, req *v1.DeletePermissionRequest) (*emptypb.Empty, error) {
	return s.uc.DeletePermission(ctx, req)
}

func (s *PermissionService) GetPermission(ctx context.Context, req *v1.GetPermissionRequest) (*v1.Permission, error) {
	return s.uc.GetPermission(ctx, req)
}

func (s *PermissionService) ListPermissions(ctx context.Context, req *v1.ListPermissionsRequest) (*v1.ListPermissionsResponse, error) {
	return s.uc.ListPermissions(ctx, req)
}

func (s *PermissionService) CreatePermissionGroup(ctx context.Context, req *v1.CreatePermissionGroupRequest) (*v1.PermissionGroup, error) {
	return s.group.CreatePermissionGroup(ctx, req)
}

func (s *PermissionService) UpdatePermissionGroup(ctx context.Context, req *v1.UpdatePermissionGroupRequest) (*v1.PermissionGroup, error) {
	return s.group.UpdatePermissionGroup(ctx, req)
}

func (s *PermissionService) DeletePermissionGroup(ctx context.Context, req *v1.DeletePermissionGroupRequest) (*emptypb.Empty, error) {
	return s.group.DeletePermissionGroup(ctx, req)
}

func (s *PermissionService) GetPermissionGroup(ctx context.Context, req *v1.GetPermissionGroupRequest) (*v1.PermissionGroup, error) {
	return s.group.GetPermissionGroup(ctx, req)
}

func (s *PermissionService) ListPermissionGroups(ctx context.Context, req *v1.ListPermissionGroupsRequest) (*v1.ListPermissionGroupsResponse, error) {
	return s.group.ListPermissionGroups(ctx, req)
}
