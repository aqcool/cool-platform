package biz

import (
	integrationimpl "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration/impl"
	"github.com/google/wire"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewAppUsecase,
	NewAgentPublishOrchestrator,
	NewAgentResourceValidator,
	NewAgentUsecase,
	NewShortcutCommandUsecase,
	NewWorkflowUsecase,
	NewKnowledgeUsecase,
	NewConversationUsecase,
	NewFolderUsecase,
	integrationimpl.NewRegistry,
	NewIntegrationUsecase,
	NewPromptUsecase,
	NewDatabaseUsecase,
	NewPluginUsecase,
	wire.Bind(new(PluginPublisher), new(*PluginUsecase)),
	NewVariableInstanceUsecase,
	NewVariablesMetaUsecase,
	wire.Bind(new(VariablesMetaPublisher), new(*VariablesMetaUsecase)),
	NewChatflowRoleUsecase,
)
