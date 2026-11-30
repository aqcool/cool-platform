package middleware

import (
	"context"
	"strconv"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
)

// HeaderAuthMiddleware 从 HTTP Header 读取用户信息并注入到 context
// 用于 Gateway 下游服务，由 Gateway 统一验证 JWT
func HeaderAuthMiddleware() middleware.Middleware {
	logger := log.NewHelper(log.GetLogger())
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// 使用 Kratos HTTP Context 直接获取 Header
			if httpRequest, ok := khttp.RequestFromServerContext(ctx); ok {
				userIDStr := httpRequest.Header.Get("X-User-ID")
				tenantIDStr := httpRequest.Header.Get("X-Tenant-ID")
				access := httpRequest.Header.Get("X-User-Access")

				logger.Infof("HeaderAuthMiddleware: X-User-ID=%s, X-Tenant-ID=%s, X-User-Access=%s", userIDStr, tenantIDStr, access)

				// 解析用户 ID
				var userID int64
				if userIDStr != "" {
					userID, _ = strconv.ParseInt(userIDStr, 10, 64)
				}

				// 解析租户 ID
				var tenantID int64
				if tenantIDStr != "" {
					tenantID, _ = strconv.ParseInt(tenantIDStr, 10, 64)
				}

				// 如果有用户信息，注入到 context
				if userID > 0 {
					a := &auth.Auth{
						UserID:   userID,
						TenantID: tenantID,
						Access:   auth.Access(access),
					}
					ctx = auth.NewContext(ctx, a)

					// 同时注入租户 ID 到 context
					if tenantID > 0 {
						ctx = WithTenantID(ctx, tenantID)
					}
					logger.Infof("HeaderAuthMiddleware: injected auth into context, user_id=%d, tenant_id=%d", userID, tenantID)
				} else {
					logger.Warnf("HeaderAuthMiddleware: no user_id in header, skipping auth injection")
				}
			} else {
				logger.Warnf("HeaderAuthMiddleware: failed to get HTTP context")
			}

			return handler(ctx, req)
		}
	}
}