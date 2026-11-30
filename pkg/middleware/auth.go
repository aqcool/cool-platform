package middleware

import (
	"context"
	"strings"

	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

// AuthMiddleware 增强的认证中间件,集成黑名单检查
func AuthMiddleware(jwtManager *auth.JWTManager, blacklist *auth.Blacklist) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// 从传输层获取 Token
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return nil, errors.InternalServer("TRANSPORT", "failed to get transport")
			}

			// 获取 Token 字符串
			var tokenStr string
			authHeader := tr.RequestHeader().Get("Authorization")
			if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
				tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
			} else {
				// 尝试从 Cookie 获取
				cookie := tr.RequestHeader().Get("Cookie")
				if cookie != "" {
					// 解析 Cookie (简化实现,实际应使用标准库)
					// 这里假设 Cookie 格式为: _auth_token=xxx
					parts := strings.Split(cookie, ";")
					for _, part := range parts {
						part = strings.TrimSpace(part)
						if strings.HasPrefix(part, "_auth_token=") {
							tokenStr = strings.TrimPrefix(part, "_auth_token=")
							break
						}
					}
				}
			}

			if tokenStr == "" {
				return nil, auth.ErrUnauthorized
			}

			// 解析 Token
			claims, err := jwtManager.ParseAccessToken(tokenStr)
			if err != nil {
				return nil, auth.ErrUnauthorized
			}

			// 检查 Token 是否在黑名单
			blacklisted, err := blacklist.Exists(ctx, claims.JTI)
			if err != nil {
				return nil, errors.InternalServer("AUTH", "failed to check blacklist")
			}
			if blacklisted {
				return nil, auth.ErrTokenRevoked
			}

			// 检查用户 Token 是否被撤销
			revoked, err := blacklist.IsUserTokenRevoked(ctx, claims.UserID, claims.IssuedAt.Time)
			if err != nil {
				return nil, errors.InternalServer("AUTH", "failed to check user token revocation")
			}
			if revoked {
				return nil, auth.ErrTokenRevoked
			}

			// 将认证信息注入上下文
			authCtx := &auth.Auth{
				UserID:   claims.UserID,
				TenantID: claims.TenantID,
				Access:   claims.Access,
				JTI:      claims.JTI,
				Type:     claims.Type,
				RegisteredClaims: claims.RegisteredClaims,
			}
			ctx = auth.NewContext(ctx, authCtx)

			return handler(ctx, req)
		}
	}
}