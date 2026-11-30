package server

import (
	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data"
	"github.com/aqcool/cool-platform/app/core/internal/service"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/aqcool/cool-platform/app/core/internal/infra/authz"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utils"
	"github.com/aqcool/cool-platform/pkg/config"

	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(
	c *config.Server,
	dbKeyVerifier *data.DBKeyVerifierImpl,
	authzClient *authz.Client,
	account *service.AccountService,
	authService *service.AuthService,
	role *service.RoleService,
	menu *service.MenuService,
	dept *service.DeptService,
	post *service.PostService,
	configuration *service.ConfigurationService,
	tenant *service.TenantService,
	blacklist *service.BlacklistService,
	permission *service.PermissionService,
) (*grpc.Server, error) {
	// 使用数据库密钥验证（用于直接调用）
	authMiddleware := auth.GRPCMiddlewareWithDBKeyVerifier(dbKeyVerifier)

	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			authMiddleware,
			authz.GRPCMiddleware(authzClient),
			pkgMiddleware.HeaderAuthMiddleware(), // 从 Header 读取用户信息（由 Gateway 注入）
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
	v1.RegisterAuthServiceServer(srv, authService)
	v1.RegisterRoleServiceServer(srv, role)
	v1.RegisterMenuServiceServer(srv, menu)
	v1.RegisterDeptServiceServer(srv, dept)
	v1.RegisterPostServiceServer(srv, post)
	v1.RegisterConfigurationServiceServer(srv, configuration)
	v1.RegisterTenantServiceServer(srv, tenant)
	v1.RegisterBlacklistServiceServer(srv, blacklist)
	v1.RegisterPermissionServiceServer(srv, permission)
	return srv, nil
}
