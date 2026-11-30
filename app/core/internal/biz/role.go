package biz

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utility/tree"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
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
	ListRoles(ctx context.Context, opts ...ListOption) ([]*ent.Role, int, error)
	CreateRole(ctx context.Context, role *ent.Role) (*ent.Role, error)
	UpdateRole(ctx context.Context, role *ent.Role) (*ent.Role, error)
	DeleteRole(ctx context.Context, id int64) error
	// Tree operations
	ListByPID(ctx context.Context, pid int64) ([]*ent.Role, error)
	ListByTreePrefix(ctx context.Context, treePrefix string) ([]*ent.Role, error)
	UpdateTreePath(ctx context.Context, id int64, level int, tree string) error
	DeleteWithDescendants(ctx context.Context, id int64) error
	// MoveRoleTree moves a role and all its descendants to a new parent in a single transaction.
	MoveRoleTree(ctx context.Context, roleID, newParentID int64, newLevel int, newTree string, oldTree string) error
}

// RoleUsecase is a Role usecase.
type RoleUsecase struct {
	role          RoleRepo
	permission    PermissionRepo
	authz         AuthorizationService
	policyChecker *pkgAuthz.PolicyChecker
	log           *slog.Logger
}

// NewRoleUsecase new a Role usecase.
func NewRoleUsecase(roleRepo RoleRepo, permissionRepo PermissionRepo, authz AuthorizationService, policyChecker *pkgAuthz.PolicyChecker, logger *slog.Logger) *RoleUsecase {
	return &RoleUsecase{
		role:          roleRepo,
		permission:    permissionRepo,
		authz:         authz,
		policyChecker: policyChecker,
		log:           logger,
	}
}

// convertRole converts ent.Role to v1.Role proto type
func ConvertRole(po *ent.Role) *v1.Role {
	role := &v1.Role{
		Id:        po.ID,
		Name:      po.Name,
		Key:       po.Key,
		DataScope: int32(po.DataScope),
		Pid:       po.Pid,
		Level:     int32(po.Level),
		Tree:      po.Tree,
		Remark:    po.Remark,
		Sort:      int32(po.Sort),
		Status:    int32(po.Status),
		// TenantId:  po.TenantID,
		CreatedAt: timestamppb.New(po.CreatedAt),
		UpdatedAt: timestamppb.New(po.UpdatedAt),
	}
	if po.CustomDept != nil {
		role.CustomDept = &v1.CustomDept{
			DeptIds: po.CustomDept,
		}
	}
	if po.AccessPolicy != nil {
		role.AccessPolicy = convertAccessPolicyToProto(po.AccessPolicy)
	}
	return role
}

// convertAccessPolicyToProto converts pkgAuthz.AccessPolicy to v1.AccessPolicy proto
func convertAccessPolicyToProto(policy *pkgAuthz.AccessPolicy) *v1.AccessPolicy {
	if policy == nil {
		return nil
	}
	return &v1.AccessPolicy{
		Time:   convertTimePolicyToProto(policy.Time),
		Ip:     convertIPPolicyToProto(policy.IP),
		Region: convertRegionPolicyToProto(policy.Region),
	}
}

// convertTimePolicyToProto converts pkgAuthz.TimePolicy to v1.TimePolicy proto
func convertTimePolicyToProto(policy *pkgAuthz.TimePolicy) *v1.TimePolicy {
	if policy == nil {
		return nil
	}
	tp := &v1.TimePolicy{}
	if policy.ValidFrom != nil {
		tp.ValidFrom = timestamppb.New(*policy.ValidFrom)
	}
	if policy.ValidUntil != nil {
		tp.ValidUntil = timestamppb.New(*policy.ValidUntil)
	}
	if policy.WeeklySchedule != nil {
		tp.WeeklySchedule = make([]*v1.WeeklySlot, len(policy.WeeklySchedule))
		for i, slot := range policy.WeeklySchedule {
			tp.WeeklySchedule[i] = &v1.WeeklySlot{
				DayOfWeek: slot.DayOfWeek,
				StartTime: slot.StartTime,
				EndTime:   slot.EndTime,
			}
		}
	}
	return tp
}

// convertIPPolicyToProto converts pkgAuthz.IPPolicy to v1.IPPolicy proto
func convertIPPolicyToProto(policy *pkgAuthz.IPPolicy) *v1.IPPolicy {
	if policy == nil {
		return nil
	}
	return &v1.IPPolicy{
		Mode:  policy.Mode,
		Cidrs: policy.CIDRs,
	}
}

// convertRegionPolicyToProto converts pkgAuthz.RegionPolicy to v1.RegionPolicy proto
func convertRegionPolicyToProto(policy *pkgAuthz.RegionPolicy) *v1.RegionPolicy {
	if policy == nil {
		return nil
	}
	return &v1.RegionPolicy{
		Mode:         policy.Mode,
		CountryCodes: policy.CountryCodes,
	}
}

// convertAccessPolicyFromProto converts v1.AccessPolicy proto to pkgAuthz.AccessPolicy
func convertAccessPolicyFromProto(policy *v1.AccessPolicy) *pkgAuthz.AccessPolicy {
	if policy == nil {
		return nil
	}
	return &pkgAuthz.AccessPolicy{
		Time:   convertTimePolicyFromProto(policy.Time),
		IP:     convertIPPolicyFromProto(policy.Ip),
		Region: convertRegionPolicyFromProto(policy.Region),
	}
}

// convertTimePolicyFromProto converts v1.TimePolicy proto to pkgAuthz.TimePolicy
func convertTimePolicyFromProto(policy *v1.TimePolicy) *pkgAuthz.TimePolicy {
	if policy == nil {
		return nil
	}
	tp := &pkgAuthz.TimePolicy{}
	if policy.ValidFrom != nil {
		t := policy.ValidFrom.AsTime()
		tp.ValidFrom = &t
	}
	if policy.ValidUntil != nil {
		t := policy.ValidUntil.AsTime()
		tp.ValidUntil = &t
	}
	if policy.WeeklySchedule != nil {
		tp.WeeklySchedule = make([]pkgAuthz.WeeklySlot, len(policy.WeeklySchedule))
		for i, slot := range policy.WeeklySchedule {
			tp.WeeklySchedule[i] = pkgAuthz.WeeklySlot{
				DayOfWeek: slot.DayOfWeek,
				StartTime: slot.StartTime,
				EndTime:   slot.EndTime,
			}
		}
	}
	return tp
}

// convertIPPolicyFromProto converts v1.IPPolicy proto to pkgAuthz.IPPolicy
func convertIPPolicyFromProto(policy *v1.IPPolicy) *pkgAuthz.IPPolicy {
	if policy == nil {
		return nil
	}
	return &pkgAuthz.IPPolicy{
		Mode:  policy.Mode,
		CIDRs: policy.Cidrs,
	}
}

// convertRegionPolicyFromProto converts v1.RegionPolicy proto to pkgAuthz.RegionPolicy
func convertRegionPolicyFromProto(policy *v1.RegionPolicy) *pkgAuthz.RegionPolicy {
	if policy == nil {
		return nil
	}
	return &pkgAuthz.RegionPolicy{
		Mode:         policy.Mode,
		CountryCodes: policy.CountryCodes,
	}
}

// moveRole moves a role to a new parent.
func (uc *RoleUsecase) moveRole(ctx context.Context, id int64, newPID int64) (*ent.Role, error) {
	// Get the role to move
	role, err := uc.role.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Prevent moving to self or descendant
	if newPID == id {
		return nil, errors.BadRequest("ROLE", "不能将角色移动到自身")
	}

	// If new parent is not root, validate it
	var newParent *ent.Role
	if newPID > 0 {
		newParent, err = uc.role.FindByID(ctx, newPID)
		if err != nil {
			return nil, errors.NotFound("ROLE", "新的上级角色不存在")
		}

		// Check if new parent is a descendant
		if strings.HasPrefix(newParent.Tree, role.Tree+",") || newParent.Tree == role.Tree {
			return nil, errors.BadRequest("ROLE", "不能将角色移动到其子角色下")
		}
	}

	// Calculate new level and tree
	var newLevel int
	var newTree string
	if newParent != nil {
		newLevel = tree.CalculateLevel(newParent.Level)
		newTree = tree.CalculatePath(newParent.Tree, role.ID)
	} else {
		newLevel = 0
		newTree = fmt.Sprintf("%d", role.ID)
	}

	if err := uc.authz.SetRoleParent(ctx, id, role.Pid, newPID); err != nil {
		return nil, err
	}

	// Use transaction to move role and all descendants.
	if err := uc.role.MoveRoleTree(ctx, id, newPID, newLevel, newTree, role.Tree); err != nil {
		if rollbackErr := uc.authz.SetRoleParent(ctx, id, newPID, role.Pid); rollbackErr != nil {
			uc.log.Error("failed to rollback role inheritance", "role_id", id, "err", rollbackErr)
		}
		return nil, err
	}

	return uc.role.FindByID(ctx, id)
}

// assignRoleToUser assigns a role to a user.
func (uc *RoleUsecase) assignRoleToUser(ctx context.Context, userID, roleID int64) error {
	// Verify role exists
	if _, err := uc.role.FindByID(ctx, roleID); err != nil {
		return err
	}

	// Assign role in authorization engine
	return uc.authz.AssignRole(ctx, userID, roleID)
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

// isPlatformOnlyPermission 判断权限是否属于平台级管理权限，非平台超管禁止分配。
func isPlatformOnlyPermission(perm *ent.Permission) bool {
	if perm == nil {
		return false
	}
	res := strings.ToLower(strings.TrimSpace(perm.Resource))
	switch res {
	case "tenant", "menu", "permission", "permission_group", "core.tenant", "core.permission":
		return true
	}
	code := strings.ToLower(strings.TrimSpace(perm.Code))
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

// assignPermissions assigns action permissions to a role using permission codes.
// This syncs the permissions to the authorization engine so the middleware can check them.
func (uc *RoleUsecase) assignPermissions(ctx context.Context, roleID int64, codes []string) error {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}
	if _, err := uc.role.FindByID(ctx, roleID); err != nil {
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

	// 非平台超管：禁止分配平台级权限，且仅允许分配自身已拥有的权限子集，防止租户管理员提权。
	if !claims.IsSuper {
		for _, perm := range perms {
			if isPlatformOnlyPermission(perm) {
				return errors.Forbidden("ROLE_PLATFORM_PERMISSION_FORBIDDEN", fmt.Sprintf("非平台超管禁止分配平台级权限: %s", perm.Code))
			}
		}
		if len(perms) > 0 {
			callerCodes, err := uc.authz.GetUserActions(ctx, claims.UserID)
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
		}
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
		if err := uc.authz.BatchWriteActionPermissions(ctx, roleID, writes, deletes); err != nil {
			return err
		}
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

// convertRoleTree converts ent role tree to v1.RoleTree
func convertRoleTree(t *tree.NodeAdapter[ent.Role]) *v1.RoleTree {
	if t == nil || t.Node == nil {
		return nil
	}
	result := &v1.RoleTree{
		Role: ConvertRole(t.Node),
	}
	if len(t.Children) > 0 {
		result.Children = make([]*v1.RoleTree, 0, len(t.Children))
		for _, child := range t.Children {
			result.Children = append(result.Children, convertRoleTree(child))
		}
	}
	return result
}

// ListRoles 列出角色
func (uc *RoleUsecase) ListRoles(ctx context.Context, req *v1.ListRolesRequest) (*v1.ListRolesResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("key", filtering.TypeString),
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

	roles, total, err := uc.role.ListRoles(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListPage(req.Page),
		ListPageSize(req.PageSize),
	)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Role, 0, len(roles))
	for _, role := range roles {
		items = append(items, ConvertRole(role))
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
	return ConvertRole(role), nil
}

// CreateRole 创建角色
func (uc *RoleUsecase) CreateRole(ctx context.Context, req *v1.Role) (*v1.Role, error) {
	claims, _ := authn.FromContext(ctx)
	roleCreate := &ent.Role{
		TenantID:  claims.TenantID,
		Name:      req.Name,
		Key:       req.Key,
		DataScope: int(req.DataScope),
		Pid:       req.Pid,
		Remark:    req.Remark,
		Sort:      int(req.Sort),
		Status:    int(req.Status),
	}
	if req.CustomDept != nil {
		roleCreate.CustomDept = req.CustomDept.DeptIds
	}
	if req.AccessPolicy != nil {
		roleCreate.AccessPolicy = convertAccessPolicyFromProto(req.AccessPolicy)
		if err := roleCreate.AccessPolicy.Validate(); err != nil {
			return nil, errors.BadRequest("ROLE_ACCESS_POLICY_INVALID", err.Error())
		}
	}

	// 业务逻辑：检查key是否已存在
	if existing, _ := uc.role.FindByKey(ctx, roleCreate.Key); existing != nil {
		return nil, errors.Conflict("ROLE", "角色标识已存在")
	}

	// 业务逻辑：验证父角色
	if roleCreate.Pid > 0 {
		if _, err := uc.role.FindByID(ctx, roleCreate.Pid); err != nil {
			return nil, errors.NotFound("ROLE", "上级角色不存在")
		}
	}

	// 创建角色
	created, err := uc.role.CreateRole(ctx, roleCreate)
	if err != nil {
		return nil, err
	}

	// 同步角色继承关系到 Casbin。
	if err := uc.authz.SetRoleParent(ctx, created.ID, 0, created.Pid); err != nil {
		if delErr := uc.role.DeleteRole(ctx, created.ID); delErr != nil {
			uc.log.Error(fmt.Sprintf("Failed to rollback role creation: %v", delErr))
		}
		return nil, err
	}

	// 更新 PolicyChecker 缓存
	if uc.policyChecker != nil && created.AccessPolicy != nil {
		if err := uc.policyChecker.UpdatePolicy(ctx, created.ID, created.AccessPolicy); err != nil {
			if policyErr := uc.policyChecker.DeletePolicy(ctx, created.ID); policyErr != nil {
				uc.log.Error("failed to roll back access policy after role creation error", "role_id", created.ID, "error", policyErr)
			}
			if authzErr := uc.authz.DeleteRole(ctx, created.ID); authzErr != nil {
				uc.log.Error("failed to roll back role authorization after access policy error", "role_id", created.ID, "error", authzErr)
			}
			if deleteErr := uc.role.DeleteRole(ctx, created.ID); deleteErr != nil {
				uc.log.Error("failed to roll back role creation after access policy error", "role_id", created.ID, "error", deleteErr)
			}
			return nil, err
		}
	}

	return ConvertRole(created), nil
}

// UpdateRole 更新角色
func (uc *RoleUsecase) UpdateRole(ctx context.Context, req *v1.Role) (*v1.Role, error) {
	update := &ent.Role{
		ID:        req.Id,
		Name:      req.Name,
		Key:       req.Key,
		DataScope: int(req.DataScope),
		Pid:       req.Pid,
		Remark:    req.Remark,
		Sort:      int(req.Sort),
		Status:    int(req.Status),
	}
	if req.CustomDept != nil {
		update.CustomDept = req.CustomDept.DeptIds
	}
	if req.AccessPolicy != nil {
		update.AccessPolicy = convertAccessPolicyFromProto(req.AccessPolicy)
		if err := update.AccessPolicy.Validate(); err != nil {
			return nil, errors.BadRequest("ROLE_ACCESS_POLICY_INVALID", err.Error())
		}
	}

	// 业务逻辑：检查角色是否存在
	existing, err := uc.role.FindByID(ctx, update.ID)
	if err != nil {
		return nil, err
	}

	// 业务逻辑：检查key是否冲突
	if update.Key != existing.Key {
		if conflict, _ := uc.role.FindByKey(ctx, update.Key); conflict != nil {
			return nil, errors.Conflict("ROLE", "角色标识已存在")
		}
	}

	// 更新角色
	updated, err := uc.role.UpdateRole(ctx, update)
	if err != nil {
		return nil, err
	}

	// 更新 PolicyChecker 缓存
	if uc.policyChecker != nil {
		if err := uc.policyChecker.UpdatePolicy(ctx, updated.ID, updated.AccessPolicy); err != nil {
			if _, rollbackErr := uc.role.UpdateRole(ctx, existing); rollbackErr != nil {
				uc.log.Error("failed to roll back role after access policy error", "role_id", updated.ID, "error", rollbackErr)
			}
			if policyErr := uc.policyChecker.UpdatePolicy(ctx, existing.ID, existing.AccessPolicy); policyErr != nil {
				uc.log.Error("failed to restore access policy after role update error", "role_id", updated.ID, "error", policyErr)
			}
			return nil, err
		}
	}

	return ConvertRole(updated), nil
}

// DeleteRole 删除角色
func (uc *RoleUsecase) DeleteRole(ctx context.Context, req *v1.DeleteRoleRequest) (*emptypb.Empty, error) {
	// 业务逻辑：检查角色是否有子角色
	children, err := uc.role.ListByPID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if len(children) > 0 {
		return nil, errors.BadRequest("ROLE", "该角色存在子角色，无法删除")
	}

	// 业务逻辑：先从授权引擎删除权限关系
	if err := uc.authz.DeleteRole(ctx, req.Id); err != nil {
		// 授权引擎删除失败，DB 数据保留，用户可以重试
		return nil, err
	}
	if uc.policyChecker != nil {
		if err := uc.policyChecker.DeletePolicy(ctx, req.Id); err != nil {
			return nil, err
		}
	}

	// 业务逻辑：授权引擎成功后，再从数据库删除
	if err := uc.role.DeleteRole(ctx, req.Id); err != nil {
		// DB 删除失败，授权引擎已删除，记录日志但返回错误
		uc.log.Error(fmt.Sprintf("authz deleted but DB delete failed for role %d: %v", req.Id, err))
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// MoveRole 移动角色
func (uc *RoleUsecase) MoveRole(ctx context.Context, req *v1.MoveRoleRequest) (*v1.Role, error) {
	role, err := uc.moveRole(ctx, req.Id, req.NewParentId)
	if err != nil {
		return nil, err
	}
	return ConvertRole(role), nil
}

// GetRoleTree 获取角色树
func (uc *RoleUsecase) GetRoleTree(ctx context.Context, req *v1.GetRoleTreeRequest) (*v1.RoleTree, error) {
	rootID := req.RootId
	if rootID == 0 {
		rootID = 0 // Use 0 as root
	}

	// 获取所有角色
	roles, _, err := uc.role.ListRoles(ctx)
	if err != nil {
		return &v1.RoleTree{}, nil
	}

	// 构建树
	builder := &tree.Builder[ent.Role]{
		GetID:  func(r *ent.Role) int64 { return r.ID },
		GetPID: func(r *ent.Role) int64 { return r.Pid },
	}
	trees := builder.Build(roles, rootID)

	if len(trees) == 0 {
		return &v1.RoleTree{}, nil
	}

	// If a specific root was requested, return that tree
	if req.RootId > 0 && len(trees) > 0 {
		return convertRoleTree(trees[0]), nil
	}

	// Otherwise, return the first root
	return convertRoleTree(trees[0]), nil
}

// AssignRoleToUser 分配角色给用户
func (uc *RoleUsecase) AssignRoleToUser(ctx context.Context, req *v1.AssignRoleToUserRequest) (*emptypb.Empty, error) {
	for _, userID := range req.UserIds {
		if err := uc.assignRoleToUser(ctx, userID, req.RoleId); err != nil {
			return nil, err
		}
	}
	return &emptypb.Empty{}, nil
}

// RevokeRoleFromUser 撤销用户的角色
func (uc *RoleUsecase) RevokeRoleFromUser(ctx context.Context, req *v1.RevokeRoleFromUserRequest) (*emptypb.Empty, error) {
	if err := uc.revokeRoleFromUser(ctx, req.UserId, req.RoleId); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// GetRoleUsers 获取角色下的用户
func (uc *RoleUsecase) GetRoleUsers(ctx context.Context, req *v1.GetRoleUsersRequest) (*v1.GetRoleUsersResponse, error) {
	userIDs, err := uc.listUsersForRole(ctx, req.RoleId)
	if err != nil {
		return nil, err
	}

	return &v1.GetRoleUsersResponse{UserIds: userIDs}, nil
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
