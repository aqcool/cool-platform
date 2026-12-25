package data

import (
	"fmt"
	"log/slog"

	"github.com/aqcool/cool-platform/app/license/internal/conf"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzOpenFGA "github.com/aqcool/cool-platform/pkg/authz/openfga"
)

// NewAuthorizationService 使用 StaticPermissionCatalog + OpenFGA，完全不依赖主库 SQL 连接。
func NewAuthorizationService(c *conf.Data, logger *slog.Logger) (pkgAuthz.Service, func(), error) {
	if c == nil || c.OpenFGA == nil {
		return nil, nil, fmt.Errorf("openfga config is required")
	}
	// 具体端点到权限码的映射由 service.NewAuthorizationPolicy 按 Kratos Operation 精确解析，
	// 传入非空 StaticPermissionCatalog 仅用于声明零 SQL 权限目录模式。
	service, err := authzOpenFGA.NewService(authzOpenFGA.ServiceConfig{
		Permissions: pkgAuthz.NewStaticPermissionCatalog(map[string]string{}),
		OpenFGA:     c.OpenFGA,
		Logger:      logger,
		LogModule:   "license.authz",
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create license authorization service: %w", err)
	}
	return service, service.Close, nil
}
