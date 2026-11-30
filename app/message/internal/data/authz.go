package data

import (
	"fmt"
	"log/slog"

	"github.com/aqcool/cool-platform/app/message/internal/conf"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzCasbin "github.com/aqcool/cool-platform/pkg/authz/casbin"
	"github.com/redis/go-redis/v9"
)

func NewAuthorizationService(c *conf.Data, redis *redis.Client, logger *slog.Logger) (pkgAuthz.Service, func(), error) {
	service, err := authzCasbin.NewService(authzCasbin.ServiceConfig{
		Driver:        c.Database.Driver,
		Source:        c.Database.Source,
		Redis:         redis,
		PolicyChecker: pkgAuthz.NewPolicyChecker(redis, nil, logger),
		Logger:        logger,
		LogModule:     "message.authz",
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create message authorization service: %w", err)
	}
	return service, service.Close, nil
}
