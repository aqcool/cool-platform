package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"

	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
	httpTransport "github.com/go-kratos/kratos/v3/transport/http"
)

// Server applies one endpoint-policy and authorization chain to HTTP and gRPC.
func Server(authorizer authz.Authorizer, policies authz.PolicyResolver) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, request any) (any, error) {
			endpoint, clientIP := endpointFromContext(ctx)
			policy, err := policies.Resolve(ctx, endpoint)
			if err != nil {
				// 策略无法解析时不能继续执行业务，否则配置或数据库故障会退化成未授权访问。
				return nil, errors.InternalServer("AUTHORIZATION_POLICY", "解析端点策略失败")
			}
			if err := authz.ValidateEndpointPolicy(policy); err != nil {
				// 零值、未知模式或缺少主体/权限都属于策略配置错误，统一 fail closed。
				return nil, errors.InternalServer("AUTHORIZATION_POLICY", "端点策略无效")
			}
			if policy.Access == authz.Public {
				return handler(ctx, request)
			}

			// 授权只消费认证层写入上下文的身份，不从请求字段重新构造主体，避免出现第二个身份事实来源。
			claims, ok := authn.FromContext(ctx)
			if !ok {
				return nil, authn.ErrUnauthorized
			}
			if !policy.AllowsSubject(claims.SubjectType) {
				return nil, authz.ErrForbidden
			}
			// 全链路统一以认证令牌中的 TenantID 为唯一租户事实来源（切换租户通过换发新 Token 实现），
			// 不允许客户端 Header 覆盖已认证身份的租户域。
			if policy.Tenant == authz.TenantRequired && claims.TenantID <= 0 {
				return nil, errors.Forbidden("TENANT_REQUIRED", "缺少租户身份")
			}
			if claims.TenantID > 0 {
				ctx = pkgMiddleware.WithTenantID(ctx, claims.TenantID)
			}
			ctx = pkgMiddleware.WithClientIP(ctx, clientIP)
			if policy.Access == authz.Authenticated {
				return handler(ctx, request)
			}
			allowed, err := authorizer.Authorize(ctx, authz.Request{
				Claims:     claims,
				Permission: policy.Permission,
				ClientIP:   clientIP,
			})
			if err != nil {
				return nil, errors.InternalServer("AUTHORIZATION", "授权校验失败")
			}
			if !allowed {
				return nil, errors.Forbidden("PERMISSION_DENIED", "权限不足")
			}
			return handler(ctx, request)
		}
	}
}

func endpointFromContext(ctx context.Context) (authz.Endpoint, string) {
	transporter, ok := transport.FromServerContext(ctx)
	if !ok {
		return authz.Endpoint{}, ""
	}
	endpoint := authz.Endpoint{Operation: transporter.Operation()}
	// X-Client-IP 参与 IP/地域策略，部署入口必须先覆盖客户端自带值，只信任网关写入的结果。
	clientIP := strings.TrimSpace(transporter.RequestHeader().Get("X-Client-IP"))
	if request, ok := httpTransport.RequestFromServerContext(ctx); ok {
		endpoint.Method = request.Method
		endpoint.Path = request.URL.Path
		if clientIP == "" {
			clientIP = extractClientIP(request)
		}
	}
	return endpoint, clientIP
}

func extractClientIP(request *http.Request) string {
	// 这些转发头只有在反向代理负责清洗时才可信；直连部署应以 RemoteAddr 为准。
	if forwarded := request.Header.Get("X-Forwarded-For"); forwarded != "" {
		if index := strings.Index(forwarded, ","); index >= 0 {
			return strings.TrimSpace(forwarded[:index])
		}
		return strings.TrimSpace(forwarded)
	}
	if realIP := strings.TrimSpace(request.Header.Get("X-Real-IP")); realIP != "" {
		return realIP
	}
	if host, _, err := net.SplitHostPort(request.RemoteAddr); err == nil {
		return host
	}
	return request.RemoteAddr
}
