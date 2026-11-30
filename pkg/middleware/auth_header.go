package middleware

import (
	"context"
	"log/slog"
	"strings"

	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
)

// TrustedIdentityMiddleware 验证网关或上游服务签发的短生命周期内部 JWT，并将强类型身份写入 context。
// 不再信任明文 X-User-* 身份头；若请求未携带合法内部 JWT 但携带了明文身份头，直接拒绝以防止伪造。
func TrustedIdentityMiddleware() middleware.Middleware {
	return InternalJWTMiddleware("")
}

// InternalJWTMiddleware 使用显式密钥（为空时回落默认配置/环境变量）校验内部 JWT。
func InternalJWTMiddleware(secret string) middleware.Middleware {
	logger := slog.Default()
	var codec *authn.InternalTokenCodec
	if strings.TrimSpace(secret) != "" {
		codec, _ = authn.NewInternalTokenCodec(secret, authn.DefaultInternalTokenTTL)
	}
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			if _, ok := authn.FromContext(ctx); ok {
				return handler(ctx, req)
			}
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return handler(ctx, req)
			}

			header := tr.RequestHeader()
			rawToken := strings.TrimSpace(header.Get(authn.HeaderInternalToken))
			if rawToken == "" {
				// 兼容 gRPC metadata 小写 key
				rawToken = strings.TrimSpace(header.Get(strings.ToLower(authn.HeaderInternalToken)))
			}
			if rawToken == "" {
				// 明确拒绝仅携带历史明文身份头的请求，防止内网直连或 SSRF 伪造身份。
				if authn.HasLegacyIdentityHeaders(header) {
					logger.Warn("InternalJWTMiddleware: rejected untrusted plaintext identity headers")
					return nil, authn.ErrUnauthorized
				}
				return handler(ctx, req)
			}

			activeCodec := codec
			if activeCodec == nil {
				activeCodec = authn.DefaultInternalTokenCodec()
			}
			claims, err := activeCodec.Verify(rawToken)
			if err != nil {
				logger.Warn("InternalJWTMiddleware: invalid internal token", "error", err)
				return nil, authn.ErrUnauthorized
			}
			ctx = authn.NewContext(ctx, claims)
			if claims.TenantID > 0 {
				ctx = WithTenantID(ctx, claims.TenantID)
			}
			return handler(ctx, req)
		}
	}
}

// InternalJWTClientMiddleware 为 Kratos HTTP/gRPC Client 自动附带内部短 JWT：
// 若当前 ctx 已存在用户/租户身份则透传该身份，否则以指定服务身份（SubjectService）签发短期令牌。
func InternalJWTClientMiddleware(serviceName string, secret string, scopes ...string) middleware.Middleware {
	var codec *authn.InternalTokenCodec
	if strings.TrimSpace(secret) != "" {
		codec, _ = authn.NewInternalTokenCodec(secret, authn.DefaultInternalTokenTTL)
	}
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			tr, ok := transport.FromClientContext(ctx)
			if !ok {
				return handler(ctx, req)
			}
			activeCodec := codec
			if activeCodec == nil {
				activeCodec = authn.DefaultInternalTokenCodec()
			}
			var (
				token string
				err   error
			)
			if claims, ok := authn.FromContext(ctx); ok {
				token, err = activeCodec.Sign(claims)
			} else if strings.TrimSpace(serviceName) != "" {
				token, err = activeCodec.SignService(serviceName, GetTenantIDFromContext(ctx), scopes...)
			}
			if err != nil {
				return nil, err
			}
			if token != "" {
				tr.RequestHeader().Set(authn.HeaderInternalToken, token)
			}
			return handler(ctx, req)
		}
	}
}
