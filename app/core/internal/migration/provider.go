package migration

import (
	"context"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/conf"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/migrate"
	"github.com/aqcool/cool-platform/app/core/internal/infra/database"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// ProviderSet 提供数据库管理器和迁移器
var ProviderSet = wire.NewSet(
	NewDBManager,
	NewTenantMigrator,
	wire.Bind(new(biz.DBManager), new(*DBManagerAdapter)),
	wire.Bind(new(biz.TenantMigrator), new(*TenantMigrator)),
)

// DBManagerAdapter 适配器，将泛型 DBManager 适配到 biz.DBManager 接口
type DBManagerAdapter struct {
	*database.DBManager[*ent.Client]
}

// NewDBManager 创建数据库管理器
func NewDBManager(c *conf.Data, logger log.Logger) (*DBManagerAdapter, func(), error) {
	if c.Database == nil {
		return nil, nil, nil
	}

	// 定义 ent 特定的 opener
	opener := func(driver, dsn string) (*ent.Client, error) {
		return ent.Open(driver, dsn)
	}

	// 定义 ent 特定的 migrator
	migrator := func(ctx context.Context, client *ent.Client) error {
		return client.Schema.Create(ctx, migrate.WithDropIndex(true), migrate.WithDropColumn(true))
	}

	// 定义 ent 特定的 closer
	closer := func(client *ent.Client) error {
		return client.Close()
	}

	manager, err := database.NewDBManager(&database.DBManagerConfig[*ent.Client]{
		SharedDSN:    c.Database.Source,
		SharedDriver: c.Database.Driver,
		Opener:       opener,
		Migrator:     migrator,
		Closer:       closer,
	})
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() {
		manager.CloseAll()
	}

	return &DBManagerAdapter{manager}, cleanup, nil
}

// GetClient 实现 biz.DBManager 接口
func (a *DBManagerAdapter) GetClient(ctx context.Context, tenantID int64, dbConfig *database.TenantDBConfig) (any, error) {
	return a.DBManager.GetClient(ctx, tenantID, dbConfig)
}

// NewTenantMigrator 创建租户迁移器
func NewTenantMigrator(adapter *DBManagerAdapter, logger log.Logger) *TenantMigrator {
	return &TenantMigrator{
		manager: adapter.DBManager,
		logger:  log.NewHelper(logger),
	}
}
