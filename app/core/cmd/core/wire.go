//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/conf"
	"github.com/aqcool/cool-platform/app/core/internal/data"
	"github.com/aqcool/cool-platform/app/core/internal/migration"
	"github.com/aqcool/cool-platform/app/core/internal/server"
	"github.com/aqcool/cool-platform/app/core/internal/service"
	"github.com/aqcool/cool-platform/pkg/config"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// wireApp init kratos application.
func wireApp(*config.Server, *conf.Data, *conf.Auth, *conf.Tenant, *conf.SAML, *config.Registry, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, migration.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}
