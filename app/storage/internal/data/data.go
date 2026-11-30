package data

import (
	"context"
	"os"
	"strconv"

	"github.com/aqcool/cool-platform/app/storage/internal/conf"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	_ "github.com/lib/pq"
	"github.com/yitter/idgenerator-go/idgen"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	NewEntClient,
	NewS3Client,
	NewS3ClientManager,
	NewFileRepo,
	NewTenantStorageConfigRepo,
	ProviderBucketManager,
	ProviderLifecycle,
)

// Data .
type Data struct {
	db  *ent.Client
	s3  *S3Client
	log *log.Helper
}

// NewData .
func NewData(db *ent.Client, s3Client *S3Client, logger log.Logger) (*Data, func(), error) {
	l := log.NewHelper(log.With(logger, "module", "data/storage"))

	cleanup := func() {
		l.Info("closing the data resources")
		if err := db.Close(); err != nil {
			l.Errorf("failed to close ent client: %v", err)
		}
	}

	return &Data{
		db:  db,
		s3:  s3Client,
		log: l,
	}, cleanup, nil
}

// NewEntClient creates ent client.
func NewEntClient(c *conf.Data, logger log.Logger) (*ent.Client, error) {
	l := log.NewHelper(log.With(logger, "module", "data/ent"))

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
		l.Errorf("failed opening connection to database: %v", err)
		return nil, err
	}

	// Run the auto migration tool.
	if err := client.Schema.Create(context.Background()); err != nil {
		l.Errorf("failed creating schema resources: %v", err)
		return nil, err
	}

	return client, nil
}

// GetS3Client 返回 S3 客户端
func (d *Data) GetS3Client() *S3Client {
	return d.s3
}

// GetEntClient 返回 ENT 客户端
func (d *Data) GetEntClient() *ent.Client {
	return d.db
}
