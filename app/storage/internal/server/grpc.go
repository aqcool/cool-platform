package server

import (
	v1 "github.com/aqcool/cool-platform/api/storage/v1"
	"github.com/aqcool/cool-platform/pkg/config"
	"github.com/aqcool/cool-platform/app/storage/internal/service"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"

	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer creates a gRPC server.
func NewGRPCServer(c *config.Server, fileSvc *service.FileService, tenantStorageConfigSvc *service.TenantStorageConfigService) *grpc.Server {

	srv := grpc.NewServer(
		grpc.Address(c.Grpc.Addr),
		grpc.Timeout(c.Grpc.Timeout.Duration),
		grpc.Middleware(
			recovery.Recovery(),
			pkgMiddleware.HeaderAuthMiddleware(), // 从 Header 读取用户信息（由 Gateway 注入）
		),
	)

	v1.RegisterFileServiceServer(srv, fileSvc)
	v1.RegisterTenantStorageConfigServiceServer(srv, tenantStorageConfigSvc)

	return srv
}
