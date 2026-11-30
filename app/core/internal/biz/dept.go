package biz

import (
	"context"
	stderrors "errors"
	"fmt"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utility/tree"
	"github.com/go-kratos/kratos/v3/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// DeptRepo is a Dept repo.
type DeptRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Dept, error)
	FindByCode(ctx context.Context, code string) (*ent.Dept, error)
	ListDepts(ctx context.Context, opts ...ListOption) ([]*ent.Dept, int, error)
	CreateDept(ctx context.Context, dept *ent.Dept) (*ent.Dept, error)
	UpdateDept(ctx context.Context, dept *ent.Dept) (*ent.Dept, error)
	DeleteDept(ctx context.Context, id int64) error
	// Tree operations
	ListByPID(ctx context.Context, pid int64) ([]*ent.Dept, error)
	ListByTreePrefix(ctx context.Context, treePrefix string) ([]*ent.Dept, error)
	UpdateTreePath(ctx context.Context, id int64, level int, tree string) error
	DeleteWithDescendants(ctx context.Context, id int64) error
	// MoveDeptTree moves a department and all its descendants to a new parent in a single transaction.
	MoveDeptTree(ctx context.Context, deptID, newParentID int64, newLevel int, newTree string, oldTree string) error
}

// DeptUsecase is a Dept usecase.
type DeptUsecase struct {
	dept DeptRepo
}

// NewDeptUsecase new a Dept usecase.
func NewDeptUsecase(repo DeptRepo) *DeptUsecase {
	return &DeptUsecase{dept: repo}
}

// ListDepts 列出部门
func (uc *DeptUsecase) ListDepts(ctx context.Context, req *v1.ListDeptsRequest) (*v1.ListDeptsResponse, error) {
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

	depts, total, err := uc.dept.ListDepts(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListPage(req.Page),
		ListPageSize(req.PageSize),
	)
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

// GetDept 获取部门
func (uc *DeptUsecase) GetDept(ctx context.Context, req *v1.GetDeptRequest) (*v1.Dept, error) {
	dept, err := uc.dept.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertDept(dept), nil
}

// CreateDept 创建部门
func (uc *DeptUsecase) CreateDept(ctx context.Context, req *v1.Dept) (*v1.Dept, error) {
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

	// Check if code already exists
	if dept.Code != "" {
		existing, err := uc.dept.FindByCode(ctx, dept.Code)
		if err != nil && !stderrors.Is(err, ErrDeptNotFound) {
			return nil, err
		}
		if existing != nil {
			return nil, errors.Conflict("DEPT", "部门编码已存在")
		}
	}

	// 仓储计算树路径时从当前租户读取父部门，同时确认归属，避免重复查询。
	created, err := uc.dept.CreateDept(ctx, dept)
	if err != nil {
		return nil, err
	}
	return convertDept(created), nil
}

// UpdateDept 更新部门
func (uc *DeptUsecase) UpdateDept(ctx context.Context, req *v1.Dept) (*v1.Dept, error) {
	dept := &ent.Dept{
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

	// Check if department exists
	existing, err := uc.dept.FindByID(ctx, dept.ID)
	if err != nil {
		return nil, err
	}

	// Check if code is being changed and if it conflicts
	if dept.Code != "" && dept.Code != existing.Code {
		conflict, err := uc.dept.FindByCode(ctx, dept.Code)
		if err != nil && !stderrors.Is(err, ErrDeptNotFound) {
			return nil, err
		}
		if conflict != nil {
			return nil, errors.Conflict("DEPT", "部门编码已存在")
		}
	}

	updated, err := uc.dept.UpdateDept(ctx, dept)
	if err != nil {
		return nil, err
	}
	return convertDept(updated), nil
}

// DeleteDept 删除部门
func (uc *DeptUsecase) DeleteDept(ctx context.Context, req *v1.DeleteDeptRequest) (*emptypb.Empty, error) {
	// Check if department has children
	children, err := uc.dept.ListByPID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if len(children) > 0 {
		return nil, errors.BadRequest("DEPT", "该部门存在子部门，无法删除")
	}

	if err := uc.dept.DeleteDept(ctx, req.Id); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// MoveDept 移动部门
func (uc *DeptUsecase) MoveDept(ctx context.Context, req *v1.MoveDeptRequest) (*v1.Dept, error) {
	// Get the department to move
	dept, err := uc.dept.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	// Prevent moving to self or descendant
	if req.NewParentId == req.Id {
		return nil, errors.BadRequest("DEPT", "不能将部门移动到自身")
	}

	// If new parent is not root, validate it
	var newParent *ent.Dept
	if req.NewParentId > 0 {
		newParent, err = uc.dept.FindByID(ctx, req.NewParentId)
		if err != nil {
			return nil, err
		}

		// Check if new parent is a descendant
		// Tree 已包含自身 ID，重复拼接会使后代检查失效并允许形成循环。
		if strings.HasPrefix(newParent.Tree, dept.Tree+",") || newParent.Tree == dept.Tree {
			return nil, errors.BadRequest("DEPT", "不能将部门移动到其子部门下")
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
	if err := uc.dept.MoveDeptTree(ctx, req.Id, req.NewParentId, newLevel, newTree, dept.Tree); err != nil {
		return nil, err
	}

	updated, err := uc.dept.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertDept(updated), nil
}

// GetDeptTree 获取部门树
func (uc *DeptUsecase) GetDeptTree(ctx context.Context, req *v1.GetDeptTreeRequest) (*v1.DeptTree, error) {
	rootID := req.RootId

	trees, _, err := uc.dept.ListDepts(ctx)
	if err != nil {
		return nil, err
	}

	builder := &tree.Builder[ent.Dept]{
		GetID:  func(d *ent.Dept) int64 { return d.ID },
		GetPID: func(d *ent.Dept) int64 { return d.Pid },
	}
	nodeTrees := builder.Build(trees, rootID)

	if len(nodeTrees) == 0 {
		return &v1.DeptTree{}, nil
	}

	return convertDeptTree(nodeTrees[0]), nil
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

var (
	// ErrDeptNotFound error department not found.
	ErrDeptNotFound = errors.NotFound("Dept", "部门不存在")
)
