package biz

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Permission status constants
const (
	PermissionStatusDisabled = 0
	PermissionStatusEnabled  = 1
)

// Permission type constants
const (
	PermissionTypeView   = 1 // View
	PermissionTypeCreate = 2 // Create
	PermissionTypeEdit   = 3 // Edit
	PermissionTypeDelete = 4 // Delete
	PermissionTypeOther  = 5 // Other
)

// PermissionRepo is a Permission repo.
type PermissionRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Permission, error)
	FindByCode(ctx context.Context, code string) (*ent.Permission, error)
	FindByCodes(ctx context.Context, codes []string) ([]*ent.Permission, error)
	FindByActions(ctx context.Context, actions []string) ([]*ent.Permission, error)
	FindByPathMethod(ctx context.Context, path, method string) (*ent.Permission, error)
	ListPermissions(ctx context.Context, opts ...ListOption) ([]*ent.Permission, error)
	CreatePermission(ctx context.Context, permission *ent.Permission) (*ent.Permission, error)
	UpdatePermission(ctx context.Context, permission *ent.Permission) (*ent.Permission, error)
	DeletePermission(ctx context.Context, id int64) error
}

// PermissionUsecase is a Permission usecase.
type PermissionUsecase struct {
	repo PermissionRepo
	log  *log.Helper
}

// NewPermissionUsecase new a Permission usecase.
func NewPermissionUsecase(repo PermissionRepo, logger log.Logger) *PermissionUsecase {
	return &PermissionUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

// GetPermission retrieves a permission by ID.
func (uc *PermissionUsecase) GetPermission(ctx context.Context, id int64) (*ent.Permission, error) {
	return uc.repo.FindByID(ctx, id)
}

// GetPermissionByCode retrieves a permission by code.
func (uc *PermissionUsecase) GetPermissionByCode(ctx context.Context, code string) (*ent.Permission, error) {
	return uc.repo.FindByCode(ctx, code)
}

// GetPermissionByPathMethod retrieves a permission by path and method.
func (uc *PermissionUsecase) GetPermissionByPathMethod(ctx context.Context, path, method string) (*ent.Permission, error) {
	return uc.repo.FindByPathMethod(ctx, path, method)
}

// ListPermissions lists permissions with pagination.
func (uc *PermissionUsecase) ListPermissions(ctx context.Context, opts ...ListOption) ([]*ent.Permission, error) {
	return uc.repo.ListPermissions(ctx, opts...)
}

// CreatePermission creates a new permission.
func (uc *PermissionUsecase) CreatePermission(ctx context.Context, permission *ent.Permission) (*ent.Permission, error) {
	// Check if code already exists
	existing, err := uc.repo.FindByCode(ctx, permission.Code)
	if err == nil && existing != nil {
		return nil, errors.BadRequest("PERMISSION", "permission code already exists")
	}

	created, err := uc.repo.CreatePermission(ctx, permission)
	if err != nil {
		return nil, err
	}

	return created, nil
}

// UpdatePermission updates an existing permission.
func (uc *PermissionUsecase) UpdatePermission(ctx context.Context, permission *ent.Permission) (*ent.Permission, error) {
	// Check if code already exists (excluding current permission)
	if permission.Code != "" {
		existing, err := uc.repo.FindByCode(ctx, permission.Code)
		if err == nil && existing != nil && existing.ID != permission.ID {
			return nil, errors.BadRequest("PERMISSION", "permission code already exists")
		}
	}

	return uc.repo.UpdatePermission(ctx, permission)
}

// DeletePermission deletes a permission by ID.
func (uc *PermissionUsecase) DeletePermission(ctx context.Context, id int64) error {
	return uc.repo.DeletePermission(ctx, id)
}

// PermissionGroup status constants
const (
	PermissionGroupStatusDisabled = 0
	PermissionGroupStatusEnabled  = 1
)

// PermissionGroupRepo is a PermissionGroup repo.
type PermissionGroupRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.PermissionGroup, error)
	FindByCode(ctx context.Context, code string) (*ent.PermissionGroup, error)
	ListPermissionGroups(ctx context.Context, opts ...ListOption) ([]*ent.PermissionGroup, error)
	CreatePermissionGroup(ctx context.Context, group *ent.PermissionGroup) (*ent.PermissionGroup, error)
	UpdatePermissionGroup(ctx context.Context, group *ent.PermissionGroup) (*ent.PermissionGroup, error)
	DeletePermissionGroup(ctx context.Context, id int64) error
	CountPermissionsByGroupID(ctx context.Context, groupID int64) (int, error)
}

// PermissionGroupUsecase is a PermissionGroup usecase.
type PermissionGroupUsecase struct {
	repo       PermissionGroupRepo
	permission PermissionRepo
	log        *log.Helper
}

// NewPermissionGroupUsecase new a PermissionGroup usecase.
func NewPermissionGroupUsecase(repo PermissionGroupRepo, permissionRepo PermissionRepo, logger log.Logger) *PermissionGroupUsecase {
	return &PermissionGroupUsecase{
		repo:       repo,
		permission: permissionRepo,
		log:        log.NewHelper(logger),
	}
}

// GetPermissionGroup retrieves a permission group by ID.
func (uc *PermissionGroupUsecase) GetPermissionGroup(ctx context.Context, id int64) (*ent.PermissionGroup, error) {
	return uc.repo.FindByID(ctx, id)
}

// GetPermissionGroupByCode retrieves a permission group by code.
func (uc *PermissionGroupUsecase) GetPermissionGroupByCode(ctx context.Context, code string) (*ent.PermissionGroup, error) {
	return uc.repo.FindByCode(ctx, code)
}

// ListPermissionGroups lists permission groups with pagination.
func (uc *PermissionGroupUsecase) ListPermissionGroups(ctx context.Context, opts ...ListOption) ([]*ent.PermissionGroup, error) {
	return uc.repo.ListPermissionGroups(ctx, opts...)
}

// CreatePermissionGroup creates a new permission group.
func (uc *PermissionGroupUsecase) CreatePermissionGroup(ctx context.Context, group *ent.PermissionGroup) (*ent.PermissionGroup, error) {
	// Check if code already exists
	existing, err := uc.repo.FindByCode(ctx, group.Code)
	if err == nil && existing != nil {
		return nil, errors.BadRequest("PERMISSION_GROUP", "permission group code already exists")
	}

	created, err := uc.repo.CreatePermissionGroup(ctx, group)
	if err != nil {
		return nil, err
	}

	return created, nil
}

// UpdatePermissionGroup updates an existing permission group.
func (uc *PermissionGroupUsecase) UpdatePermissionGroup(ctx context.Context, group *ent.PermissionGroup) (*ent.PermissionGroup, error) {
	// Check if code already exists (excluding current group)
	if group.Code != "" {
		existing, err := uc.repo.FindByCode(ctx, group.Code)
		if err == nil && existing != nil && existing.ID != group.ID {
			return nil, errors.BadRequest("PERMISSION_GROUP", "permission group code already exists")
		}
	}

	return uc.repo.UpdatePermissionGroup(ctx, group)
}

// DeletePermissionGroup deletes a permission group by ID.
func (uc *PermissionGroupUsecase) DeletePermissionGroup(ctx context.Context, id int64) error {
	// 检查是否有关联的权限
	count, err := uc.repo.CountPermissionsByGroupID(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New(400, "PERMISSION_GROUP_IN_USE", "权限组下存在关联权限，无法删除")
	}
	return uc.repo.DeletePermissionGroup(ctx, id)
}

// ========== WithAuth 方法（接收 proto 类型，返回 proto 类型）==========

// CreatePermissionWithAuth 创建权限
func (uc *PermissionUsecase) CreatePermissionWithAuth(ctx context.Context, req *v1.CreatePermissionRequest) (*v1.Permission, error) {
	permission := &ent.Permission{
		Name:        req.Name,
		Code:        req.Code,
		GroupID:     req.GroupId,
		Type:        int(req.Type),
		Resource:    req.Resource,
		Action:      req.Action,
		Path:        req.Path,
		Method:      req.Method,
		Description: req.Description,
		Sort:        int(req.Sort),
		Status:      int(req.Status),
	}

	created, err := uc.CreatePermission(ctx, permission)
	if err != nil {
		return nil, err
	}

	return convertPermission(created), nil
}

// UpdatePermissionWithAuth 更新权限
func (uc *PermissionUsecase) UpdatePermissionWithAuth(ctx context.Context, req *v1.UpdatePermissionRequest) (*v1.Permission, error) {
	permission := &ent.Permission{
		ID:          req.Id,
		Name:        req.Name,
		Code:        req.Code,
		GroupID:     req.GroupId,
		Type:        int(req.Type),
		Resource:    req.Resource,
		Action:      req.Action,
		Path:        req.Path,
		Method:      req.Method,
		Description: req.Description,
		Sort:        int(req.Sort),
		Status:      int(req.Status),
	}

	updated, err := uc.UpdatePermission(ctx, permission)
	if err != nil {
		return nil, err
	}

	return convertPermission(updated), nil
}

// DeletePermissionWithAuth 删除权限
func (uc *PermissionUsecase) DeletePermissionWithAuth(ctx context.Context, req *v1.DeletePermissionRequest) (*emptypb.Empty, error) {
	if err := uc.DeletePermission(ctx, req.Id); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// GetPermissionWithAuth 获取权限
func (uc *PermissionUsecase) GetPermissionWithAuth(ctx context.Context, req *v1.GetPermissionRequest) (*v1.Permission, error) {
	permission, err := uc.GetPermission(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return convertPermission(permission), nil
}

// ListPermissionsWithAuth 列出权限
func (uc *PermissionUsecase) ListPermissionsWithAuth(ctx context.Context, req *v1.ListPermissionsRequest) (*v1.ListPermissionsResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("code", filtering.TypeString),
		filtering.DeclareIdent("group_id", filtering.TypeInt),
		filtering.DeclareIdent("type", filtering.TypeInt),
		filtering.DeclareIdent("resource", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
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

	permissions, err := uc.ListPermissions(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListLimit(int(req.PageSize)),
		ListOffset(int(req.PageSize)*int(req.Page-1)),
	)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Permission, 0, len(permissions))
	for _, p := range permissions {
		items = append(items, convertPermission(p))
	}

	return &v1.ListPermissionsResponse{
		Items: items,
		Total: int32(len(permissions)),
	}, nil
}

// CreatePermissionGroupWithAuth 创建权限组
func (uc *PermissionGroupUsecase) CreatePermissionGroupWithAuth(ctx context.Context, req *v1.CreatePermissionGroupRequest) (*v1.PermissionGroup, error) {
	group := &ent.PermissionGroup{
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Sort:        int(req.Sort),
		Status:      int(req.Status),
	}

	created, err := uc.CreatePermissionGroup(ctx, group)
	if err != nil {
		return nil, err
	}

	return convertPermissionGroup(created), nil
}

// UpdatePermissionGroupWithAuth 更新权限组
func (uc *PermissionGroupUsecase) UpdatePermissionGroupWithAuth(ctx context.Context, req *v1.UpdatePermissionGroupRequest) (*v1.PermissionGroup, error) {
	group := &ent.PermissionGroup{
		ID:          req.Id,
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Sort:        int(req.Sort),
		Status:      int(req.Status),
	}

	updated, err := uc.UpdatePermissionGroup(ctx, group)
	if err != nil {
		return nil, err
	}

	return convertPermissionGroup(updated), nil
}

// DeletePermissionGroupWithAuth 删除权限组
func (uc *PermissionGroupUsecase) DeletePermissionGroupWithAuth(ctx context.Context, req *v1.DeletePermissionGroupRequest) (*emptypb.Empty, error) {
	if err := uc.DeletePermissionGroup(ctx, req.Id); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// GetPermissionGroupWithAuth 获取权限组
func (uc *PermissionGroupUsecase) GetPermissionGroupWithAuth(ctx context.Context, req *v1.GetPermissionGroupRequest) (*v1.PermissionGroup, error) {
	group, err := uc.GetPermissionGroup(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return convertPermissionGroup(group), nil
}

// ListPermissionGroupsWithAuth 列出权限组
func (uc *PermissionGroupUsecase) ListPermissionGroupsWithAuth(ctx context.Context, req *v1.ListPermissionGroupsRequest) (*v1.ListPermissionGroupsResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("code", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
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

	groups, err := uc.ListPermissionGroups(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListLimit(int(req.PageSize)),
		ListOffset(int(req.PageSize)*int(req.Page-1)),
	)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.PermissionGroup, 0, len(groups))
	for _, g := range groups {
		items = append(items, convertPermissionGroup(g))
	}

	return &v1.ListPermissionGroupsResponse{
		Items: items,
		Total: int32(len(groups)),
	}, nil
}

// convertPermission 转换权限对象为 Proto
func convertPermission(p *ent.Permission) *v1.Permission {
	return &v1.Permission{
		Id:          p.ID,
		Name:        p.Name,
		Code:        p.Code,
		GroupId:     p.GroupID,
		Type:        int32(p.Type),
		Resource:    p.Resource,
		Action:      p.Action,
		Path:        p.Path,
		Method:      p.Method,
		Description: p.Description,
		Sort:        int32(p.Sort),
		Status:      int32(p.Status),
		CreatedAt:   timestamppb.New(p.CreatedAt),
		UpdatedAt:   timestamppb.New(p.UpdatedAt),
	}
}

// convertPermissionGroup 转换权限组对象为 Proto
func convertPermissionGroup(g *ent.PermissionGroup) *v1.PermissionGroup {
	return &v1.PermissionGroup{
		Id:          g.ID,
		Name:        g.Name,
		Code:        g.Code,
		Description: g.Description,
		Sort:        int32(g.Sort),
		Status:      int32(g.Status),
		CreatedAt:   timestamppb.New(g.CreatedAt),
		UpdatedAt:   timestamppb.New(g.UpdatedAt),
	}
}