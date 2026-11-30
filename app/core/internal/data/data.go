package data

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/conf"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/account"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/tenant"
	"github.com/aqcool/cool-platform/app/core/internal/infra/authz"
	"github.com/aqcool/cool-platform/app/core/internal/infra/action"
	"github.com/aqcool/cool-platform/app/core/internal/infra/captcha"
	"github.com/aqcool/cool-platform/pkg/event"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utils"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/aqcool/cool-platform/app/core/internal/infra/risk"
	"github.com/aqcool/cool-platform/pkg/config"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/registry"
	_ "github.com/go-sql-driver/mysql"
	"github.com/google/wire"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/yitter/idgenerator-go/idgen"
	clientv3 "go.etcd.io/etcd/client/v3"
	"golang.org/x/crypto/bcrypt"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	NewRedisClient,
	NewAuthzClient,
	NewAccountRepo,
	NewRoleRepo,
	NewMenuRepo,
	NewDeptRepo,
	NewPostRepo,
	NewConfigurationRepo,
	NewAPIKeyRepo,
	NewLoginSessionRepo,
	NewLockoutPolicyRepo,
	NewOAuthClientRepo,
	NewAuthorizationCodeStore,
	NewOAuthServer,
	NewOAuthConsentRepo,
	NewSAMLProviderRepo,
	NewSAMLBindingRepo,
	NewSAMLService,
	NewTenantRepo,
	NewDictRepo,
	NewBlacklistRepo,
	NewCaptcha,
	NewDeviceTrustRepo,
	NewTwoFactorRepo,
	NewOAuthRepo,
	NewOAuthProviderRepo,
	NewPermissionGroupRepo,
	NewPermissionRepo,
	NewEtcdClient,
	NewRegistrar,
	NewDiscovery,
	NewRiskAssessor,
	NewAPIKeyLoader,
	NewAPIKeyValidator,
	NewTenantResolver,
	NewSessionEventRepo,
	NewEventPublisher,
	NewMfaPolicyRepo,
	NewAuthActionRepo,
	NewActionExecutionLogRepo,
	NewGeoIPService,
	NewActionEngine,
	NewAuditLogRepo,
	NewKeyRepo,
	NewKeyManager,
	NewWebAuthNCredentialRepo,
	NewWebAuthNChallengeRepo,
	NewWebAuthNVerifierAdapter,
	wire.Bind(new(biz.DeviceTrustRepo), new(*deviceTrustRepo)),
	wire.Bind(new(biz.DeviceTrustManager), new(*deviceTrustRepo)),
	wire.Bind(new(biz.TwoFactorRepo), new(*twoFactorRepo)),
	wire.Bind(new(middleware.TenantResolver), new(*TenantResolverAdapter)),
	wire.Bind(new(biz.MfaPolicyRepo), new(*MfaPolicyRepo)),
	wire.Bind(new(biz.ActionRepository), new(*AuthActionRepo)),
	wire.Bind(new(biz.ExecutionLogRepository), new(*ActionExecutionLogRepo)),
	wire.Bind(new(action.ActionRepository), new(*AuthActionRepo)),
	wire.Bind(new(action.ExecutionLogRepository), new(*ActionExecutionLogRepo)),
	AuthProviderSet,
)

// Data is a struct that contains the database client.
type Data struct {
	db         *ent.Client
	redis      *redis.Client
	etcdClient *clientv3.Client
}

func NewData(c *conf.Data, authzClient *authz.Client, redis *redis.Client, etcdClient *clientv3.Client, logger log.Logger) (*Data, func()) {
	// 初始化 雪花ID
	workerId, err := strconv.Atoi(os.Getenv("WORKER_ID"))
	if err != nil && workerId == 0 {
		workerId = 1
	}
	idgen.SetIdGenerator(idgen.NewIdGeneratorOptions(uint16(workerId)))
	db, err := ent.Open(c.Database.Driver, c.Database.Source)
	if err != nil {
		panic("数据库连接失败，请检查配置")
	}
	// 使用超时 context 进行数据库迁移
	// 注意：生产环境建议使用 Atlas 等版本化迁移工具
	// 参见: https://atlasgo.io/
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err = db.Schema.Create(ctx); err != nil {
		panic(fmt.Sprintf("数据库迁移失败%s", err.Error()))
	}

	data := &Data{
		db:         db,
		redis:      redis,
		etcdClient: etcdClient,
	}

	if err := InitData(data, c, authzClient, logger); err != nil {
		panic(fmt.Errorf("init data failed: %w", err))
	}

	cleanup := func() {
		db.Close()
		redis.Close()
		etcdClient.Close()
	}
	return data, cleanup
}

// initDefaultTenantAndAdmin initializes the default tenant (master) and admin account.
// Returns the admin user ID if created, 0 if already exists.
func initDefaultTenantAndAdmin(ctx context.Context, client *ent.Client, authzClient *authz.Client) (int64, error) {
	now := time.Now()

	// Check if tenant already exists by slug
	existingTenant, err := client.Tenant.Query().Where(tenant.Slug("master")).First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return 0, err
	}

	var tenantID int64
	if existingTenant != nil {
		tenantID = existingTenant.ID
		log.Info("Default tenant already exists, skipping creation")
	} else {
		// Create default tenant with generated ID
		tenantID = idgen.NextId()
		_, err = client.Tenant.Create().
			SetID(tenantID).
			SetName("Master").
			SetSlug("master").
			SetType(1).   // 企业类型
			SetStatus(1). // 正常状态
			SetMaxUsers(100).
			SetMaxStorage(10).
			SetCreatedAt(now).
			SetUpdatedAt(now).
			Save(ctx)
		if err != nil {
			log.Warnf("Failed to create default tenant: %v", err)
			return 0, err
		}
		log.Info("Default tenant 'Master' created successfully")
	}

	// Check if admin account already exists
	adminExists, err := client.Account.Query().Where(account.Username("admin")).Exist(ctx)
	if err != nil {
		return 0, err
	}

	if adminExists {
		log.Info("Admin account already exists, skipping creation")
		return 0, nil
	}

	// Hash the default password "123456" using bcrypt
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	// Create default admin account
	adminID := idgen.NextId()
	_, err = client.Account.Create().
		SetID(adminID).
		SetTenantID(tenantID).
		SetDeptID(int64(0)).
		SetUsername("admin").
		SetPasswordHash(string(passwordHash)).
		SetSalt("bcrypt"). // bcrypt doesn't need separate salt
		SetRealName("Administrator").
		SetEmail("admin@master.local").
		SetMobile("").
		SetAvatar("").
		SetSex(0).
		SetRemark("Default super administrator").
		SetStatus(1).                           // 正常状态
		SetAccess(account.AccessPlatformAdmin). // 超级管理员权限
		SetName("Administrator").
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Warnf("Failed to create admin account: %v", err)
		return 0, err
	}
	log.Info("Default admin account 'admin' created successfully")

	// Sync to OpenFGA
	// 1. User belongs to tenant
	if err := authzClient.Write(ctx,
		fmt.Sprintf("user:%d", adminID),
		"tenant",
		fmt.Sprintf("tenant:%d", tenantID),
	); err != nil {
		log.Warnf("Failed to add user-tenant relation in OpenFGA: %v", err)
	} else {
		log.Info("User-tenant relation added to OpenFGA")
	}

	// 2. User is tenant admin
	if err := authzClient.Write(ctx,
		fmt.Sprintf("tenant:%d", tenantID),
		"admin",
		fmt.Sprintf("user:%d", adminID),
	); err != nil {
		log.Warnf("Failed to add tenant-admin relation in OpenFGA: %v", err)
	} else {
		log.Info("Tenant-admin relation added to OpenFGA")
	}

	return adminID, nil
}

// NewRedisClient creates a new Redis client.
func NewRedisClient(c *conf.Data) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:         c.Redis.Addr,
		Password:     c.Redis.Password,
		ReadTimeout:  c.Redis.ReadTimeout.Duration,
		WriteTimeout: c.Redis.WriteTimeout.Duration,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		panic(fmt.Sprintf("redis connection failed: %v", err))
	}

	return client
}

// NewAuthzClient creates a new OpenFGA authorization client.
// Panics if OpenFGA is not configured or connection fails.
func NewAuthzClient(c *conf.Data) *authz.Client {
	if c.Openfga == nil || c.Openfga.ApiUrl == "" {
		panic("OpenFGA config is required")
	}

	timeout := time.Duration(30) * time.Second
	if c.Openfga.Timeout.Duration > 0 {
		timeout = c.Openfga.Timeout.Duration
	}

	client, err := authz.NewClient(&authz.Config{
		APIUrl:  c.Openfga.ApiUrl,
		StoreID: c.Openfga.StoreId,
		Timeout: timeout,
	})
	if err != nil {
		panic(fmt.Sprintf("OpenFGA connection failed: %v", err))
	}

	return client
}

// NewGeoIPService creates a GeoIP service
func NewGeoIPService(c *conf.Data) *utils.GeoIPService {
	if c.Geoip == nil || c.Geoip.DbPath == "" {
		return nil
	}
	svc, err := utils.NewGeoIPService(c.Geoip.DbPath)
	if err != nil {
		log.Warnf("Failed to load GeoIP database from %s: %v", c.Geoip.DbPath, err)
		return nil
	}
	log.Infof("GeoIP database loaded from %s", c.Geoip.DbPath)
	return svc
}

// NewRiskAssessor 创建风险评估器
func NewRiskAssessor(c *conf.Data, rdb *redis.Client, deviceTrustRepo *deviceTrustRepo, geoipService *utils.GeoIPService) *risk.RiskAssessor {
	return risk.NewRiskAssessor(
		rdb,
		deviceTrustRepo,
		geoipService,
		10, // maxFailCount
		30, // trustDays
	)
}

// NewActionEngine 创建 Action 执行引擎
func NewActionEngine(repo action.ActionRepository, logRepo action.ExecutionLogRepository, logger log.Logger) *action.Engine {
	return action.NewEngine(repo, logRepo, logger)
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
func NewTenantResolver(repo biz.TenantRepo) *TenantResolverAdapter {
	return &TenantResolverAdapter{repo: repo.(*tenantRepo)}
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
func NewEventPublisher(store event.EventStore, logger log.Logger) event.Publisher {
	return event.NewPublisher(store, logger, 1000)
}

// NewCaptcha 创建验证码引擎
func NewCaptcha(data *Data) *captcha.Engine {
	repo := captcha.NewRedisStore(data.redis, "captcha:", 5*time.Minute)
	return captcha.NewEngine(repo)
}