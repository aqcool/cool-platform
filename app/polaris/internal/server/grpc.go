package server

import (
	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/utility/utils"
	"github.com/aqcool/cool-platform/app/polaris/internal/service"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzMiddleware "github.com/aqcool/cool-platform/pkg/authz/middleware"
	"github.com/aqcool/cool-platform/pkg/config"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(
	c *config.Server,
	authzService pkgAuthz.Service,
	authzPolicy pkgAuthz.PolicyResolver,
	account *service.AccountService,
	webauthn *service.WebAuthNService,
	group *service.GroupService,
	configuration *service.ConfigurationService,
	apiKey *service.APIKeyService,
) (*grpc.Server, error) {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			pkgMiddleware.TrustedIdentityMiddleware(), // 从可信服务传递的 Header 恢复身份
			authzMiddleware.Server(authzService, authzPolicy),
			utils.Middleware(),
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
	v1.RegisterAccountServiceServer(srv, account)
	v1.RegisterWebAuthNServiceServer(srv, webauthn)
	v1.RegisterGroupServiceServer(srv, group)
	v1.RegisterConfigurationServiceServer(srv, configuration)
	v1.RegisterAPIKeyServiceServer(srv, apiKey)
	return srv, nil
}
