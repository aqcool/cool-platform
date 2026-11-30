package data

import (
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/adapter"

	"github.com/go-kratos/kratos/v2/log"
)

// NewEngine creates the MindCore workflow engine wired with infra adapters.
func NewEngine(
	data *Data,
	integrationRepo *integrationRepo,
	knowledgeRepo biz.KnowledgeRepo,
	memProvider *memoryProvider,
	workflowRepo *workflowRepo,
	databaseRepo biz.DatabaseRepo,
	pluginRepo biz.PluginRepo,
	agentRepo biz.AgentRepo,
	agentToolPublishRepo biz.AgentToolPublishRepo,
	pluginOAuthRepo biz.PluginOAuthRepo,
	conversationRepo biz.ConversationRepo,
	messageRepo biz.MessageRepo,
	logger log.Logger,
) *workflow.Engine {
	pluginExec := biz.NewPluginUsecase(pluginRepo, agentRepo, agentToolPublishRepo, pluginOAuthRepo, logger)
	deps := adapter.Deps{
		DB:                 data.db,
		TenantID:           TenantIDFromCtx,
		IntegrationLLM:     integrationRepo,
		Knowledge:          knowledgeRepo,
		Memory:             memProvider,
		Workflow:           workflowRepo,
		Database:           databaseRepo,
		Plugin:             pluginRepo,
		PluginToolExecutor: pluginExec,
		Conversation:       conversationRepo,
		Message:            messageRepo,
	}
	providers := adapter.NewProviders(deps, logger)
	recorder := adapter.NewExecutionRecorder(data.db, TenantIDFromCtx, logger)
	eng := workflow.NewEngine(providers, recorder, logger)
	providers.SubWorkflow = adapter.NewSubWorkflowRunner(eng, workflowRepo)
	return eng
}
