package middleware

import (
	"context"
	"strings"

	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

var (
	ErrTenantNotFound  = errors.Unauthorized("TENANT_NOT_FOUND", "tenant not found")
	ErrTenantSuspended = errors.Forbidden("TENANT_SUSPENDED", "tenant is suspended")
	ErrTenantDeleted   = errors.Forbidden("TENANT_DELETED", "tenant has been deleted")
)

type TenantResolver interface {
	ResolveBySlug(ctx context.Context, slug string) (tenantID int64, status int, err error)
	GetTenant(ctx context.Context, tenantID int64) (*TenantInfo, error)
}

type TenantInfo struct {
	ID         int64
	Slug       string
	Status     int
	MaxUsers   int
	MaxStorage int
}

type tenantIDKey struct{}

func WithTenantID(ctx context.Context, tenantID int64) context.Context {
	return context.WithValue(ctx, tenantIDKey{}, tenantID)
}

func GetTenantIDFromContext(ctx context.Context) int64 {
	if id, ok := ctx.Value(tenantIDKey{}).(int64); ok {
		return id
	}
	return 0
}

func TenantMiddleware(resolver TenantResolver, defaultTenantSlug string) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// 获取请求路径
			var path string
			if tr, ok := transport.FromServerContext(ctx); ok {
				path = tr.RequestHeader().Get(":path")
				if path == "" {
					path = tr.Operation()
				}
			}

			if auth.IsTenantExemptPath(path) {
				return handler(ctx, req)
			}

			// 1. 从 JWT 获取租户信息（已登录用户）
			if a, ok := auth.FromContext(ctx); ok && a.TenantID > 0 {
				tenant, err := resolver.GetTenant(ctx, a.TenantID)
				if err != nil {
					return nil, ErrTenantNotFound
				}
				if tenant.Status == 2 {
					return nil, ErrTenantSuspended
				}
				if tenant.Status == 3 {
					return nil, ErrTenantDeleted
				}
				ctx = WithTenantID(ctx, tenant.ID)
				return handler(ctx, req)
			}

			// 2. 从 Header 获取租户标识
			if slug := getTenantSlugFromHeader(ctx); slug != "" {
				tenantID, status, err := resolver.ResolveBySlug(ctx, slug)
				if err != nil {
					return nil, ErrTenantNotFound
				}
				if status == 2 {
					return nil, ErrTenantSuspended
				}
				if status == 3 {
					return nil, ErrTenantDeleted
				}
				ctx = WithTenantID(ctx, tenantID)
				return handler(ctx, req)
			}

			// 3. 从域名获取租户标识
			if slug := getTenantSlugFromHost(ctx); slug != "" {
				tenantID, status, err := resolver.ResolveBySlug(ctx, slug)
				if err != nil {
					return nil, ErrTenantNotFound
				}
				if status == 2 {
					return nil, ErrTenantSuspended
				}
				if status == 3 {
					return nil, ErrTenantDeleted
				}
				ctx = WithTenantID(ctx, tenantID)
				return handler(ctx, req)
			}

			// 4. 使用默认租户（通过 slug 查找）
			if defaultTenantSlug != "" {
				tenantID, status, err := resolver.ResolveBySlug(ctx, defaultTenantSlug)
				if err != nil {
					return nil, ErrTenantNotFound
				}
				if status == 2 {
					return nil, ErrTenantSuspended
				}
				if status == 3 {
					return nil, ErrTenantDeleted
				}
				ctx = WithTenantID(ctx, tenantID)
				return handler(ctx, req)
			}

			return nil, ErrTenantNotFound
		}
	}
}

func getTenantSlugFromHeader(ctx context.Context) string {
	if tr, ok := transport.FromServerContext(ctx); ok {
		return tr.RequestHeader().Get("X-Tenant-Slug")
	}
	return ""
}

func getTenantSlugFromHost(ctx context.Context) string {
	if tr, ok := transport.FromServerContext(ctx); ok {
		host := tr.RequestHeader().Get(":authority")
		if host == "" {
			return ""
		}
		host = strings.Split(host, ":")[0]
		parts := strings.Split(host, ".")
		if len(parts) >= 1 && parts[0] != "www" && parts[0] != "api" {
			return parts[0]
		}
	}
	return ""
}
