package server

import (
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzMiddleware "github.com/aqcool/cool-platform/pkg/authz/middleware"
	"github.com/aqcool/cool-platform/pkg/config"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// NewGRPCServer 创建 MindCore gRPC 服务。
// 当前 MindCore 业务接口统一通过 HTTP 暴露，gRPC 端口仅显式注册标准健康检查探针（grpc.health.v1.Health），
// 并为后续内部服务间 gRPC 扩展保留端口与统一鉴权中间件链。
func NewGRPCServer(
	c *config.Server,
	authzService pkgAuthz.Service,
	authzPolicy pkgAuthz.PolicyResolver,
) *grpc.Server {
	var opts = []grpc.ServerOption{
		// 使用自定义健康检查注册，避免与 Kratos 默认内置注册冲突。
		grpc.CustomHealth(),
		grpc.Middleware(
			recovery.Recovery(),
			pkgMiddleware.TrustedIdentityMiddleware(), // 还原可信网关写入的身份
			authzMiddleware.Server(authzService, authzPolicy),
		),
	}
	if c.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Grpc.Network))
	}
	if c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc.Timeout.Duration > 0 {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.Duration))
	}
	srv := grpc.NewServer(opts...)

	healthSrv := health.NewServer()
	healthSrv.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	healthSrv.SetServingStatus("mindcore", grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(srv, healthSrv)

	return srv
}
