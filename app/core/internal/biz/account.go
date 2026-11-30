package biz

import (
	"context"
	"time"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/account"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/aqcool/cool-platform/app/core/internal/infra/authz"
	"github.com/aqcool/cool-platform/app/core/internal/infra/tree"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// AccountRepo is a Account repo.
type AccountRepo interface {
	FindByID(context.Context, int64) (*ent.Account, error)
	FindByName(context.Context, string) (*ent.Account, error)
	FindByEmail(context.Context, string) (*ent.Account, error)
	FindByMobile(context.Context, string) (*ent.Account, error)
	ListAccounts(context.Context, ...ListOption) ([]*ent.Account, error)
	CountAccounts(context.Context, ListOptions) (int, error)
	CreateAccount(context.Context, *ent.Account) (*ent.Account, error)
	UpdateAccount(context.Context, *ent.Account) (*ent.Account, error)
	UpdatePassword(ctx context.Context, userID int64, passwordHash string, passwordHistory []string, passwordChangedAt time.Time) error
	DeleteAccount(context.Context, int64) error
}

// AccountUsecase is a Account usecase.
type AccountUsecase struct {
	account    AccountRepo
	role       RoleRepo
	menu       MenuRepo
	permission PermissionRepo
	authz      *authz.Client
}

// NewAccountUsecase new a Account usecase.
func NewAccountUsecase(repo AccountRepo, roleRepo RoleRepo, menuRepo MenuRepo, permissionRepo PermissionRepo, authzClient *authz.Client) *AccountUsecase {
	return &AccountUsecase{
		account:    repo,
		role:       roleRepo,
		menu:       menuRepo,
		permission: permissionRepo,
		authz:      authzClient,
	}
}

// HashPassword 使用 bcrypt 对密码进行哈希加密
func (uc *AccountUsecase) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// VerifyPassword 验证密码是否匹配
func (uc *AccountUsecase) VerifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// convertAccount converts ent.Account to v1.Account proto type
func convertAccount(po *ent.Account) *v1.Account {
	acc := &v1.Account{
		Id:        po.ID,
		TenantId:  po.TenantID,
		DeptId:    po.DeptID,
		RealName:  po.RealName,
		Username:  po.Username,
		Avatar:    po.Avatar,
		Sex:       int32(po.Sex),
		Email:     po.Email,
		Mobile:    po.Mobile,
		Remark:    po.Remark,
		Status:    int32(po.Status),
		Name:      po.Name,
		Access:    auth.Access(po.Access).String(),
		CreatedAt: timestamppb.New(po.CreatedAt),
		UpdatedAt: timestamppb.New(po.UpdatedAt),
	}
	if po.LastActiveAt != nil {
		acc.LastActiveAt = timestamppb.New(*po.LastActiveAt)
	}
	if po.PasswordResetToken != nil {
		acc.PasswordResetToken = *po.PasswordResetToken
	}
	return acc
}

// CreateAccount creates a new Account user with complete business logic.
// It performs permission checks, password hashing, and account creation.
func (uc *AccountUsecase) CreateAccount(ctx context.Context, req *v1.Account) (*v1.Account, error) {
	// 1. 密码哈希
	hashedPassword, err := uc.HashPassword(req.PasswordHash)
	if err != nil {
		return nil, errors.InternalServer("ACCOUNT", "failed to hash password")
	}

	// 3. 构建账户对象
	access := req.Access
	if access == "" {
		access = string(account.DefaultAccess)
	}
	accountCreate := &ent.Account{
		TenantID:     req.TenantId,
		DeptID:       req.DeptId,
		RealName:     req.RealName,
		Username:     req.Username,
		PasswordHash: hashedPassword,
		Avatar:       req.Avatar,
		Sex:          int(req.Sex),
		Email:        req.Email,
		Mobile:       req.Mobile,
		Remark:       req.Remark,
		Status:       int(req.Status),
		Name:         req.Name,
		Access:       account.Access(access),
	}

	// 4. 创建账户
	created, err := uc.account.CreateAccount(ctx, accountCreate)
	if err != nil {
		return nil, err
	}

	// 5. 添加用户到租户（OpenFGA）
	if accountCreate.TenantID > 0 {
		if err := uc.authz.AddTenantMember(ctx, accountCreate.TenantID, created.ID); err != nil {
			log.Errorf("Failed to add user to tenant in OpenFGA: %v", err)
			// 回滚：删除已创建的账户
			if delErr := uc.account.DeleteAccount(ctx, created.ID); delErr != nil {
				log.Errorf("Failed to rollback account creation: %v", delErr)
			}
			return nil, err
		}
	}

	// 6. 转换为 proto 类型返回
	return convertAccount(created), nil
}

// GetProfile returns the profile of the currently logged-in account.
func (uc *AccountUsecase) GetProfile(ctx context.Context, req *emptypb.Empty) (*v1.Account, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	account, err := uc.account.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	return convertAccount(account), nil
}

// GetAccount retrieves an account by ID.
func (uc *AccountUsecase) GetAccount(ctx context.Context, req *v1.GetAccountRequest) (*v1.Account, error) {
	account, err := uc.account.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertAccount(account), nil
}

// UpdateAccount updates an existing account.
// 注意: 密码修改不在此接口处理，应通过专门的密码修改接口进行
func (uc *AccountUsecase) UpdateAccount(ctx context.Context, req *v1.Account) (*v1.Account, error) {
	// 处理 access 字段，为空时使用默认值
	access := req.Access
	if access == "" {
		access = string(account.DefaultAccess)
	}

	accountUpdate := &ent.Account{
		ID:       req.Id,
		TenantID: req.TenantId,
		DeptID:   req.DeptId,
		RealName: req.RealName,
		Username: req.Username,
		// PasswordHash 不在此处设置，密码修改需通过专门接口
		Avatar: req.Avatar,
		Sex:    int(req.Sex),
		Email:  req.Email,
		Mobile: req.Mobile,
		Remark: req.Remark,
		Status: int(req.Status),
		Name:   req.Name,
		Access: account.Access(access),
	}

	updated, err := uc.account.UpdateAccount(ctx, accountUpdate)
	if err != nil {
		return nil, err
	}
	return convertAccount(updated), nil
}

// DeleteAccount deletes an account by ID.
func (uc *AccountUsecase) DeleteAccount(ctx context.Context, req *v1.DeleteAccountRequest) (*emptypb.Empty, error) {
	if err := uc.account.DeleteAccount(ctx, req.Id); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// ListAccounts lists accounts with filtering, ordering, and pagination.
func (uc *AccountUsecase) ListAccounts(ctx context.Context, req *v1.ListAccountsRequest) (*v1.ListAccountsResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("username", filtering.TypeString),
		filtering.DeclareIdent("email", filtering.TypeString),
		filtering.DeclareIdent("mobile", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("dept_id", filtering.TypeInt),
		filtering.DeclareIdent("role_id", filtering.TypeInt),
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

	accounts, err := uc.account.ListAccounts(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListLimit(int(req.PageSize)),
		ListOffset(offset),
	)
	if err != nil {
		return nil, err
	}

	// 获取总数
	total, err := uc.account.CountAccounts(ctx, ListOptions{Filter: filter})
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Account, 0, len(accounts))
	for _, account := range accounts {
		items = append(items, convertAccount(account))
	}

	return &v1.ListAccountsResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

// AssignRoles assigns roles to an account.
func (uc *AccountUsecase) AssignRoles(ctx context.Context, req *v1.AssignRolesRequest) (*emptypb.Empty, error) {
	// Verify account exists
	if _, err := uc.account.FindByID(ctx, req.AccountId); err != nil {
		return nil, err
	}

	// Batch verify roles exist
	roles, err := uc.role.FindByIDs(ctx, req.RoleIds)
	if err != nil {
		return nil, err
	}
	if len(roles) != len(req.RoleIds) {
		return nil, errors.NotFound("ROLE", "some roles not found")
	}

	// Assign roles in OpenFGA
	for _, roleID := range req.RoleIds {
		if err := uc.authz.AssignRole(ctx, req.AccountId, roleID); err != nil {
			return nil, err
		}
	}

	return &emptypb.Empty{}, nil
}

// GetAccountRoles retrieves roles assigned to an account.
func (uc *AccountUsecase) GetAccountRoles(ctx context.Context, req *v1.GetAccountRolesRequest) (*v1.ListRolesResponse, error) {
	// Verify account exists
	if _, err := uc.account.FindByID(ctx, req.AccountId); err != nil {
		return nil, err
	}

	// Get roles from OpenFGA
	roleIDs, err := uc.authz.GetUserRoles(ctx, req.AccountId)
	if err != nil {
		return nil, err
	}

	roles, err := uc.role.FindByIDs(ctx, roleIDs)
	if err != nil {
		log.Warnf("Failed to get roles: %v", err)
		roles = []*ent.Role{} // 降级处理
	}

	items := make([]*v1.Role, 0, len(roles))
	for _, role := range roles {
		items = append(items, convertRole(role))
	}

	return &v1.ListRolesResponse{Items: items}, nil
}

// GetAccess returns the access information for the current account.
func (uc *AccountUsecase) GetAccess(ctx context.Context, req *emptypb.Empty) (*v1.AccountAccess, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	current, err := uc.account.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}

	effectiveAccess := auth.Access(current.Access)
	if effectiveAccess == "" {
		effectiveAccess = actor.Access
	}
	if effectiveAccess.IsTenantAdmin() {
		return uc.getAdminAccess(ctx, effectiveAccess)
	}

	menus, err := uc.GetUserMenus(ctx, actor.UserID)
	if err != nil {
		log.Errorf("Failed to get user menus: %v", err)
		menus = []*ent.Menu{}
	}

	roleIDs, err := uc.authz.GetUserRoles(ctx, actor.UserID)
	if err != nil {
		log.Errorf("Failed to get user roles: %v", err)
		roleIDs = []int64{}
	}

	roles, err := uc.role.FindByIDs(ctx, roleIDs)
	if err != nil {
		log.Warnf("Failed to get roles: %v", err)
		roles = []*ent.Role{} // 降级处理
	}

	roleSummaries := make([]*v1.RoleSummary, 0, len(roles))
	for _, role := range roles {
		roleSummaries = append(roleSummaries, &v1.RoleSummary{
			Id:   role.ID,
			Name: role.Name,
			Code: role.Key,
		})
	}

	actions, err := uc.authz.GetUserActions(ctx, actor.UserID)
	if err != nil {
		log.Errorf("Failed to get user actions: %v", err)
		actions = []string{}
	}

	return &v1.AccountAccess{
		Menus:       accessMenuNodeTreeFromEntTree(BuildMenuTree(FilterEnabledMenus(menus), 0)),
		Permissions: actions,
		Roles:       roleSummaries,
	}, nil
}

func (uc *AccountUsecase) getAdminAccess(ctx context.Context, access auth.Access) (*v1.AccountAccess, error) {
	menus, err := uc.GetMenuTree(ctx, 0)
	if err != nil {
		log.Errorf("Failed to get admin menus: %v", err)
		menus = []*ent.Menu{}
	}

	permissions, err := uc.listEnabledPermissionValues(ctx)
	if err != nil {
		log.Errorf("Failed to get admin permissions: %v", err)
		permissions = []string{}
	}

	return &v1.AccountAccess{
		Menus:       accessMenuNodeTreeFromEntTree(BuildMenuTree(FilterEnabledMenus(menus), 0)),
		Permissions: permissions,
		Roles:       uc.adminRoleSummaries(ctx, access),
	}, nil
}

func (uc *AccountUsecase) listEnabledPermissionValues(ctx context.Context) ([]string, error) {
	if uc.permission == nil {
		return []string{}, nil
	}
	perms, err := uc.permission.ListPermissions(ctx, ListLimit(0))
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(perms)*2)
	values := make([]string, 0, len(perms))
	for _, perm := range perms {
		if perm == nil || perm.Status != PermissionStatusEnabled {
			continue
		}
		for _, value := range []string{perm.Action, perm.Code} {
			if value == "" {
				continue
			}
			if _, ok := seen[value]; ok {
				continue
			}
			seen[value] = struct{}{}
			values = append(values, value)
		}
	}
	return values, nil
}

func (uc *AccountUsecase) adminRoleSummaries(ctx context.Context, access auth.Access) []*v1.RoleSummary {
	keys := []string{access.String()}
	if access == auth.AccessPlatformAdmin {
		keys = append(keys, "admin")
	}
	summaries := make([]*v1.RoleSummary, 0, 1)
	for _, key := range keys {
		role, err := uc.role.FindByKey(ctx, key)
		if err != nil || role == nil {
			continue
		}
		summaries = append(summaries, &v1.RoleSummary{
			Id:   role.ID,
			Name: role.Name,
			Code: role.Key,
		})
	}
	if len(summaries) > 0 {
		return summaries
	}
	return []*v1.RoleSummary{{
		Id:   0,
		Name: adminAccessName(access),
		Code: access.String(),
	}}
}

func adminAccessName(access auth.Access) string {
	switch access {
	case auth.AccessPlatformAdmin:
		return "Platform Administrator"
	case auth.AccessTenantAdmin:
		return "Tenant Administrator"
	default:
		return access.String()
	}
}

// GetUserMenus retrieves menus accessible to a user.
func (uc *AccountUsecase) GetUserMenus(ctx context.Context, userID int64) ([]*ent.Menu, error) {
	// Verify account exists
	if _, err := uc.account.FindByID(ctx, userID); err != nil {
		return nil, err
	}

	// Get menus from OpenFGA
	menuIDs, err := uc.authz.GetUserMenus(ctx, userID)
	if err != nil {
		return nil, err
	}

	menus, err := uc.menu.FindByIDs(ctx, menuIDs)
	if err != nil {
		return nil, err
	}

	return menus, nil
}

// GetUserMenuTree retrieves the menu tree for a user.
func (uc *AccountUsecase) GetUserMenuTree(ctx context.Context, userID, rootID int64) []*tree.NodeAdapter[ent.Menu] {
	// Get user's menus
	menus, err := uc.GetUserMenus(ctx, userID)
	if err != nil {
		return []*tree.NodeAdapter[ent.Menu]{}
	}

	builder := &tree.Builder[ent.Menu]{
		GetID:  func(m *ent.Menu) int64 { return m.ID },
		GetPID: func(m *ent.Menu) int64 { return m.Pid },
	}
	return builder.Build(menus, rootID)
}

// GetMenuTree retrieves the full menu tree (for admin users).
func (uc *AccountUsecase) GetMenuTree(ctx context.Context, rootID int64) ([]*ent.Menu, error) {
	menus, err := uc.menu.ListMenus(ctx, ListLimit(1000))
	if err != nil {
		return nil, err
	}
	return menus, nil
}

// GetUserActions retrieves the action permissions for a user from OpenFGA.
func (uc *AccountUsecase) GetUserActions(ctx context.Context, userID int64) ([]string, error) {
	return uc.authz.GetUserActions(ctx, userID)
}

// ChangePassword changes a user's password with history and complexity validation.
// It checks against the last 5 passwords to prevent reuse.
func (uc *AccountUsecase) ChangePassword(ctx context.Context, userID int64, oldPassword, newPassword string) error {
	// 1. Get account
	acct, err := uc.account.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	// 2. Verify old password
	if !uc.VerifyPassword(oldPassword, acct.PasswordHash) {
		return errors.BadRequest("INVALID_OLD_PASSWORD", "旧密码错误")
	}

	// 3. Check password history (last 5 passwords)
	for _, historicalHash := range acct.PasswordHistory {
		if uc.VerifyPassword(newPassword, historicalHash) {
			return errors.BadRequest("PASSWORD_REUSE", "新密码与近期使用过的密码相同")
		}
	}

	// 4. Validate password complexity
	if err := validatePasswordComplexity(newPassword); err != nil {
		return err
	}

	// 5. Hash new password
	newHash, err := uc.HashPassword(newPassword)
	if err != nil {
		return errors.InternalServer("HASH_FAILED", "密码加密失败")
	}

	// 6. Update password history (keep last 5)
	history := append([]string{acct.PasswordHash}, acct.PasswordHistory...)
	if len(history) > 5 {
		history = history[:5]
	}

	// 7. Update password
	return uc.account.UpdatePassword(ctx, userID, newHash, history, time.Now())
}

// validatePasswordComplexity checks password meets minimum requirements.
func validatePasswordComplexity(password string) error {
	if len(password) < 8 {
		return errors.BadRequest("PASSWORD_TOO_SHORT", "密码长度至少8位")
	}

	var hasUpper, hasLower, hasDigit bool
	for _, c := range password {
		switch {
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= '0' && c <= '9':
			hasDigit = true
		}
	}

	if !hasUpper {
		return errors.BadRequest("PASSWORD_NO_UPPER", "密码需包含大写字母")
	}
	if !hasLower {
		return errors.BadRequest("PASSWORD_NO_LOWER", "密码需包含小写字母")
	}
	if !hasDigit {
		return errors.BadRequest("PASSWORD_NO_DIGIT", "密码需包含数字")
	}

	return nil
}
