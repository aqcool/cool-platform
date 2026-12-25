package data

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/license/internal/biz"
	"github.com/aqcool/cool-platform/app/license/internal/conf"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/migrate"
	"github.com/aqcool/cool-platform/app/license/internal/infra/crypto"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/google/wire"
	_ "github.com/lib/pq"
	"github.com/yitter/idgenerator-go/idgen"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewEntClient,
	NewData,
	NewMasterKey,
	NewAuthorizationService,
	NewProductRepo,
	NewPlanRepo,
	NewLicenseRepo,
	NewMachineRepo,
	NewAuditRepo,
)

type Data struct {
	db  *ent.Client
	log *slog.Logger
}

func NewEntClient(c *conf.Data, logger *slog.Logger) (*ent.Client, func(), error) {
	l := logger.With("module", "data/license")
	if c == nil || c.Database == nil || c.Database.Source == "" {
		return nil, nil, fmt.Errorf("license database config is required")
	}
	driver := c.Database.Driver
	if driver == "" {
		driver = "postgres"
	}
	drv, err := sql.Open(driver, c.Database.Source)
	if err != nil {
		return nil, nil, fmt.Errorf("open license database: %w", err)
	}
	client := ent.NewClient(ent.Driver(drv))
	if err := client.Schema.Create(
		context.Background(),
		migrate.WithForeignKeys(true),
		migrate.WithDropIndex(false),
		migrate.WithDropColumn(false),
	); err != nil {
		_ = client.Close()
		return nil, nil, fmt.Errorf("auto migrate license schema: %w", err)
	}
	l.Info("license database connected and schema ready")
	return client, func() {
		if err := client.Close(); err != nil {
			l.Warn("close license ent client failed", "err", err)
		}
	}, nil
}

func NewData(db *ent.Client, logger *slog.Logger) (*Data, func(), error) {
	workerID := int64(3)
	if raw := os.Getenv("IDGEN_WORKER_ID"); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed >= 0 {
			workerID = parsed
		}
	}
	idgen.SetIdGenerator(idgen.NewIdGeneratorOptions(uint16(workerID)))
	return &Data{
		db:  db,
		log: logger.With("module", "data/license"),
	}, func() {}, nil
}

func NewMasterKey(c *conf.Encryption) (biz.MasterKey, error) {
	if c == nil || c.MasterKey == "" {
		return nil, fmt.Errorf("LICENSE_MASTER_KEY is required")
	}
	key, err := crypto.ParseMasterKey(c.MasterKey)
	if err != nil {
		return nil, err
	}
	return biz.MasterKey(key), nil
}

// tenantScope 返回非超级管理员主体需要强制过滤的租户 ID。
func tenantScope(ctx context.Context) (int64, bool) {
	claims, ok := authn.FromContext(ctx)
	if !ok || claims.IsSuper {
		return 0, false
	}
	return claims.TenantID, true
}
