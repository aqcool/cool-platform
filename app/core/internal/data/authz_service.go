package data

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzCasbin "github.com/aqcool/cool-platform/pkg/authz/casbin"
	"github.com/aqcool/cool-platform/pkg/middleware"
	stdcasbin "github.com/casbin/casbin/v3"
	kratosErrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/redis/go-redis/v9"
)

// 确保实现 biz.AuthorizationService 接口
var _ biz.AuthorizationService = (*casbinAuthzService)(nil)

var _ pkgAuthz.Service = (*casbinAuthzService)(nil)

// casbinAuthzService 是 biz.AuthorizationService 的 Casbin 实现。
// 租户内的角色关系和权限码授权由共享的 Casbin 策略维护。
type casbinAuthzService struct {
	runtime  *authzCasbin.Runtime
	enforcer *stdcasbin.SyncedEnforcer
	log      *slog.Logger
}

// newCasbinAuthz 创建 Casbin 授权服务。
// ent-adapter 用独立连接池管理 casbin_rules 表（与项目 ent 共用同一数据库）。
func newCasbinAuthz(driver, source string, policyChecker *pkgAuthz.PolicyChecker, redisClient *redis.Client, logger *slog.Logger) (*casbinAuthzService, error) {
	runtime, err := authzCasbin.New(authzCasbin.Config{
		Driver:         driver,
		Source:         source,
		Redis:          redisClient,
		PolicyChecker:  policyChecker,
		Logger:         logger,
		LogModule:      "core.authz.casbin",
		RequireWatcher: true,
	})
	if err != nil {
		return nil, err
	}

	return &casbinAuthzService{
		runtime:  runtime,
		enforcer: runtime.Enforcer(),
		log:      logger.With("module", "core.authz.casbin"),
	}, nil
}

// Close releases the authorization runtime resources.
func (s *casbinAuthzService) Close() {
	s.runtime.Close()
}

func (s *casbinAuthzService) Authorize(_ context.Context, request pkgAuthz.Request) (bool, error) {
	if request.Permission == "" {
		return false, nil
	}
	dom, ok := authzCasbin.TenantDomain(request.Claims.TenantID)
	if !ok {
		return false, nil
	}
	switch request.Claims.SubjectType {
	case authn.SubjectAPIKey, authn.SubjectOAuthClient:
		return pkgAuthz.ClaimsGrantPermission(request.Claims, request.Permission), nil
	case authn.SubjectService:
		return false, nil
	case authn.SubjectUser:
	default:
		return false, nil
	}
	subject := authzCasbin.ClaimsSubject(request.Claims)
	if subject == "" {
		return false, nil
	}
	if s == nil || s.enforcer == nil {
		return false, fmt.Errorf("casbin authorizer is not initialized")
	}
	if request.Claims.IsSuper {
		return true, nil
	}

	lock := s.enforcer.GetLock()
	lock.RLock()
	defer lock.RUnlock()

	roles, err := s.enforcer.Enforcer.GetRolesForUser(subject, dom)
	if err != nil {
		return false, fmt.Errorf("get direct roles for user: %w", err)
	}
	for _, role := range roles {
		allowed, err := s.enforcer.Enforcer.Enforce(
			stdcasbin.NewEnforceContext("2"),
			role,
			dom,
			authzCasbin.ActionResource(request.Permission),
			"execute",
			request.ClientIP,
			false,
		)
		if err != nil {
			return false, err
		}
		if allowed {
			return true, nil
		}
	}
	return false, nil
}

// ==================== 角色管理 ====================

func domainFromCtx(ctx context.Context) (string, error) {
	dom, ok := authzCasbin.TenantDomain(middleware.GetTenantIDFromContext(ctx))
	if !ok {
		return "", kratosErrors.Forbidden("TENANT_REQUIRED", "缺少租户身份信息")
	}
	return dom, nil
}

func (s *casbinAuthzService) SetRoleParent(ctx context.Context, roleID, oldParentID, newParentID int64) error {
	dom, err := domainFromCtx(ctx)
	if err != nil {
		return err
	}
	roleKey := authzCasbin.RoleSubject(roleID)
	removedOld := false
	if oldParentID > 0 {
		removedOld, err = s.enforcer.RemoveNamedGroupingPolicy(
			authzCasbin.RoleHierarchyDefinition,
			roleKey,
			authzCasbin.RoleSubject(oldParentID),
			dom,
		)
		if err != nil {
			return fmt.Errorf("delete parent role: %w", err)
		}
	}
	if newParentID <= 0 {
		return nil
	}
	if _, err := s.enforcer.AddNamedGroupingPolicy(
		authzCasbin.RoleHierarchyDefinition,
		roleKey,
		authzCasbin.RoleSubject(newParentID),
		dom,
	); err != nil {
		if removedOld {
			if _, rollbackErr := s.enforcer.AddNamedGroupingPolicy(
				authzCasbin.RoleHierarchyDefinition,
				roleKey,
				authzCasbin.RoleSubject(oldParentID),
				dom,
			); rollbackErr != nil {
				return fmt.Errorf("add parent role: %w (restore previous parent: %v)", err, rollbackErr)
			}
		}
		return fmt.Errorf("add parent role: %w", err)
	}
	return nil
}

func (s *casbinAuthzService) DeleteRole(ctx context.Context, roleID int64) error {
	dom, err := domainFromCtx(ctx)
	if err != nil {
		return err
	}
	roleKey := authzCasbin.RoleSubject(roleID)

	// p2 只保存角色权限；用户成员边只按 g 的角色列删除，不能按左侧裸 ID
	// 删除，否则删除角色 N 会误删用户 N 的全部角色成员关系。
	if _, err := s.enforcer.RemoveFilteredNamedPolicy("p2", 0, roleKey, dom); err != nil {
		return fmt.Errorf("delete role action policies: %w", err)
	}

	if _, err := s.enforcer.RemoveFilteredGroupingPolicy(1, roleKey, dom); err != nil {
		return fmt.Errorf("delete role membership policies: %w", err)
	}

	if _, err := s.enforcer.RemoveFilteredNamedGroupingPolicy(
		authzCasbin.RoleHierarchyDefinition,
		0,
		roleKey,
		"",
		dom,
	); err != nil {
		return fmt.Errorf("delete child role hierarchy policies: %w", err)
	}
	if _, err := s.enforcer.RemoveFilteredNamedGroupingPolicy(
		authzCasbin.RoleHierarchyDefinition,
		1,
		roleKey,
		dom,
	); err != nil {
		return fmt.Errorf("delete parent role hierarchy policies: %w", err)
	}

	return nil
}

func (s *casbinAuthzService) AssignRole(ctx context.Context, userID, roleID int64) error {
	dom, err := domainFromCtx(ctx)
	if err != nil {
		return err
	}
	_, err = s.enforcer.AddRoleForUser(
		authzCasbin.UserSubject(userID),
		authzCasbin.RoleSubject(roleID),
		dom,
	)
	return err
}

func (s *casbinAuthzService) RevokeRole(ctx context.Context, userID, roleID int64) error {
	dom, err := domainFromCtx(ctx)
	if err != nil {
		return err
	}
	_, err = s.enforcer.DeleteRoleForUser(
		authzCasbin.UserSubject(userID),
		authzCasbin.RoleSubject(roleID),
		dom,
	)
	return err
}

func (s *casbinAuthzService) GetUserRoles(ctx context.Context, userID int64) ([]int64, error) {
	dom, err := domainFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	lock := s.enforcer.GetLock()
	lock.RLock()
	defer lock.RUnlock()
	roles, err := s.enforcer.Enforcer.GetRolesForUser(authzCasbin.UserSubject(userID), dom)
	if err != nil {
		return nil, fmt.Errorf("get assigned roles: %w", err)
	}

	ids := make([]int64, 0, len(roles))
	for _, r := range roles {
		if id, ok := parseInt64(r); ok {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (s *casbinAuthzService) ListRoleMembers(ctx context.Context, roleID int64) ([]int64, error) {
	dom, err := domainFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	lock := s.enforcer.GetLock()
	lock.RLock()
	defer lock.RUnlock()
	users, err := s.enforcer.Enforcer.GetUsersForRole(authzCasbin.RoleSubject(roleID), dom)
	if err != nil {
		return nil, fmt.Errorf("get users for role: %w", err)
	}

	ids := make([]int64, 0, len(users))
	for _, u := range users {
		if id, ok := parseInt64(u); ok {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// ==================== Action 权限 ====================

func (s *casbinAuthzService) BatchWriteActionPermissions(ctx context.Context, roleID int64, writes, deletes []string) error {
	roleKey := authzCasbin.RoleSubject(roleID)
	dom, err := domainFromCtx(ctx)
	if err != nil {
		return err
	}

	addRules := make([][]string, 0, len(writes))
	for _, code := range writes {
		addRules = append(addRules, []string{roleKey, dom, authzCasbin.ActionResource(code), "execute"})
	}

	removeRules := make([][]string, 0, len(deletes))
	for _, code := range deletes {
		removeRules = append(removeRules, []string{roleKey, dom, authzCasbin.ActionResource(code), "execute"})
	}

	if len(addRules) > 0 {
		ok, err := s.enforcer.AddNamedPolicies("p2", addRules)
		if err != nil {
			return fmt.Errorf("batch add action policies: %w", err)
		}
		if !ok {
			s.log.Warn("some action policies already existed")
		}
	}

	if len(removeRules) > 0 {
		ok, err := s.enforcer.RemoveNamedPolicies("p2", removeRules)
		if err != nil {
			return fmt.Errorf("batch remove action policies: %w", err)
		}
		if !ok {
			s.log.Warn("some action policies did not exist")
		}
	}

	return nil
}

func (s *casbinAuthzService) GetUserActions(ctx context.Context, userID int64) ([]string, error) {
	dom, err := domainFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	lock := s.enforcer.GetLock()
	lock.RLock()
	defer lock.RUnlock()

	roles, err := effectiveRoleSubjects(s.enforcer.Enforcer, authzCasbin.UserSubject(userID), dom)
	if err != nil {
		return nil, fmt.Errorf("get effective roles: %w", err)
	}

	seen := make(map[string]struct{})
	codes := make([]string, 0)
	for _, role := range roles {
		permissions, err := roleActionPolicies(s.enforcer.Enforcer, role, dom)
		if err != nil {
			return nil, fmt.Errorf("get permissions for role %s: %w", role, err)
		}
		for _, permission := range permissions {
			if len(permission) < 3 {
				continue
			}
			code := permission[2]
			if _, exists := seen[code]; !exists {
				seen[code] = struct{}{}
				codes = append(codes, code)
			}
		}
	}
	return codes, nil
}

// roleActionPolicies 读取角色在指定域下直接授予的 p2 动作策略。
// Casbin v3 的 GetNamedPermissionsForUser 会固定用 "p" 断言解析主体字段位置，
// 而本模型只定义了 p2，直接调用会在 model["p"]["p"] 上空指针 panic，因此按 p2 的字段顺序（sub, dom, obj, act）过滤。
// 调用方必须已持有 enforcer 读锁，这里使用未加锁的底层 Enforcer，避免重复加读锁在有写锁等待时死锁。
func roleActionPolicies(enforcer *stdcasbin.Enforcer, roleSubject, dom string) ([][]string, error) {
	return enforcer.GetFilteredNamedPolicy("p2", 0, roleSubject, dom)
}

func (s *casbinAuthzService) GetRoleActions(ctx context.Context, roleID int64) ([]string, error) {
	dom, err := domainFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	lock := s.enforcer.GetLock()
	lock.RLock()
	defer lock.RUnlock()
	policies, err := roleActionPolicies(s.enforcer.Enforcer, authzCasbin.RoleSubject(roleID), dom)
	if err != nil {
		return nil, fmt.Errorf("get role policies: %w", err)
	}

	seen := make(map[string]struct{})
	codes := make([]string, 0, len(policies))
	for _, p := range policies {
		if len(p) < 3 {
			continue
		}
		code := p[2]
		if _, exists := seen[code]; !exists {
			seen[code] = struct{}{}
			codes = append(codes, code)
		}
	}
	return codes, nil
}

func (s *casbinAuthzService) RenameActionResource(_ context.Context, oldCode, newCode string) error {
	oldResource := authzCasbin.ActionResource(oldCode)
	newResource := authzCasbin.ActionResource(newCode)
	if oldCode == newCode {
		return nil
	}

	oldPolicies, err := s.enforcer.GetFilteredNamedPolicy("p2", 2, oldResource)
	if err != nil {
		return err
	}
	newPolicies := make([][]string, len(oldPolicies))
	for i, policy := range oldPolicies {
		newPolicies[i] = append([]string(nil), policy...)
		newPolicies[i][2] = newResource
	}
	if len(oldPolicies) > 0 {
		if _, err := s.enforcer.UpdateNamedPolicies("p2", oldPolicies, newPolicies); err != nil {
			return err
		}
	}
	return nil
}

func (s *casbinAuthzService) DeleteActionResource(_ context.Context, code string) (*biz.ActionPolicySnapshot, error) {
	policies, err := s.enforcer.GetFilteredNamedPolicy("p2", 2, authzCasbin.ActionResource(code))
	if err != nil {
		return nil, err
	}
	snapshot := &biz.ActionPolicySnapshot{Policies: policies}
	if len(policies) == 0 {
		return snapshot, nil
	}
	_, err = s.enforcer.RemoveNamedPolicies("p2", policies)
	return snapshot, err
}

func (s *casbinAuthzService) RestoreActionResource(_ context.Context, snapshot *biz.ActionPolicySnapshot) error {
	if snapshot == nil || len(snapshot.Policies) == 0 {
		return nil
	}
	for _, policy := range snapshot.Policies {
		exists, err := s.enforcer.HasNamedPolicy("p2", policy)
		if err != nil {
			return fmt.Errorf("check action policy before restore: %w", err)
		}
		if exists {
			continue
		}
		if _, err := s.enforcer.AddNamedPolicy("p2", policy); err != nil {
			return fmt.Errorf("restore action policy: %w", err)
		}
	}
	return nil
}

func (s *casbinAuthzService) FindPermissionByPathMethod(ctx context.Context, path, method string) (string, bool, error) {
	return s.runtime.Permissions.FindPermissionByPathMethod(ctx, path, method)
}

// ==================== 用户策略清理 ====================

func (s *casbinAuthzService) DeleteUserPolicies(ctx context.Context, userID int64) error {
	dom, err := domainFromCtx(ctx)
	if err != nil {
		return err
	}
	userKey := authzCasbin.UserSubject(userID)

	// Remove all grouping policies where user is subject (user→role)
	if _, err := s.enforcer.RemoveFilteredGroupingPolicy(0, userKey, "", dom); err != nil {
		return fmt.Errorf("delete user grouping policies: %w", err)
	}

	return nil
}

// ==================== 内部辅助函数 ====================

func parseInt64(value string) (int64, bool) {
	id, err := strconv.ParseInt(value, 10, 64)
	return id, err == nil && id > 0
}

// effectiveRoleSubjects 必须在调用方持有 SyncedEnforcer 读锁时使用。默认 g 只返回
// 用户显式拥有的直接角色；角色的多层父级仅从 g4 展开，避免裸用户 ID 与角色 ID
// 在同一图中发生语义碰撞。
func effectiveRoleSubjects(enforcer *stdcasbin.Enforcer, user, domain string) ([]string, error) {
	directRoles, err := enforcer.GetRolesForUser(user, domain)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(directRoles))
	roles := make([]string, 0, len(directRoles))
	appendRole := func(role string) {
		if _, ok := parseInt64(role); !ok {
			return
		}
		if _, ok := seen[role]; ok {
			return
		}
		seen[role] = struct{}{}
		roles = append(roles, role)
	}
	for _, role := range directRoles {
		appendRole(role)
		inherited, err := enforcer.GetNamedImplicitRolesForUser(authzCasbin.RoleHierarchyDefinition, role, domain)
		if err != nil {
			return nil, err
		}
		for _, parent := range inherited {
			appendRole(parent)
		}
	}
	return roles, nil
}
