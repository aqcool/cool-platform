package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type RoleService struct {
	v1.UnimplementedRoleServiceServer

	uc *biz.RoleUsecase
}

func NewRoleService(uc *biz.RoleUsecase) *RoleService {
	return &RoleService{uc: uc}
}

func (s *RoleService) ListRoles(ctx context.Context, req *v1.ListRolesRequest) (*v1.ListRolesResponse, error) {
	return s.uc.ListRoles(ctx, req)
}

func (s *RoleService) GetRole(ctx context.Context, req *v1.GetRoleRequest) (*v1.Role, error) {
	return s.uc.GetRole(ctx, req)
}

func (s *RoleService) CreateRole(ctx context.Context, req *v1.Role) (*v1.Role, error) {
	return s.uc.CreateRole(ctx, req)
}

func (s *RoleService) UpdateRole(ctx context.Context, req *v1.Role) (*v1.Role, error) {
	return s.uc.UpdateRole(ctx, req)
}

func (s *RoleService) DeleteRole(ctx context.Context, req *v1.DeleteRoleRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteRole(ctx, req)
}

func (s *RoleService) AssignRoleToUser(ctx context.Context, req *v1.AssignRoleToUserRequest) (*emptypb.Empty, error) {
	return s.uc.AssignRoleToUser(ctx, req)
}

func (s *RoleService) RevokeRoleFromUser(ctx context.Context, req *v1.RevokeRoleFromUserRequest) (*emptypb.Empty, error) {
	return s.uc.RevokeRoleFromUser(ctx, req)
}

func (s *RoleService) GetRoleUsers(ctx context.Context, req *v1.GetRoleUsersRequest) (*v1.GetRoleUsersResponse, error) {
	return s.uc.GetRoleUsers(ctx, req)
}

func (s *RoleService) AssignPermissions(ctx context.Context, req *v1.AssignPermissionsRequest) (*emptypb.Empty, error) {
	return s.uc.AssignPermissions(ctx, req)
}

func (s *RoleService) GetRolePermissions(ctx context.Context, req *v1.GetRolePermissionsRequest) (*v1.GetRolePermissionsResponse, error) {
	return s.uc.GetRolePermissions(ctx, req)
}

func (s *RoleService) GetIncludedRoles(ctx context.Context, req *v1.GetIncludedRolesRequest) (*v1.GetIncludedRolesResponse, error) {
	return s.uc.GetIncludedRoles(ctx, req)
}

func (s *RoleService) SetIncludedRoles(ctx context.Context, req *v1.SetIncludedRolesRequest) (*emptypb.Empty, error) {
	return s.uc.SetIncludedRoles(ctx, req)
}
