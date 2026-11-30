package data

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzCasbin "github.com/aqcool/cool-platform/pkg/authz/casbin"
	"github.com/redis/go-redis/v9"
)

func NewRedisClient(c *conf.Data) (*redis.Client, func(), error) {
	client := redis.NewClient(&redis.Options{
		Addr:         c.Redis.Addr,
		Password:     c.Redis.Password,
		ReadTimeout:  c.Redis.ReadTimeout.Duration,
		WriteTimeout: c.Redis.WriteTimeout.Duration,
	})
	if err := client.Ping(context.Background()).Err(); err != nil {
		_ = client.Close()
		return nil, nil, fmt.Errorf("connect mindcore authz redis: %w", err)
	}
	return client, func() { _ = client.Close() }, nil
}

func NewAuthorizationService(c *conf.Data, redis *redis.Client, logger *slog.Logger) (pkgAuthz.Service, func(), error) {
	service, err := authzCasbin.NewService(authzCasbin.ServiceConfig{
		Driver:        c.Database.Driver,
		Source:        c.Database.Source,
		Redis:         redis,
		PolicyChecker: pkgAuthz.NewPolicyChecker(redis, nil, logger),
		Logger:        logger,
		LogModule:     "mindcore.authz",
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create mindcore authorization service: %w", err)
	}
	return service, service.Close, nil
}
