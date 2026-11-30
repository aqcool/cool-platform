package service

import (
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
)

func NewAuthorizationPolicy(service authz.Service) authz.PolicyResolver {
	return authz.NewEndpointPolicyResolver(authz.ResolverConfig{
		PermissionResolver: service,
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
}
