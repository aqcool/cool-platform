package server

import (
	v1 "github.com/aqcool/cool-platform/api/message/v1"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/service"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/aqcool/cool-platform/pkg/config"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(
	c *config.Server,
	notification *service.NotificationService,
	template *service.TemplateService,
	email *service.EmailService,
	sms *service.SMSService,
	im *service.ImService,
	proxyUC *biz.ProxyUsecase,
	logger log.Logger,
) *http.Server {
	var opts = []http.ServerOption{
		http.Middleware(
			recovery.Recovery(),
			pkgMiddleware.HeaderAuthMiddleware(), // 从 Header 读取用户信息（由 Gateway 注入）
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

	// Register Centrifugo proxy routes (bypass JWT auth via noAuthPaths)
	registerProxyRoutes(srv, proxyUC, logger)

	return srv
}