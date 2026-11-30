package adapter

import (
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"

	"github.com/go-kratos/kratos/v2/log"
)

// Deps holds repositories and callbacks for workflow runtime adapters.
type Deps struct {
	DB                 *ent.Client
	TenantID           TenantIDFromContext
	IntegrationLLM     IntegrationLLMSource
	Knowledge          biz.KnowledgeRepo
	Memory             external.Memory
	Workflow           biz.WorkflowRepo
	Database           biz.DatabaseRepo
	Plugin             biz.PluginRepo
	PluginToolExecutor PluginToolExecutor
	Conversation       biz.ConversationRepo
	Message            biz.MessageRepo
}

// NewProviders builds external.Providers for the workflow engine (SubWorkflow set separately).
func NewProviders(d Deps, logger log.Logger) *external.Providers {
	return &external.Providers{
		LLM:              newWorkflowLLM(d.IntegrationLLM, logger),
		Knowledge:        newWorkflowKnowledge(d.Knowledge, d.TenantID),
		Memory:           d.Memory,
		DefinitionLoader: NewDefinitionLoader(d.Workflow),
		Database:         &workflowDatabaseProvider{repo: d.Database},
		Plugin:           newWorkflowPluginProvider(d.Plugin, d.PluginToolExecutor, logger),
		Conversation:     newWorkflowConversation(d.Conversation, d.Message, d.TenantID),
	}
}

// NewExecutionRecorder persists workflow run and node execution rows.
func NewExecutionRecorder(db *ent.Client, tenantID TenantIDFromContext, logger log.Logger) *executionRecorder {
	return &executionRecorder{
		db:       db,
		tenantID: tenantID,
		log:      log.NewHelper(log.With(logger, "module", "infra/workflow/adapter/recorder")),
	}
}

// NewSubWorkflowRunner runs nested workflows using an already-constructed engine.
func NewSubWorkflowRunner(eng *workflow.Engine, repo biz.WorkflowRepo) external.SubWorkflow {
	return &subWorkflowRunner{engine: eng, repo: repo}
}
