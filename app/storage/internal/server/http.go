package server

import (
	v1 "github.com/aqcool/cool-platform/api/storage/v1"
	"github.com/aqcool/cool-platform/pkg/config"
	"github.com/aqcool/cool-platform/app/storage/internal/service"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	kratosjson "github.com/go-kratos/kratos/v2/encoding/json"

	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// NewHTTPServer creates an HTTP server.
func NewHTTPServer(c *config.Server, fileSvc *service.FileService, tenantStorageConfigSvc *service.TenantStorageConfigService) *http.Server {

	kratosjson.MarshalOptions.UseProtoNames = true

	srv := http.NewServer(
		http.Address(c.Http.Addr),
		http.Timeout(c.Http.Timeout.Duration),
		http.Middleware(
			recovery.Recovery(),
			pkgMiddleware.HeaderAuthMiddleware(), // 从 Header 读取用户信息（由 Gateway 注入）
		),
	)

	v1.RegisterFileServiceHTTPServer(srv, fileSvc)
	v1.RegisterTenantStorageConfigServiceHTTPServer(srv, tenantStorageConfigSvc)

	return srv
}
