//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"

	"github.com/aqcool/cool-platform/app/license/internal/biz"
	"github.com/aqcool/cool-platform/app/license/internal/conf"
	"github.com/aqcool/cool-platform/app/license/internal/data"
	"github.com/aqcool/cool-platform/app/license/internal/server"
	"github.com/aqcool/cool-platform/app/license/internal/service"
	"github.com/aqcool/cool-platform/pkg/config"
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
)

//go:generate go run github.com/google/wire/cmd/wire
func wireApp(*config.Server, *conf.Data, *conf.Encryption, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		server.ProviderSet,
		data.ProviderSet,
		biz.ProviderSet,
		service.ProviderSet,
		newApp,
	))
}
