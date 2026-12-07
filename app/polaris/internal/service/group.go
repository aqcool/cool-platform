package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type GroupService struct {
	v1.UnimplementedGroupServiceServer
	uc *biz.GroupUsecase
}

func NewGroupService(uc *biz.GroupUsecase) *GroupService {
	return &GroupService{uc: uc}
}

func (s *GroupService) ListGroups(ctx context.Context, req *v1.ListGroupsRequest) (*v1.ListGroupsResponse, error) {
	return s.uc.ListGroups(ctx, req)
}

func (s *GroupService) GetGroup(ctx context.Context, req *v1.GetGroupRequest) (*v1.UserGroup, error) {
	return s.uc.GetGroup(ctx, req)
}

func (s *GroupService) CreateGroup(ctx context.Context, req *v1.UserGroup) (*v1.UserGroup, error) {
	return s.uc.CreateGroup(ctx, req)
}

func (s *GroupService) UpdateGroup(ctx context.Context, req *v1.UserGroup) (*v1.UserGroup, error) {
	return s.uc.UpdateGroup(ctx, req)
}

func (s *GroupService) DeleteGroup(ctx context.Context, req *v1.DeleteGroupRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteGroup(ctx, req)
}

func (s *GroupService) ListGroupMembers(ctx context.Context, req *v1.ListGroupMembersRequest) (*v1.ListGroupMembersResponse, error) {
	return s.uc.ListGroupMembers(ctx, req)
}

func (s *GroupService) AddGroupMembers(ctx context.Context, req *v1.AddGroupMembersRequest) (*emptypb.Empty, error) {
	return s.uc.AddGroupMembers(ctx, req)
}

func (s *GroupService) RemoveGroupMembers(ctx context.Context, req *v1.RemoveGroupMembersRequest) (*emptypb.Empty, error) {
	return s.uc.RemoveGroupMembers(ctx, req)
}

func (s *GroupService) GetGroupRoles(ctx context.Context, req *v1.GetGroupRolesRequest) (*v1.GetGroupRolesResponse, error) {
	return s.uc.GetGroupRoles(ctx, req)
}

func (s *GroupService) SetGroupRoles(ctx context.Context, req *v1.SetGroupRolesRequest) (*emptypb.Empty, error) {
	return s.uc.SetGroupRoles(ctx, req)
}

func (s *GroupService) SetGroupMemberPrimary(ctx context.Context, req *v1.SetGroupMemberPrimaryRequest) (*emptypb.Empty, error) {
	return s.uc.SetGroupMemberPrimary(ctx, req)
}
