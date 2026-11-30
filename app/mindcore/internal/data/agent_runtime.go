package data

import (
	"context"
	"log/slog"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	agentbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/agent"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/adapter"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"trpc.group/trpc-go/trpc-agent-go/artifact"
)

type autonomousAgentRunner struct {
	runner external.AgentRunner
}

func NewAutonomousAgentRunner(data *Data, pluginRepo pluginbiz.PluginRepo, pluginOAuthRepo pluginbiz.PluginOAuthRepo, pluginToolExecutor pluginbiz.PluginToolExecutor, knowledgeRepo knowledgebiz.KnowledgeRepo, knowledgeRetriever knowledgebiz.KnowledgeRetriever, databaseRepo biz.DatabaseRepo, integrationRepo *integrationRepo, workflowRepo workflowbiz.WorkflowRepo, workflowEngine *workflow.Engine, skillRepo biz.SkillRepo, sessionRepo *sessionRepo, artifactSvc artifact.Service, logger *slog.Logger) agentbiz.AutonomousAgentRunner {
	toolRecorder := NewToolExecutionRecorder(data, logger)
	pluginExec := pluginbiz.NewPluginUsecase(pluginRepo, pluginOAuthRepo, pluginToolExecutor, logger).WithToolRecorder(toolRecorder)
	plugin := adapter.NewPluginProvider(pluginRepo, pluginExec, logger)
	knowledge := adapter.NewKnowledgeProviderWithRecorder(knowledgeRepo, knowledgeRetriever, TenantIDFromCtx, toolRecorder)
	database := adapter.NewDatabaseProvider(databaseRepo)
	runner := agent.NewRuntime(agent.RuntimeDeps{
		PluginRepo:                   pluginRepo,
		Plugin:                       plugin,
		Knowledge:                    knowledge,
		Database:                     database,
		DatabaseRepo:                 databaseRepo,
		WorkflowRepo:                 workflowRepo,
		ModelResolver:                adapter.NewAgentModelResolver(integrationRepo, logger),
		TenantID:                     TenantIDFromCtx,
		Session:                      sessionRepo.Service,
		CodeExec:                     newAgentCodeExecutorFromEnv(logger),
		Artifact:                     artifactSvc,
		Skills:                       newSkillsRepositoryFromEnv(logger, skillRepo),
		ToolRecorder:                 toolRecorder,
		WorkspaceExecAllowedCommands: commandListFromEnv("MINDCORE_AGENT_WORKSPACE_EXEC_ALLOWED_COMMANDS", nil),
		WorkspaceExecDeniedCommands:  commandListFromEnv("MINDCORE_AGENT_WORKSPACE_EXEC_DENIED_COMMANDS", defaultAgentDeniedCommands()),
		SkillRunAllowedCommands:      commandListFromEnv("MINDCORE_AGENT_SKILL_RUN_ALLOWED_COMMANDS", nil),
		SkillRunDeniedCommands:       commandListFromEnv("MINDCORE_AGENT_SKILL_RUN_DENIED_COMMANDS", defaultAgentDeniedCommands()),
		WorkflowInvoker:              adapter.NewSubWorkflowRunner(workflowEngine, workflowRepo),
	}, logger)
	if runner == nil {
		return nil
	}
	return &autonomousAgentRunner{runner: runner}
}

func (r *autonomousAgentRunner) Run(ctx context.Context, req *agentbiz.AutonomousAgentRunRequest) (*agentbiz.AutonomousAgentRunResult, error) {
	return r.run(ctx, req, nil)
}

func (r *autonomousAgentRunner) RunStream(ctx context.Context, req *agentbiz.AutonomousAgentRunRequest, onToken func(string) error) (*agentbiz.AutonomousAgentRunResult, error) {
	return r.run(ctx, req, onToken)
}

func (r *autonomousAgentRunner) RunEvents(ctx context.Context, req *agentbiz.AutonomousAgentRunRequest, emit func(*agentbiz.AutonomousAgentRuntimeEvent) error) (*agentbiz.AutonomousAgentRunResult, error) {
	eventRunner, ok := r.runner.(external.RuntimeEventAgentRunner)
	if !ok {
		return r.run(ctx, req, func(delta string) error {
			if emit == nil {
				return nil
			}
			return emit(&agentbiz.AutonomousAgentRuntimeEvent{Type: "message.delta", Content: delta})
		})
	}
	result, err := eventRunner.RunEvents(ctx, &external.AgentRunRequest{
		ModelName:     req.ModelName,
		SystemPrompt:  req.SystemPrompt,
		UserPrompt:    req.UserPrompt,
		Temperature:   req.Temperature,
		MaxTokens:     req.MaxTokens,
		MaxIterations: req.MaxIterations,
		ToolsJSON:     req.ToolsJSON,
		KnowledgeJSON: req.KnowledgeJSON,
		DatabaseJSON:  req.DatabaseJSON,
		SkillsJSON:    req.SkillsJSON,
		WorkflowsJSON: req.WorkflowsJSON,
		AppName:       req.AppName,
		UserID:        req.UserID,
		SessionID:     req.SessionID,
		AgentID:       req.AgentID,
		AgentRunID:    req.AgentRunID,
	}, func(item *external.AgentRuntimeEvent) error {
		if item == nil || emit == nil {
			return nil
		}
		return emit(&agentbiz.AutonomousAgentRuntimeEvent{Type: item.Type, Content: item.Content, Data: item.Data})
	})
	if err != nil {
		return nil, err
	}
	return toBizAgentRunResult(result), nil
}

func (r *autonomousAgentRunner) run(ctx context.Context, req *agentbiz.AutonomousAgentRunRequest, onToken func(string) error) (*agentbiz.AutonomousAgentRunResult, error) {
	result, err := r.runner.Run(ctx, &external.AgentRunRequest{
		ModelName:     req.ModelName,
		SystemPrompt:  req.SystemPrompt,
		UserPrompt:    req.UserPrompt,
		Temperature:   req.Temperature,
		MaxTokens:     req.MaxTokens,
		MaxIterations: req.MaxIterations,
		ToolsJSON:     req.ToolsJSON,
		KnowledgeJSON: req.KnowledgeJSON,
		DatabaseJSON:  req.DatabaseJSON,
		SkillsJSON:    req.SkillsJSON,
		WorkflowsJSON: req.WorkflowsJSON,
		AppName:       req.AppName,
		UserID:        req.UserID,
		SessionID:     req.SessionID,
		AgentID:       req.AgentID,
		AgentRunID:    req.AgentRunID,
	}, onToken)
	if err != nil {
		return nil, err
	}
	return toBizAgentRunResult(result), nil
}

func toBizAgentRunResult(result *external.AgentRunResult) *agentbiz.AutonomousAgentRunResult {
	if result == nil {
		return &agentbiz.AutonomousAgentRunResult{}
	}
	return &agentbiz.AutonomousAgentRunResult{
		Content:      result.Content,
		ArtifactRefs: bizArtifactRefs(result.ArtifactRefs),
		TraceID:      result.TraceID,
		SpanID:       result.SpanID,
	}
}

func bizArtifactRefs(in []external.ArtifactRef) []agentbiz.ArtifactRef {
	if len(in) == 0 {
		return nil
	}
	out := make([]agentbiz.ArtifactRef, 0, len(in))
	for _, item := range in {
		out = append(out, agentbiz.ArtifactRef{
			ToolCallID: item.ToolCallID,
			Name:       item.Name,
			Version:    item.Version,
			Ref:        item.Ref,
		})
	}
	return out
}
