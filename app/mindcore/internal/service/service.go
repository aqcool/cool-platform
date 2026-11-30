package service

import "github.com/google/wire"

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(
	NewAuthorizationPolicy,
	NewAgentService,
	NewWorkflowService,
	NewKnowledgeService,
	NewIntegrationService,
	NewDatabaseService,
	NewPluginService,
	NewSessionService,
	NewEvaluationService,
	NewPromptTemplateService,
	NewSkillService,
	NewFavoriteService,
	NewArtifactService,
)
