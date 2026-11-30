package service

import "github.com/google/wire"

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(
	NewAppService,
	NewAgentService,
	NewShortcutCommandService,
	NewWorkflowService,
	NewKnowledgeService,
	NewConversationService,
	NewFolderService,
	NewIntegrationService,
	NewPromptService,
	NewDatabaseService,
	NewPluginService,
	NewMemoryVariableService,
	NewChatflowRoleService,
	NewPlaygroundService,
)
