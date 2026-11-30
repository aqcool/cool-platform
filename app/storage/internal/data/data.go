package data

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	filebiz "github.com/aqcool/cool-platform/app/storage/internal/biz/file"
	"github.com/aqcool/cool-platform/app/storage/internal/conf"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent/migrate"
	"github.com/google/wire"
	_ "github.com/lib/pq"
	"github.com/yitter/idgenerator-go/idgen"
)

var ProviderSet = wire.NewSet(
	NewData,
	NewEntClient,
	NewRedisClient,
	NewAuthorizationService,
	NewS3Client,
	NewS3ClientManager,
	NewCoreConfigClient,
	NewFileRepo,
	ProviderBucketManager,
	ProviderLifecycle,
	wire.Bind(new(filebiz.S3ClientManager), new(*S3ClientManager)),
)

type Data struct {
	db  *ent.Client
	s3  *S3Client
	log *slog.Logger
}

// NewData .
func NewData(db *ent.Client, s3Client *S3Client, logger *slog.Logger) (*Data, func(), error) {
	l := logger.With("module", "data/storage")

	cleanup := func() {
		l.Info("closing the data resources")
		if err := db.Close(); err != nil {
			l.Error(fmt.Sprintf("failed to close ent client: %v", err))
		}
	}

	return &Data{
		db:  db,
		s3:  s3Client,
		log: l,
	}, cleanup, nil
}

// NewEntClient creates ent client.
func NewEntClient(c *conf.Data, logger *slog.Logger) (*ent.Client, error) {
	l := logger.With("module", "data/ent")

	// Initialize idgen from environment variable
	workerID := int64(1)
	if id := os.Getenv("IDGEN_WORKER_ID"); id != "" {
		workerID, _ = strconv.ParseInt(id, 10, 64)
	}
	idgen.SetIdGenerator(idgen.NewIdGeneratorOptions(uint16(workerID)))

	// 根据环境变量决定是否启用Debug模式
	opts := []ent.Option{}
	// TODO: 添加配置字段 c.Data.Debug 来控制Debug模式
	// opts = append(opts, ent.Debug())

	client, err := ent.Open(
		c.Database.Driver,
		c.Database.Source,
		opts...,
	)
	if err != nil {
		l.Error(fmt.Sprintf("failed opening connection to database: %v", err))
		return nil, err
	}

	// Run the auto migration tool.
	if err := client.Schema.Create(context.Background(), migrate.WithDropIndex(true)); err != nil {
		l.Error(fmt.Sprintf("failed creating schema resources: %v", err))
		return nil, err
	}

	// 挂载租户读写隔离兜底拦截器
	attachTenantGuard(client)

	return client, nil
}
