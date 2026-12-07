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
	"github.com/go-kratos/kratos/v3/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// RoleRepo is a Role repo.
type RoleRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Role, error)
	FindByIDs(ctx context.Context, ids []int64) ([]*ent.Role, error)
	FindByKey(ctx context.Context, key string) (*ent.Role, error)
	FindByScopeKey(ctx context.Context, appID int64, key string) (*ent.Role, error)
	ListRoles(ctx context.Context, opts ...ListOption) ([]*ent.Role, int, error)
	CreateRole(ctx context.Context, role *ent.Role) (*ent.Role, error)
	UpdateRole(ctx context.Context, role *ent.Role) (*ent.Role, error)
	DeleteRole(ctx context.Context, id int64) error
	ListIncludedRoleIDs(ctx context.Context, roleID int64) ([]int64, error)
	ListInclusionsByRoleIDs(ctx context.Context, roleIDs []int64) (map[int64][]int64, error)
	ListAllInclusions(ctx context.Context, tenantID int64) (map[int64][]int64, error)
	ReplaceRoleInclusions(ctx context.Context, tenantID, roleID int64, includedRoleIDs []int64) error
}

// RoleUsecase is a Role usecase.
type RoleUsecase struct {
	role       RoleRepo
	permission PermissionRepo
	authz      AuthorizationService
	log        *slog.Logger
}

// NewRoleUsecase new a Role usecase.
func NewRoleUsecase(roleRepo RoleRepo, permissionRepo PermissionRepo, authz AuthorizationService, logger *slog.Logger) *RoleUsecase {
	return &RoleUsecase{
		role:       roleRepo,
		permission: permissionRepo,
		authz:      authz,
		log:        logger,
	}
}

// ConvertRole converts ent.Role to v1.Role proto type
func ConvertRole(po *ent.Role) *v1.Role {
	role := &v1.Role{
		Id:        po.ID,
		AppId:     po.AppID,
		Name:      po.Name,
		Key:       po.Key,
		Remark:    po.Remark,
		Sort:      int32(po.Sort),
		Status:    int32(po.Status),
		IsBuiltin: po.IsBuiltin,
		CreatedAt: timestamppb.New(po.CreatedAt),
		UpdatedAt: timestamppb.New(po.UpdatedAt),
	}
	if po.ValidFrom != nil {
		role.ValidFrom = timestamppb.New(*po.ValidFrom)
	}
	if po.ValidUntil != nil {
		role.ValidUntil = timestamppb.New(*po.ValidUntil)
	}
	return role
}

func parseRoleValidityWindow(validFromPB, validUntilPB *timestamppb.Timestamp) (*time.Time, *time.Time, error) {
	var validFrom, validUntil *time.Time
	if validFromPB != nil {
		t := validFromPB.AsTime().UTC()
		validFrom = &t
	}
	if validUntilPB != nil {
		t := validUntilPB.AsTime().UTC()
		validUntil = &t
	}
	if validFrom != nil && validUntil != nil && validFrom.After(*validUntil) {
		return nil, nil, errors.BadRequest("ROLE_VALIDITY_INVALID", "角色生效开始时间不能晚于结束时间")
	}
	return validFrom, validUntil, nil
}

func equalTimePtr(a, b *time.Time) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Equal(*b)
}

// assignRoleToUser assigns a role to a user.
func (uc *RoleUsecase) assignRoleToUser(ctx context.Context, userID, roleID int64) error {
	role, err := uc.role.FindByID(ctx, roleID)
	if err != nil {
		return err
	}

	return uc.authz.AssignRoleWithValidity(ctx, userID, roleID, role.ValidFrom, role.ValidUntil)
}

// revokeRoleFromUser revokes a role from a user.
func (uc *RoleUsecase) revokeRoleFromUser(ctx context.Context, userID, roleID int64) error {
	// Verify role exists
	if _, err := uc.role.FindByID(ctx, roleID); err != nil {
		return err
	}

	// Revoke role in authorization engine
	return uc.authz.RevokeRole(ctx, userID, roleID)
}

// GetUserRoles gets all roles assigned to a user.
func (uc *RoleUsecase) GetUserRoles(ctx context.Context, userID int64) ([]*ent.Role, error) {
	// Get role IDs from authorization engine
	roleIDs, err := uc.authz.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, err
	}

	roles := make([]*ent.Role, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		role, err := uc.role.FindByID(ctx, roleID)
		if err != nil {
			continue // Skip if role was deleted
		}
		roles = append(roles, role)
	}

	return roles, nil
}

// listUsersForRole gets all user IDs assigned to a specific role.
func (uc *RoleUsecase) listUsersForRole(ctx context.Context, roleID int64) ([]int64, error) {
	// Verify role exists
	if _, err := uc.role.FindByID(ctx, roleID); err != nil {
		return nil, err
	}

	members, err := uc.authz.ListRoleMembers(ctx, roleID)
	if err != nil {
		return nil, err
	}
	return members, nil
}

// isPlatformOnlyPermissionCode 判断权限编码是否属于平台级管理权限。
func isPlatformOnlyPermissionCode(rawCode string) bool {
	code := strings.ToLower(strings.TrimSpace(rawCode))
	// 只读权限目录接口允许租户角色持有，以便租户管理员在「权限配置」页面查看可选权限树。
	switch code {
	case "core.permission.list",
		"core.permission.group.list",
		"core.permission.get_permission",
		"core.permission.get_permission_group":
		return false
	}
	if code == "audit:delete" || code == "core.audit.delete_audit_logs" {
		return true
	}
	for _, prefix := range []string{"tenant:", "menu:", "permission:", "core.tenant.", "core.permission."} {
		if strings.HasPrefix(code, prefix) {
			return true
		}
	}
	return false
}

// isPlatformOnlyPermission 判断权限是否属于平台级管理权限，非平台超管禁止分配。
func isPlatformOnlyPermission(perm *ent.Permission) bool {
	if perm == nil {
		return false
	}
	if isPlatformOnlyPermissionCode(perm.Code) {
		return true
	}
	code := strings.ToLower(strings.TrimSpace(perm.Code))
	switch code {
	case "core.permission.list",
		"core.permission.group.list",
		"core.permission.get_permission",
		"core.permission.get_permission_group":
		return false
	}
	res := strings.ToLower(strings.TrimSpace(perm.Resource))
	switch res {
	case "tenant", "menu", "permission", "permission_group", "core.tenant", "core.permission":
		return true
	}
	return false
}

// assignPermissions assigns action permissions to a role using permission codes.
// This syncs the permissions to the authorization engine so the middleware can check them.
func (uc *RoleUsecase) assignPermissions(ctx context.Context, roleID int64, codes []string) error {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}
	roleEntity, err := uc.role.FindByID(ctx, roleID)
	if err != nil {
		return err
	}

	requestedCodes := make([]string, 0, len(codes))
	requestedCodeSet := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		if _, exists := requestedCodeSet[code]; exists {
			continue
		}
		requestedCodeSet[code] = struct{}{}
		requestedCodes = append(requestedCodes, code)
	}

	perms, err := uc.permission.FindByCodes(ctx, requestedCodes)
	if err != nil {
		return err
	}
	if len(perms) != len(requestedCodes) {
		return errors.BadRequest("PERMISSION", "一个或多个权限编码不存在")
	}
	for _, perm := range perms {
		if perm.AppID != roleEntity.AppID {
			return errors.BadRequest("ROLE_PERMISSION_APP_MISMATCH", fmt.Sprintf("权限 %s 不属于当前角色所在应用作用域", perm.Code))
		}
	}

	// 非平台超管：禁止分配平台级权限，且仅允许分配自身已拥有的权限子集，防止租户管理员提权。
	if err := uc.ensureNonSuperPermissionsAllowed(ctx, claims, perms); err != nil {
		return err
	}

	permCodes := make([]string, 0, len(perms))
	for _, perm := range perms {
		permCodes = append(permCodes, perm.Code)
	}

	currentCodes, err := uc.authz.GetRoleActions(ctx, roleID)
	if err != nil {
		return err
	}

	currentCodeSet := make(map[string]struct{}, len(currentCodes))
	for _, code := range currentCodes {
		currentCodeSet[code] = struct{}{}
	}

	nextCodeSet := make(map[string]struct{}, len(permCodes))
	for _, code := range permCodes {
		if _, ok := nextCodeSet[code]; ok {
			continue
		}
		nextCodeSet[code] = struct{}{}
	}

	// Collect writes and deletes for batch operation
	writes := make([]string, 0)
	deletes := make([]string, 0)

	// Collect codes to revoke
	for _, code := range currentCodes {
		if _, ok := nextCodeSet[code]; !ok {
			deletes = append(deletes, code)
		}
	}

	// Collect codes to grant
	for code := range nextCodeSet {
		if _, ok := currentCodeSet[code]; ok {
			continue
		}
		writes = append(writes, code)
	}

	// Batch write/delete to authorization engine
	if len(writes) > 0 || len(deletes) > 0 {
		if err := uc.authz.BatchWriteActionPermissions(ctx, roleID, roleEntity.AppID, writes, deletes); err != nil {
			return err
		}
		RecordAdminEvent(ctx, AdminEventRecord{
			TenantID:      roleEntity.TenantID,
			EventType:     "role.permission.updated",
			OperationType: AdminOperationUpdate,
			ResourceType:  AdminResourceRolePermMapping,
			TargetType:    "role",
			TargetID:      auditID(roleEntity.ID),
			TargetName:    roleEntity.Name,
			Summary:       fmt.Sprintf("变更角色 %s 的权限分配（新增 %d / 移除 %d）", roleEntity.Name, len(writes), len(deletes)),
			Representation: map[string]any{
				"granted": writes,
				"revoked": deletes,
			},
		})
	}

	return nil
}

// getRolePermissions retrieves action permissions assigned to a role and returns their codes.
func (uc *RoleUsecase) getRolePermissions(ctx context.Context, roleID int64) ([]string, error) {
	// Verify role exists
	if _, err := uc.role.FindByID(ctx, roleID); err != nil {
		return nil, err
	}

	codes, err := uc.authz.GetRoleActions(ctx, roleID)
	if err != nil {
		return nil, err
	}

	return codes, nil
}

// ListRoles 列出角色
func (uc *RoleUsecase) ListRoles(ctx context.Context, req *v1.ListRolesRequest) (*v1.ListRolesResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("key", filtering.TypeString),
		filtering.DeclareIdent("app_id", filtering.TypeInt),
		filtering.DeclareIdent("status", filtering.TypeInt),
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

	opts := []ListOption{
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListPage(req.Page),
		ListPageSize(req.PageSize),
	}
	if req.AppId != nil {
		opts = append(opts, ListInt64Filter("app_id", req.GetAppId()))
	}
	roles, total, err := uc.role.ListRoles(ctx, opts...)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Role, 0, len(roles))
	roleIDs := make([]int64, 0, len(roles))
	for _, r := range roles {
		roleIDs = append(roleIDs, r.ID)
	}
	inclusionsMap, err := uc.role.ListInclusionsByRoleIDs(ctx, roleIDs)
	if err != nil {
		return nil, err
	}
	for _, role := range roles {
		item := ConvertRole(role)
		item.IncludedRoleIds = inclusionsMap[role.ID]
		items = append(items, item)
	}

	return &v1.ListRolesResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

// GetRole 获取角色
func (uc *RoleUsecase) GetRole(ctx context.Context, req *v1.GetRoleRequest) (*v1.Role, error) {
	role, err := uc.role.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	includedIDs, err := uc.role.ListIncludedRoleIDs(ctx, role.ID)
	if err != nil {
		return nil, err
	}
	res := ConvertRole(role)
	res.IncludedRoleIds = includedIDs
	return res, nil
}

// CreateRole 创建角色
func (uc *RoleUsecase) CreateRole(ctx context.Context, req *v1.Role) (*v1.Role, error) {
	claims, _ := authn.FromContext(ctx)
	validFrom, validUntil, err := parseRoleValidityWindow(req.ValidFrom, req.ValidUntil)
	if err != nil {
		return nil, err
	}
	roleCreate := &ent.Role{
		TenantID:   claims.TenantID,
		AppID:      req.AppId,
		Name:       req.Name,
		Key:        req.Key,
		Remark:     req.Remark,
		Sort:       int(req.Sort),
		Status:     int(req.Status),
		ValidFrom:  validFrom,
		ValidUntil: validUntil,
	}

	// 业务逻辑：按租户+应用作用域检查 key 是否已存在
	if existing, _ := uc.role.FindByScopeKey(ctx, roleCreate.AppID, roleCreate.Key); existing != nil {
		return nil, errors.Conflict("ROLE", "角色标识已存在")
	}

	// 创建角色
	created, err := uc.role.CreateRole(ctx, roleCreate)
	if err != nil {
		return nil, err
	}

	if err := uc.authz.EnsureRoleScope(ctx, created.ID, created.AppID); err != nil {
		if delErr := uc.role.DeleteRole(ctx, created.ID); delErr != nil {
			uc.log.Error(fmt.Sprintf("Failed to rollback role creation: %v", delErr))
		}
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      created.TenantID,
		EventType:     "role.created",
		OperationType: AdminOperationCreate,
		ResourceType:  AdminResourceRole,
		TargetType:    "role",
		TargetID:      auditID(created.ID),
		TargetName:    created.Name,
		Summary:       fmt.Sprintf("创建角色 %s", created.Name),
		Representation: map[string]any{
			"name":   created.Name,
			"key":    created.Key,
			"app_id": created.AppID,
			"status": created.Status,
		},
	})

	return ConvertRole(created), nil
}

// UpdateRole 更新角色
func (uc *RoleUsecase) UpdateRole(ctx context.Context, req *v1.Role) (*v1.Role, error) {
	validFrom, validUntil, err := parseRoleValidityWindow(req.ValidFrom, req.ValidUntil)
	if err != nil {
		return nil, err
	}
	// 业务逻辑：检查角色是否存在
	existing, err := uc.role.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if existing.IsBuiltin {
		if req.Key != existing.Key {
			return nil, errors.Forbidden("ROLE_BUILTIN_KEY_IMMUTABLE", "内置角色标识不可修改")
		}
		if req.Status != 1 {
			return nil, errors.Forbidden("ROLE_BUILTIN_PROTECTED", "内置角色不可禁用")
		}
	}

	update := &ent.Role{
		ID:         req.Id,
		AppID:      existing.AppID,
		Name:       req.Name,
		Key:        req.Key,
		Remark:     req.Remark,
		Sort:       int(req.Sort),
		Status:     int(req.Status),
		ValidFrom:  validFrom,
		ValidUntil: validUntil,
	}

	// 业务逻辑：检查 key 在当前应用作用域内是否冲突
	if update.Key != existing.Key {
		if conflict, _ := uc.role.FindByScopeKey(ctx, existing.AppID, update.Key); conflict != nil {
			return nil, errors.Conflict("ROLE", "角色标识已存在")
		}
	}

	// 更新角色
	updated, err := uc.role.UpdateRole(ctx, update)
	if err != nil {
		return nil, err
	}

	if !equalTimePtr(existing.ValidFrom, updated.ValidFrom) || !equalTimePtr(existing.ValidUntil, updated.ValidUntil) {
		if err := uc.authz.SyncRoleValidity(ctx, updated.ID, updated.ValidFrom, updated.ValidUntil); err != nil {
			if _, rollbackErr := uc.role.UpdateRole(ctx, existing); rollbackErr != nil {
				uc.log.Error("failed to roll back role after validity sync error", "role_id", updated.ID, "error", rollbackErr)
			}
			return nil, err
		}
	}

	includedIDs, err := uc.role.ListIncludedRoleIDs(ctx, updated.ID)
	if err != nil {
		return nil, err
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      updated.TenantID,
		EventType:     "role.updated",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceRole,
		TargetType:    "role",
		TargetID:      auditID(updated.ID),
		TargetName:    updated.Name,
		Summary:       fmt.Sprintf("更新角色 %s", updated.Name),
		Representation: map[string]any{
			"name_before": existing.Name,
			"name_after":  updated.Name,
			"key":         updated.Key,
			"status":      updated.Status,
		},
	})
	res := ConvertRole(updated)
	res.IncludedRoleIds = includedIDs
	return res, nil
}

// DeleteRole 删除角色
func (uc *RoleUsecase) DeleteRole(ctx context.Context, req *v1.DeleteRoleRequest) (*emptypb.Empty, error) {
	existing, err := uc.role.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if existing.IsBuiltin {
		return nil, errors.Forbidden("ROLE_BUILTIN_PROTECTED", "内置角色不可删除")
	}

	// 业务逻辑：先从授权引擎删除权限关系
	if err := uc.authz.DeleteRole(ctx, req.Id); err != nil {
		// 授权引擎删除失败，DB 数据保留，用户可以重试
		return nil, err
	}

	// 业务逻辑：授权引擎成功后，再从数据库删除
	if err := uc.role.DeleteRole(ctx, req.Id); err != nil {
		// DB 删除失败，授权引擎已删除，记录日志但返回错误
		uc.log.Error(fmt.Sprintf("authz deleted but DB delete failed for role %d: %v", req.Id, err))
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "role.deleted",
		OperationType: AdminOperationDelete,
		ResourceType:  AdminResourceRole,
		TargetType:    "role",
		TargetID:      auditID(req.Id),
		Summary:       fmt.Sprintf("删除角色 #%d", req.Id),
	})

	return &emptypb.Empty{}, nil
}

// AssignRoleToUser 分配角色给用户
func (uc *RoleUsecase) AssignRoleToUser(ctx context.Context, req *v1.AssignRoleToUserRequest) (*emptypb.Empty, error) {
	if err := uc.ensureCallerCanAssignRole(ctx, req.RoleId); err != nil {
		return nil, err
	}
	for _, userID := range req.UserIds {
		if err := uc.assignRoleToUser(ctx, userID, req.RoleId); err != nil {
			return nil, err
		}
	}
	if len(req.UserIds) > 0 {
		targets := make([]AuditTarget, 0, len(req.UserIds))
		for _, uid := range req.UserIds {
			targets = append(targets, auditTarget("user", uid, ""))
		}
		RecordAdminEvent(ctx, AdminEventRecord{
			EventType:     "role.member.added",
			OperationType: AdminOperationUpdate,
			ResourceType:  AdminResourceRoleMembership,
			TargetType:    "role",
			TargetID:      auditID(req.RoleId),
			Targets:       targets,
			Summary:       fmt.Sprintf("向角色 #%d 添加 %d 名成员", req.RoleId, len(req.UserIds)),
			Representation: map[string]any{
				"user_ids": req.UserIds,
			},
		})
	}
	return &emptypb.Empty{}, nil
}

// RevokeRoleFromUser 撤销用户的角色
func (uc *RoleUsecase) RevokeRoleFromUser(ctx context.Context, req *v1.RevokeRoleFromUserRequest) (*emptypb.Empty, error) {
	if err := uc.revokeRoleFromUser(ctx, req.UserId, req.RoleId); err != nil {
		return nil, err
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "role.member.removed",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceRoleMembership,
		TargetType:    "role",
		TargetID:      auditID(req.RoleId),
		Targets:       []AuditTarget{auditTarget("user", req.UserId, "")},
		Summary:       fmt.Sprintf("从角色 #%d 撤销用户 #%d", req.RoleId, req.UserId),
		Representation: map[string]any{
			"user_id": req.UserId,
		},
	})
	return &emptypb.Empty{}, nil
}

// GetRoleUsers 获取角色下的用户及关联的用户组
func (uc *RoleUsecase) GetRoleUsers(ctx context.Context, req *v1.GetRoleUsersRequest) (*v1.GetRoleUsersResponse, error) {
	userIDs, err := uc.listUsersForRole(ctx, req.RoleId)
	if err != nil {
		return nil, err
	}
	var groupIDs []int64
	if uc.authz != nil {
		groupIDs, err = uc.authz.ListRoleGroups(ctx, req.RoleId)
		if err != nil {
			return nil, err
		}
	}

	return &v1.GetRoleUsersResponse{UserIds: userIDs, GroupIds: groupIDs}, nil
}

// AssignPermissions 分配权限给角色
func (uc *RoleUsecase) AssignPermissions(ctx context.Context, req *v1.AssignPermissionsRequest) (*emptypb.Empty, error) {
	if err := uc.assignPermissions(ctx, req.RoleId, req.Codes); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// GetRolePermissions 获取角色的权限
func (uc *RoleUsecase) GetRolePermissions(ctx context.Context, req *v1.GetRolePermissionsRequest) (*v1.GetRolePermissionsResponse, error) {
	codes, err := uc.getRolePermissions(ctx, req.RoleId)
	if err != nil {
		return nil, err
	}

	return &v1.GetRolePermissionsResponse{Codes: codes}, nil
}

// GetIncludedRoles 获取复合角色直接包含的子角色 ID 列表
func (uc *RoleUsecase) GetIncludedRoles(ctx context.Context, req *v1.GetIncludedRolesRequest) (*v1.GetIncludedRolesResponse, error) {
	if _, err := uc.role.FindByID(ctx, req.RoleId); err != nil {
		return nil, err
	}
	includedIDs, err := uc.role.ListIncludedRoleIDs(ctx, req.RoleId)
	if err != nil {
		return nil, err
	}
	return &v1.GetIncludedRolesResponse{IncludedRoleIds: includedIDs}, nil
}

// SetIncludedRoles 覆盖设置复合角色直接包含的子角色（含应用作用域、有向无环图校验及非超管传递防提权）。
func (uc *RoleUsecase) SetIncludedRoles(ctx context.Context, req *v1.SetIncludedRolesRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	roleEntity, err := uc.role.FindByID(ctx, req.RoleId)
	if err != nil {
		return nil, err
	}

	targetIDs := make([]int64, 0, len(req.IncludedRoleIds))
	targetSet := make(map[int64]struct{}, len(req.IncludedRoleIds))
	for _, id := range req.IncludedRoleIds {
		if id <= 0 {
			return nil, errors.BadRequest("ROLE", "包含的角色 ID 无效")
		}
		if id == req.RoleId {
			return nil, errors.BadRequest("ROLE_COMPOSITE_CYCLE", "角色不能包含自身")
		}
		if _, exists := targetSet[id]; exists {
			continue
		}
		targetSet[id] = struct{}{}
		targetIDs = append(targetIDs, id)
	}

	if len(targetIDs) > 0 {
		includedRoles, err := uc.role.FindByIDs(ctx, targetIDs)
		if err != nil {
			return nil, err
		}
		if len(includedRoles) != len(targetIDs) {
			return nil, errors.BadRequest("ROLE", "一个或多个被包含角色不存在")
		}
		for _, incRole := range includedRoles {
			if incRole.TenantID != roleEntity.TenantID {
				return nil, errors.BadRequest("ROLE", "不能包含其他租户的角色")
			}
			// 全局角色（app_id=0）可聚合任意应用角色；应用角色（app_id>0）只能包含同应用角色，避免跨应用边界越权。
			if roleEntity.AppID > 0 && incRole.AppID != roleEntity.AppID {
				return nil, errors.BadRequest("ROLE_COMPOSITE_APP_MISMATCH", fmt.Sprintf("应用角色只能包含同应用的子角色: %s", incRole.Name))
			}
		}
	}

	adj, err := uc.role.ListAllInclusions(ctx, roleEntity.TenantID)
	if err != nil {
		return nil, err
	}
	transitiveIDs, err := collectCompositeReachable(req.RoleId, targetIDs, adj)
	if err != nil {
		return nil, err
	}

	if !claims.IsSuper && len(transitiveIDs) > 0 {
		codeSet := make(map[string]struct{})
		for _, incID := range transitiveIDs {
			codes, err := uc.authz.GetRoleActions(ctx, incID)
			if err != nil {
				return nil, err
			}
			for _, code := range codes {
				codeSet[code] = struct{}{}
			}
		}
		if len(codeSet) > 0 {
			allCodes := make([]string, 0, len(codeSet))
			for code := range codeSet {
				allCodes = append(allCodes, code)
			}
			perms, err := uc.permission.FindByCodes(ctx, allCodes)
			if err != nil {
				return nil, err
			}
			if err := uc.ensureNonSuperPermissionsAllowed(ctx, claims, perms); err != nil {
				return nil, err
			}
		}
	}

	currentIDs, err := uc.role.ListIncludedRoleIDs(ctx, req.RoleId)
	if err != nil {
		return nil, err
	}
	addedIDs, removedIDs := diffInt64Slice(currentIDs, targetIDs)
	if len(addedIDs) == 0 && len(removedIDs) == 0 {
		return &emptypb.Empty{}, nil
	}

	if err := uc.role.ReplaceRoleInclusions(ctx, roleEntity.TenantID, req.RoleId, targetIDs); err != nil {
		return nil, err
	}
	if err := uc.authz.SyncRoleInclusions(ctx, req.RoleId, addedIDs, removedIDs); err != nil {
		if rollbackErr := uc.role.ReplaceRoleInclusions(ctx, roleEntity.TenantID, req.RoleId, currentIDs); rollbackErr != nil {
			uc.log.Error("failed to roll back role inclusions after openfga sync error", "role_id", req.RoleId, "error", rollbackErr)
		}
		return nil, err
	}

	targets := make([]AuditTarget, 0, len(addedIDs)+len(removedIDs))
	for _, id := range addedIDs {
		targets = append(targets, auditTarget("role", id, ""))
	}
	for _, id := range removedIDs {
		targets = append(targets, auditTarget("role", id, ""))
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      roleEntity.TenantID,
		EventType:     "role.inclusion.updated",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceRoleInclusion,
		TargetType:    "role",
		TargetID:      auditID(roleEntity.ID),
		TargetName:    roleEntity.Name,
		Targets:       targets,
		Summary:       fmt.Sprintf("变更复合角色 %s 包含关系（新增 %d / 移除 %d）", roleEntity.Name, len(addedIDs), len(removedIDs)),
		Representation: map[string]any{
			"added_role_ids":    addedIDs,
			"removed_role_ids":  removedIDs,
			"included_role_ids": targetIDs,
		},
	})

	return &emptypb.Empty{}, nil
}

func (uc *RoleUsecase) ensureCallerCanAssignRole(ctx context.Context, roleID int64) error {
	return ensureCallerCanGrantRoles(ctx, uc.role, uc.permission, uc.authz, []int64{roleID})
}

// ensureCallerCanGrantRoles 校验非超管调用方只能授予自身已拥有权限范围内的角色（含复合角色传递包含的权限）。
// 账号、用户组、角色三个分配入口共用；permRepo 为 nil 时仅按权限编码判断。
func ensureCallerCanGrantRoles(ctx context.Context, roles RoleRepo, permRepo PermissionRepo, authz AuthorizationService, roleIDs []int64) error {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}
	if claims.IsSuper || len(roleIDs) == 0 {
		return nil
	}
	codeSet := make(map[string]struct{})
	for _, roleID := range roleIDs {
		allRoleIDs := []int64{roleID}
		if roles != nil {
			roleEntity, err := roles.FindByID(ctx, roleID)
			if err != nil {
				return err
			}
			adj, err := roles.ListAllInclusions(ctx, roleEntity.TenantID)
			if err != nil {
				return err
			}
			if included := adj[roleID]; len(included) > 0 {
				transitiveIDs, err := collectCompositeReachable(roleID, included, adj)
				if err != nil {
					return err
				}
				allRoleIDs = append(allRoleIDs, transitiveIDs...)
			}
		}
		for _, rid := range allRoleIDs {
			codes, err := authz.GetRoleActions(ctx, rid)
			if err != nil {
				return err
			}
			for _, code := range codes {
				codeSet[code] = struct{}{}
			}
		}
	}
	if len(codeSet) == 0 {
		return nil
	}
	allCodes := make([]string, 0, len(codeSet))
	for code := range codeSet {
		allCodes = append(allCodes, code)
	}
	var perms []*ent.Permission
	if permRepo != nil {
		found, err := permRepo.FindByCodes(ctx, allCodes)
		if err != nil {
			return err
		}
		perms = found
	} else {
		for _, code := range allCodes {
			perms = append(perms, &ent.Permission{Code: code})
		}
	}
	return ensureNonSuperPermissionsAllowed(ctx, authz, claims, perms)
}

func (uc *RoleUsecase) ensureNonSuperPermissionsAllowed(ctx context.Context, claims authn.Claims, perms []*ent.Permission) error {
	return ensureNonSuperPermissionsAllowed(ctx, uc.authz, claims, perms)
}

// ensureNonSuperPermissionsAllowed 非超管不得分配平台级权限，且只能分配自身已拥有的权限。
func ensureNonSuperPermissionsAllowed(ctx context.Context, authz AuthorizationService, claims authn.Claims, perms []*ent.Permission) error {
	if claims.IsSuper {
		return nil
	}
	for _, perm := range perms {
		if isPlatformOnlyPermission(perm) {
			return errors.Forbidden("ROLE_PLATFORM_PERMISSION_FORBIDDEN", fmt.Sprintf("非平台超管禁止分配平台级权限: %s", perm.Code))
		}
	}
	if len(perms) == 0 {
		return nil
	}
	callerCodes, err := authz.GetUserActions(ctx, claims.UserID)
	if err != nil {
		return err
	}
	callerCodeSet := make(map[string]struct{}, len(callerCodes))
	for _, c := range callerCodes {
		callerCodeSet[c] = struct{}{}
	}
	for _, perm := range perms {
		if _, owned := callerCodeSet[perm.Code]; !owned {
			return errors.Forbidden("ROLE_PERMISSION_ESCALATION_FORBIDDEN", fmt.Sprintf("不能分配超出自身权限范围的权限: %s", perm.Code))
		}
	}
	return nil
}

// collectCompositeReachable 从直接包含角色集合出发执行 BFS，校验 DAG 无环并返回所有传递包含的角色 ID。
func collectCompositeReachable(rootRoleID int64, directIDs []int64, adj map[int64][]int64) ([]int64, error) {
	if len(directIDs) == 0 {
		return nil, nil
	}
	visited := make(map[int64]struct{}, len(directIDs))
	queue := make([]int64, 0, len(directIDs))
	reachable := make([]int64, 0, len(directIDs))
	for _, id := range directIDs {
		if id == rootRoleID {
			return nil, errors.BadRequest("ROLE_COMPOSITE_CYCLE", "复合角色包含关系存在循环依赖")
		}
		if _, ok := visited[id]; !ok {
			visited[id] = struct{}{}
			queue = append(queue, id)
			reachable = append(reachable, id)
		}
	}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, next := range adj[curr] {
			if next == rootRoleID {
				return nil, errors.BadRequest("ROLE_COMPOSITE_CYCLE", "复合角色包含关系存在循环依赖")
			}
			if _, ok := visited[next]; ok {
				continue
			}
			visited[next] = struct{}{}
			queue = append(queue, next)
			reachable = append(reachable, next)
		}
	}
	return reachable, nil
}

func diffInt64Slice(current, next []int64) (added, removed []int64) {
	currSet := make(map[int64]struct{}, len(current))
	for _, id := range current {
		currSet[id] = struct{}{}
	}
	nextSet := make(map[int64]struct{}, len(next))
	for _, id := range next {
		nextSet[id] = struct{}{}
		if _, ok := currSet[id]; !ok {
			added = append(added, id)
		}
	}
	for _, id := range current {
		if _, ok := nextSet[id]; !ok {
			removed = append(removed, id)
		}
	}
	return added, removed
}
