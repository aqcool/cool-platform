package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

// DeptService is a department service.
type DeptService struct {
	v1.UnimplementedDeptServiceServer
	uc *biz.DeptUsecase
}

// NewDeptService creates a new department service.
func NewDeptService(uc *biz.DeptUsecase) *DeptService {
	return &DeptService{uc: uc}
}

// ListDepts returns a list of departments.
func (s *DeptService) ListDepts(ctx context.Context, req *v1.ListDeptsRequest) (*v1.ListDeptsResponse, error) {
	return s.uc.ListDeptsWithAuth(ctx, req)
}

// GetDept retrieves a department by ID.
func (s *DeptService) GetDept(ctx context.Context, req *v1.GetDeptRequest) (*v1.Dept, error) {
	return s.uc.GetDeptWithAuth(ctx, req)
}

// CreateDept creates a new department.
func (s *DeptService) CreateDept(ctx context.Context, req *v1.Dept) (*v1.Dept, error) {
	return s.uc.CreateDeptWithAuth(ctx, req)
}

// UpdateDept updates an existing department.
func (s *DeptService) UpdateDept(ctx context.Context, req *v1.Dept) (*v1.Dept, error) {
	return s.uc.UpdateDeptWithAuth(ctx, req)
}

// DeleteDept deletes a department by ID.
func (s *DeptService) DeleteDept(ctx context.Context, req *v1.DeleteDeptRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteDeptWithAuth(ctx, req)
}

// MoveDept moves a department to a new parent.
func (s *DeptService) MoveDept(ctx context.Context, req *v1.MoveDeptRequest) (*v1.Dept, error) {
	return s.uc.MoveDeptWithAuth(ctx, req)
}

// GetDeptTree returns the department tree.
func (s *DeptService) GetDeptTree(ctx context.Context, req *v1.GetDeptTreeRequest) (*v1.DeptTree, error) {
	return s.uc.GetDeptTreeWithAuth(ctx, req)
}
