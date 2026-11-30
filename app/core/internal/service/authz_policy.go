package service

import (
	"context"

	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
)

var publicHTTPRoutes = authz.NewRoutePolicy(
	[]string{
		"/v1/auth/login",
		"/v1/auth/check-identity",
		"/v1/auth/send-sms-code",
		"/v1/auth/send-email-code",
		"/v1/auth/refresh",
		"/v1/auth/register",
		"/v1/auth/send-register-code",
		"/v1/auth/reset-password",
		"/v1/auth/send-reset-code",
		"/v1/auth/unlock-account",
		"/v1/oauth/providers",
		"/v1/oauth/login",
		"/v1/public/configuration/login",
		"/v1/captcha/generate",
		"/v1/captcha/verify",
		"/.well-known/openid-configuration",
		"/.well-known/jwks.json",
		"/oauth/token",
		"/oauth/introspect",
		"/oauth/revoke",
		"/oauth/logout",
		"/oauth/device_authorization",
	},
	[]string{"/v1/oauth/auth-url/"},
)

var authenticatedHTTPRoutes = authz.NewRoutePolicy(
	[]string{
		"/v1/auth/logout",
		"/v1/auth/logout-all",
		"/v1/auth/switch-tenant",
		"/v1/auth/sessions",
		"/v1/auth/sessions/delete",
		"/v1/auth/trusted-devices",
		"/v1/auth/trusted-devices/delete",
		"/v1/auth/2fa/enable",
		"/v1/auth/2fa/verify-and-enable",
		"/v1/auth/2fa/verify",
		"/v1/auth/2fa/disable",
		"/v1/auth/2fa/backup-codes",
		"/v1/account/profile",
		"/v1/account/access",
		"/v1/account/contacts",
		"/v1/account/change-password",
		"/v1/account/password-policy",
		"/v1/oauth/bind",
		"/v1/oauth/bindings",
		"/v1/oauth/authorize/preview",
		"/v1/oauth/authorize/decision",
		"/v1/oauth/authorizations",
		"/v1/oauth/authorizations/revoke",
		"/oauth/authorize",
		"/oauth/userinfo",
	},
	[]string{"/v1/oauth/bindings/"},
)

var publicGRPCOperations = []string{
	"/grpc.health.v1.Health/Check",
	"/grpc.health.v1.Health/Watch",
}

var authenticatedGRPCOperations = []string{
	"/core.v1.APIKeyService/ValidateAPIKey",
	"/core.v1.ConfigurationService/GetTenantStorageConfig",
	"/core.v1.AccountService/GetProfile",
	"/core.v1.DeptService/GetDept",
}

// internalServiceGRPCOperations 允许服务间调用（SubjectService）在不携带租户上下文时访问。
var internalServiceGRPCOperations = map[string]struct{}{
	"/core.v1.APIKeyService/ValidateAPIKey":                {},
	"/core.v1.ConfigurationService/GetTenantStorageConfig": {},
}

type corePolicyResolver struct {
	base authz.PolicyResolver
}

func (r *corePolicyResolver) Resolve(ctx context.Context, endpoint authz.Endpoint) (authz.EndpointPolicy, error) {
	policy, err := r.base.Resolve(ctx, endpoint)
	if err != nil {
		return policy, err
	}
	if endpoint.Path == "" {
		if _, ok := internalServiceGRPCOperations[endpoint.Operation]; ok {
			policy.Tenant = authz.TenantOptional
		}
	}
	return policy, nil
}

func NewAuthorizationPolicy(service authz.Service) authz.PolicyResolver {
	base := authz.NewEndpointPolicyResolver(authz.ResolverConfig{
		PublicHTTP:              publicHTTPRoutes,
		AuthenticatedHTTP:       authenticatedHTTPRoutes,
		PublicOperations:        publicGRPCOperations,
		AuthenticatedOperations: authenticatedGRPCOperations,
		PermissionResolver:      service,
		AuthenticatedSubjects: []authn.SubjectType{
			authn.SubjectUser,
			authn.SubjectService,
		},
		AuthorizedSubjects: []authn.SubjectType{
			authn.SubjectUser,
			authn.SubjectAPIKey,
			authn.SubjectOAuthClient,
		},
		AuthenticatedTenant: authz.TenantRequired,
		AuthorizedTenant:    authz.TenantRequired,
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
	return &corePolicyResolver{base: base}
}
