package server

import (
	"context"
	"fmt"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/conf"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utility/utils"
	"github.com/aqcool/cool-platform/app/core/internal/service"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzMiddleware "github.com/aqcool/cool-platform/pkg/authz/middleware"
	"github.com/aqcool/cool-platform/pkg/config"
	pkgEncoding "github.com/aqcool/cool-platform/pkg/encoding"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"

	"log/slog"

	"github.com/go-kratos/kratos/v3/errors"
	kratosMiddleware "github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport"
	"github.com/go-kratos/kratos/v3/transport/http"
	"go.opentelemetry.io/otel/trace"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(
	c *config.Server,
	tenantConf *conf.Tenant,
	authzService pkgAuthz.Service,
	authzPolicy pkgAuthz.PolicyResolver,
	tenantResolver pkgMiddleware.TenantResolver,
	logger *slog.Logger,
	account *service.AccountService,
	auth *service.AuthService,
	role *service.RoleService,
	dept *service.DeptService,
	post *service.PostService,
	configuration *service.ConfigurationService,
	oauthClient *service.OAuthClientService,
	oauthService *service.OAuthService,
	oidcService *service.OIDCService,
	apikey *service.APIKeyService,

	captcha *service.CaptchaService,
	tenant *service.TenantService,
	permission *service.PermissionService,
	audit *service.AuditService,
	auditRecorder biz.AuditLogRecorder,
) (*http.Server, error) {
	pkgEncoding.RegisterProtoJSONCodec()

	// 创建 IP 验证器（用于从受信任代理获取真实客户端 IP）
	ipValidator := pkgMiddleware.NewDefaultIPValidator()

	var opts = []http.ServerOption{
		http.Filter(
			// OTel 链路追踪（自动生成 Span）
			pkgMiddleware.TracingFilter("core"),
			ipValidator.Middleware,
			// HTTP 访问日志（记录 method/url/ip/status/耗时，标记 log_type=access_log）
			pkgMiddleware.AccessLogFilter(pkgMiddleware.AccessLogConfig{Logger: logger}),
		),
		http.Middleware(
			recovery.Recovery(),
			pkgMiddleware.TrustedIdentityMiddleware(), // 还原可信网关写入的身份
			auditLogMiddleware(auditRecorder),
			authzMiddleware.Server(authzService, authzPolicy),
			pkgMiddleware.TenantMiddleware(tenantResolver, tenantConf.DefaultTenantSlug),
			utils.Middleware(),
		),
	}
	if c.Http.Network != "" {
		opts = append(opts, http.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, http.Address(c.Http.Addr))
	}
	if c.Http.Timeout.Duration > 0 {
		opts = append(opts, http.Timeout(c.Http.Timeout.Duration))
	}
	srv := http.NewServer(opts...)

	// 注册 gRPC-HTTP 服务
	v1.RegisterAccountServiceHTTPServer(srv, account)
	v1.RegisterAuthServiceHTTPServer(srv, auth)
	v1.RegisterRoleServiceHTTPServer(srv, role)
	v1.RegisterDeptServiceHTTPServer(srv, dept)
	v1.RegisterPostServiceHTTPServer(srv, post)
	v1.RegisterConfigurationServiceHTTPServer(srv, configuration)
	v1.RegisterOAuthClientServiceHTTPServer(srv, oauthClient)
	v1.RegisterOAuthServiceHTTPServer(srv, oauthService)
	v1.RegisterAPIKeyServiceHTTPServer(srv, apikey)
	v1.RegisterCaptchaServiceHTTPServer(srv, captcha)
	v1.RegisterTenantServiceHTTPServer(srv, tenant)
	v1.RegisterPermissionServiceHTTPServer(srv, permission)
	v1.RegisterOIDCServiceHTTPServer(srv, oidcService)
	v1.RegisterAuditServiceHTTPServer(srv, audit)

	return srv, nil
}

// auditLogMiddleware 在 TrustedIdentityMiddleware 之后记录 HTTP 访问日志与异常服务日志。
// 放置于身份还原之后，才能直接从 authn.FromContext(ctx) 读取真实 UserID/TenantID。
func auditLogMiddleware(recorder biz.AuditLogRecorder) kratosMiddleware.Middleware {
	return func(handler kratosMiddleware.Handler) kratosMiddleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			if recorder == nil {
				return handler(ctx, req)
			}
			start := time.Now()
			reply, err := handler(ctx, req)

			httpReq, ok := http.RequestFromServerContext(ctx)
			if !ok || httpReq == nil {
				return reply, err
			}
			urlPath := httpReq.URL.Path
			// 跳过审计日志自身的只读查询与健康/JWKS 探针，避免自产生噪音循环。
			if strings.HasPrefix(urlPath, "/v1/audit/") || strings.HasPrefix(urlPath, "/.well-known/") {
				return reply, err
			}

			statusCode := 200
			errMsg := ""
			if err != nil {
				se := errors.FromError(err)
				statusCode = int(se.Code)
				if statusCode <= 0 {
					statusCode = 500
				}
				errMsg = se.Message
			}

			var tenantID, userID int64
			var username string
			if claims, ok := authn.FromContext(ctx); ok {
				tenantID = claims.TenantID
				userID = claims.UserID
				username = claims.SubjectID
			}

			ip := strings.TrimSpace(httpReq.Header.Get("X-Client-IP"))
			if ip == "" {
				ip = strings.TrimSpace(httpReq.Header.Get("X-Real-IP"))
			}
			if ip == "" {
				ip = httpReq.RemoteAddr
			}

			traceID := ""
			if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
				traceID = sc.TraceID().String()
			}

			durationMs := time.Since(start).Milliseconds()
			now := time.Now()
			operation := ""
			if tr, ok := transport.FromServerContext(ctx); ok {
				operation = tr.Operation()
			}

			recorder.RecordAsync(&biz.AuditLogRecord{
				TenantID:   tenantID,
				UserID:     userID,
				Username:   username,
				LogType:    biz.LogTypeAccessLog,
				Level:      "INFO",
				Service:    "core",
				Method:     httpReq.Method,
				URL:        urlPath,
				IP:         ip,
				StatusCode: statusCode,
				TakeUpTime: durationMs,
				UserAgent:  httpReq.UserAgent(),
				TraceID:    traceID,
				Message:    fmt.Sprintf("%s %s (%d)", httpReq.Method, urlPath, statusCode),
				Metadata:   map[string]any{"operation": operation},
				CreatedAt:  now,
			})

			if statusCode >= 400 {
				level := "WARN"
				if statusCode >= 500 {
					level = "ERROR"
				}
				recorder.RecordAsync(&biz.AuditLogRecord{
					TenantID:   tenantID,
					UserID:     userID,
					Username:   username,
					LogType:    biz.LogTypeServeLog,
					Level:      level,
					Service:    "core",
					Method:     httpReq.Method,
					URL:        urlPath,
					IP:         ip,
					StatusCode: statusCode,
					TakeUpTime: durationMs,
					UserAgent:  httpReq.UserAgent(),
					TraceID:    traceID,
					Message:    fmt.Sprintf("%s %s -> HTTP %d: %s", httpReq.Method, urlPath, statusCode, errMsg),
					Metadata:   map[string]any{"operation": operation, "error": errMsg},
					CreatedAt:  now,
				})
			}

			return reply, err
		}
	}
}
