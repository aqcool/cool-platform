package data

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/app/storage/internal/biz"
	"github.com/aqcool/cool-platform/app/storage/internal/conf"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"
	"github.com/aws/aws-sdk-go-v2/aws"
	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/go-kratos/kratos/v2/log"
)

// tenantClientCache wraps a cached S3 client with expiration.
type tenantClientCache struct {
	client    *S3Client
	createdAt time.Time
}

const clientCacheTTL = 10 * time.Minute

// S3ClientManager manages S3 clients with tenant-level configuration support.
type S3ClientManager struct {
	defaultClient  *S3Client
	tenantClients  sync.Map // tenant_id -> *tenantClientCache
	defaultConfig  *conf.Storage
	configRepo     biz.TenantStorageConfigRepo
	log            *log.Helper
}

// NewS3ClientManager creates a new S3 client manager.
func NewS3ClientManager(defaultClient *S3Client, defaultConfig *conf.Storage, configRepo biz.TenantStorageConfigRepo, logger log.Logger) biz.S3ClientManager {
	return &S3ClientManager{
		defaultClient: defaultClient,
		defaultConfig: defaultConfig,
		configRepo:    configRepo,
		log:           log.NewHelper(log.With(logger, "module", "data/s3-client-manager")),
	}
}

// GetClient returns the S3 client for a tenant (tenant config priority).
func (m *S3ClientManager) GetClient(ctx context.Context, tenantID int64) (biz.S3Client, error) {
	// 1. Check cache for tenant client (with TTL)
	if cached, ok := m.tenantClients.Load(tenantID); ok {
		entry := cached.(*tenantClientCache)
		if time.Since(entry.createdAt) < clientCacheTTL {
			return entry.client, nil
		}
		// Cache expired, remove it
		m.tenantClients.Delete(tenantID)
	}

	// 2. Query tenant config
	tenantConfig, err := m.configRepo.FindByTenantID(ctx, tenantID)
	if err != nil {
		// Query failed, use default config
		m.log.Warnf("failed to query tenant config for tenant %d: %v, using default config", tenantID, err)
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
		m.log.Warnf("failed to create tenant client for tenant %d: %v, using default config", tenantID, err)
		return m.defaultClient, nil
	}

	// 5. Cache tenant client with TTL
	m.tenantClients.Store(tenantID, &tenantClientCache{
		client:    client,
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
			return entry.client.GetBucket()
		}
	}

	// Use default bucket
	return m.defaultClient.GetBucket()
}

// InvalidateClient clears the tenant client cache (call after config update).
func (m *S3ClientManager) InvalidateClient(tenantID int64) {
	m.tenantClients.Delete(tenantID)
}

// createTenantClient creates a tenant-specific S3 client.
func (m *S3ClientManager) createTenantClient(config *ent.TenantStorageConfig) (*S3Client, error) {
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
	})

	return &S3Client{
		client:         client,
		bucket:         config.Bucket,
		uploadExpire:   config.UploadExpire,
		downloadExpire: config.DownloadExpire,
		log:            m.log,
	}, nil
}