package server

import (
	v1 "github.com/aqcool/cool-platform/api/message/v1"
	"github.com/aqcool/cool-platform/app/message/internal/service"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/aqcool/cool-platform/pkg/config"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(
	c *config.Server,
	notification *service.NotificationService,
	template *service.TemplateService,
	email *service.EmailService,
	sms *service.SMSService,
	im *service.ImService,
	logger log.Logger,
) *grpc.Server {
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

	// Register message services
	v1.RegisterNotificationServiceServer(srv, notification)
	v1.RegisterTemplateServiceServer(srv, template)
	v1.RegisterEmailServiceServer(srv, email)
	v1.RegisterSMSServiceServer(srv, sms)
	v1.RegisterImServiceServer(srv, im)

	return srv
}