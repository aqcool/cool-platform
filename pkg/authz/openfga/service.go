package openfga

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/aqcool/cool-platform/pkg/config"
)

var _ authz.Service = (*Service)(nil)

// ServiceConfig 描述微服务接入 OpenFGA 授权与只读权限目录所需的配置。
// 当传入自定义 Permissions（如 StaticPermissionCatalog）时，不再打开授权数据库连接。
type ServiceConfig struct {
	Driver      string
	Source      string
	Permissions authz.RoutePermissionResolver
	OpenFGA     *config.OpenFGA
	Logger      *slog.Logger
	LogModule   string
}

// Service 为非 Core 微服务提供统一的 OpenFGA 鉴权与路由权限解析能力。
type Service struct {
	Client      *Client
	Permissions authz.RoutePermissionResolver
	dbDriver    *sql.Driver
	log         *slog.Logger
}

// NewService 初始化权限目录与 OpenFGA 客户端。
func NewService(cfg ServiceConfig) (*Service, error) {
	permissions := cfg.Permissions
	var driver *sql.Driver
	if permissions == nil {
		if cfg.Driver == "" || cfg.Source == "" {
			return nil, fmt.Errorf("authz database driver and source are required when permissions resolver is nil")
		}
		opened, err := sql.Open(cfg.Driver, cfg.Source)
		if err != nil {
			return nil, fmt.Errorf("open authz permission catalog db: %w", err)
		}
		driver = opened
		permissions = authz.NewPermissionCatalog(driver)
	}

	logger := cfg.Logger
	if logger != nil && cfg.LogModule != "" {
		logger = logger.With("module", cfg.LogModule)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := NewClient(ctx, cfg.OpenFGA, logger)
	if err != nil {
		if driver != nil {
			_ = driver.Close()
		}
		return nil, err
	}

	return &Service{
		Client:      client,
		Permissions: permissions,
		dbDriver:    driver,
		log:         logger,
	}, nil
}

// Close 释放权限目录只读数据库连接。
func (s *Service) Close() {
	if s != nil && s.dbDriver != nil {
		_ = s.dbDriver.Close()
	}
}

// Authorize 使用 OpenFGA 裁决身份主体是否拥有目标权限码。
func (s *Service) Authorize(ctx context.Context, request authz.Request) (bool, error) {
	if request.Permission == "" || request.Claims.TenantID <= 0 {
		return false, nil
	}

	switch request.Claims.SubjectType {
	case authn.SubjectAPIKey, authn.SubjectOAuthClient:
		return authz.ClaimsGrantPermission(request.Claims, request.Permission), nil
	case authn.SubjectService:
		return false, nil
	case authn.SubjectUser:
	default:
		return false, nil
	}

	if request.Claims.UserID <= 0 {
		return false, nil
	}
	if request.Claims.IsSuper {
		return true, nil
	}
	if s == nil || s.Client == nil {
		return false, fmt.Errorf("openfga authorizer is not initialized")
	}

	return s.Client.Check(
		ctx,
		UserObject(request.Claims.UserID),
		"execute",
		PermissionObject(request.Claims.TenantID, request.Permission),
		BuildTimeWindowContext(time.Now().UTC()),
	)
}

// FindPermissionByPathMethod 根据 HTTP 路径和方法解析权威权限编码。
func (s *Service) FindPermissionByPathMethod(ctx context.Context, path, method string) (string, bool, error) {
	if s == nil || s.Permissions == nil {
		return "", false, fmt.Errorf("permission catalog is not initialized")
	}
	return s.Permissions.FindPermissionByPathMethod(ctx, path, method)
}
