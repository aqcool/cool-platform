package server

import (
	v1 "github.com/aqcool/cool-platform/api/gen/storage/v1"
	"github.com/aqcool/cool-platform/app/storage/internal/service"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzMiddleware "github.com/aqcool/cool-platform/pkg/authz/middleware"
	"github.com/aqcool/cool-platform/pkg/config"
	pkgEncoding "github.com/aqcool/cool-platform/pkg/encoding"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"

	"log/slog"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/http"
)

// NewHTTPServer creates an HTTP server.
func NewHTTPServer(
	c *config.Server,
	fileSvc *service.FileService,
	authzService pkgAuthz.Service,
	authzPolicy pkgAuthz.PolicyResolver,
	logger *slog.Logger,
) *http.Server {

	pkgEncoding.RegisterProtoJSONCodec()

	srv := http.NewServer(
		http.Address(c.Http.Addr),
		http.Timeout(c.Http.Timeout.Duration),
		http.Filter(
			// OTel 链路追踪（自动生成 Span）
			pkgMiddleware.TracingFilter("storage"),
			// HTTP 访问日志（记录 method/url/ip/status/耗时，标记 log_type=access_log）
			pkgMiddleware.AccessLogFilter(pkgMiddleware.AccessLogConfig{Logger: logger}),
		),
		http.Middleware(
			recovery.Recovery(),
			pkgMiddleware.TrustedIdentityMiddleware(), // 还原可信网关写入的身份
			authzMiddleware.Server(authzService, authzPolicy),
		),
	)

	v1.RegisterFileServiceHTTPServer(srv, fileSvc)

	return srv
}
