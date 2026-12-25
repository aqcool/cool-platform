package server

import (
	v1 "github.com/aqcool/cool-platform/api/gen/license/v1"
	"github.com/aqcool/cool-platform/app/license/internal/service"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzMiddleware "github.com/aqcool/cool-platform/pkg/authz/middleware"
	"github.com/aqcool/cool-platform/pkg/config"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// NewGRPCServer 创建 License gRPC 服务并注册健康检查探针。
func NewGRPCServer(
	c *config.Server,
	productSvc *service.ProductService,
	planSvc *service.PlanService,
	licenseSvc *service.LicenseService,
	machineSvc *service.MachineService,
	auditSvc *service.AuditService,
	authzService pkgAuthz.Service,
	authzPolicy pkgAuthz.PolicyResolver,
) *grpc.Server {
	opts := []grpc.ServerOption{
		grpc.CustomHealth(),
		grpc.Middleware(
			recovery.Recovery(),
			pkgMiddleware.TrustedIdentityMiddleware(),
			authzMiddleware.Server(authzService, authzPolicy),
		),
	}
	if c != nil && c.Grpc != nil {
		if c.Grpc.Network != "" {
			opts = append(opts, grpc.Network(c.Grpc.Network))
		}
		if c.Grpc.Addr != "" {
			opts = append(opts, grpc.Address(c.Grpc.Addr))
		}
		if c.Grpc.Timeout.Duration > 0 {
			opts = append(opts, grpc.Timeout(c.Grpc.Timeout.Duration))
		}
	}

	srv := grpc.NewServer(opts...)
	healthSrv := health.NewServer()
	healthSrv.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	healthSrv.SetServingStatus("license", grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(srv, healthSrv)

	v1.RegisterProductServiceServer(srv, productSvc)
	v1.RegisterPlanServiceServer(srv, planSvc)
	v1.RegisterLicenseServiceServer(srv, licenseSvc)
	v1.RegisterMachineServiceServer(srv, machineSvc)
	v1.RegisterAuditServiceServer(srv, auditSvc)
	return srv
}
