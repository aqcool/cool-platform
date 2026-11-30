package service

import (
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
)

var authenticatedMessageRoutes = authz.NewRoutePolicy(
	[]string{
		"/v1/notification/detail",
		"/v1/notification/list",
		"/v1/notification/mark-read",
		"/v1/notification/mark-all-read",
		"/v1/notification/unread-count",
		"/v1/notification/delete",
		"/v1/user/presence",
	},
	[]string{
		"/v1/conversation/",
		"/v1/message/",
		"/v1/im/",
		"/v1/im-file/",
	},
)

func NewAuthorizationPolicy(service authz.Service) authz.PolicyResolver {
	return authz.NewEndpointPolicyResolver(authz.ResolverConfig{
		AuthenticatedHTTP:     authenticatedMessageRoutes,
		PermissionResolver:    service,
		AuthenticatedSubjects: []authn.SubjectType{authn.SubjectUser},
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
