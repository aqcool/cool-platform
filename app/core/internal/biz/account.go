package biz

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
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
	ListAccounts(context.Context, ...ListOption) ([]*ent.Account, int, error)
	CreateAccount(context.Context, *ent.Account) (*ent.Account, error)
	UpdateAccount(context.Context, *ent.Account) (*ent.Account, error)
	GetAccountPostIDs(context.Context, int64) ([]int64, error)
	SyncAccountPosts(context.Context, int64, []int64) error
	UpdatePassword(ctx context.Context, userID int64, passwordHash string, passwordHistory []string, passwordChangedAt time.Time) error
	UpdateLockedUntil(ctx context.Context, userID int64, lockedUntil *time.Time) error
	DeleteAccount(context.Context, int64) error
}

// AccountUsecase is a Account usecase.
type AccountUsecase struct {
	account       AccountRepo
	role          RoleRepo
	post          PostRepo
	dept          DeptRepo
	permission    PermissionRepo
	authz         AuthorizationService
	configuration ConfigurationRepo
	twoFactor     TwoFactorRepo
}

// NewAccountUsecase new a Account usecase.
func NewAccountUsecase(repo AccountRepo, roleRepo RoleRepo, postRepo PostRepo, deptRepo DeptRepo, permissionRepo PermissionRepo, authzService AuthorizationService, configurationRepo ConfigurationRepo, twoFactorRepo TwoFactorRepo) *AccountUsecase {
	return &AccountUsecase{
		account:       repo,
		role:          roleRepo,
		post:          postRepo,
		dept:          deptRepo,
		permission:    permissionRepo,
		authz:         authzService,
		configuration: configurationRepo,
		twoFactor:     twoFactorRepo,
	}
}

const (
	defaultPasswordMinLength    = 8
	defaultPasswordHistoryCount = 5
	defaultPasswordMaxAgeDays   = 90
	defaultPasswordReminderDays = 14
)

type passwordPolicy struct {
	MinLength      int
	RequireSpecial bool
	HistoryCount   int
	MaxAgeDays     int
	ReminderDays   int
}

func defaultPasswordPolicy() passwordPolicy {
	return passwordPolicy{
		MinLength:    defaultPasswordMinLength,
		HistoryCount: defaultPasswordHistoryCount,
		MaxAgeDays:   defaultPasswordMaxAgeDays,
		ReminderDays: defaultPasswordReminderDays,
	}
}

func effectiveConfigurationValue(config *ent.Configuration) string {
	if config.ConfigValue != "" {
		return config.ConfigValue
	}
	return config.DefaultValue
}

func (uc *AccountUsecase) passwordPolicy(ctx context.Context, tenantID int64) (passwordPolicy, error) {
	policy := defaultPasswordPolicy()
	if uc.configuration == nil {
		return policy, nil
	}

	configs, err := uc.configuration.FindByGroup(ctx, tenantID, ConfigurationGroupSecurity)
	if err != nil {
		return passwordPolicy{}, err
	}
	values := make(map[string]string, len(configs))
	for _, config := range configs {
		values[config.Key] = effectiveConfigurationValue(config)
	}

	policy.MinLength = passwordPolicyInt(values[ConfigSecurityPasswordMinLength], defaultPasswordMinLength, 6, 128)
	policy.HistoryCount = passwordPolicyInt(values[ConfigSecurityPasswordHistoryCount], defaultPasswordHistoryCount, 0, 24)
	policy.MaxAgeDays = passwordPolicyInt(values[ConfigSecurityPasswordMaxAgeDays], defaultPasswordMaxAgeDays, 0, 3650)
	policy.ReminderDays = passwordPolicyInt(values[ConfigSecurityPasswordReminderDays], defaultPasswordReminderDays, 0, 365)
	if policy.MaxAgeDays > 0 && policy.ReminderDays > policy.MaxAgeDays {
		policy.ReminderDays = policy.MaxAgeDays
	}
	if value, ok := values[ConfigSecurityPasswordRequireSpecial]; ok {
		if parsed, parseErr := strconv.ParseBool(value); parseErr == nil {
			policy.RequireSpecial = parsed
		}
	}
	return policy, nil
}

func passwordPolicyInt(value string, fallback, minValue, maxValue int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < minValue || parsed > maxValue {
		return fallback
	}
	return parsed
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
		IsSuper:   po.IsSuper,
		CreatedAt: timestamppb.New(po.CreatedAt),
		UpdatedAt: timestamppb.New(po.UpdatedAt),
	}
	if po.LastActiveAt != nil {
		acc.LastActiveAt = timestamppb.New(*po.LastActiveAt)
	}
	if po.LockedUntil != nil {
		acc.LockedUntil = timestamppb.New(*po.LockedUntil)
	}
	return acc
}

func uniqueInt64s(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		result = append(result, id)
	}
	return result
}

func (uc *AccountUsecase) attachAccountBindings(ctx context.Context, acc *v1.Account) *v1.Account {
	if acc == nil || acc.Id == 0 {
		return acc
	}
	if roleIDs, err := uc.authz.GetUserRoles(ctx, acc.Id); err == nil {
		acc.RoleIds = roleIDs
	} else {
		slog.Warn(fmt.Sprintf("Failed to attach account roles: %v", err))
	}
	if postIDs, err := uc.account.GetAccountPostIDs(ctx, acc.Id); err == nil {
		acc.PostIds = postIDs
	} else {
		slog.Warn(fmt.Sprintf("Failed to attach account posts: %v", err))
	}
	return acc
}

func (uc *AccountUsecase) validateRoleIDs(ctx context.Context, roleIDs []int64) ([]int64, error) {
	roleIDs = uniqueInt64s(roleIDs)
	if len(roleIDs) == 0 {
		return roleIDs, nil
	}
	roles, err := uc.role.FindByIDs(ctx, roleIDs)
	if err != nil {
		return nil, err
	}
	if len(roles) != len(roleIDs) {
		return nil, errors.NotFound("ROLE", "部分角色不存在")
	}
	return roleIDs, nil
}

func (uc *AccountUsecase) validatePostIDs(ctx context.Context, postIDs []int64) ([]int64, error) {
	postIDs = uniqueInt64s(postIDs)
	if len(postIDs) == 0 {
		return postIDs, nil
	}
	posts, err := uc.post.FindByIDs(ctx, postIDs)
	if err != nil {
		return nil, err
	}
	if len(posts) != len(postIDs) {
		return nil, errors.NotFound("POST", "部分岗位不存在")
	}
	return postIDs, nil
}

func (uc *AccountUsecase) validateDeptID(ctx context.Context, deptID int64) error {
	if deptID == 0 {
		return nil
	}
	// 部门仓储按可信租户查询，账号不能通过提交其他租户的 ID 建立跨租户关联。
	_, err := uc.dept.FindByID(ctx, deptID)
	return err
}

func (uc *AccountUsecase) syncAccountRoles(ctx context.Context, accountID int64, roleIDs []int64) error {
	roleIDs, err := uc.validateRoleIDs(ctx, roleIDs)
	if err != nil {
		return err
	}

	existing, err := uc.authz.GetUserRoles(ctx, accountID)
	if err != nil {
		return err
	}

	existSet := make(map[int64]bool)
	for _, id := range existing {
		existSet[id] = true
	}
	newSet := make(map[int64]bool)
	for _, id := range roleIDs {
		newSet[id] = true
	}

	for _, id := range roleIDs {
		if !existSet[id] {
			if err := uc.authz.AssignRole(ctx, accountID, id); err != nil {
				return err
			}
		}
	}

	for _, id := range existing {
		if !newSet[id] {
			if err := uc.authz.RevokeRole(ctx, accountID, id); err != nil {
				return err
			}
		}
	}

	return nil
}

func (uc *AccountUsecase) syncAccountPosts(ctx context.Context, accountID int64, postIDs []int64) error {
	postIDs, err := uc.validatePostIDs(ctx, postIDs)
	if err != nil {
		return err
	}
	return uc.account.SyncAccountPosts(ctx, accountID, postIDs)
}

func (uc *AccountUsecase) rollbackCreatedAccount(ctx context.Context, accountID int64) {
	if err := uc.authz.DeleteUserPolicies(ctx, accountID); err != nil {
		slog.Error(fmt.Sprintf("Failed to rollback account policies: %v", err))
	}
	if err := uc.account.DeleteAccount(ctx, accountID); err != nil {
		slog.Error(fmt.Sprintf("Failed to rollback account creation: %v", err))
	}
}

// CreateAccount creates a new Account user with complete business logic.
// It performs permission checks, password hashing, and account creation.
func (uc *AccountUsecase) CreateAccount(ctx context.Context, req *v1.CreateAccountRequest) (*v1.Account, error) {
	// 超级管理员是系统保留身份，账号管理权限不能用于创建绕过授权的账号。
	if req.IsSuper {
		return nil, errors.Forbidden("ACCOUNT_SUPERUSER_READONLY", "超级管理员只能通过初始化或受控运维创建")
	}
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	if err := uc.validateDeptID(ctx, req.DeptId); err != nil {
		return nil, err
	}
	policy, err := uc.passwordPolicy(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	// 1. 密码校验与哈希
	if req.Password == "" {
		return nil, errors.BadRequest("PASSWORD_REQUIRED", "密码不能为空")
	}
	if err := validatePasswordComplexity(req.Password, policy); err != nil {
		return nil, err
	}
	hashedPassword, err := uc.HashPassword(req.Password)
	if err != nil {
		return nil, errors.InternalServer("ACCOUNT", "密码加密失败")
	}

	roleIDs, err := uc.validateRoleIDs(ctx, req.RoleIds)
	if err != nil {
		return nil, err
	}
	postIDs, err := uc.validatePostIDs(ctx, req.PostIds)
	if err != nil {
		return nil, err
	}

	passwordChangedAt := time.Now()
	accountCreate := &ent.Account{
		TenantID:          tenantID,
		DeptID:            req.DeptId,
		RealName:          req.RealName,
		Username:          req.Username,
		PasswordHash:      hashedPassword,
		PasswordChangedAt: &passwordChangedAt,
		Avatar:            req.Avatar,
		Sex:               int(req.Sex),
		Email:             req.Email,
		Mobile:            req.Mobile,
		Remark:            req.Remark,
		Status:            int(req.Status),
		Name:              req.Name,
	}

	// 4. 创建账户
	created, err := uc.account.CreateAccount(ctx, accountCreate)
	if err != nil {
		if isAccountUsernameConstraintError(err) {
			return nil, ErrAccountUsernameExists
		}
		return nil, err
	}

	if req.RoleIds != nil {
		if err := uc.syncAccountRoles(ctx, created.ID, roleIDs); err != nil {
			uc.rollbackCreatedAccount(ctx, created.ID)
			return nil, err
		}
	}
	if req.PostIds != nil {
		if err := uc.account.SyncAccountPosts(ctx, created.ID, postIDs); err != nil {
			uc.rollbackCreatedAccount(ctx, created.ID)
			return nil, err
		}
	}

	// 6. 转换为 proto 类型返回
	return uc.attachAccountBindings(ctx, convertAccount(created)), nil
}

// GetProfile returns the profile of the currently logged-in account.
func (uc *AccountUsecase) GetProfile(ctx context.Context, req *emptypb.Empty) (*v1.Account, error) {
	actor, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	account, err := uc.account.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	profile := uc.attachAccountBindings(ctx, convertAccount(account))
	profile.IsSuper = actor.IsSuper && account.IsSuper
	if uc.twoFactor != nil {
		if enabled, err := uc.twoFactor.Is2FAEnabled(ctx, account.ID); err == nil {
			profile.TotpEnabled = enabled
		}
	}
	return profile, nil
}

// UnlockAccount clears an account's lockout state within the current tenant scope.
func (uc *AccountUsecase) UnlockAccount(ctx context.Context, req *v1.UnlockAccountByAdminRequest) (*emptypb.Empty, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	if req.GetId() <= 0 {
		return nil, errors.BadRequest("INVALID_ACCOUNT_ID", "无效的账号 ID")
	}
	account, err := uc.account.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := uc.account.UpdateLockedUntil(ctx, account.ID, nil); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// GetAccount retrieves an account by ID.
func (uc *AccountUsecase) GetAccount(ctx context.Context, req *v1.GetAccountRequest) (*v1.Account, error) {
	account, err := uc.account.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return uc.attachAccountBindings(ctx, convertAccount(account)), nil
}

// UpdateAccount updates an existing account.
func (uc *AccountUsecase) UpdateAccount(ctx context.Context, req *v1.Account) (*v1.Account, error) {
	existing, err := uc.account.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if req.IsSuper != existing.IsSuper {
		return nil, errors.Forbidden("ACCOUNT_SUPERUSER_READONLY", "超级管理员身份不能通过账号接口修改")
	}
	if req.TenantId != existing.TenantID {
		return nil, errors.Forbidden("ACCOUNT_TENANT_READONLY", "账号不能通过更新接口变更租户")
	}
	if existing.IsSuper {
		// 资料页复用更新接口；仅允许本人维护，避免其他账号通过改绑邮箱等方式接管内置账号。
		claims, _ := authn.FromContext(ctx)
		if claims.SubjectType != authn.SubjectUser || claims.UserID != existing.ID {
			return nil, errors.Forbidden("ACCOUNT_SUPERUSER_PROTECTED", "内置超级管理员的资料只能由本人修改")
		}
		if req.Status != 1 {
			return nil, errors.Forbidden("ACCOUNT_SUPERUSER_PROTECTED", "内置超级管理员不能禁用")
		}
	}

	if err := uc.validateDeptID(ctx, req.DeptId); err != nil {
		return nil, err
	}
	var roleIDs []int64
	if req.RoleIds != nil {
		roleIDs, err = uc.validateRoleIDs(ctx, req.RoleIds)
		if err != nil {
			return nil, err
		}
	}
	var postIDs []int64
	if req.PostIds != nil {
		postIDs, err = uc.validatePostIDs(ctx, req.PostIds)
		if err != nil {
			return nil, err
		}
	}

	accountUpdate := &ent.Account{
		ID:       req.Id,
		TenantID: existing.TenantID,
		DeptID:   req.DeptId,
		RealName: req.RealName,
		Username: req.Username,
		// PasswordHash 不在此处设置，密码修改需通过专门接口
		Avatar:  req.Avatar,
		Sex:     int(req.Sex),
		Email:   req.Email,
		Mobile:  req.Mobile,
		Remark:  req.Remark,
		Status:  int(req.Status),
		Name:    req.Name,
		IsSuper: existing.IsSuper,
	}

	updated, err := uc.account.UpdateAccount(ctx, accountUpdate)
	if err != nil {
		if isAccountUsernameConstraintError(err) {
			return nil, ErrAccountUsernameExists
		}
		return nil, err
	}
	if req.RoleIds != nil {
		if err := uc.syncAccountRoles(ctx, updated.ID, roleIDs); err != nil {
			return nil, err
		}
	}
	if req.PostIds != nil {
		if err := uc.account.SyncAccountPosts(ctx, updated.ID, postIDs); err != nil {
			return nil, err
		}
	}
	return uc.attachAccountBindings(ctx, convertAccount(updated)), nil
}

func isAccountUsernameConstraintError(err error) bool {
	return ent.IsConstraintError(err) && strings.Contains(err.Error(), "account_username_key")
}

// DeleteAccount deletes an account by ID.
func (uc *AccountUsecase) DeleteAccount(ctx context.Context, req *v1.DeleteAccountRequest) (*emptypb.Empty, error) {
	existing, err := uc.account.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	// 必须在清理角色和岗位关系之前拒绝删除，保证失败请求不损坏内置账号。
	if existing.IsSuper {
		return nil, errors.Forbidden("ACCOUNT_SUPERUSER_PROTECTED", "内置超级管理员不能删除")
	}
	// Casbin cleanup first (idempotent, can retry)
	if err := uc.authz.DeleteUserPolicies(ctx, req.Id); err != nil {
		return nil, fmt.Errorf("clean casbin policies for user %d: %w", req.Id, err)
	}
	// DB delete second (if fails, Casbin is already clean — log but return error)
	if err := uc.account.DeleteAccount(ctx, req.Id); err != nil {
		slog.Error(fmt.Sprintf("casbin cleaned but DB delete failed for user %d: %v", req.Id, err))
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

	accounts, total, err := uc.account.ListAccounts(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListPage(req.Page),
		ListPageSize(req.PageSize),
	)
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

// ListContacts 返回当前租户启用状态的联系人公开信息，避免普通用户发起聊天时依赖管理端 account/list 权限。
func (uc *AccountUsecase) ListContacts(ctx context.Context, req *v1.ListContactsRequest) (*v1.ListContactsResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}

	page := req.GetPage()
	if page <= 0 {
		page = 1
	}
	pageSize := req.GetPageSize()
	if pageSize <= 0 {
		pageSize = 200
	}
	if pageSize > 500 {
		pageSize = 500
	}

	accounts, total, err := uc.account.ListAccounts(ctx,
		ListPage(page),
		ListPageSize(pageSize),
	)
	if err != nil {
		return nil, err
	}

	kw := strings.ToLower(strings.TrimSpace(req.GetKeyword()))
	items := make([]*v1.Contact, 0, len(accounts))
	for _, acc := range accounts {
		if acc.Status != 1 {
			continue
		}
		if kw != "" &&
			!strings.Contains(strings.ToLower(acc.Username), kw) &&
			!strings.Contains(strings.ToLower(acc.Name), kw) &&
			!strings.Contains(strings.ToLower(acc.RealName), kw) {
			continue
		}
		items = append(items, &v1.Contact{
			Id:       acc.ID,
			Username: acc.Username,
			Name:     acc.Name,
			RealName: acc.RealName,
			Avatar:   acc.Avatar,
		})
	}
	if kw != "" {
		total = len(items)
	}
	return &v1.ListContactsResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

// AssignRoles assigns roles to an account using diff-sync mode.
func (uc *AccountUsecase) AssignRoles(ctx context.Context, req *v1.AssignRolesRequest) (*emptypb.Empty, error) {
	if _, err := uc.account.FindByID(ctx, req.AccountId); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, uc.syncAccountRoles(ctx, req.AccountId, req.RoleIds)
}

// GetAccountRoles retrieves roles assigned to an account.
func (uc *AccountUsecase) GetAccountRoles(ctx context.Context, req *v1.GetAccountRolesRequest) (*v1.ListRolesResponse, error) {
	// Verify account exists
	if _, err := uc.account.FindByID(ctx, req.AccountId); err != nil {
		return nil, err
	}

	// Get roles from authz engine
	roleIDs, err := uc.authz.GetUserRoles(ctx, req.AccountId)
	if err != nil {
		return nil, err
	}

	roles, err := uc.role.FindByIDs(ctx, roleIDs)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Role, 0, len(roles))
	for _, role := range roles {
		items = append(items, ConvertRole(role))
	}

	return &v1.ListRolesResponse{Items: items}, nil
}

// GetAccess returns the access information for the current account.
func (uc *AccountUsecase) GetAccess(ctx context.Context, req *emptypb.Empty) (*v1.AccountAccess, error) {
	actor, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	current, err := uc.account.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}

	if actor.IsSuper && current.IsSuper {
		return uc.getSuperAccess(ctx)
	}

	roleIDs, err := uc.authz.GetUserRoles(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}

	roles, err := uc.role.FindByIDs(ctx, roleIDs)
	if err != nil {
		return nil, err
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
		return nil, err
	}

	permissions, err := uc.permission.FindByCodes(ctx, actions)
	if err != nil {
		return nil, err
	}
	return &v1.AccountAccess{
		Permissions: enabledPermissionCodes(permissions),
		Roles:       roleSummaries,
	}, nil
}

func (uc *AccountUsecase) getSuperAccess(ctx context.Context) (*v1.AccountAccess, error) {
	permissions, err := uc.listEnabledPermissionValues(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.AccountAccess{
		Permissions: permissions,
		Roles:       []*v1.RoleSummary{{Id: 0, Name: "Super User", Code: "super"}},
	}, nil
}

func (uc *AccountUsecase) listEnabledPermissionValues(ctx context.Context) ([]string, error) {
	perms, err := uc.permission.ListPermissions(ctx, ListPageSize(0))
	if err != nil {
		return nil, err
	}
	return enabledPermissionCodes(perms), nil
}

func enabledPermissionCodes(perms []*ent.Permission) []string {
	values := make([]string, 0, len(perms))
	for _, perm := range perms {
		if perm.Status == PermissionStatusEnabled {
			values = append(values, perm.Code)
		}
	}
	return values
}

// GetUserActions retrieves the action permissions for a user.
func (uc *AccountUsecase) GetUserActions(ctx context.Context, userID int64) ([]string, error) {
	return uc.authz.GetUserActions(ctx, userID)
}

// ChangePassword changes a user's password with history and complexity validation.
// It checks the effective tenant history window to prevent reuse.
func (uc *AccountUsecase) ChangePasswordFromProto(ctx context.Context, req *v1.ChangePasswordRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID
	if userID == 0 {
		return nil, authn.ErrUnauthorized
	}
	if err := uc.ChangePassword(ctx, userID, req.GetOldPassword(), req.GetNewPassword()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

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
	policy, err := uc.passwordPolicy(ctx, acct.TenantID)
	if err != nil {
		return err
	}

	// 3. Reject the current password and check the configured password history.
	if uc.VerifyPassword(newPassword, acct.PasswordHash) {
		return errors.BadRequest("PASSWORD_REUSE", "新密码不能与当前密码相同")
	}
	historyToCheck := acct.PasswordHistory
	if len(historyToCheck) > policy.HistoryCount {
		historyToCheck = historyToCheck[:policy.HistoryCount]
	}
	for _, historicalHash := range historyToCheck {
		if uc.VerifyPassword(newPassword, historicalHash) {
			return errors.BadRequest("PASSWORD_REUSE", "新密码与近期使用过的密码相同")
		}
	}

	// 4. Validate password complexity
	if err := validatePasswordComplexity(newPassword, policy); err != nil {
		return err
	}

	// 5. Hash new password
	newHash, err := uc.HashPassword(newPassword)
	if err != nil {
		return errors.InternalServer("HASH_FAILED", "密码加密失败")
	}

	// 6. Update password history using the effective tenant policy.
	history := append([]string{acct.PasswordHash}, acct.PasswordHistory...)
	if len(history) > policy.HistoryCount {
		history = history[:policy.HistoryCount]
	}

	// 7. Update password
	return uc.account.UpdatePassword(ctx, userID, newHash, history, time.Now())
}

// GetPasswordPolicyStatus returns the effective policy and current account password age.
func (uc *AccountUsecase) GetPasswordPolicyStatus(ctx context.Context, _ *emptypb.Empty) (*v1.PasswordPolicyStatus, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID
	if userID == 0 {
		return nil, authn.ErrUnauthorized
	}
	acct, err := uc.account.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	policy, err := uc.passwordPolicy(ctx, acct.TenantID)
	if err != nil {
		return nil, err
	}

	changedAt := acct.CreatedAt
	if acct.PasswordChangedAt != nil {
		changedAt = *acct.PasswordChangedAt
	}
	status := &v1.PasswordPolicyStatus{
		ChangedAt:      timestamppb.New(changedAt),
		MinLength:      int32(policy.MinLength),
		RequireSpecial: policy.RequireSpecial,
		HistoryCount:   int32(policy.HistoryCount),
		MaxAgeDays:     int32(policy.MaxAgeDays),
		ReminderDays:   int32(policy.ReminderDays),
	}
	if policy.MaxAgeDays == 0 {
		return status, nil
	}

	expiresAt := changedAt.AddDate(0, 0, policy.MaxAgeDays)
	status.ExpiresAt = timestamppb.New(expiresAt)
	remaining := time.Until(expiresAt)
	if remaining <= 0 {
		status.Expired = true
		return status, nil
	}
	status.DaysRemaining = int32((remaining + 24*time.Hour - 1) / (24 * time.Hour))
	status.ExpiringSoon = status.DaysRemaining <= int32(policy.ReminderDays)
	return status, nil
}

// validatePasswordComplexity checks password meets the effective tenant requirements.
func validatePasswordComplexity(password string, policy passwordPolicy) error {
	if utf8.RuneCountInString(password) < policy.MinLength {
		return errors.BadRequest("PASSWORD_TOO_SHORT", fmt.Sprintf("密码长度至少%d位", policy.MinLength))
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, c := range password {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
			hasLower = true
		case unicode.IsDigit(c):
			hasDigit = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			hasSpecial = true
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
	if policy.RequireSpecial && !hasSpecial {
		return errors.BadRequest("PASSWORD_NO_SPECIAL", "密码需包含特殊字符")
	}
	return nil
}
