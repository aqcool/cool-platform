package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type DeptService struct {
	v1.UnimplementedDeptServiceServer
	uc *biz.DeptUsecase
}

func NewDeptService(uc *biz.DeptUsecase) *DeptService {
	return &DeptService{uc: uc}
}

func (s *DeptService) ListDepts(ctx context.Context, req *v1.ListDeptsRequest) (*v1.ListDeptsResponse, error) {
	return s.uc.ListDepts(ctx, req)
}

func (s *DeptService) GetDept(ctx context.Context, req *v1.GetDeptRequest) (*v1.Dept, error) {
	return s.uc.GetDept(ctx, req)
}

func (s *DeptService) CreateDept(ctx context.Context, req *v1.Dept) (*v1.Dept, error) {
	return s.uc.CreateDept(ctx, req)
}

func (s *DeptService) UpdateDept(ctx context.Context, req *v1.Dept) (*v1.Dept, error) {
	return s.uc.UpdateDept(ctx, req)
}

func (s *DeptService) DeleteDept(ctx context.Context, req *v1.DeleteDeptRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteDept(ctx, req)
}

func (s *DeptService) MoveDept(ctx context.Context, req *v1.MoveDeptRequest) (*v1.Dept, error) {
	return s.uc.MoveDept(ctx, req)
}

func (s *DeptService) GetDeptTree(ctx context.Context, req *v1.GetDeptTreeRequest) (*v1.DeptTree, error) {
	return s.uc.GetDeptTree(ctx, req)
}
