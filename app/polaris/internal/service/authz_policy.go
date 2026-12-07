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
		"/v1/auth/activate/info",
		"/v1/auth/activate",
		"/v1/oauth/providers",
		"/v1/oauth/login",
		"/v1/webauthn/authenticate/start",
		"/v1/webauthn/authenticate/finish",
		"/v1/public/configuration/login",
		"/v1/captcha/generate",
		"/v1/captcha/verify",
		"/.well-known/openid-configuration",
		"/.well-known/jwks.json",
		"/oauth/authorize",
		"/oauth/token",
		"/oauth/par",
		"/oauth/device_authorization",
		"/oauth/introspect",
		"/oauth/revoke",
		"/oauth/logout",
		"/saml/metadata",
		"/v1/public/hrd/resolve",
		"/v1/auth/magic-link/send",
		"/v1/auth/magic-link/verify",
	},
	[]string{"/v1/oauth/auth-url/", "/v1/assets/", "/v1/public/invitations/", "/saml/sp/", "/scim/v2/"},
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
		"/v1/webauthn/register/start",
		"/v1/webauthn/register/finish",
		"/v1/webauthn/credentials",
		"/v1/webauthn/credentials/update",
		"/v1/webauthn/credentials/delete",
		"/v1/account/profile",
		"/v1/account/contact/send-code",
		"/v1/account/contact/verify",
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
		"/v1/assets/upload",
		"/v1/invitations/accept",
		"/v1/account/deletion/request",
		"/v1/account/deletion/cancel",
		"/v1/account/export-my-data",
		"/v1/oauth/device/approve",
		"/saml/sso",
		"/oauth/userinfo",
	},
	[]string{"/v1/oauth/bindings/"},
)

var publicGRPCOperations = []string{
	"/grpc.health.v1.Health/Check",
	"/grpc.health.v1.Health/Watch",
}

var authenticatedGRPCOperations = []string{
	"/polaris.v1.APIKeyService/ValidateAPIKey",
	"/polaris.v1.AccountService/GetProfile",
}

// internalServiceGRPCOperations 允许服务间调用（SubjectService）在不携带租户上下文时访问。
var internalServiceGRPCOperations = map[string]struct{}{
	"/polaris.v1.APIKeyService/ValidateAPIKey": {},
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
