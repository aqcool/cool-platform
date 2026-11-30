package biz

import (
	"context"
	"fmt"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/infra/tree"
	"github.com/go-kratos/kratos/v2/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// DeptRepo is a Dept repo.
type DeptRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Dept, error)
	FindByCode(ctx context.Context, code string) (*ent.Dept, error)
	ListDepts(ctx context.Context, opts ...ListOption) ([]*ent.Dept, error)
	CountDepts(ctx context.Context, opts ...ListOption) (int, error)
	CreateDept(ctx context.Context, dept *ent.Dept) (*ent.Dept, error)
	UpdateDept(ctx context.Context, dept *ent.Dept) (*ent.Dept, error)
	DeleteDept(ctx context.Context, id int64) error
	// Tree operations
	ListByPID(ctx context.Context, pid int64) ([]*ent.Dept, error)
	ListByTreePrefix(ctx context.Context, treePrefix string) ([]*ent.Dept, error)
	UpdateTreePath(ctx context.Context, id int64, level int, tree string) error
	DeleteWithDescendants(ctx context.Context, id int64) error
	// MoveDeptTree moves a department and all its descendants to a new parent in a single transaction.
	MoveDeptTree(ctx context.Context, deptID int64, newLevel int, newTree string, oldTree string) error
}

// DeptUsecase is a Dept usecase.
type DeptUsecase struct {
	dept DeptRepo
}

// NewDeptUsecase new a Dept usecase.
func NewDeptUsecase(repo DeptRepo) *DeptUsecase {
	return &DeptUsecase{dept: repo}
}

// GetDept retrieves a department by ID.
func (uc *DeptUsecase) GetDept(ctx context.Context, id int64) (*ent.Dept, error) {
	return uc.dept.FindByID(ctx, id)
}

// ListDepts lists departments with pagination.
func (uc *DeptUsecase) ListDepts(ctx context.Context, opts ...ListOption) ([]*ent.Dept, error) {
	return uc.dept.ListDepts(ctx, opts...)
}

// CountDepts counts departments.
func (uc *DeptUsecase) CountDepts(ctx context.Context, opts ...ListOption) (int, error) {
	return uc.dept.CountDepts(ctx, opts...)
}

// CreateDept creates a new department.
func (uc *DeptUsecase) CreateDept(ctx context.Context, dept *ent.Dept) (*ent.Dept, error) {
	// Check if code already exists
	if dept.Code != "" {
		if existing, _ := uc.dept.FindByCode(ctx, dept.Code); existing != nil {
			return nil, errors.Conflict("DEPT", "department code already exists")
		}
	}

	// Resolve parent for tree path calculation in data layer
	if dept.Pid > 0 {
		if _, err := uc.dept.FindByID(ctx, dept.Pid); err != nil {
			return nil, errors.NotFound("DEPT", "parent department not found")
		}
	}

	return uc.dept.CreateDept(ctx, dept)
}

// UpdateDept updates an existing department.
func (uc *DeptUsecase) UpdateDept(ctx context.Context, dept *ent.Dept) (*ent.Dept, error) {
	// Check if department exists
	existing, err := uc.dept.FindByID(ctx, dept.ID)
	if err != nil {
		return nil, err
	}

	// Check if code is being changed and if it conflicts
	if dept.Code != "" && dept.Code != existing.Code {
		if conflict, _ := uc.dept.FindByCode(ctx, dept.Code); conflict != nil {
			return nil, errors.Conflict("DEPT", "department code already exists")
		}
	}

	return uc.dept.UpdateDept(ctx, dept)
}

// DeleteDept deletes a department by ID.
func (uc *DeptUsecase) DeleteDept(ctx context.Context, id int64) error {
	// Check if department has children
	children, err := uc.dept.ListByPID(ctx, id)
	if err != nil {
		return err
	}
	if len(children) > 0 {
		return errors.BadRequest("DEPT", "cannot delete department with children")
	}

	return uc.dept.DeleteDept(ctx, id)
}

// MoveDept moves a department to a new parent.
func (uc *DeptUsecase) MoveDept(ctx context.Context, id int64, newPID int64) (*ent.Dept, error) {
	// Get the department to move
	dept, err := uc.dept.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Prevent moving to self or descendant
	if newPID == id {
		return nil, errors.BadRequest("DEPT", "cannot move department to itself")
	}

	// If new parent is not root, validate it
	var newParent *ent.Dept
	if newPID > 0 {
		newParent, err = uc.dept.FindByID(ctx, newPID)
		if err != nil {
			return nil, errors.NotFound("DEPT", "new parent department not found")
		}

		// Check if new parent is a descendant
		deptFullPath := tree.CalculatePath(dept.Tree, dept.ID)
		if strings.HasPrefix(newParent.Tree, deptFullPath+",") || newParent.Tree == deptFullPath {
			return nil, errors.BadRequest("DEPT", "cannot move department to its descendant")
		}
	}

	// Calculate new level and tree
	var newLevel int
	var newTree string
	if newParent != nil {
		newLevel = tree.CalculateLevel(newParent.Level)
		newTree = tree.CalculatePath(newParent.Tree, dept.ID)
	} else {
		newLevel = 0
		newTree = fmt.Sprintf("%d", dept.ID)
	}

	// Use transaction to move department and all descendants
	if err := uc.dept.MoveDeptTree(ctx, id, newLevel, newTree, dept.Tree); err != nil {
		return nil, err
	}

	return uc.dept.FindByID(ctx, id)
}

// GetDeptTree returns the department tree.
func (uc *DeptUsecase) GetDeptTree(ctx context.Context, rootID int64) ([]*tree.NodeAdapter[ent.Dept], error) {
	depts, err := uc.dept.ListDepts(ctx)
	if err != nil {
		return nil, err
	}

	builder := &tree.Builder[ent.Dept]{
		GetID:  func(d *ent.Dept) int64 { return d.ID },
		GetPID: func(d *ent.Dept) int64 { return d.Pid },
	}
	return builder.Build(depts, rootID), nil
}

// ========== WithAuth 方法（接收 proto 类型，返回 proto 类型）==========

// ListDeptsWithAuth 列出部门
func (uc *DeptUsecase) ListDeptsWithAuth(ctx context.Context, req *v1.ListDeptsRequest) (*v1.ListDeptsResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("code", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("pid", filtering.TypeInt),
		filtering.DeclareIdent("created_at", filtering.TypeTimestamp),
	)
	if err != nil {
		return nil, err
	}
	filter, err := filtering.ParseFilter(req, declarations)
	if err != nil {
		return nil, err
	}
	orderBy, err := ordering.ParseOrderBy(req)
	if err != nil {
		return nil, err
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	offset := int((page - 1) * req.PageSize)

	depts, err := uc.ListDepts(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListLimit(int(req.PageSize)),
		ListOffset(offset),
	)
	if err != nil {
		return nil, err
	}

	total, err := uc.CountDepts(ctx, ListFilter(filter))
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Dept, 0, len(depts))
	for _, dept := range depts {
		items = append(items, convertDept(dept))
	}

	return &v1.ListDeptsResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

// GetDeptWithAuth 获取部门
func (uc *DeptUsecase) GetDeptWithAuth(ctx context.Context, req *v1.GetDeptRequest) (*v1.Dept, error) {
	dept, err := uc.GetDept(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertDept(dept), nil
}

// CreateDeptWithAuth 创建部门
func (uc *DeptUsecase) CreateDeptWithAuth(ctx context.Context, req *v1.Dept) (*v1.Dept, error) {
	dept := &ent.Dept{
		Pid:    req.Pid,
		Name:   req.Name,
		Code:   req.Code,
		Type:   req.Type,
		Leader: req.Leader,
		Phone:  req.Phone,
		Email:  req.Email,
		Sort:   int(req.Sort),
		Status: int(req.Status),
	}

	created, err := uc.CreateDept(ctx, dept)
	if err != nil {
		return nil, err
	}
	return convertDept(created), nil
}

// UpdateDeptWithAuth 更新部门
func (uc *DeptUsecase) UpdateDeptWithAuth(ctx context.Context, req *v1.Dept) (*v1.Dept, error) {
	update := &ent.Dept{
		ID:     req.Id,
		Pid:    req.Pid,
		Name:   req.Name,
		Code:   req.Code,
		Type:   req.Type,
		Leader: req.Leader,
		Phone:  req.Phone,
		Email:  req.Email,
		Sort:   int(req.Sort),
		Status: int(req.Status),
	}

	updated, err := uc.UpdateDept(ctx, update)
	if err != nil {
		return nil, err
	}
	return convertDept(updated), nil
}

// DeleteDeptWithAuth 删除部门
func (uc *DeptUsecase) DeleteDeptWithAuth(ctx context.Context, req *v1.DeleteDeptRequest) (*emptypb.Empty, error) {
	if err := uc.DeleteDept(ctx, req.Id); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// MoveDeptWithAuth 移动部门
func (uc *DeptUsecase) MoveDeptWithAuth(ctx context.Context, req *v1.MoveDeptRequest) (*v1.Dept, error) {
	dept, err := uc.MoveDept(ctx, req.Id, req.NewParentId)
	if err != nil {
		return nil, err
	}
	return convertDept(dept), nil
}

// GetDeptTreeWithAuth 获取部门树
func (uc *DeptUsecase) GetDeptTreeWithAuth(ctx context.Context, req *v1.GetDeptTreeRequest) (*v1.DeptTree, error) {
	rootID := req.RootId
	if rootID == 0 {
		rootID = 0
	}

	trees, err := uc.GetDeptTree(ctx, rootID)
	if err != nil {
		return nil, err
	}

	if len(trees) == 0 {
		return &v1.DeptTree{}, nil
	}

	return convertDeptTree(trees[0]), nil
}

// convertDept 转换部门对象为 Proto
func convertDept(po *ent.Dept) *v1.Dept {
	return &v1.Dept{
		Id:        po.ID,
		Pid:       po.Pid,
		Name:      po.Name,
		Code:      po.Code,
		Type:      po.Type,
		Leader:    po.Leader,
		Phone:     po.Phone,
		Email:     po.Email,
		Level:     int32(po.Level),
		Tree:      po.Tree,
		Sort:      int32(po.Sort),
		Status:    int32(po.Status),
		CreatedAt: timestamppb.New(po.CreatedAt),
		UpdatedAt: timestamppb.New(po.UpdatedAt),
	}
}

// convertDeptTree 转换部门树为 Proto
func convertDeptTree(t *tree.NodeAdapter[ent.Dept]) *v1.DeptTree {
	if t == nil || t.Node == nil {
		return nil
	}
	result := &v1.DeptTree{
		Dept: convertDept(t.Node),
	}
	if len(t.Children) > 0 {
		result.Children = make([]*v1.DeptTree, 0, len(t.Children))
		for _, child := range t.Children {
			result.Children = append(result.Children, convertDeptTree(child))
		}
	}
	return result
}
