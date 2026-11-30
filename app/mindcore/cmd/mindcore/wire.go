//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	agentbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/agent"
	integrationbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/integration"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data"
	"github.com/aqcool/cool-platform/app/mindcore/internal/server"
	"github.com/aqcool/cool-platform/app/mindcore/internal/service"
	"github.com/aqcool/cool-platform/pkg/config"

	"log/slog"

	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
)

// wireApp init kratos application.
func wireApp(*config.Server, *conf.Data, *conf.Encryption, *conf.Storage, *conf.Hatchet, *conf.KnowledgeRuntime, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		server.ProviderSet,
		data.ProviderSet,
		biz.ProviderSet,
		agentbiz.NewAgentUsecase,
		agentbiz.NewAgentRunUsecase,
		workflowbiz.NewWorkflowUsecase,
		knowledgebiz.NewKnowledgeUsecase,
		integrationbiz.NewIntegrationUsecase,
		pluginbiz.NewPluginUsecase,
		wire.Bind(new(biz.EvaluationAgentRunner), new(*agentbiz.AgentRunUsecase)),
		wire.Bind(new(biz.EvaluationWorkflowRunner), new(*workflowbiz.WorkflowUsecase)),
		service.ProviderSet,
		newApp,
	))
}
