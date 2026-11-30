package server

import (
	"github.com/aqcool/cool-platform/pkg/config"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(c *config.Server, logger log.Logger) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			pkgMiddleware.HeaderAuthMiddleware(), // 从 Header 读取用户信息（由 Gateway 注入）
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
	return srv
}
