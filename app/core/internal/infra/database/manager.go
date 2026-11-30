package database

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// ClientOpener 定义打开数据库连接的函数签名
type ClientOpener[T any] func(driver, dsn string) (T, error)

// SchemaMigrator 定义执行 schema 迁移的函数签名
type ClientMigrator[T any] func(ctx context.Context, client T) error

// ClientCloser 定义关闭数据库连接的函数签名
type ClientCloser[T any] func(client T) error

// DBManager 数据库连接管理器
// 管理共享数据库和租户独立数据库连接
type DBManager[T any] struct {
	sharedDB         T
	dedicatedClients sync.Map // map[int64]T
	configs          sync.Map // map[int64]*TenantDBConfig
	mu               sync.RWMutex
	cleanupInterval  time.Duration
	idleTimeout      time.Duration
	lastUsed         sync.Map // map[int64]time.Time
	stopCleanup      chan struct{}

	// 依赖注入的函数
	opener   ClientOpener[T]
	migrator ClientMigrator[T]
	closer   ClientCloser[T]
}

// DBManagerConfig 管理器配置
type DBManagerConfig[T any] struct {
	// SharedDSN 共享数据库 DSN
	SharedDSN string
	// SharedDriver 共享数据库驱动
	SharedDriver string
	// CleanupInterval 清理间隔（默认 5 分钟）
	CleanupInterval time.Duration
	// IdleTimeout 空闲超时（默认 30 分钟）
	IdleTimeout time.Duration
	// Opener 打开数据库连接的函数
	Opener ClientOpener[T]
	// Migrator 执行 schema 迁移的函数
	Migrator ClientMigrator[T]
	// Closer 关闭数据库连接的函数
	Closer ClientCloser[T]
}

// NewDBManager 创建数据库管理器
func NewDBManager[T any](cfg *DBManagerConfig[T]) (*DBManager[T], error) {
	if cfg.CleanupInterval == 0 {
		cfg.CleanupInterval = 5 * time.Minute
	}
	if cfg.IdleTimeout == 0 {
		cfg.IdleTimeout = 30 * time.Minute
	}

	if cfg.Opener == nil {
		return nil, fmt.Errorf("opener function is required")
	}

	// 初始化共享数据库
	sharedDB, err := cfg.Opener(cfg.SharedDriver, cfg.SharedDSN)
	if err != nil {
		return nil, fmt.Errorf("failed to open shared database: %w", err)
	}

	// 运行迁移（仅对共享数据库）
	if cfg.Migrator != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := cfg.Migrator(ctx, sharedDB); err != nil {
			return nil, fmt.Errorf("failed to create shared database schema: %w", err)
		}
	}

	m := &DBManager[T]{
		sharedDB:        sharedDB,
		cleanupInterval: cfg.CleanupInterval,
		idleTimeout:     cfg.IdleTimeout,
		stopCleanup:     make(chan struct{}),
		opener:          cfg.Opener,
		migrator:        cfg.Migrator,
		closer:          cfg.Closer,
	}

	// 启动清理协程
	go m.cleanupLoop()

	return m, nil
}

// GetClient 获取租户数据库客户端
// 如果租户配置了独立数据库，返回独立客户端；否则返回共享客户端
func (m *DBManager[T]) GetClient(ctx context.Context, tenantID int64, dbConfig *TenantDBConfig) (T, error) {
	var zero T

	// 如果没有独立数据库配置，使用共享数据库
	if dbConfig == nil || !dbConfig.IsDedicated() {
		m.lastUsed.Store(tenantID, time.Now())
		return m.sharedDB, nil
	}

	// 检查是否已有缓存的客户端
	if client, ok := m.getDedicatedClient(tenantID); ok {
		m.lastUsed.Store(tenantID, time.Now())
		return client, nil
	}

	// 懒加载创建独立数据库客户端
	client, err := m.createDedicatedClient(tenantID, dbConfig)
	if err != nil {
		return zero, err
	}

	m.lastUsed.Store(tenantID, time.Now())
	return client, nil
}

// getDedicatedClient 从缓存获取独立数据库客户端
func (m *DBManager[T]) getDedicatedClient(tenantID int64) (T, bool) {
	var zero T
	value, ok := m.dedicatedClients.Load(tenantID)
	if !ok {
		return zero, false
	}
	return value.(T), true
}

// createDedicatedClient 创建独立数据库客户端
func (m *DBManager[T]) createDedicatedClient(tenantID int64, cfg *TenantDBConfig) (T, error) {
	var zero T

	m.mu.Lock()
	defer m.mu.Unlock()

	// 双重检查
	if client, ok := m.getDedicatedClient(tenantID); ok {
		return client, nil
	}

	// 验证配置
	if err := cfg.Validate(); err != nil {
		return zero, fmt.Errorf("invalid database config: %w", err)
	}

	// 创建客户端
	client, err := m.opener(cfg.Driver, cfg.DSN())
	if err != nil {
		return zero, fmt.Errorf("failed to open dedicated database: %w", err)
	}

	// 运行迁移（创建表结构）
	if m.migrator != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := m.migrator(ctx, client); err != nil {
			m.closeClient(client)
			return zero, fmt.Errorf("failed to create dedicated database schema: %w", err)
		}
	}

	// 缓存客户端和配置
	m.dedicatedClients.Store(tenantID, client)
	m.configs.Store(tenantID, cfg)

	return client, nil
}

// closeClient 安全关闭客户端
func (m *DBManager[T]) closeClient(client T) error {
	if m.closer != nil {
		return m.closer(client)
	}
	return nil
}

// CloseDedicated 关闭指定租户的独立数据库连接
func (m *DBManager[T]) CloseDedicated(tenantID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	value, ok := m.dedicatedClients.Load(tenantID)
	if !ok {
		return nil // 没有独立连接
	}

	if err := m.closeClient(value.(T)); err != nil {
		return fmt.Errorf("failed to close dedicated database: %w", err)
	}

	m.dedicatedClients.Delete(tenantID)
	m.configs.Delete(tenantID)
	m.lastUsed.Delete(tenantID)

	return nil
}

// CloseAll 关闭所有数据库连接
func (m *DBManager[T]) CloseAll() error {
	// 停止清理协程
	close(m.stopCleanup)

	var errs []error

	// 关闭所有独立连接
	m.dedicatedClients.Range(func(key, value interface{}) bool {
		if err := m.closeClient(value.(T)); err != nil {
			errs = append(errs, fmt.Errorf("tenant %d: %w", key.(int64), err))
		}
		return true
	})

	// 关闭共享连接
	if err := m.closeClient(m.sharedDB); err != nil {
		errs = append(errs, fmt.Errorf("shared: %w", err))
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing databases: %v", errs)
	}

	return nil
}

// CleanupIdle 清理空闲连接
func (m *DBManager[T]) CleanupIdle() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	cleaned := 0

	m.dedicatedClients.Range(func(key, value interface{}) bool {
		tenantID := key.(int64)

		// 检查最后使用时间
		lastUsedValue, ok := m.lastUsed.Load(tenantID)
		if !ok {
			return true
		}

		lastUsed := lastUsedValue.(time.Time)
		if now.Sub(lastUsed) < m.idleTimeout {
			return true // 未超时，继续
		}

		// 关闭连接
		if err := m.closeClient(value.(T)); err != nil {
			// 记录错误但继续清理
			fmt.Printf("failed to close idle database for tenant %d: %v\n", tenantID, err)
		}

		m.dedicatedClients.Delete(tenantID)
		m.configs.Delete(tenantID)
		m.lastUsed.Delete(tenantID)
		cleaned++

		return true
	})

	return cleaned
}

// cleanupLoop 清理循环
func (m *DBManager[T]) cleanupLoop() {
	ticker := time.NewTicker(m.cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.CleanupIdle()
		case <-m.stopCleanup:
			return
		}
	}
}

// GetSharedClient 获取共享数据库客户端
func (m *DBManager[T]) GetSharedClient() T {
	return m.sharedDB
}

// HasDedicatedClient 检查租户是否有独立数据库客户端
func (m *DBManager[T]) HasDedicatedClient(tenantID int64) bool {
	_, ok := m.dedicatedClients.Load(tenantID)
	return ok
}

// GetDedicatedClient 获取租户的独立数据库客户端（如果存在）
func (m *DBManager[T]) GetDedicatedClient(tenantID int64) (T, bool) {
	return m.getDedicatedClient(tenantID)
}

// CreateDedicatedClient 创建独立数据库客户端（公开方法，供迁移使用）
func (m *DBManager[T]) CreateDedicatedClient(tenantID int64, cfg *TenantDBConfig) (T, error) {
	return m.createDedicatedClient(tenantID, cfg)
}

// GetConfig 获取租户数据库配置
func (m *DBManager[T]) GetConfig(tenantID int64) (*TenantDBConfig, bool) {
	value, ok := m.configs.Load(tenantID)
	if !ok {
		return nil, false
	}
	return value.(*TenantDBConfig), true
}

// UpdateConfig 更新租户数据库配置（需要关闭旧连接并创建新连接）
func (m *DBManager[T]) UpdateConfig(ctx context.Context, tenantID int64, newConfig *TenantDBConfig) error {
	// 关闭旧连接
	if err := m.CloseDedicated(tenantID); err != nil {
		return err
	}

	// 如果新配置不是独立数据库，不需要创建新连接
	if newConfig == nil || !newConfig.IsDedicated() {
		return nil
	}

	// 创建新连接
	_, err := m.createDedicatedClient(tenantID, newConfig)
	return err
}

// Stats 获取管理器统计信息
func (m *DBManager[T]) Stats() DBManagerStats {
	stats := DBManagerStats{
		HasSharedDB: true, // 泛型无法判断零值，假设始终存在
	}

	m.dedicatedClients.Range(func(key, value interface{}) bool {
		stats.DedicatedCount++
		stats.DedicatedTenantIDs = append(stats.DedicatedTenantIDs, key.(int64))
		return true
	})

	return stats
}

// DBManagerStats 管理器统计信息
type DBManagerStats struct {
	HasSharedDB        bool
	DedicatedCount     int
	DedicatedTenantIDs []int64
}
