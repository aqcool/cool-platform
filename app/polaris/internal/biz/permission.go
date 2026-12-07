package biz

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	openfga "github.com/openfga/go-sdk"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ==================== 授权服务接口（Authorization Service） ====================

// AuthorizationService 抽象授权引擎的能力，使业务层不依赖具体的权限引擎实现。
// 当前实现: app/polaris/internal/data.openfgaAuthzService (OpenFGA)
type AuthorizationService interface {
	// ==================== 角色管理 ====================

	// EnsureRoleScope 同步角色所属租户与应用归属（appID=0 表示全局角色）。
	EnsureRoleScope(ctx context.Context, roleID, appID int64) error
	// SyncRoleInclusions 增量同步复合角色的包含关系（role:composite -> included_by -> role:included）。
	SyncRoleInclusions(ctx context.Context, roleID int64, addedIncludedIDs, removedIncludedIDs []int64) error
	// DeleteRole 从授权引擎删除角色及其所有关联关系。
	DeleteRole(ctx context.Context, roleID int64) error
	// AssignRole 给用户分配长期有效角色。
	AssignRole(ctx context.Context, userID, roleID int64) error
	// AssignRoleWithValidity 给用户分配带可选起止有效期的角色。
	AssignRoleWithValidity(ctx context.Context, userID, roleID int64, validFrom, validUntil *time.Time) error
	// SyncRoleValidity 同步角色有效期变更到该角色的所有直接成员。
	SyncRoleValidity(ctx context.Context, roleID int64, validFrom, validUntil *time.Time) error
	// RevokeRole 撤销用户的角色。
	RevokeRole(ctx context.Context, userID, roleID int64) error
	// GetUserRoles 返回直接分配给用户的角色 ID。
	GetUserRoles(ctx context.Context, userID int64) ([]int64, error)
	// GetUserEffectiveRoles 返回用户在 OpenFGA 中生效的角色 ID 列表（含层级用户组继承及角色包含）。
	GetUserEffectiveRoles(ctx context.Context, userID int64) ([]int64, error)
	// ListRoleMembers 返回直接分配给指定角色的用户 ID。
	ListRoleMembers(ctx context.Context, roleID int64) ([]int64, error)
	// ListRoleGroups 返回直接分配给指定角色的用户组 ID。
	ListRoleGroups(ctx context.Context, roleID int64) ([]int64, error)

	// ==================== Action 权限 ====================

	// BatchWriteActionPermissions 批量授予/撤销角色的操作权限。
	BatchWriteActionPermissions(ctx context.Context, roleID, appID int64, writes, deletes []string) error
	// GetUserActions 返回用户当前可执行的所有权限码。
	GetUserActions(ctx context.Context, userID int64) ([]string, error)
	// GetRoleActions 返回角色直接关联的所有权限码。
	GetRoleActions(ctx context.Context, roleID int64) ([]string, error)
	// RenameActionResource 同步权限编码变更。
	RenameActionResource(ctx context.Context, oldCode, newCode string) error
	// DeleteActionResource 删除权限编码的授权关系，并返回可用于回滚的快照。
	DeleteActionResource(ctx context.Context, code string) (*ActionPolicySnapshot, error)
	// RestoreActionResource 恢复 DeleteActionResource 删除的授权关系。
	RestoreActionResource(ctx context.Context, snapshot *ActionPolicySnapshot) error

	// ==================== 租户/用户组/应用同步与清理 ====================

	// SyncTenantMember 同步用户的租户成员及超管身份。
	SyncTenantMember(ctx context.Context, tenantID, userID int64, isSuper bool) error
	// EnsureGroupScope 同步用户组所属租户边（tenant -> group）。
	EnsureGroupScope(ctx context.Context, tenantID, groupID int64) error
	// SyncGroupParent 同步用户组的上下级继承关系（group:child -> child -> group:parent）。
	SyncGroupParent(ctx context.Context, tenantID, groupID, oldParentID, newParentID int64) error
	// AddGroupMembers 批量同步用户加入指定用户组。
	AddGroupMembers(ctx context.Context, tenantID, groupID int64, userIDs []int64) error
	// RemoveGroupMembers 批量同步用户移出指定用户组。
	RemoveGroupMembers(ctx context.Context, tenantID, groupID int64, userIDs []int64) error
	// DeleteGroup 删除用户组在授权引擎中的全部关系边。
	DeleteGroup(ctx context.Context, tenantID, groupID int64) error
	// GetGroupRoles 返回直接分配给用户组的角色 ID 列表。
	GetGroupRoles(ctx context.Context, tenantID, groupID int64) ([]int64, error)
	// AssignGroupRole 为用户组分配角色（作用于该用户组及其所有子组成员）。
	AssignGroupRole(ctx context.Context, tenantID, groupID, roleID int64) error
	// RevokeGroupRole 取消用户组的直属角色分配。
	RevokeGroupRole(ctx context.Context, tenantID, groupID, roleID int64) error
	// SyncAppAccessPolicy 同步应用的访问门禁策略（allow_all / restricted）。
	SyncAppAccessPolicy(ctx context.Context, tenantID, appID int64, mode string, roleIDs, groupIDs, userIDs []int64) error
	// CheckAppAccess 检查用户是否满足指定应用的访问门禁。
	CheckAppAccess(ctx context.Context, tenantID, userID, appID int64) (bool, error)
	// DeleteUserPolicies 清理用户在授权引擎中的全部直连关系边。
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

// ActionPolicySnapshot 保留删除权限时需要回滚的 OpenFGA 元组快照。
type ActionPolicySnapshot struct {
	Tuples []openfga.Tuple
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
	FindByScopeCode(ctx context.Context, tenantID, appID int64, code string) (*ent.Permission, error)
	FindByCodes(ctx context.Context, codes []string) ([]*ent.Permission, error)
	FindByActions(ctx context.Context, actions []string) ([]*ent.Permission, error)
	FindByPathMethod(ctx context.Context, path, method string) (*ent.Permission, error)
	ListPermissions(ctx context.Context, opts ...ListOption) ([]*ent.Permission, error)
	CountPermissions(ctx context.Context, opts ...ListOption) (int, error)
	CreatePermission(ctx context.Context, permission *ent.Permission) (*ent.Permission, error)
	UpdatePermission(ctx context.Context, permission *ent.Permission) (*ent.Permission, error)
	DeletePermission(ctx context.Context, id int64) error
}

// PermissionUsecase is a Permission usecase.
type PermissionUsecase struct {
	repo      PermissionRepo
	groupRepo PermissionGroupRepo
	authz     AuthorizationService
	log       *slog.Logger
}

// NewPermissionUsecase new a Permission usecase.
func NewPermissionUsecase(repo PermissionRepo, groupRepo PermissionGroupRepo, authzService AuthorizationService, logger *slog.Logger) *PermissionUsecase {
	return &PermissionUsecase{
		repo:      repo,
		groupRepo: groupRepo,
		authz:     authzService,
		log:       logger,
	}
}

// PermissionGroupRepo is a PermissionGroup repo.
type PermissionGroupRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.PermissionGroup, error)
	FindByScopeCode(ctx context.Context, tenantID, appID int64, code string) (*ent.PermissionGroup, error)
	ListPermissionGroups(ctx context.Context, opts ...ListOption) ([]*ent.PermissionGroup, error)
	CountPermissionGroups(ctx context.Context, opts ...ListOption) (int, error)
	CreatePermissionGroup(ctx context.Context, group *ent.PermissionGroup) (*ent.PermissionGroup, error)
	UpdatePermissionGroup(ctx context.Context, group *ent.PermissionGroup) (*ent.PermissionGroup, error)
	DeletePermissionGroup(ctx context.Context, id int64) error
	CountPermissionsByGroupID(ctx context.Context, groupID int64) (int, error)
}

// PermissionGroupUsecase is a PermissionGroup usecase.
type PermissionGroupUsecase struct {
	repo PermissionGroupRepo
	log  *slog.Logger
}

// NewPermissionGroupUsecase new a PermissionGroup usecase.
func NewPermissionGroupUsecase(repo PermissionGroupRepo, logger *slog.Logger) *PermissionGroupUsecase {
	return &PermissionGroupUsecase{
		repo: repo,
		log:  logger,
	}
}

func resolvePermissionScopeTenant(ctx context.Context, appID int64) (int64, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return 0, authn.ErrUnauthorized
	}
	if appID == 0 {
		if !claims.IsSuper {
			return 0, errors.Forbidden("PERMISSION_APP_REQUIRED", "非平台超管只能在指定应用下维护权限")
		}
		return 0, nil
	}
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		return tenantID, nil
	}
	if claims.TenantID > 0 {
		return claims.TenantID, nil
	}
	return 0, nil
}

func ensurePermissionReadable(ctx context.Context, tenantID int64) error {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}
	if claims.IsSuper || tenantID == 0 || tenantID == claims.TenantID {
		return nil
	}
	return errors.Forbidden("PERMISSION_FORBIDDEN", "无权访问其他租户的权限定义")
}

func ensurePermissionWritable(ctx context.Context, tenantID int64) error {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}
	if claims.IsSuper {
		return nil
	}
	if tenantID == 0 || tenantID != claims.TenantID {
		return errors.Forbidden("PERMISSION_FORBIDDEN", "无权修改平台全局或其他租户的权限定义")
	}
	return nil
}

// CreatePermission 创建权限
func (uc *PermissionUsecase) CreatePermission(ctx context.Context, req *v1.CreatePermissionRequest) (*v1.Permission, error) {
	scopeTenantID, err := resolvePermissionScopeTenant(ctx, req.AppId)
	if err != nil {
		return nil, err
	}

	existing, err := uc.repo.FindByScopeCode(ctx, scopeTenantID, req.AppId, req.Code)
	if err == nil && existing != nil {
		return nil, errors.BadRequest("PERMISSION", "权限编码已存在")
	}
	if err := uc.ensureGroupCompatible(ctx, req.GroupId, scopeTenantID, req.AppId); err != nil {
		return nil, err
	}

	path, method := normalizePermissionEndpoint(req.Path, req.Method)
	if err := uc.ensureEndpointAvailable(ctx, path, method, 0); err != nil {
		return nil, err
	}

	permission := &ent.Permission{
		TenantID:    scopeTenantID,
		AppID:       req.AppId,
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
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      created.TenantID,
		EventType:     "permission.created",
		OperationType: AdminOperationCreate,
		ResourceType:  AdminResourcePermission,
		TargetType:    "permission",
		TargetID:      auditID(created.ID),
		TargetName:    created.Name,
		Targets:       []AuditTarget{auditTarget("permission_group", created.GroupID, "")},
		Summary:       fmt.Sprintf("创建权限 %s (%s)", created.Name, created.Code),
		Representation: map[string]any{
			"code":     created.Code,
			"name":     created.Name,
			"method":   created.Method,
			"path":     created.Path,
			"group_id": created.GroupID,
		},
	})
	return convertPermission(created), nil
}

// UpdatePermission 更新权限
func (uc *PermissionUsecase) UpdatePermission(ctx context.Context, req *v1.UpdatePermissionRequest) (*v1.Permission, error) {
	current, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if err := ensurePermissionWritable(ctx, current.TenantID); err != nil {
		return nil, err
	}

	appID := current.AppID
	if req.AppId > 0 {
		appID = req.AppId
	}
	if req.Code != "" {
		existing, err := uc.repo.FindByScopeCode(ctx, current.TenantID, appID, req.Code)
		if err == nil && existing != nil && existing.ID != req.Id {
			return nil, errors.BadRequest("PERMISSION", "权限编码已存在")
		}
	}
	if err := uc.ensureGroupCompatible(ctx, req.GroupId, current.TenantID, appID); err != nil {
		return nil, err
	}
	path, method := normalizePermissionEndpoint(req.Path, req.Method)
	if err := uc.ensureEndpointAvailable(ctx, path, method, req.Id); err != nil {
		return nil, err
	}

	permission := &ent.Permission{
		ID:          req.Id,
		TenantID:    current.TenantID,
		AppID:       appID,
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

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      updated.TenantID,
		EventType:     "permission.updated",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourcePermission,
		TargetType:    "permission",
		TargetID:      auditID(updated.ID),
		TargetName:    updated.Name,
		Targets:       []AuditTarget{auditTarget("permission_group", updated.GroupID, "")},
		Summary:       fmt.Sprintf("更新权限 %s (%s)", updated.Name, updated.Code),
		Representation: map[string]any{
			"code":     updated.Code,
			"name":     updated.Name,
			"method":   updated.Method,
			"path":     updated.Path,
			"group_id": updated.GroupID,
		},
	})

	return convertPermission(updated), nil
}

// DeletePermission 删除权限
func (uc *PermissionUsecase) DeletePermission(ctx context.Context, req *v1.DeletePermissionRequest) (*emptypb.Empty, error) {
	current, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if err := ensurePermissionWritable(ctx, current.TenantID); err != nil {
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

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      current.TenantID,
		EventType:     "permission.deleted",
		OperationType: AdminOperationDelete,
		ResourceType:  AdminResourcePermission,
		TargetType:    "permission",
		TargetID:      auditID(current.ID),
		TargetName:    current.Name,
		Targets:       []AuditTarget{auditTarget("permission_group", current.GroupID, "")},
		Summary:       fmt.Sprintf("删除权限 %s (%s)", current.Name, current.Code),
	})

	return &emptypb.Empty{}, nil
}

func (uc *PermissionUsecase) ensureGroupCompatible(ctx context.Context, groupID, tenantID, appID int64) error {
	if groupID <= 0 {
		return errors.BadRequest("PERMISSION_GROUP_REQUIRED", "请选择所属权限组")
	}
	group, err := uc.groupRepo.FindByID(ctx, groupID)
	if err != nil {
		return err
	}
	if group.TenantID != tenantID || group.AppID != appID {
		return errors.BadRequest("PERMISSION_GROUP_SCOPE_MISMATCH", "权限与所选权限组的租户或应用归属不匹配")
	}
	return nil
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
	if err := ensurePermissionReadable(ctx, permission.TenantID); err != nil {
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
		filtering.DeclareIdent("app_id", filtering.TypeInt),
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

	countOpts := []ListOption{ListFilter(filter)}
	opts := []ListOption{
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListPage(req.Page),
		ListPageSize(req.PageSize),
	}
	if req.AppId != nil {
		countOpts = append(countOpts, ListInt64Filter("app_id", req.GetAppId()))
		opts = append(opts, ListInt64Filter("app_id", req.GetAppId()))
	}
	total, err := uc.repo.CountPermissions(ctx, countOpts...)
	if err != nil {
		return nil, err
	}
	permissions, err := uc.repo.ListPermissions(ctx, opts...)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Permission, 0, len(permissions))
	for _, p := range permissions {
		items = append(items, convertPermission(p))
	}

	return &v1.ListPermissionsResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

// CreatePermissionGroup 创建权限组
func (uc *PermissionGroupUsecase) CreatePermissionGroup(ctx context.Context, req *v1.CreatePermissionGroupRequest) (*v1.PermissionGroup, error) {
	scopeTenantID, err := resolvePermissionScopeTenant(ctx, req.AppId)
	if err != nil {
		return nil, err
	}

	existing, err := uc.repo.FindByScopeCode(ctx, scopeTenantID, req.AppId, req.Code)
	if err == nil && existing != nil {
		return nil, errors.BadRequest("PERMISSION_GROUP", "权限组编码已存在")
	}

	group := &ent.PermissionGroup{
		TenantID:    scopeTenantID,
		AppID:       req.AppId,
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Sort:        int(req.Sort),
	}

	created, err := uc.repo.CreatePermissionGroup(ctx, group)
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      created.TenantID,
		EventType:     "permission_group.created",
		OperationType: AdminOperationCreate,
		ResourceType:  AdminResourcePermissionGroup,
		TargetType:    "permission_group",
		TargetID:      auditID(created.ID),
		TargetName:    created.Name,
		Summary:       fmt.Sprintf("创建权限分组 %s (%s)", created.Name, created.Code),
	})

	return convertPermissionGroup(created), nil
}

// UpdatePermissionGroup 更新权限组
func (uc *PermissionGroupUsecase) UpdatePermissionGroup(ctx context.Context, req *v1.UpdatePermissionGroupRequest) (*v1.PermissionGroup, error) {
	current, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if err := ensurePermissionWritable(ctx, current.TenantID); err != nil {
		return nil, err
	}

	appID := current.AppID
	if req.AppId > 0 {
		appID = req.AppId
	}
	if appID != current.AppID {
		count, err := uc.repo.CountPermissionsByGroupID(ctx, req.Id)
		if err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, errors.New(400, "PERMISSION_GROUP_IN_USE", "权限组下存在关联权限，禁止变更所属应用")
		}
	}
	if req.Code != "" {
		existing, err := uc.repo.FindByScopeCode(ctx, current.TenantID, appID, req.Code)
		if err == nil && existing != nil && existing.ID != req.Id {
			return nil, errors.BadRequest("PERMISSION_GROUP", "权限组编码已存在")
		}
	}

	group := &ent.PermissionGroup{
		ID:          req.Id,
		TenantID:    current.TenantID,
		AppID:       appID,
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Sort:        int(req.Sort),
	}

	updated, err := uc.repo.UpdatePermissionGroup(ctx, group)
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      updated.TenantID,
		EventType:     "permission_group.updated",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourcePermissionGroup,
		TargetType:    "permission_group",
		TargetID:      auditID(updated.ID),
		TargetName:    updated.Name,
		Summary:       fmt.Sprintf("更新权限分组 %s (%s)", updated.Name, updated.Code),
	})

	return convertPermissionGroup(updated), nil
}

// DeletePermissionGroup 删除权限组
func (uc *PermissionGroupUsecase) DeletePermissionGroup(ctx context.Context, req *v1.DeletePermissionGroupRequest) (*emptypb.Empty, error) {
	current, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if err := ensurePermissionWritable(ctx, current.TenantID); err != nil {
		return nil, err
	}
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

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      current.TenantID,
		EventType:     "permission_group.deleted",
		OperationType: AdminOperationDelete,
		ResourceType:  AdminResourcePermissionGroup,
		TargetType:    "permission_group",
		TargetID:      auditID(current.ID),
		TargetName:    current.Name,
		Summary:       fmt.Sprintf("删除权限分组 %s (%s)", current.Name, current.Code),
	})

	return &emptypb.Empty{}, nil
}

// GetPermissionGroup 获取权限组
func (uc *PermissionGroupUsecase) GetPermissionGroup(ctx context.Context, req *v1.GetPermissionGroupRequest) (*v1.PermissionGroup, error) {
	group, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if err := ensurePermissionReadable(ctx, group.TenantID); err != nil {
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
		filtering.DeclareIdent("app_id", filtering.TypeInt),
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

	countOpts := []ListOption{ListFilter(filter)}
	opts := []ListOption{
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListPage(req.Page),
		ListPageSize(req.PageSize),
	}
	if req.AppId != nil {
		countOpts = append(countOpts, ListInt64Filter("app_id", req.GetAppId()))
		opts = append(opts, ListInt64Filter("app_id", req.GetAppId()))
	}
	total, err := uc.repo.CountPermissionGroups(ctx, countOpts...)
	if err != nil {
		return nil, err
	}
	groups, err := uc.repo.ListPermissionGroups(ctx, opts...)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.PermissionGroup, 0, len(groups))
	for _, g := range groups {
		items = append(items, convertPermissionGroup(g))
	}

	return &v1.ListPermissionGroupsResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

// convertPermission 转换权限对象为 Proto
func convertPermission(p *ent.Permission) *v1.Permission {
	return &v1.Permission{
		Id:          p.ID,
		TenantId:    p.TenantID,
		AppId:       p.AppID,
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
		TenantId:    g.TenantID,
		AppId:       g.AppID,
		Name:        g.Name,
		Code:        g.Code,
		Description: g.Description,
		Sort:        int32(g.Sort),
		CreatedAt:   timestamppb.New(g.CreatedAt),
		UpdatedAt:   timestamppb.New(g.UpdatedAt),
	}
}

func formatScopeError(roleAppID, permAppID int64, code string) error {
	return errors.BadRequest(
		"ROLE_PERMISSION_SCOPE_MISMATCH",
		fmt.Sprintf("权限 %s 归属应用(%d)与当前角色所属应用(%d)不匹配", code, permAppID, roleAppID),
	)
}
