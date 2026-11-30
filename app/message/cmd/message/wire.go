//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	deliverybiz "github.com/aqcool/cool-platform/app/message/internal/biz/delivery"
	imbiz "github.com/aqcool/cool-platform/app/message/internal/biz/im"
	"github.com/aqcool/cool-platform/app/message/internal/conf"
	"github.com/aqcool/cool-platform/app/message/internal/data"
	"github.com/aqcool/cool-platform/app/message/internal/server"
	"github.com/aqcool/cool-platform/app/message/internal/service"
	"github.com/aqcool/cool-platform/pkg/config"

	"log/slog"

	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
)

// wireApp init kratos application.
func wireApp(*config.Server, *conf.Data, *conf.Email, *conf.SMS, *conf.SocketIO, *conf.Hatchet, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		server.ProviderSet,
		data.ProviderSet,
		deliverybiz.NewNotificationUsecase,
		deliverybiz.NewTemplateUsecase,
		deliverybiz.NewEmailUsecase,
		deliverybiz.NewSMSUsecase,
		deliverybiz.NewVerificationUsecase,
		deliverybiz.NewDeliveryWorker,
		imbiz.NewImUsecase,
		imbiz.NewIMEnhancementUsecase,
		service.ProviderSet,
		newApp,
	))
}
