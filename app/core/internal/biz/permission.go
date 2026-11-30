package biz

import (
	"context"
	"log/slog"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/go-kratos/kratos/v3/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ==================== 授权服务接口（Authorization Service） ====================

// AuthorizationService 抽象授权引擎的能力，使业务层不依赖具体的权限引擎实现。
//
// 当前实现: app/core/internal/data.casbinAuthzService (Casbin)
type AuthorizationService interface {
	// ==================== 角色管理 ====================

	// SetRoleParent 同步角色的直接父角色；0 表示根角色。
	SetRoleParent(ctx context.Context, roleID, oldParentID, newParentID int64) error
	// DeleteRole 从授权引擎删除角色及其所有关联关系。
	DeleteRole(ctx context.Context, roleID int64) error
	// AssignRole 给用户分配角色。
	AssignRole(ctx context.Context, userID, roleID int64) error
	// RevokeRole 撤销用户的角色。
	RevokeRole(ctx context.Context, userID, roleID int64) error
	// GetUserRoles 返回直接分配给用户的角色 ID；角色继承只影响有效权限。
	GetUserRoles(ctx context.Context, userID int64) ([]int64, error)
	// ListRoleMembers 返回通过 g 直接分配给指定角色的用户 ID；角色继承由 g4 独立维护。
	ListRoleMembers(ctx context.Context, roleID int64) ([]int64, error)

	// ==================== Action 权限 ====================

	// BatchWriteActionPermissions 批量授予/撤销 action 权限（writes/deletes 为权限码如 "role:view"）。
	BatchWriteActionPermissions(ctx context.Context, roleID int64, writes, deletes []string) error
	// GetUserActions 返回用户可执行的所有权限码（如 "role:view"）。
	GetUserActions(ctx context.Context, userID int64) ([]string, error)
	// GetRoleActions 返回角色关联的所有权限码。
	GetRoleActions(ctx context.Context, roleID int64) ([]string, error)
	// RenameActionResource 同步 Action 编码变更。
	RenameActionResource(ctx context.Context, oldCode, newCode string) error
	// DeleteActionResource 删除 Action 的授权策略，并返回可用于失败补偿的快照。
	DeleteActionResource(ctx context.Context, code string) (*ActionPolicySnapshot, error)
	// RestoreActionResource 恢复 DeleteActionResource 删除的授权策略。
	RestoreActionResource(ctx context.Context, snapshot *ActionPolicySnapshot) error
	// ==================== 用户策略清理 ====================

	// DeleteUserPolicies 删除用户的所有 Casbin 策略（grouping + direct policies）。
	// 用于删除用户前清理授权引擎中的残留数据。
	DeleteUserPolicies(ctx context.Context, userID int64) error
}

var (
	// ErrRoleNotFound error role not found.
	ErrRoleNotFound = errors.NotFound("Role", "角色不存在")

	// === Permission 相关错误 ===
	// ErrPermissionNotFound permission not found.
	ErrPermissionNotFound = errors.NotFound("PERMISSION", "权限不存在")

	// ErrPermissionGroupNotFound permission group not found.
	ErrPermissionGroupNotFound = errors.NotFound("PERMISSION_GROUP", "权限组不存在")
)

// Permission status constants
const (
	PermissionStatusDisabled = 0
	PermissionStatusEnabled  = 1
)

// ActionPolicySnapshot 保留删除权限时需要回滚的 Casbin Action 策略。
type ActionPolicySnapshot struct {
	Policies [][]string
}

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
	repo  PermissionRepo
	authz AuthorizationService
	log   *slog.Logger
}

// NewPermissionUsecase new a Permission usecase.
func NewPermissionUsecase(repo PermissionRepo, authzService AuthorizationService, logger *slog.Logger) *PermissionUsecase {
	return &PermissionUsecase{
		repo:  repo,
		authz: authzService,
		log:   logger,
	}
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
	log        *slog.Logger
}

// NewPermissionGroupUsecase new a PermissionGroup usecase.
func NewPermissionGroupUsecase(repo PermissionGroupRepo, permissionRepo PermissionRepo, logger *slog.Logger) *PermissionGroupUsecase {
	return &PermissionGroupUsecase{
		repo:       repo,
		permission: permissionRepo,
		log:        logger,
	}
}

// CreatePermission 创建权限
func (uc *PermissionUsecase) CreatePermission(ctx context.Context, req *v1.CreatePermissionRequest) (*v1.Permission, error) {
	// Check if code already exists
	existing, err := uc.repo.FindByCode(ctx, req.Code)
	if err == nil && existing != nil {
		return nil, errors.BadRequest("PERMISSION", "权限编码已存在")
	}

	path, method := normalizePermissionEndpoint(req.Path, req.Method)
	if err := uc.ensureEndpointAvailable(ctx, path, method, 0); err != nil {
		return nil, err
	}

	permission := &ent.Permission{
		Name:        req.Name,
		Code:        req.Code,
		GroupID:     req.GroupId,
		Type:        int(req.Type),
		Resource:    req.Resource,
		Action:      req.Action,
		Path:        path,
		Method:      method,
		Description: req.Description,
		Sort:        int(req.Sort),
		Status:      int(req.Status),
	}

	created, err := uc.repo.CreatePermission(ctx, permission)
	if err != nil {
		return nil, err
	}
	return convertPermission(created), nil
}

// UpdatePermission 更新权限
func (uc *PermissionUsecase) UpdatePermission(ctx context.Context, req *v1.UpdatePermissionRequest) (*v1.Permission, error) {
	current, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if req.Code != "" {
		existing, err := uc.repo.FindByCode(ctx, req.Code)
		if err == nil && existing != nil && existing.ID != req.Id {
			return nil, errors.BadRequest("PERMISSION", "权限编码已存在")
		}
	}
	path, method := normalizePermissionEndpoint(req.Path, req.Method)
	if err := uc.ensureEndpointAvailable(ctx, path, method, req.Id); err != nil {
		return nil, err
	}

	permission := &ent.Permission{
		ID:          req.Id,
		Name:        req.Name,
		Code:        req.Code,
		GroupID:     req.GroupId,
		Type:        int(req.Type),
		Resource:    req.Resource,
		Action:      req.Action,
		Path:        path,
		Method:      method,
		Description: req.Description,
		Sort:        int(req.Sort),
		Status:      int(req.Status),
	}

	if err := uc.authz.RenameActionResource(ctx, current.Code, permission.Code); err != nil {
		return nil, err
	}
	updated, err := uc.repo.UpdatePermission(ctx, permission)
	if err != nil {
		if rollbackErr := uc.authz.RenameActionResource(ctx, permission.Code, current.Code); rollbackErr != nil {
			uc.log.Error("rollback action resource rename failed", "permission_id", current.ID, "err", rollbackErr)
		}
		return nil, err
	}

	return convertPermission(updated), nil
}

// DeletePermission 删除权限
func (uc *PermissionUsecase) DeletePermission(ctx context.Context, req *v1.DeletePermissionRequest) (*emptypb.Empty, error) {
	current, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	actionPolicies, err := uc.authz.DeleteActionResource(ctx, current.Code)
	if err != nil {
		if rollbackErr := uc.authz.RestoreActionResource(ctx, actionPolicies); rollbackErr != nil {
			uc.log.Error("rollback action resource removal failed", "permission_id", current.ID, "err", rollbackErr)
		}
		return nil, err
	}
	if err := uc.repo.DeletePermission(ctx, req.Id); err != nil {
		if rollbackErr := uc.authz.RestoreActionResource(ctx, actionPolicies); rollbackErr != nil {
			uc.log.Error("rollback action resource removal failed", "permission_id", current.ID, "err", rollbackErr)
		}
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func normalizePermissionEndpoint(path, method string) (string, string) {
	return strings.TrimSpace(path), strings.ToUpper(strings.TrimSpace(method))
}

func (uc *PermissionUsecase) ensureEndpointAvailable(ctx context.Context, path, method string, currentID int64) error {
	if path == "" || method == "" {
		return nil
	}
	existing, err := uc.repo.FindByPathMethod(ctx, path, method)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}
	if existing.ID != currentID {
		return errors.BadRequest("PERMISSION_ENDPOINT_EXISTS", "请求路径和方法已配置权限")
	}
	return nil
}

// GetPermission 获取权限
func (uc *PermissionUsecase) GetPermission(ctx context.Context, req *v1.GetPermissionRequest) (*v1.Permission, error) {
	permission, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return convertPermission(permission), nil
}

// ListPermissions 列出权限
func (uc *PermissionUsecase) ListPermissions(ctx context.Context, req *v1.ListPermissionsRequest) (*v1.ListPermissionsResponse, error) {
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

	permissions, err := uc.repo.ListPermissions(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListPage(req.Page),
		ListPageSize(req.PageSize),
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

// CreatePermissionGroup 创建权限组
func (uc *PermissionGroupUsecase) CreatePermissionGroup(ctx context.Context, req *v1.CreatePermissionGroupRequest) (*v1.PermissionGroup, error) {
	// Check if code already exists
	existing, err := uc.repo.FindByCode(ctx, req.Code)
	if err == nil && existing != nil {
		return nil, errors.BadRequest("PERMISSION_GROUP", "权限组编码已存在")
	}

	group := &ent.PermissionGroup{
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Sort:        int(req.Sort),
		Status:      int(req.Status),
	}

	created, err := uc.repo.CreatePermissionGroup(ctx, group)
	if err != nil {
		return nil, err
	}

	return convertPermissionGroup(created), nil
}

// UpdatePermissionGroup 更新权限组
func (uc *PermissionGroupUsecase) UpdatePermissionGroup(ctx context.Context, req *v1.UpdatePermissionGroupRequest) (*v1.PermissionGroup, error) {
	// Check if code already exists (excluding current group)
	if req.Code != "" {
		existing, err := uc.repo.FindByCode(ctx, req.Code)
		if err == nil && existing != nil && existing.ID != req.Id {
			return nil, errors.BadRequest("PERMISSION_GROUP", "权限组编码已存在")
		}
	}

	group := &ent.PermissionGroup{
		ID:          req.Id,
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Sort:        int(req.Sort),
		Status:      int(req.Status),
	}

	updated, err := uc.repo.UpdatePermissionGroup(ctx, group)
	if err != nil {
		return nil, err
	}

	return convertPermissionGroup(updated), nil
}

// DeletePermissionGroup 删除权限组
func (uc *PermissionGroupUsecase) DeletePermissionGroup(ctx context.Context, req *v1.DeletePermissionGroupRequest) (*emptypb.Empty, error) {
	// 检查是否有关联的权限
	count, err := uc.repo.CountPermissionsByGroupID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errors.New(400, "PERMISSION_GROUP_IN_USE", "权限组下存在关联权限，无法删除")
	}

	if err := uc.repo.DeletePermissionGroup(ctx, req.Id); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// GetPermissionGroup 获取权限组
func (uc *PermissionGroupUsecase) GetPermissionGroup(ctx context.Context, req *v1.GetPermissionGroupRequest) (*v1.PermissionGroup, error) {
	group, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return convertPermissionGroup(group), nil
}

// ListPermissionGroups 列出权限组
func (uc *PermissionGroupUsecase) ListPermissionGroups(ctx context.Context, req *v1.ListPermissionGroupsRequest) (*v1.ListPermissionGroupsResponse, error) {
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

	groups, err := uc.repo.ListPermissionGroups(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListPage(req.Page),
		ListPageSize(req.PageSize),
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
