package middleware

import (
	"context"

	"github.com/aqcool/cool-platform/pkg/authn"
)

type skipTenantScopeKey struct{}

// SkipTenantScope 显式标记当前上下文跳过 ENT 数据层默认租户隔离。
// 仅限平台超管跨租户用例、登录/刷新/OAuth 协议端点、以及后台系统任务使用。
func SkipTenantScope(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, skipTenantScopeKey{}, true)
}

// IsTenantScopeSkipped 返回当前上下文是否显式跳过了默认租户隔离。
func IsTenantScopeSkipped(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	skipped, ok := ctx.Value(skipTenantScopeKey{}).(bool)
	return ok && skipped
}

// TenantScopeID 返回数据层拦截器应当强制施加的租户 ID。
// 返回 (_, false) 表示当前上下文已显式跳过租户隔离，或未携带有效租户上下文（如匿名/后台系统路径）。
func TenantScopeID(ctx context.Context) (int64, bool) {
	if ctx == nil || IsTenantScopeSkipped(ctx) {
		return 0, false
	}
	if claims, ok := authn.FromContext(ctx); ok {
		if claims.TenantID > 0 {
			return claims.TenantID, true
		}
		return 0, false
	}
	if tenantID := GetTenantIDFromContext(ctx); tenantID > 0 {
		return tenantID, true
	}
	return 0, false
}
