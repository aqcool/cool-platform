package authz

import (
	"context"
	"slices"

	"github.com/aqcool/cool-platform/pkg/authn"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
)

// Request is the transport-independent authorization input.
type Request struct {
	Claims     authn.Claims
	Permission string
	ClientIP   string
}

// Authorizer is the single capability used by middleware and business code.
type Authorizer interface {
	Authorize(ctx context.Context, request Request) (bool, error)
}

// Service is the authorization capability injected into service middleware.
type Service interface {
	Authorizer
	RoutePermissionResolver
}

// Require checks permission for the identity already established in context.
func Require(ctx context.Context, authorizer Authorizer, permission string) (bool, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return false, nil
	}
	return authorizer.Authorize(ctx, Request{
		Claims:     claims,
		Permission: permission,
		ClientIP:   pkgMiddleware.GetClientIPFromContext(ctx),
	})
}

// ClaimsGrantPermission 处理可信凭据直接携带的权限。
// 仅 API Key 和 OAuth Client 允许 Scope 直接授权；用户和服务身份仍交给 OpenFGA，
// 避免令牌声明绕过角色关系与租户域。
func ClaimsGrantPermission(claims authn.Claims, permission string) bool {
	if permission == "" {
		return false
	}
	return (claims.SubjectType == authn.SubjectAPIKey || claims.SubjectType == authn.SubjectOAuthClient) &&
		(slices.Contains(claims.Scopes, permission) || slices.Contains(claims.Scopes, "*"))
}

// RoutePermissionResolver resolves an HTTP route to its permission code.
type RoutePermissionResolver interface {
	FindPermissionByPathMethod(ctx context.Context, path, method string) (code string, found bool, err error)
}
