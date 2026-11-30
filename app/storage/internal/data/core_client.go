package data

import (
	"context"
	"fmt"
	"time"

	"log/slog"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/storage/internal/conf"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	kratosgrpc "github.com/go-kratos/kratos/v3/transport/grpc"
	"google.golang.org/grpc"
)

// CoreConfigClient 封装到 Core 服务的 gRPC 连接，用于获取租户存储配置。
type CoreConfigClient struct {
	conn   *grpc.ClientConn
	cfgSvc v1.ConfigurationServiceClient
	log    *slog.Logger
}

// NewCoreConfigClient 创建到 Core 服务的 gRPC 客户端。
func NewCoreConfigClient(config *conf.Core, logger *slog.Logger) (*CoreConfigClient, func(), error) {
	addr := config.Addr
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 通过 Kratos gRPC Client 挂载内部 JWT 中间件，满足 Core 对内部服务接口的鉴权要求。
	conn, err := kratosgrpc.NewClient(ctx,
		kratosgrpc.WithEndpoint(addr),
		kratosgrpc.WithTimeout(10*time.Second),
		kratosgrpc.WithHealthCheck(false),
		kratosgrpc.WithMiddleware(
			pkgMiddleware.InternalJWTClientMiddleware("storage", ""),
		),
		kratosgrpc.WithOptions(
			grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(4*1024*1024)),
		),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("dial core gRPC %s: %w", addr, err)
	}

	client := &CoreConfigClient{
		conn:   conn,
		cfgSvc: v1.NewConfigurationServiceClient(conn),
		log:    logger.With("module", "data/core-client"),
	}

	client.log.Info(fmt.Sprintf("core gRPC client connected to %s", addr))
	return client, client.Close, nil
}

// Close 关闭 gRPC 连接。
func (c *CoreConfigClient) Close() {
	if c.conn != nil {
		_ = c.conn.Close()
	}
}

// GetTenantStorageConfig 通过 Core gRPC 获取租户存储配置。
func (c *CoreConfigClient) GetTenantStorageConfig(ctx context.Context, tenantID int64) (*v1.TenantStorageConfigResponse, error) {
	resp, err := c.cfgSvc.GetTenantStorageConfig(ctx, &v1.GetTenantStorageConfigRequest{TenantId: tenantID})
	if err != nil {
		c.log.Warn(fmt.Sprintf("RPC GetTenantStorageConfig failed for tenant %d: %v", tenantID, err))
		return nil, err
	}
	return resp, nil
}
