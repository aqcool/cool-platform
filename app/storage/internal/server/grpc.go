package server

import (
	v1 "github.com/aqcool/cool-platform/api/gen/storage/v1"
	"github.com/aqcool/cool-platform/app/storage/internal/service"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzMiddleware "github.com/aqcool/cool-platform/pkg/authz/middleware"
	"github.com/aqcool/cool-platform/pkg/config"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
)

// NewGRPCServer creates a gRPC server.
func NewGRPCServer(
	c *config.Server,
	fileSvc *service.FileService,
	authzService pkgAuthz.Service,
	authzPolicy pkgAuthz.PolicyResolver,
) *grpc.Server {

	srv := grpc.NewServer(
		grpc.Address(c.Grpc.Addr),
		grpc.Timeout(c.Grpc.Timeout.Duration),
		grpc.Middleware(
			recovery.Recovery(),
			pkgMiddleware.TrustedIdentityMiddleware(), // 还原可信网关写入的身份
			authzMiddleware.Server(authzService, authzPolicy),
		),
	)

	v1.RegisterFileServiceServer(srv, fileSvc)

	return srv
}
