package casbin

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sync"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	stdcasbin "github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	"github.com/casbin/casbin/v3/persist"
	entadapter "github.com/casbin/ent-adapter"
	policyent "github.com/casbin/ent-adapter/ent"
	rediswatcher "github.com/casbin/redis-watcher/v2"
	"github.com/redis/go-redis/v9"

	"github.com/aqcool/cool-platform/pkg/authz"
)

const (
	defaultWatcherChannel = "casbin_policy_update"

	// RoleHierarchyDefinition 独立保存角色到父角色的继承边。用户成员关系继续使用默认 g；
	// 两类节点即使都使用裸数字 ID，也不能混入同一个角色图，否则相同 ID 会被 Casbin
	// 的自反角色关系误判为已授权。
	RoleHierarchyDefinition = "g4"
)

// Config contains the infrastructure required by the shared Casbin runtime.
type Config struct {
	Driver        string
	Source        string
	Redis         *redis.Client
	PolicyChecker *authz.PolicyChecker
	Logger        *slog.Logger
	LogModule     string
	// RequireWatcher 控制多实例策略同步是否为启动硬依赖；核心授权入口应开启，避免实例长期持有旧策略。
	RequireWatcher bool
}

// Runtime owns the shared Casbin enforcer and policy watcher lifecycle.
type Runtime struct {
	Permissions         *authz.PermissionCatalog
	db                  *sql.DB
	enforcer            *stdcasbin.SyncedEnforcer
	watcher             persist.Watcher
	policyRefreshCancel context.CancelFunc
	policyRefreshDone   chan struct{}
	closeOnce           sync.Once
	log                 *slog.Logger
}

// New creates and loads a Casbin runtime.
func New(cfg Config) (*Runtime, error) {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	if cfg.LogModule != "" {
		logger = logger.With("module", cfg.LogModule)
	}

	db, err := sql.Open(cfg.Driver, cfg.Source)
	if err != nil {
		return nil, err
	}
	ready := false
	defer func() {
		if !ready {
			_ = db.Close()
		}
	}()
	dialectName := cfg.Driver
	if dialectName == "pgx" {
		dialectName = dialect.Postgres
	}
	driver := entsql.OpenDB(dialectName, db)
	adapter, err := entadapter.NewAdapterWithClient(policyent.NewClient(policyent.Driver(driver)))
	if err != nil {
		return nil, fmt.Errorf("create casbin ent adapter: %w", err)
	}

	casbinModel, err := NewModel()
	if err != nil {
		return nil, fmt.Errorf("create casbin model: %w", err)
	}

	enforcer, err := stdcasbin.NewSyncedEnforcer(casbinModel, adapter)
	if err != nil {
		return nil, fmt.Errorf("create casbin enforcer: %w", err)
	}
	authz.RegisterCasbinFunctions(enforcer, cfg.PolicyChecker)

	runtime := &Runtime{
		db:          db,
		Permissions: authz.NewPermissionCatalog(driver),
		enforcer:    enforcer,
		log:         logger,
	}
	// 先建立 watcher 再加载策略，缩小启动加载与后续更新之间可能漏掉通知的窗口。
	if err := runtime.configureWatcher(cfg.Redis, cfg.RequireWatcher); err != nil {
		return nil, err
	}
	if err := enforcer.LoadPolicy(); err != nil {
		runtime.Close()
		return nil, fmt.Errorf("load casbin policy: %w", err)
	}
	runtime.startPolicyRefresh(cfg.PolicyChecker)
	ready = true
	return runtime, nil
}

// NewModel builds the shared RBAC-with-domains Action authorization model.
func NewModel() (model.Model, error) {
	m := model.NewModel()
	if !m.AddDef("r", "r2", authz.RequestDefWithIP) {
		return nil, fmt.Errorf("add action request definition failed")
	}
	if !m.AddDef("p", "p2", "sub, dom, obj, act") {
		return nil, fmt.Errorf("add action policy definition failed")
	}
	if !m.AddDef("g", "g", "_, _, _") {
		return nil, fmt.Errorf("add user role definition failed")
	}
	if !m.AddDef("g", RoleHierarchyDefinition, "_, _, _") {
		return nil, fmt.Errorf("add role hierarchy definition failed")
	}
	// Casbin v3 加载策略时仍会读取默认 e 断言来判断是否需要按主体优先级排序，
	// 即使实际鉴权始终通过 EnforceContext("2") 使用 e2；缺少它会在启动时 panic。
	if !m.AddDef("e", "e", "some(where (p.eft == allow))") {
		return nil, fmt.Errorf("add default policy effect failed")
	}
	if !m.AddDef("e", "e2", "some(where (p.eft == allow))") {
		return nil, fmt.Errorf("add action policy effect failed")
	}
	if !m.AddDef("m", "m2", authz.ActionAccessPolicyMatcherExpr) {
		return nil, fmt.Errorf("add action matcher failed")
	}
	return m, nil
}

// Enforcer returns the runtime's shared enforcer.
func (r *Runtime) Enforcer() *stdcasbin.SyncedEnforcer {
	if r == nil {
		return nil
	}
	return r.enforcer
}

// Close releases the policy watcher.
func (r *Runtime) Close() {
	if r == nil {
		return
	}
	r.closeOnce.Do(func() {
		defer r.db.Close()
		if r.policyRefreshCancel != nil {
			r.policyRefreshCancel()
		}
		if r.policyRefreshDone != nil {
			<-r.policyRefreshDone
		}
		if r.watcher != nil {
			r.watcher.Close()
		}
	})
}

func (r *Runtime) startPolicyRefresh(checker *authz.PolicyChecker) {
	if checker == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	r.policyRefreshCancel = cancel
	r.policyRefreshDone = done
	go func() {
		defer close(done)
		checker.SubscribeRefresh(ctx)
	}()
}

func (r *Runtime) configureWatcher(redisClient *redis.Client, required bool) error {
	if redisClient == nil {
		if required {
			return fmt.Errorf("create casbin redis watcher: redis client is required")
		}
		// watcher 可选时允许单实例或开发环境启动，但策略变更不会自动同步，必须重启或显式重载。
		r.log.Warn("casbin redis watcher disabled; policy changes require restart")
		return nil
	}

	watcher, err := rediswatcher.NewWatcher("", rediswatcher.WatcherOptions{
		SubClient:  redisClient,
		PubClient:  redisClient,
		Channel:    defaultWatcherChannel,
		IgnoreSelf: true,
	})
	if err != nil {
		return fmt.Errorf("create casbin redis watcher: %w", err)
	}
	if err := r.enforcer.SetWatcher(watcher); err != nil {
		watcher.Close()
		return fmt.Errorf("set casbin watcher: %w", err)
	}
	if err := watcher.SetUpdateCallback(func(string) {
		r.log.Info("casbin policy update received, reloading")
		// 通知只作为失效信号，不信任其携带增量；完整重载以数据库中的权威策略为准。
		if err := r.enforcer.LoadPolicy(); err != nil {
			r.log.Error("reload casbin policy", "err", err)
		}
	}); err != nil {
		watcher.Close()
		return fmt.Errorf("set casbin watcher callback: %w", err)
	}
	r.watcher = watcher
	return nil
}
