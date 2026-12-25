package server

import (
	"log/slog"

	v1 "github.com/aqcool/cool-platform/api/gen/license/v1"
	"github.com/aqcool/cool-platform/app/license/internal/service"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzMiddleware "github.com/aqcool/cool-platform/pkg/authz/middleware"
	"github.com/aqcool/cool-platform/pkg/config"
	pkgEncoding "github.com/aqcool/cool-platform/pkg/encoding"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/http"
)

// NewHTTPServer 创建 License HTTP 服务。
func NewHTTPServer(
	c *config.Server,
	logger *slog.Logger,
	productSvc *service.ProductService,
	planSvc *service.PlanService,
	licenseSvc *service.LicenseService,
	machineSvc *service.MachineService,
	auditSvc *service.AuditService,
	authzService pkgAuthz.Service,
	authzPolicy pkgAuthz.PolicyResolver,
) *http.Server {
	pkgEncoding.RegisterProtoJSONCodec()

	opts := []http.ServerOption{
		http.Filter(
			pkgMiddleware.TracingFilter("license"),
			pkgMiddleware.AccessLogFilter(pkgMiddleware.AccessLogConfig{Logger: logger}),
		),
		http.Middleware(
			recovery.Recovery(),
			pkgMiddleware.TrustedIdentityMiddleware(),
			authzMiddleware.Server(authzService, authzPolicy),
		),
	}
	if c != nil && c.Http != nil {
		if c.Http.Network != "" {
			opts = append(opts, http.Network(c.Http.Network))
		}
		if c.Http.Addr != "" {
			opts = append(opts, http.Address(c.Http.Addr))
		}
		if c.Http.Timeout.Duration > 0 {
			opts = append(opts, http.Timeout(c.Http.Timeout.Duration))
		}
	}

	srv := http.NewServer(opts...)
	v1.RegisterProductServiceHTTPServer(srv, productSvc)
	v1.RegisterPlanServiceHTTPServer(srv, planSvc)
	v1.RegisterLicenseServiceHTTPServer(srv, licenseSvc)
	v1.RegisterMachineServiceHTTPServer(srv, machineSvc)
	v1.RegisterAuditServiceHTTPServer(srv, auditSvc)
	return srv
}
