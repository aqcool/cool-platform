package service

import (
	"context"
	"testing"

	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
)

type stubAuthzService struct {
	authz.Service
	routes map[string]string
}

func (s stubAuthzService) FindPermissionByPathMethod(_ context.Context, path, method string) (string, bool, error) {
	code, ok := s.routes[method+" "+path]
	return code, ok, nil
}

func TestAuthorizationPolicy_FailClosedAndPersonalRoutes(t *testing.T) {
	resolver := NewAuthorizationPolicy(stubAuthzService{
		routes: map[string]string{
			"POST /v1/agent/create": "mindcore:agent:create",
		},
	})
	ctx := context.Background()

	// 1. 未登记路径必须进入 Fail-Closed Fallback（Authorized 且无权限码，校验必失败）
	for _, ep := range []authz.Endpoint{
		{Path: "/v1/unregistered/admin", Method: "POST"},
		{Path: "/v1/artifact/backfill", Method: "POST"},
		{Path: "/v1/integration/create", Method: "POST"},
	} {
		policy, err := resolver.Resolve(ctx, ep)
		if err != nil {
			t.Fatalf("resolve %s: unexpected error: %v", ep.Path, err)
		}
		if policy.Access != authz.Authorized {
			t.Fatalf("expected Fail-Closed Authorized for %s, got %v", ep.Path, policy.Access)
		}
		if policy.Permission != "" {
			t.Fatalf("expected empty permission for unregistered %s, got %q", ep.Path, policy.Permission)
		}
		if err := authz.ValidateEndpointPolicy(policy); err == nil {
			t.Fatalf("expected ValidateEndpointPolicy to reject unregistered %s", ep.Path)
		}
	}

	// 2. 个人态路由允许已认证用户主体（仅 SubjectUser + TenantRequired）
	for _, path := range []string{
		"/v1/favorite/list",
		"/v1/artifact/list",
		"/v1/artifact/download",
		"/v1/session/list",
		"/v1/agent/recently-edit",
		"/v1/agent-run/list",
		"/v1/workflow/run-trace",
	} {
		policy, err := resolver.Resolve(ctx, authz.Endpoint{Path: path, Method: "GET"})
		if err != nil {
			t.Fatalf("resolve %s: unexpected error: %v", path, err)
		}
		if policy.Access != authz.Authenticated {
			t.Fatalf("expected Authenticated for %s, got %v", path, policy.Access)
		}
		if policy.Tenant != authz.TenantRequired {
			t.Fatalf("expected TenantRequired for %s, got %v", path, policy.Tenant)
		}
		if !policy.AllowsSubject(authn.SubjectUser) || policy.AllowsSubject(authn.SubjectAPIKey) || policy.AllowsSubject(authn.SubjectOAuthClient) {
			t.Fatalf("expected %s to allow only SubjectUser, got %v", path, policy.Subjects)
		}
		if err := authz.ValidateEndpointPolicy(policy); err != nil {
			t.Fatalf("expected valid policy for %s, got %v", path, err)
		}
	}

	// 2.5 运行态接口允许 SubjectUser、SubjectAPIKey、SubjectOAuthClient
	for _, path := range []string{
		"/v1/agent/run",
		"/v1/agent/chat",
		"/v1/workflow/run",
		"/v1/workflow/run-stream",
	} {
		policy, err := resolver.Resolve(ctx, authz.Endpoint{Path: path, Method: "POST"})
		if err != nil {
			t.Fatalf("resolve %s: unexpected error: %v", path, err)
		}
		if policy.Access != authz.Authenticated {
			t.Fatalf("expected Authenticated for %s, got %v", path, policy.Access)
		}
		if policy.Tenant != authz.TenantRequired {
			t.Fatalf("expected TenantRequired for %s, got %v", path, policy.Tenant)
		}
		if !policy.AllowsSubject(authn.SubjectUser) || !policy.AllowsSubject(authn.SubjectAPIKey) || !policy.AllowsSubject(authn.SubjectOAuthClient) {
			t.Fatalf("expected %s to allow user/apikey/oauth_client, got %v", path, policy.Subjects)
		}
		if policy.AllowsSubject(authn.SubjectService) {
			t.Fatalf("expected %s not to allow service subject, got %v", path, policy.Subjects)
		}
		if err := authz.ValidateEndpointPolicy(policy); err != nil {
			t.Fatalf("expected valid policy for %s, got %v", path, err)
		}
	}

	// 2.6 若运行态接口在权限表中登记了权限码，则升级为 Authorized 并继续支持外部凭据 Scope 校验
	scopedResolver := NewAuthorizationPolicy(stubAuthzService{
		routes: map[string]string{
			"POST /v1/agent/run": "mindcore:agent:run",
		},
	})
	scopedPolicy, err := scopedResolver.Resolve(ctx, authz.Endpoint{Path: "/v1/agent/run", Method: "POST"})
	if err != nil {
		t.Fatalf("resolve scoped /v1/agent/run: %v", err)
	}
	if scopedPolicy.Access != authz.Authorized || scopedPolicy.Permission != "mindcore:agent:run" {
		t.Fatalf("expected Authorized with permission mindcore:agent:run, got %+v", scopedPolicy)
	}
	if !scopedPolicy.AllowsSubject(authn.SubjectAPIKey) || !scopedPolicy.AllowsSubject(authn.SubjectOAuthClient) {
		t.Fatalf("expected scoped /v1/agent/run to allow external subjects, got %v", scopedPolicy.Subjects)
	}

	// 3. 已登记管理面端点必须走 RBAC 权限码授权
	policy, err := resolver.Resolve(ctx, authz.Endpoint{Path: "/v1/agent/create", Method: "POST"})
	if err != nil {
		t.Fatalf("resolve /v1/agent/create: %v", err)
	}
	if policy.Access != authz.Authorized || policy.Permission != "mindcore:agent:create" {
		t.Fatalf("unexpected policy for /v1/agent/create: %+v", policy)
	}

	// 4. 公开 OAuth 回调保持 Public
	publicPolicy, err := resolver.Resolve(ctx, authz.Endpoint{Path: "/v1/oauth/callback", Method: "GET"})
	if err != nil {
		t.Fatalf("resolve /v1/oauth/callback: %v", err)
	}
	if publicPolicy.Access != authz.Public {
		t.Fatalf("expected Public for /v1/oauth/callback, got %v", publicPolicy.Access)
	}
}
