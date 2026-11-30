package data

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/conf"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/infra/event"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utility/captcha"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	"github.com/aqcool/cool-platform/pkg/config"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/aqcool/cool-platform/pkg/utility/utils"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3/registry"
	"github.com/google/wire"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/yitter/idgenerator-go/idgen"
	clientv3 "go.etcd.io/etcd/client/v3"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	NewEntClient,
	NewRedisClient,
	NewPolicyChecker,
	NewAuthzService,
	wire.Bind(new(biz.AuthorizationService), new(*casbinAuthzService)),
	wire.Bind(new(pkgAuthz.Service), new(*casbinAuthzService)),
	NewAccountRepo,

	NewRoleRepo,
	NewDeptRepo,
	NewPostRepo,
	NewConfigurationRepo,
	NewAPIKeyRepo,
	NewLoginSessionRepo,
	NewLockoutPolicyRepo,
	NewOAuthClientRepo,
	NewAuthorizationCodeStore,
	NewOAuthTokenRepoAdapter,
	NewOAuthConsentRepo,
	NewTenantRepo,
	NewCaptcha,
	NewDeviceTrustRepo,
	NewTwoFactorRepo,
	NewOAuthRepo,
	NewOAuthProviderRepo,
	NewExternalOAuthClientFactory,
	NewPermissionGroupRepo,
	NewPermissionRepo,
	NewEtcdClient,
	NewRegistrar,
	NewDiscovery,
	NewRiskAssessor,
	NewTenantResolver,
	NewSessionEventRepo,
	NewLoginAuditRepo,
	NewAuditLogRecorder,
	NewEventPublisher,
	NewGeoIPService,
	NewCertificateRepo,
	NewWebAuthNCredentialRepo,
	NewWebAuthNChallengeRepo,
	NewWebAuthNVerifierAdapter,
	NewDeviceTrustQuery,
	AuthProviderSet,
	NewLokiClientProvider,
)

// NewLokiClientProvider 根据 Observability 配置创建 Loki 客户端。
// Loki 仅承载 serve_log/access_log；login_log 已由 PostgreSQL 提供。
func NewLokiClientProvider(obs *conf.Observability) biz.LokiClient {
	if obs == nil || obs.Loki == nil || obs.Loki.Endpoint == "" {
		return nil
	}
	return NewLokiClient(obs.Loki.Endpoint, obs.Loki.QueryTimeout)
}

type Data struct {
	db         *ent.Client
	redis      *redis.Client
	etcdClient *clientv3.Client
	auditLog   *auditLogStore
}

func NewData(c *conf.Data, entClient *ent.Client, redis *redis.Client, etcdClient *clientv3.Client, logger *slog.Logger) (*Data, func(), error) {
	workerId, err := strconv.Atoi(os.Getenv("WORKER_ID"))
	if err != nil && workerId == 0 {
		workerId = 1
	}
	idgen.SetIdGenerator(idgen.NewIdGeneratorOptions(uint16(workerId)))

	auditStore := newAuditLogStore(entClient, logger)
	data := &Data{
		db:         entClient,
		redis:      redis,
		etcdClient: etcdClient,
		auditLog:   auditStore,
	}

	cleanup := func() {
		auditStore.Close()
		redis.Close()
		etcdClient.Close()
	}
	return data, cleanup, nil
}

func NewEntClient(c *conf.Data) *ent.Client {
	db, err := ent.Open(c.Database.Driver, c.Database.Source)
	if err != nil {
		panic(fmt.Errorf("connect database: %w", err))
	}

	// schema 迁移（生产建议用 Atlas 等版本化工具）
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err = db.Schema.Create(ctx); err != nil {
		db.Close()
		panic(fmt.Sprintf("failed creating schema resources: %v", err))
	}
	registerTenantGuard(db)
	return db
}

func NewRedisClient(c *conf.Data) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:         c.Redis.Addr,
		Password:     c.Redis.Password,
		ReadTimeout:  c.Redis.ReadTimeout.Duration,
		WriteTimeout: c.Redis.WriteTimeout.Duration,
	})
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		panic(fmt.Sprintf("redis connection failed: %v", err))
	}
	return client
}

func NewPolicyChecker(redis *redis.Client, geoipService *utils.GeoIPService, logger *slog.Logger) *pkgAuthz.PolicyChecker {
	return pkgAuthz.NewPolicyChecker(redis, geoipService, logger)
}

func NewAuthzService(
	c *conf.Data,
	redis *redis.Client,
	policyChecker *pkgAuthz.PolicyChecker,
	logger *slog.Logger,
) (*casbinAuthzService, func(), error) {
	svc, err := newCasbinAuthz(c.Database.Driver, c.Database.Source, policyChecker, redis, logger)
	if err != nil {
		return nil, nil, fmt.Errorf("create casbin authz service: %w", err)
	}
	return svc, svc.Close, nil
}

func NewGeoIPService(c *conf.Data) *utils.GeoIPService {
	if c.Geoip == nil || c.Geoip.DbPath == "" {
		return nil
	}
	svc, err := utils.NewGeoIPService(c.Geoip.DbPath)
	if err != nil {
		slog.Warn(fmt.Sprintf("Failed to load GeoIP database from %s: %v", c.Geoip.DbPath, err))
		return nil
	}
	slog.Info(fmt.Sprintf("GeoIP database loaded from %s", c.Geoip.DbPath))
	return svc
}

// NewRiskAssessor 创建风险评估器
func NewRiskAssessor(c *conf.Data, rdb *redis.Client, deviceTrustRepo biz.DeviceTrustRepo, geoipService *utils.GeoIPService) *biz.RiskAssessor {
	return biz.NewRiskAssessor(
		newRiskStateStore(rdb),
		deviceTrustRepo,
		geoipService,
		10, // maxFailCount
		30, // trustDays
	)
}

// NewEtcdClient creates a new etcd client.
func NewEtcdClient(registryConf *config.Registry) *clientv3.Client {
	etcdConf := registryConf.Etcd
	if etcdConf == nil {
		return nil
	}

	cfg := clientv3.Config{
		Endpoints: etcdConf.Endpoints,
	}
	if etcdConf.Username != "" {
		cfg.Username = etcdConf.Username
	}
	if etcdConf.Password != "" {
		cfg.Password = etcdConf.Password
	}

	client, err := clientv3.New(cfg)
	if err != nil {
		panic(fmt.Sprintf("failed to create etcd client: %v", err))
	}

	return client
}

// NewRegistrar creates a new etcd registrar.
func NewRegistrar(client *clientv3.Client) registry.Registrar {
	return etcd.New(client)
}

// NewDiscovery creates a new etcd discovery.
func NewDiscovery(client *clientv3.Client) registry.Discovery {
	return etcd.New(client)
}

// TenantResolverAdapter 适配 tenantRepo 到 middleware.TenantResolver 接口
type TenantResolverAdapter struct {
	repo *tenantRepo
}

// NewTenantResolver 创建租户解析器
func NewTenantResolver(data *Data) middleware.TenantResolver {
	return &TenantResolverAdapter{repo: &tenantRepo{data: data}}
}

// ResolveBySlug 通过 slug 解析租户ID
func (a *TenantResolverAdapter) ResolveBySlug(ctx context.Context, slug string) (int64, int, error) {
	return a.repo.ResolveBySlug(ctx, slug)
}

// GetTenant 获取租户信息
func (a *TenantResolverAdapter) GetTenant(ctx context.Context, tenantID int64) (*middleware.TenantInfo, error) {
	return a.repo.GetTenantInfo(ctx, tenantID)
}

// Ensure TenantResolverAdapter implements middleware.TenantResolver
var _ middleware.TenantResolver = (*TenantResolverAdapter)(nil)

// NewEventPublisher 创建事件发布器
func NewEventPublisher(store event.EventStore, logger *slog.Logger) event.Publisher {
	return event.NewPublisher(store, logger, 1000)
}

// NewCaptcha 创建验证码引擎
func NewCaptcha(data *Data) *captcha.Engine {
	repo := captcha.NewRedisStore(data.redis, "captcha:", 5*time.Minute)
	return captcha.NewEngine(repo)
}
