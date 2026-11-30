//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"github.com/aqcool/cool-platform/app/atlas/internal/biz"
	"github.com/aqcool/cool-platform/app/atlas/internal/conf"
	"github.com/aqcool/cool-platform/app/atlas/internal/data"
	"github.com/aqcool/cool-platform/app/atlas/internal/server"
	"github.com/aqcool/cool-platform/app/atlas/internal/service"
	"github.com/aqcool/cool-platform/pkg/config"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// wireApp init kratos application.
func wireApp(*config.Server, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		server.ProviderSet,
		data.ProviderSet,
		biz.ProviderSet,
		service.ProviderSet,
		newApp,
	))
}