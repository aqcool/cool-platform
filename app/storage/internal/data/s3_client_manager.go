package data

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	filebiz "github.com/aqcool/cool-platform/app/storage/internal/biz/file"
	"github.com/aqcool/cool-platform/app/storage/internal/conf"
	"github.com/aws/aws-sdk-go-v2/aws"
	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// tenantClientCache wraps a cached S3 client with expiration.
type tenantClientCache struct {
	client    filebiz.S3Client
	bucket    string
	createdAt time.Time
}

const clientCacheTTL = 10 * time.Minute

// S3ClientManager manages S3 clients with tenant-level configuration support.
type S3ClientManager struct {
	defaultClient    *S3Client
	tenantClients    sync.Map // tenant_id -> *tenantClientCache
	defaultConfig    *conf.Storage
	coreConfigClient *CoreConfigClient
	log              *slog.Logger
}

// NewS3ClientManager creates a new S3 client manager.
func NewS3ClientManager(defaultClient *S3Client, defaultConfig *conf.Storage, coreConfigClient *CoreConfigClient, logger *slog.Logger) *S3ClientManager {
	return &S3ClientManager{
		defaultClient:    defaultClient,
		defaultConfig:    defaultConfig,
		coreConfigClient: coreConfigClient,
		log:              logger.With("module", "data/s3-client-manager"),
	}
}

// GetClient returns the S3 client for a tenant (tenant config priority).
func (m *S3ClientManager) GetClient(ctx context.Context, tenantID int64) (filebiz.S3Client, error) {
	// 1. Check cache for tenant client (with TTL)
	if cached, ok := m.tenantClients.Load(tenantID); ok {
		entry := cached.(*tenantClientCache)
		if time.Since(entry.createdAt) < clientCacheTTL {
			return entry.client, nil
		}
		// Cache expired, remove it
		m.tenantClients.Delete(tenantID)
	}

	// 2. Query tenant config via Core RPC
	tenantConfig, err := m.coreConfigClient.GetTenantStorageConfig(ctx, tenantID)
	if err != nil {
		// Query failed, use default config
		m.log.Warn(fmt.Sprintf("failed to query tenant config for tenant %d: %v, using default config", tenantID, err))
		return m.defaultClient, nil
	}

	// 3. If tenant has no custom config, use default config
	if tenantConfig == nil || !tenantConfig.IsCustom {
		return m.defaultClient, nil
	}

	// 4. Create tenant-specific client
	client, err := m.createTenantClient(tenantConfig)
	if err != nil {
		// Creation failed, use default config
		m.log.Warn(fmt.Sprintf("failed to create tenant client for tenant %d: %v, using default config", tenantID, err))
		return m.defaultClient, nil
	}

	// 5. Cache tenant client with TTL
	m.tenantClients.Store(tenantID, &tenantClientCache{
		client:    client,
		bucket:    tenantConfig.Bucket,
		createdAt: time.Now(),
	})

	return client, nil
}

// GetDefaultBucket returns the default bucket name for a tenant.
func (m *S3ClientManager) GetDefaultBucket(tenantID int64) string {
	// Check cache for tenant client (with TTL)
	if cached, ok := m.tenantClients.Load(tenantID); ok {
		entry := cached.(*tenantClientCache)
		if time.Since(entry.createdAt) < clientCacheTTL {
			return entry.bucket
		}
	}

	// Use default bucket
	return m.defaultClient.GetBucket()
}

func (m *S3ClientManager) GetPlatformClient() filebiz.S3Client {
	return m.defaultClient
}

func (m *S3ClientManager) GetPlatformBucket() string {
	return m.defaultClient.GetBucket()
}

// InvalidateClient clears the tenant client cache (call after config update).
func (m *S3ClientManager) InvalidateClient(tenantID int64) {
	m.tenantClients.Delete(tenantID)
}

// createTenantClient creates a tenant-specific S3 client from RPC response.
func (m *S3ClientManager) createTenantClient(config *v1.TenantStorageConfigResponse) (*S3Client, error) {
	// Load AWS SDK configuration
	awsCfg, err := awscfg.LoadDefaultConfig(context.TODO(),
		awscfg.WithRegion(config.Region),
		awscfg.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			config.AccessKey,
			config.SecretKey,
			"",
		)),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	// Create S3 client
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		// Custom endpoint
		if config.Endpoint != "" {
			endpoint := config.Endpoint
			// Ensure endpoint has protocol prefix
			if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
				if config.UseSsl {
					endpoint = "https://" + endpoint
				} else {
					endpoint = "http://" + endpoint
				}
			}
			o.BaseEndpoint = aws.String(endpoint)
		}
		// Disable HTTPS
		if !config.UseSsl {
			o.EndpointOptions.DisableHTTPS = true
		}
		// 强制使用路径样式，防止桶名被拼成子域名（MinIO/自建S3需要）
		o.UsePathStyle = true
	})

	uploadExpire := config.UploadExpire
	if uploadExpire <= 0 {
		uploadExpire = int32(m.defaultConfig.Presign.UploadExpires)
	}
	downloadExpire := config.DownloadExpire
	if downloadExpire <= 0 {
		downloadExpire = int32(m.defaultConfig.Presign.DownloadExpires)
	}

	return &S3Client{
		client:         client,
		bucket:         config.Bucket,
		uploadExpire:   uploadExpire,
		downloadExpire: downloadExpire,
		log:            m.log,
	}, nil
}
