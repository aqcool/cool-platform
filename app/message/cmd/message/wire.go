//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/conf"
	"github.com/aqcool/cool-platform/app/message/internal/data"
	"github.com/aqcool/cool-platform/app/message/internal/server"
	"github.com/aqcool/cool-platform/app/message/internal/service"
	"github.com/aqcool/cool-platform/pkg/config"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// wireApp init kratos application.
func wireApp(*config.Server, *conf.Data, *conf.Email, *conf.SMS, *conf.Centrifugo, *conf.Asynq, *conf.Auth, *conf.Hatchet, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}