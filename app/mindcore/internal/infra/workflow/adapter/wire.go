package adapter

import (
	"log/slog"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	workflowcodeexec "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/codeexec"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"trpc.group/trpc-go/trpc-agent-go/artifact"
	trpccodeexecutor "trpc.group/trpc-go/trpc-agent-go/codeexecutor"
	"trpc.group/trpc-go/trpc-agent-go/session"
	"trpc.group/trpc-go/trpc-agent-go/skill"
)

// Deps holds repositories and callbacks for workflow runtime adapters.
type Deps struct {
	DB                           *ent.Client
	TenantID                     TenantIDFromContext
	IntegrationLLM               IntegrationLLMSource
	Knowledge                    knowledgebiz.KnowledgeRepo
	KnowledgeRetriever           knowledgebiz.KnowledgeRetriever
	Workflow                     workflowbiz.WorkflowRepo
	Database                     biz.DatabaseRepo
	Plugin                       pluginbiz.PluginRepo
	PluginToolExecutor           pluginbiz.PluginToolExecutor
	Session                      session.Service
	CodeExecutor                 trpccodeexecutor.CodeExecutor
	AgentCodeExecutor            trpccodeexecutor.CodeExecutor
	Artifact                     artifact.Service
	Skills                       skill.Repository
	ToolRecorder                 agent.ToolRecorder
	WorkspaceExecAllowedCommands []string
	WorkspaceExecDeniedCommands  []string
	SkillRunAllowedCommands      []string
	SkillRunDeniedCommands       []string
}

// NewProviders builds external.Providers for the workflow engine (SubWorkflow set separately).
func NewProviders(d Deps, logger *slog.Logger) *external.Providers {
	knowledge := newWorkflowKnowledge(d.Knowledge, d.KnowledgeRetriever, d.TenantID).(*workflowKnowledge)
	knowledge.toolRecorder = d.ToolRecorder
	plugin := newWorkflowPluginProvider(d.Plugin, d.PluginToolExecutor, logger)
	if p, ok := plugin.(*workflowPluginProvider); ok {
		p.recorder = d.ToolRecorder
	}
	database := &workflowDatabaseProvider{repo: d.Database, log: logger}
	agentRunner := agent.NewRuntime(agent.RuntimeDeps{
		PluginRepo:                   d.Plugin,
		Plugin:                       plugin,
		Knowledge:                    knowledge,
		DatabaseRepo:                 d.Database,
		WorkflowRepo:                 d.Workflow,
		Database:                     database,
		ModelResolver:                NewAgentModelResolver(d.IntegrationLLM, logger),
		TenantID:                     d.TenantID,
		Session:                      d.Session,
		CodeExec:                     d.AgentCodeExecutor,
		Artifact:                     d.Artifact,
		Skills:                       d.Skills,
		ToolRecorder:                 d.ToolRecorder,
		WorkspaceExecAllowedCommands: d.WorkspaceExecAllowedCommands,
		WorkspaceExecDeniedCommands:  d.WorkspaceExecDeniedCommands,
		SkillRunAllowedCommands:      d.SkillRunAllowedCommands,
		SkillRunDeniedCommands:       d.SkillRunDeniedCommands,
	}, logger)
	return &external.Providers{
		LLM:          newWorkflowLLM(d.IntegrationLLM, logger),
		Knowledge:    knowledge,
		Database:     database,
		Plugin:       plugin,
		CodeExecutor: workflowcodeexec.New(d.CodeExecutor, d.Artifact),
		AgentRunner:  agentRunner,
	}
}

func NewPluginProvider(repo pluginbiz.PluginRepo, exec pluginbiz.PluginToolExecutor, logger *slog.Logger) external.Plugin {
	return newWorkflowPluginProvider(repo, exec, logger)
}

func NewPluginProviderWithRecorder(repo pluginbiz.PluginRepo, exec pluginbiz.PluginToolExecutor, recorder agent.ToolRecorder, logger *slog.Logger) external.Plugin {
	plugin := newWorkflowPluginProvider(repo, exec, logger).(*workflowPluginProvider)
	plugin.recorder = recorder
	return plugin
}

func NewKnowledgeProvider(repo knowledgebiz.KnowledgeRepo, retriever knowledgebiz.KnowledgeRetriever, tenantID TenantIDFromContext) external.Knowledge {
	return newWorkflowKnowledge(repo, retriever, tenantID)
}

func NewKnowledgeProviderWithRecorder(repo knowledgebiz.KnowledgeRepo, retriever knowledgebiz.KnowledgeRetriever, tenantID TenantIDFromContext, recorder agent.ToolRecorder) external.Knowledge {
	knowledge := newWorkflowKnowledge(repo, retriever, tenantID).(*workflowKnowledge)
	knowledge.toolRecorder = recorder
	return knowledge
}

func NewDatabaseProvider(repo biz.DatabaseRepo) external.Database {
	return &workflowDatabaseProvider{repo: repo}
}

// NewExecutionRecorder persists workflow run and node execution rows.
func NewExecutionRecorder(db *ent.Client, tenantID TenantIDFromContext, logger *slog.Logger) *executionRecorder {
	return &executionRecorder{
		db:       db,
		tenantID: tenantID,
		log:      logger.With("module", "infra/workflow/adapter/recorder"),
	}
}

// NewSubWorkflowRunner runs nested workflows using an already-constructed engine.
func NewSubWorkflowRunner(eng *workflow.Engine, repo workflowbiz.WorkflowRepo) external.SubWorkflow {
	return &subWorkflowRunner{engine: eng, repo: repo}
}
