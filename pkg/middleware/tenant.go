package middleware

import (
	"context"
	"net"
	"strings"

	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
	httpTransport "github.com/go-kratos/kratos/v3/transport/http"
)

var (
	ErrTenantNotFound  = errors.Unauthorized("TENANT_NOT_FOUND", "租户不存在")
	ErrTenantSuspended = errors.Forbidden("TENANT_SUSPENDED", "租户已暂停使用")
	ErrTenantDeleted   = errors.Forbidden("TENANT_DELETED", "租户已删除")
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

// ---- Client IP context ----

type clientIPKey struct{}

// WithClientIP stores the client IP address in the context.
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, clientIPKey{}, ip)
}

// GetClientIPFromContext retrieves the client IP from the context.
// Returns empty string if not set.
func GetClientIPFromContext(ctx context.Context) string {
	if ip, ok := ctx.Value(clientIPKey{}).(string); ok {
		return ip
	}
	return ""
}

func TenantMiddleware(resolver TenantResolver, defaultTenantSlug string) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			var path string
			if request, ok := httpTransport.RequestFromServerContext(ctx); ok {
				path = request.URL.Path
			} else if tr, ok := transport.FromServerContext(ctx); ok {
				path = tr.Operation()
			}

			// 公开访问与无需租户是两回事。这里只豁免能从令牌或协议自身
			// 完成归属判断的端点；登录等匿名接口仍需解析租户。
			if isTenantExemptPath(path) {
				return handler(ctx, req)
			}

			// 1. 从 JWT 获取租户信息（已登录用户）
			if claims, ok := authn.FromContext(ctx); ok {
				if claims.TenantID > 0 {
					tenant, err := resolver.GetTenant(ctx, claims.TenantID)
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
	var host string
	if request, ok := httpTransport.RequestFromServerContext(ctx); ok {
		host = request.Host
	} else if tr, ok := transport.FromServerContext(ctx); ok {
		host = tr.RequestHeader().Get(":authority")
	}
	host = strings.TrimSuffix(strings.TrimSpace(host), ".")
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		host = parsedHost
	}
	host = strings.Trim(host, "[]")
	if host == "" || net.ParseIP(host) != nil {
		return ""
	}
	parts := strings.Split(host, ".")
	// 没有显式 base-domain 配置时，只把 tenant.example.com 这类明确的
	// 子域结构视为租户。localhost、单标签主机和 example.com 应回落到默认租户。
	if len(parts) >= 3 && parts[0] != "www" && parts[0] != "api" {
		return parts[0]
	}
	return ""
}

// isTenantExemptPath 检查路径是否为租户豁免路径（不需要租户信息）
func isTenantExemptPath(path string) bool {
	if path == "" {
		return false
	}

	// 这些协议端点不依赖请求预先选定的租户：refresh 从受签名令牌
	// 恢复租户，OAuth 端点从客户端/令牌恢复归属，Well-Known 是全局元数据。
	exemptPaths := map[string]struct{}{
		"/v1/auth/refresh":                  {},
		"/.well-known/openid-configuration": {},
		"/.well-known/jwks.json":            {},
		"/oauth/token":                      {},
		"/oauth/introspect":                 {},
		"/oauth/revoke":                     {},
		"/oauth/logout":                     {},
		"/oauth/device_authorization":       {},
	}

	if _, ok := exemptPaths[path]; ok {
		return true
	}

	// 未来增加 Well-Known 文档时仍保持全局元数据语义。
	exemptPrefixes := []string{"/.well-known/"}
	for _, prefix := range exemptPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	return false
}
