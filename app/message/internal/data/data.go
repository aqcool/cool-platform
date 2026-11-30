package data

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"log/slog"

	"entgo.io/ent/dialect/sql/schema"
	"github.com/aqcool/cool-platform/app/message/internal/conf"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"github.com/yitter/idgenerator-go/idgen"

	_ "github.com/lib/pq"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	NewRedisClient,
	NewAuthorizationService,
	NewNotificationRepo,
	NewTemplateRepo,
	NewSendLogRepo,
	NewVerificationCodeRepo,
	NewImConversationRepo,
	NewImMessageRepo,
	NewImParticipantRepo,
	NewIMFileRepo,
	NewIMPresenceRepo,
	NewIMEnhancementRepo,
)

type Data struct {
	db    *ent.Client
	redis *redis.Client
	log   *slog.Logger
}

func NewData(c *conf.Data, logger *slog.Logger) (*Data, func(), error) {
	logHelper := logger

	// 初始化分布式 ID 生成器
	workerID := int64(1)
	if id := os.Getenv("IDGEN_WORKER_ID"); id != "" {
		workerID, _ = strconv.ParseInt(id, 10, 64)
	}
	idgen.SetIdGenerator(idgen.NewIdGeneratorOptions(uint16(workerID)))

	// Create ent client
	client, err := ent.Open(
		c.Database.Driver,
		c.Database.Source,
		ent.Debug(),
	)
	if err != nil {
		logHelper.Error(fmt.Sprintf("failed opening connection to database: %v", err))
		return nil, nil, err
	}

	// Run the auto migration tool
	if err := client.Schema.Create(context.Background(), schema.WithForeignKeys(false), schema.WithDropIndex(true)); err != nil {
		logHelper.Error(fmt.Sprintf("failed creating schema resources: %v", err))
		return nil, nil, err
	}

	// 挂载数据层租户读写隔离兜底
	registerTenantGuard(client)

	// Create redis client
	rdb := redis.NewClient(&redis.Options{
		Addr:         c.Redis.Addr,
		Password:     c.Redis.Password,
		ReadTimeout:  c.Redis.ReadTimeout.Duration,
		WriteTimeout: c.Redis.WriteTimeout.Duration,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		logHelper.Error(fmt.Sprintf("failed connecting to redis: %v", err))
		return nil, nil, err
	}

	d := &Data{
		db:    client,
		redis: rdb,
		log:   logHelper,
	}

	cleanup := func() {
		logHelper.Info("closing the data resources")
		if err := client.Close(); err != nil {
			logHelper.Error(fmt.Sprintf("failed closing database connection: %v", err))
		}
		if err := rdb.Close(); err != nil {
			logHelper.Error(fmt.Sprintf("failed closing redis connection: %v", err))
		}
	}

	return d, cleanup, nil
}

// NewRedisClient creates a new redis client.
// Panics if Redis config is missing.
func NewRedisClient(c *conf.Data) *redis.Client {
	if c.Redis == nil {
		panic("redis config is required")
	}
	return redis.NewClient(&redis.Options{
		Addr:         c.Redis.Addr,
		Password:     c.Redis.Password,
		ReadTimeout:  c.Redis.ReadTimeout.Duration,
		WriteTimeout: c.Redis.WriteTimeout.Duration,
	})
}
