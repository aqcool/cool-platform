package casbin

import (
	"context"
	"fmt"

	stdcasbin "github.com/casbin/casbin/v3"

	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
)

// Authorizer executes shared subject/action/domain policies on a local runtime.
type Authorizer struct {
	runtime *Runtime
}

func NewAuthorizer(runtime *Runtime) *Authorizer {
	return &Authorizer{runtime: runtime}
}

func (a *Authorizer) Authorize(_ context.Context, request authz.Request) (bool, error) {
	if request.Permission == "" {
		return false, nil
	}
	// 每次授权都必须落入明确租户域；缺失租户时直接拒绝，避免策略跨租户匹配。
	domain, ok := TenantDomain(request.Claims.TenantID)
	if !ok {
		return false, nil
	}
	switch request.Claims.SubjectType {
	case authn.SubjectAPIKey, authn.SubjectOAuthClient:
		// 机器凭据只能由已验证凭据携带的精确 Scope（或 *）授权；Scope
		// 不命中时必须直接拒绝，不能落入历史 Casbin 主体记录。
		return authz.ClaimsGrantPermission(request.Claims, request.Permission), nil
	case authn.SubjectService:
		// 服务身份只用于显式 Authenticated 内部端点，不进入用户 RBAC 图。
		return false, nil
	case authn.SubjectUser:
		// 用户继续使用租户域内的 Casbin RBAC。
	default:
		return false, nil
	}
	subject := ClaimsSubject(request.Claims)
	if subject == "" {
		return false, nil
	}
	if a == nil || a.runtime == nil || a.runtime.Enforcer() == nil {
		return false, fmt.Errorf("casbin authorizer is not initialized")
	}
	if request.Claims.IsSuper {
		return true, nil
	}

	enforcer := a.runtime.Enforcer()
	lock := enforcer.GetLock()
	lock.RLock()
	defer lock.RUnlock()

	// g 只保存用户到直接角色的真实成员边。不能把用户直接交给 matcher：Casbin
	// RoleManager 会把同名节点视为天然相连，而用户 ID 与角色 ID 来自独立序列。
	roles, err := enforcer.Enforcer.GetRolesForUser(subject, domain)
	if err != nil {
		return false, fmt.Errorf("get direct roles for user: %w", err)
	}
	for _, role := range roles {
		// 已持有 SyncedEnforcer 的读锁，必须调用底层 Enforcer，避免递归 RLock
		// 在策略写入等待期间形成死锁。g4 在 matcher 中继续处理多层角色继承。
		allowed, err := enforcer.Enforcer.Enforce(
			stdcasbin.NewEnforceContext("2"),
			role,
			domain,
			ActionResource(request.Permission),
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

var _ authz.Authorizer = (*Authorizer)(nil)
