package biz

import (
	"context"
	"fmt"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/infra/authz"
	"github.com/aqcool/cool-platform/app/core/internal/infra/tree"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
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
	ListRoles(ctx context.Context, opts ...ListOption) ([]*ent.Role, error)
	CountRoles(ctx context.Context, opts ...ListOption) (int, error)
	CreateRole(ctx context.Context, role *ent.Role) (*ent.Role, error)
	UpdateRole(ctx context.Context, role *ent.Role) (*ent.Role, error)
	DeleteRole(ctx context.Context, id int64) error
	// Tree operations
	ListByPID(ctx context.Context, pid int64) ([]*ent.Role, error)
	ListByTreePrefix(ctx context.Context, treePrefix string) ([]*ent.Role, error)
	UpdateTreePath(ctx context.Context, id int64, level int, tree string) error
	DeleteWithDescendants(ctx context.Context, id int64) error
	// MoveRoleTree moves a role and all its descendants to a new parent in a single transaction.
	MoveRoleTree(ctx context.Context, roleID int64, newLevel int, newTree string, oldTree string) error
}

// RoleUsecase is a Role usecase.
type RoleUsecase struct {
	role       RoleRepo
	menu       MenuRepo
	permission PermissionRepo
	authz      *authz.Client
	log        *log.Helper
}

// NewRoleUsecase new a Role usecase.
func NewRoleUsecase(roleRepo RoleRepo, menuRepo MenuRepo, permissionRepo PermissionRepo, authzClient *authz.Client, logger log.Logger) *RoleUsecase {
	return &RoleUsecase{
		role:       roleRepo,
		menu:       menuRepo,
		permission: permissionRepo,
		authz:      authzClient,
		log:        log.NewHelper(logger),
	}
}

// convertRole converts ent.Role to v1.Role proto type
func convertRole(po *ent.Role) *v1.Role {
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
	return role
}

// GetRole retrieves a role by ID.
func (uc *RoleUsecase) GetRole(ctx context.Context, id int64) (*ent.Role, error) {
	return uc.role.FindByID(ctx, id)
}

// ListRoles lists roles with pagination.
func (uc *RoleUsecase) ListRoles(ctx context.Context, opts ...ListOption) ([]*ent.Role, error) {
	return uc.role.ListRoles(ctx, opts...)
}

// CountRoles counts roles.
func (uc *RoleUsecase) CountRoles(ctx context.Context, opts ...ListOption) (int, error) {
	return uc.role.CountRoles(ctx, opts...)
}

// CreateRole creates a new role.
func (uc *RoleUsecase) CreateRole(ctx context.Context, role *ent.Role) (*ent.Role, error) {
	// Check if key already exists
	if existing, _ := uc.role.FindByKey(ctx, role.Key); existing != nil {
		return nil, errors.Conflict("ROLE", "role key already exists")
	}

	// Resolve parent for tree path calculation in data layer
	if role.Pid > 0 {
		if _, err := uc.role.FindByID(ctx, role.Pid); err != nil {
			return nil, errors.NotFound("ROLE", "parent role not found")
		}
	}

	// Create role in database
	created, err := uc.role.CreateRole(ctx, role)
	if err != nil {
		return nil, err
	}

	// Sync to OpenFGA
	if role.TenantID > 0 {
		if err := uc.authz.CreateRole(ctx, created.ID, role.TenantID); err != nil {
			// 回滚：删除已创建的角色
			if delErr := uc.role.DeleteRole(ctx, created.ID); delErr != nil {
				uc.log.Errorf("Failed to rollback role creation: %v", delErr)
			}
			return nil, err
		}
	}

	return created, nil
}

// UpdateRole updates an existing role.
func (uc *RoleUsecase) UpdateRole(ctx context.Context, role *ent.Role) (*ent.Role, error) {
	// Check if role exists
	existing, err := uc.role.FindByID(ctx, role.ID)
	if err != nil {
		return nil, err
	}

	// Check if key is being changed and if it conflicts
	if role.Key != existing.Key {
		if conflict, _ := uc.role.FindByKey(ctx, role.Key); conflict != nil {
			return nil, errors.Conflict("ROLE", "role key already exists")
		}
	}

	return uc.role.UpdateRole(ctx, role)
}

// DeleteRole deletes a role by ID.
// 先删除 OpenFGA 权限，再删除 DB 记录，避免权限残留
func (uc *RoleUsecase) DeleteRole(ctx context.Context, id int64) error {
	// Check if role has children
	children, err := uc.role.ListByPID(ctx, id)
	if err != nil {
		return err
	}
	if len(children) > 0 {
		return errors.BadRequest("ROLE", "cannot delete role with children")
	}

	// 1. 先从 OpenFGA 删除权限关系
	if err := uc.authz.DeleteRole(ctx, id); err != nil {
		// OpenFGA 删除失败，DB 数据保留，用户可以重试
		return err
	}

	// 2. OpenFGA 成功后，再从数据库删除
	if err := uc.role.DeleteRole(ctx, id); err != nil {
		// DB 删除失败，OpenFGA 已删除，记录日志但返回错误
		// 这种情况极少，可以通过重新创建角色来恢复
		uc.log.Errorf("OpenFGA deleted but DB delete failed for role %d: %v", id, err)
		return err
	}

	return nil
}

// MoveRole moves a role to a new parent.
func (uc *RoleUsecase) MoveRole(ctx context.Context, id int64, newPID int64) (*ent.Role, error) {
	// Get the role to move
	role, err := uc.role.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Prevent moving to self or descendant
	if newPID == id {
		return nil, errors.BadRequest("ROLE", "cannot move role to itself")
	}

	// If new parent is not root, validate it
	var newParent *ent.Role
	if newPID > 0 {
		newParent, err = uc.role.FindByID(ctx, newPID)
		if err != nil {
			return nil, errors.NotFound("ROLE", "new parent role not found")
		}

		// Check if new parent is a descendant
		roleFullPath := tree.CalculatePath(role.Tree, role.ID)
		if strings.HasPrefix(newParent.Tree, roleFullPath+",") || newParent.Tree == roleFullPath {
			return nil, errors.BadRequest("ROLE", "cannot move role to its descendant")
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

	// Use transaction to move role and all descendants
	if err := uc.role.MoveRoleTree(ctx, id, newLevel, newTree, role.Tree); err != nil {
		return nil, err
	}

	return uc.role.FindByID(ctx, id)
}

// GetRoleTree returns the role tree.
func (uc *RoleUsecase) GetRoleTree(ctx context.Context, rootID int64) []*tree.NodeAdapter[ent.Role] {
	roles, err := uc.role.ListRoles(ctx)
	if err != nil {
		return []*tree.NodeAdapter[ent.Role]{}
	}

	builder := &tree.Builder[ent.Role]{
		GetID:  func(r *ent.Role) int64 { return r.ID },
		GetPID: func(r *ent.Role) int64 { return r.Pid },
	}
	return builder.Build(roles, rootID)
}

// AssignMenus assigns menus to a role.
func (uc *RoleUsecase) AssignMenus(ctx context.Context, roleID int64, menuIDs []int64) error {
	// Verify role exists
	if _, err := uc.role.FindByID(ctx, roleID); err != nil {
		return err
	}

	// Deduplicate menu IDs
	nextMenuIDs := make(map[int64]struct{}, len(menuIDs))
	deduplicatedIDs := make([]int64, 0, len(menuIDs))
	for _, menuID := range menuIDs {
		if _, ok := nextMenuIDs[menuID]; ok {
			continue
		}
		nextMenuIDs[menuID] = struct{}{}
		deduplicatedIDs = append(deduplicatedIDs, menuID)
	}

	// Batch verify menus exist
	menus, err := uc.menu.FindByIDs(ctx, deduplicatedIDs)
	if err != nil {
		return err
	}
	if len(menus) != len(deduplicatedIDs) {
		return errors.NotFound("MENU", "some menus not found")
	}

	currentMenuIDs, err := uc.authz.GetRoleMenus(ctx, roleID)
	if err != nil {
		return err
	}

	currentMenuIDSet := make(map[int64]struct{}, len(currentMenuIDs))
	for _, menuID := range currentMenuIDs {
		currentMenuIDSet[menuID] = struct{}{}
	}

	// Collect writes and deletes for batch operation
	writes := make([]int64, 0)
	deletes := make([]int64, 0)

	// Collect menu IDs to revoke
	for _, menuID := range currentMenuIDs {
		if _, ok := nextMenuIDs[menuID]; !ok {
			deletes = append(deletes, menuID)
		}
	}

	// Collect menu IDs to grant
	for menuID := range nextMenuIDs {
		if _, ok := currentMenuIDSet[menuID]; ok {
			continue
		}
		writes = append(writes, menuID)
	}

	// Batch write/delete to OpenFGA
	if len(writes) > 0 || len(deletes) > 0 {
		if err := uc.authz.BatchWriteMenuPermissions(ctx, roleID, writes, deletes, "viewer"); err != nil {
			return err
		}
	}

	return nil
}

// GetRoleMenus retrieves menus assigned to a role.
func (uc *RoleUsecase) GetRoleMenus(ctx context.Context, roleID int64) ([]*ent.Menu, error) {
	// Verify role exists
	if _, err := uc.role.FindByID(ctx, roleID); err != nil {
		return nil, err
	}

	// Get menus from OpenFGA
	menuIDs, err := uc.authz.GetRoleMenus(ctx, roleID)
	if err != nil {
		return nil, err
	}

	menus, err := uc.menu.FindByIDs(ctx, menuIDs)
	if err != nil {
		return nil, err
	}

	return menus, nil
}

// AssignRoleToUser assigns a role to a user.
func (uc *RoleUsecase) AssignRoleToUser(ctx context.Context, userID, roleID int64) error {
	// Verify role exists
	if _, err := uc.role.FindByID(ctx, roleID); err != nil {
		return err
	}

	// Assign role in OpenFGA
	return uc.authz.AssignRole(ctx, userID, roleID)
}

// RevokeRoleFromUser revokes a role from a user.
func (uc *RoleUsecase) RevokeRoleFromUser(ctx context.Context, userID, roleID int64) error {
	// Verify role exists
	if _, err := uc.role.FindByID(ctx, roleID); err != nil {
		return err
	}

	// Revoke role in OpenFGA
	return uc.authz.RevokeRole(ctx, userID, roleID)
}

// GetUserRoles gets all roles assigned to a user.
func (uc *RoleUsecase) GetUserRoles(ctx context.Context, userID int64) ([]*ent.Role, error) {
	// Get role IDs from OpenFGA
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

// ListUsersForRole gets all user IDs assigned to a specific role.
func (uc *RoleUsecase) ListUsersForRole(ctx context.Context, roleID int64) ([]int64, error) {
	// Verify role exists
	if _, err := uc.role.FindByID(ctx, roleID); err != nil {
		return nil, err
	}

	return uc.authz.ListUsersForRole(ctx, roleID)
}

// AssignPermissions assigns action permissions to a role using permission codes.
// This syncs the permissions to OpenFGA so the middleware can check them.
func (uc *RoleUsecase) AssignPermissions(ctx context.Context, roleID int64, codes []string) error {
	// Verify role exists
	if _, err := uc.role.FindByID(ctx, roleID); err != nil {
		return err
	}

	// Get permissions by codes to verify they exist
	perms, err := uc.permission.FindByCodes(ctx, codes)
	if err != nil {
		return err
	}

	// Extract codes from permissions
	permCodes := make([]string, 0, len(perms))
	for _, perm := range perms {
		permCodes = append(permCodes, perm.Code)
	}

	// Get current codes from OpenFGA
	currentCodes, err := uc.authz.GetRoleActions(ctx, roleID)
	if err != nil {
		// If error, assume no current codes
		currentCodes = []string{}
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

	// Batch write/delete to OpenFGA
	if len(writes) > 0 || len(deletes) > 0 {
		if err := uc.authz.BatchWriteActionPermissions(ctx, roleID, writes, deletes); err != nil {
			return err
		}
	}

	return nil
}

// GetRolePermissions retrieves action permissions assigned to a role and returns their codes.
func (uc *RoleUsecase) GetRolePermissions(ctx context.Context, roleID int64) ([]string, error) {
	// Verify role exists
	if _, err := uc.role.FindByID(ctx, roleID); err != nil {
		return nil, err
	}

	// Get codes directly from OpenFGA (already converted from role_view to role:view)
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
		Role: convertRole(t.Node),
	}
	if len(t.Children) > 0 {
		result.Children = make([]*v1.RoleTree, 0, len(t.Children))
		for _, child := range t.Children {
			result.Children = append(result.Children, convertRoleTree(child))
		}
	}
	return result
}

// ListRolesWithAuth 列出角色
func (uc *RoleUsecase) ListRolesWithAuth(ctx context.Context, req *v1.ListRolesRequest) (*v1.ListRolesResponse, error) {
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

	// 计算 offset
	page := req.Page
	if page <= 0 {
		page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	offset := int((page - 1) * req.PageSize)

	roles, err := uc.role.ListRoles(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListLimit(int(req.PageSize)),
		ListOffset(offset),
	)
	if err != nil {
		return nil, err
	}

	// 获取总数
	total, err := uc.role.CountRoles(ctx, ListFilter(filter))
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Role, 0, len(roles))
	for _, role := range roles {
		items = append(items, convertRole(role))
	}

	return &v1.ListRolesResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

// GetRoleWithAuth 获取角色
func (uc *RoleUsecase) GetRoleWithAuth(ctx context.Context, req *v1.GetRoleRequest) (*v1.Role, error) {
	role, err := uc.role.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertRole(role), nil
}

// CreateRoleWithAuth 创建角色
func (uc *RoleUsecase) CreateRoleWithAuth(ctx context.Context, req *v1.Role) (*v1.Role, error) {
	roleCreate := &ent.Role{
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

	created, err := uc.CreateRole(ctx, roleCreate)
	if err != nil {
		return nil, err
	}
	return convertRole(created), nil
}

// UpdateRoleWithAuth 更新角色
func (uc *RoleUsecase) UpdateRoleWithAuth(ctx context.Context, req *v1.Role) (*v1.Role, error) {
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

	updated, err := uc.UpdateRole(ctx, update)
	if err != nil {
		return nil, err
	}
	return convertRole(updated), nil
}

// DeleteRoleWithAuth 删除角色
func (uc *RoleUsecase) DeleteRoleWithAuth(ctx context.Context, req *v1.DeleteRoleRequest) (*emptypb.Empty, error) {
	if err := uc.DeleteRole(ctx, req.Id); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// MoveRoleWithAuth 移动角色
func (uc *RoleUsecase) MoveRoleWithAuth(ctx context.Context, req *v1.MoveRoleRequest) (*v1.Role, error) {
	role, err := uc.MoveRole(ctx, req.Id, req.NewParentId)
	if err != nil {
		return nil, err
	}
	return convertRole(role), nil
}

// GetRoleTreeWithAuth 获取角色树
func (uc *RoleUsecase) GetRoleTreeWithAuth(ctx context.Context, req *v1.GetRoleTreeRequest) (*v1.RoleTree, error) {
	rootID := req.RootId
	if rootID == 0 {
		rootID = 0 // Use 0 as root
	}

	trees := uc.GetRoleTree(ctx, rootID)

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

// AssignMenusWithAuth 分配菜单给角色
func (uc *RoleUsecase) AssignMenusWithAuth(ctx context.Context, req *v1.AssignMenusRequest) (*emptypb.Empty, error) {
	if err := uc.AssignMenus(ctx, req.RoleId, req.MenuIds); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// GetRoleMenusWithAuth 获取角色的菜单
func (uc *RoleUsecase) GetRoleMenusWithAuth(ctx context.Context, req *v1.GetRoleMenusRequest) (*v1.ListMenusResponse, error) {
	menus, err := uc.GetRoleMenus(ctx, req.RoleId)
	if err != nil {
		return nil, err
	}

	// Convert menus to proto
	items := make([]*v1.MenuNode, 0, len(menus))
	for _, menu := range menus {
		items = append(items, &v1.MenuNode{
			Id:        menu.ID,
			Pid:       menu.Pid,
			Title:     menu.Title,
			Name:      menu.Name,
			Path:      menu.Path,
			Icon:      menu.Icon,
			Type:      int32(menu.Type),
			Component: menu.Component,
			Redirect:  menu.Redirect,
			IsRoot:    int32(menu.IsRoot),
			IsFrame:   int32(menu.IsFrame),
			Remark:    menu.Remark,
			Sort:      int32(menu.Sort),
			Status:    int32(menu.Status),
		})
	}

	return &v1.ListMenusResponse{Items: items}, nil
}

// AssignRoleToUserWithAuth 分配角色给用户
func (uc *RoleUsecase) AssignRoleToUserWithAuth(ctx context.Context, req *v1.AssignRoleToUserRequest) (*emptypb.Empty, error) {
	for _, userID := range req.UserIds {
		if err := uc.AssignRoleToUser(ctx, userID, req.RoleId); err != nil {
			return nil, err
		}
	}
	return &emptypb.Empty{}, nil
}

// RevokeRoleFromUserWithAuth 撤销用户的角色
func (uc *RoleUsecase) RevokeRoleFromUserWithAuth(ctx context.Context, req *v1.RevokeRoleFromUserRequest) (*emptypb.Empty, error) {
	if err := uc.RevokeRoleFromUser(ctx, req.UserId, req.RoleId); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// GetRoleUsersWithAuth 获取角色下的用户
func (uc *RoleUsecase) GetRoleUsersWithAuth(ctx context.Context, req *v1.GetRoleUsersRequest) (*v1.GetRoleUsersResponse, error) {
	userIDs, err := uc.ListUsersForRole(ctx, req.RoleId)
	if err != nil {
		return nil, err
	}

	return &v1.GetRoleUsersResponse{UserIds: userIDs}, nil
}

// AssignPermissionsWithAuth 分配权限给角色
func (uc *RoleUsecase) AssignPermissionsWithAuth(ctx context.Context, req *v1.AssignPermissionsRequest) (*emptypb.Empty, error) {
	if err := uc.AssignPermissions(ctx, req.RoleId, req.Codes); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// GetRolePermissionsWithAuth 获取角色的权限
func (uc *RoleUsecase) GetRolePermissionsWithAuth(ctx context.Context, req *v1.GetRolePermissionsRequest) (*v1.GetRolePermissionsResponse, error) {
	codes, err := uc.GetRolePermissions(ctx, req.RoleId)
	if err != nil {
		return nil, err
	}

	return &v1.GetRolePermissionsResponse{Codes: codes}, nil
}
