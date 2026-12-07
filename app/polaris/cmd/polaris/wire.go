//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data"
	"github.com/aqcool/cool-platform/app/polaris/internal/server"
	"github.com/aqcool/cool-platform/app/polaris/internal/service"
	"github.com/aqcool/cool-platform/pkg/config"

	"log/slog"

	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
)

// wireApp init kratos application.
func wireApp(*config.Server, *conf.Data, *conf.Auth, *conf.Tenant, *config.Registry, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}
