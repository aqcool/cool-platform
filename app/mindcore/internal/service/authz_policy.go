package service

import (
	"context"

	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
)

// authenticatedHTTPRoutes 仅登记明确按 UserID + TenantID 隔离的用户个人态接口；
// 所有管理面端点必须走 RBAC/Scope 授权，未登记端点由 Fail-Closed Fallback 拒绝。
var authenticatedHTTPRoutes = authz.NewRoutePolicy(
	[]string{
		// 个人收藏
		"/v1/favorite/set",
		"/v1/favorite/list",
		"/v1/favorite/detail",
		// 个人制品（/v1/artifact/backfill 属于管理维护端点，不在此列）
		"/v1/artifact/list",
		"/v1/artifact/versions",
		"/v1/artifact/delete",
		"/v1/artifact/download",
		// 知识库对象代理读取（业务层按 TenantID 前缀隔离）
		"/v1/knowledge/object",
		// 个人会话
		"/v1/session/create",
		"/v1/session/detail",
		"/v1/session/list",
		"/v1/session/delete",
		// 个人运行记录与最近编辑
		"/v1/agent/recently-edit",
		"/v1/agent-run/detail",
		"/v1/agent-run/list",
		// 个人工作流运行态控制与追踪
		"/v1/workflow/cancel-run",
		"/v1/workflow/pause-run",
		"/v1/workflow/resume-run",
		"/v1/workflow/run-trace",
		// 用户个人级插件 OAuth 授权态管理
		"/v1/oauth/status",
		"/v1/oauth/revoke",
		"/v1/oauth/save-token",
		"/v1/oauth/exchange",
		"/v1/oauth/confirm-info",
		"/v1/oauth/confirm",
	},
	nil,
)

// runtimeHTTPRoutes 为面向用户与外部集成（API Key / OAuth Client）的运行态入口；
// 若权限表配置了显式权限码则走 Authorized（同时校验 Scope/RBAC），否则放行已认证的租户主体，
// 并在业务层校验资源启用与外部发布态边界。
var runtimeHTTPRoutes = authz.NewRoutePolicy(
	[]string{
		"/v1/agent/chat",
		"/v1/agent/run",
		"/v1/workflow/run",
		"/v1/workflow/run-stream",
	},
	nil,
)

var runtimeAllowedSubjects = []authn.SubjectType{
	authn.SubjectUser,
	authn.SubjectAPIKey,
	authn.SubjectOAuthClient,
}

type mindcorePolicyResolver struct {
	base       authz.PolicyResolver
	permission authz.RoutePermissionResolver
}

func (r *mindcorePolicyResolver) Resolve(ctx context.Context, endpoint authz.Endpoint) (authz.EndpointPolicy, error) {
	if endpoint.Path != "" && runtimeHTTPRoutes.Matches(endpoint.Path) {
		if r.permission != nil {
			code, found, err := r.permission.FindPermissionByPathMethod(ctx, endpoint.Path, endpoint.Method)
			if err != nil {
				return authz.EndpointPolicy{}, err
			}
			if found && code != "" {
				return authz.EndpointPolicy{
					Access:     authz.Authorized,
					Tenant:     authz.TenantRequired,
					Permission: code,
					Subjects:   append([]authn.SubjectType(nil), runtimeAllowedSubjects...),
				}, nil
			}
		}
		return authz.EndpointPolicy{
			Access:   authz.Authenticated,
			Tenant:   authz.TenantRequired,
			Subjects: append([]authn.SubjectType(nil), runtimeAllowedSubjects...),
		}, nil
	}
	return r.base.Resolve(ctx, endpoint)
}

func NewAuthorizationPolicy(service authz.Service) authz.PolicyResolver {
	base := authz.NewEndpointPolicyResolver(authz.ResolverConfig{
		PublicHTTP:            authz.NewRoutePolicy([]string{"/v1/oauth/callback"}, nil),
		AuthenticatedHTTP:     authenticatedHTTPRoutes,
		PermissionResolver:    service,
		AuthenticatedSubjects: []authn.SubjectType{authn.SubjectUser},
		AuthorizedSubjects: []authn.SubjectType{
			authn.SubjectUser,
			authn.SubjectAPIKey,
			authn.SubjectOAuthClient,
		},
		AuthenticatedTenant: authz.TenantRequired,
		AuthorizedTenant:    authz.TenantRequired,
		// Fail-Closed：未在 Public/Authenticated/RBAC 权限表中登记的端点一律因缺少权限码被拒绝。
		Fallback: authz.EndpointPolicy{
			Access: authz.Authorized,
			Tenant: authz.TenantRequired,
			Subjects: []authn.SubjectType{
				authn.SubjectUser,
				authn.SubjectAPIKey,
				authn.SubjectOAuthClient,
			},
		},
	})
	return &mindcorePolicyResolver{
		base:       base,
		permission: service,
	}
}
