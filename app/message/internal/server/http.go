package server

import (
	v1 "github.com/aqcool/cool-platform/api/gen/message/v1"
	"github.com/aqcool/cool-platform/app/message/internal/service"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzMiddleware "github.com/aqcool/cool-platform/pkg/authz/middleware"
	"github.com/aqcool/cool-platform/pkg/config"
	pkgEncoding "github.com/aqcool/cool-platform/pkg/encoding"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"

	"log/slog"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/http"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(
	c *config.Server,
	notification *service.NotificationService,
	template *service.TemplateService,
	email *service.EmailService,
	sms *service.SMSService,
	im *service.ImService,
	authzService pkgAuthz.Service,
	authzPolicy pkgAuthz.PolicyResolver,
	logger *slog.Logger,
) *http.Server {
	pkgEncoding.RegisterProtoJSONCodec()

	var opts = []http.ServerOption{
		http.Filter(
			// OTel 链路追踪（自动生成 Span）
			pkgMiddleware.TracingFilter("message"),
			// HTTP 访问日志（记录 method/url/ip/status/耗时，标记 log_type=access_log）
			pkgMiddleware.AccessLogFilter(pkgMiddleware.AccessLogConfig{Logger: logger}),
		),
		http.Middleware(
			recovery.Recovery(),
			pkgMiddleware.TrustedIdentityMiddleware(), // 还原可信网关写入的身份
			authzMiddleware.Server(authzService, authzPolicy),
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

	// Register message services
	v1.RegisterNotificationServiceHTTPServer(srv, notification)
	v1.RegisterTemplateServiceHTTPServer(srv, template)
	v1.RegisterEmailServiceHTTPServer(srv, email)
	v1.RegisterSMSServiceHTTPServer(srv, sms)
	v1.RegisterImServiceHTTPServer(srv, im)

	return srv
}
