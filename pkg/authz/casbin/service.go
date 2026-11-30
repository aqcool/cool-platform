package casbin

import (
	"context"
	"log/slog"

	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/redis/go-redis/v9"
)

type ServiceConfig struct {
	Driver        string
	Source        string
	Redis         *redis.Client
	PolicyChecker *authz.PolicyChecker
	Logger        *slog.Logger
	LogModule     string
}

// Service owns the local enforcer and route permission resolver.
type Service struct {
	runtime    *Runtime
	authorizer *Authorizer
}

func NewService(config ServiceConfig) (*Service, error) {
	runtime, err := New(Config{
		Driver:        config.Driver,
		Source:        config.Source,
		Redis:         config.Redis,
		PolicyChecker: config.PolicyChecker,
		Logger:        config.Logger,
		LogModule:     config.LogModule,
	})
	if err != nil {
		return nil, err
	}
	return &Service{
		runtime:    runtime,
		authorizer: NewAuthorizer(runtime),
	}, nil
}

func (s *Service) Authorize(ctx context.Context, request authz.Request) (bool, error) {
	return s.authorizer.Authorize(ctx, request)
}

func (s *Service) FindPermissionByPathMethod(ctx context.Context, path, method string) (string, bool, error) {
	return s.runtime.Permissions.FindPermissionByPathMethod(ctx, path, method)
}

func (s *Service) Close() {
	if s == nil {
		return
	}
	s.runtime.Close()
}

var _ authz.Service = (*Service)(nil)
