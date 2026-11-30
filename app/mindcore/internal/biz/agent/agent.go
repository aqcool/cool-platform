package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	workflowruntime "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/go-kratos/kratos/v3/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"trpc.group/trpc-go/trpc-agent-go/session"
)

type AgentRepo interface {
	FindByID(context.Context, int64) (*ent.Agent, error)
	ListAgents(context.Context, ...querybiz.ListOption) ([]*ent.Agent, int, error)
	CreateAgent(context.Context, *ent.Agent) (*ent.Agent, error)
	UpdateAgent(context.Context, *ent.Agent, bool) (*ent.Agent, error)
	SetPublished(context.Context, int64, bool) (*ent.Agent, error)
	DeleteAgent(context.Context, int64) error
	ReplaceAgentBindings(context.Context, int64, AgentBindings) error
	GetAgentBindings(context.Context, int64) (AgentBindings, error)
	EnsureTool(context.Context, int64) error
	EnsureKnowledge(context.Context, int64) error
	EnsureDatabase(context.Context, int64, int64, string) error
	EnsureWorkflow(context.Context, int64) error
}

type AgentBindings struct {
	Tools         []AgentToolBinding
	Knowledge     []AgentKnowledgeBinding
	Databases     []AgentDatabaseBinding
	Workflows     []AgentWorkflowBinding
	PluginJSON    string
	KnowledgeJSON string
	DatabaseJSON  string
	WorkflowJSON  string
}

type AgentToolBinding struct {
	ToolID     int64
	ConfigJSON string
}

type AgentKnowledgeBinding struct {
	KnowledgeID               int64
	QueryMode                 string
	VectorTopK                int32
	EntityTopK                int32
	RelationTopK              int32
	ChunkTopK                 int32
	ScoreThreshold            float64
	RerankEnabled             bool
	RerankModelRef            string
	VisualVerificationEnabled bool
	VisualVerificationTopK    int32
	GraphHops                 int32
	MetadataFilter            map[string]any
	MaxEntityTokens           int32
	MaxRelationTokens         int32
	MaxChunkTokens            int32
	MaxTotalTokens            int32
}

type AgentDatabaseBinding struct {
	SourceID   int64
	TableID    int64
	AccessMode string
	ConfigJSON string
}

type AgentWorkflowBinding struct {
	WorkflowID int64
	Role       string
	ConfigJSON string
}

type AgentUsecase struct {
	repo AgentRepo
	log  *slog.Logger
}

type AgentRunUsecase struct {
	agentRepo  AgentRepo
	agentRun   AgentRunRepo
	workflow   workflowbiz.WorkflowRepo
	engine     workflowbiz.Engine
	sessionUC  *biz.SessionUsecase
	runner     AutonomousAgentRunner
	multiAgent MultiAgentGraphRunner
	log        *slog.Logger
}

type AutonomousAgentRunner interface {
	Run(ctx context.Context, req *AutonomousAgentRunRequest) (*AutonomousAgentRunResult, error)
}

// AutonomousAgentStreamRunner is the streaming projection used by the public
// Agent runtime surface. It is optional at the interface boundary so existing
// workflow/node runners remain focused on final results.
type AutonomousAgentStreamRunner interface {
	RunStream(ctx context.Context, req *AutonomousAgentRunRequest, onToken func(string) error) (*AutonomousAgentRunResult, error)
}

// AutonomousAgentRuntimeEvent is the stable business-layer projection of a
// trpc-agent-go runtime event. It is also used by the public Agent SSE chat.
type AutonomousAgentRuntimeEvent struct {
	Type    string
	Content string
	Data    map[string]any
}

type AutonomousAgentRuntimeEventRunner interface {
	RunEvents(ctx context.Context, req *AutonomousAgentRunRequest, emit func(*AutonomousAgentRuntimeEvent) error) (*AutonomousAgentRunResult, error)
}

type AutonomousAgentRunRequest struct {
	ModelName     string
	SystemPrompt  string
	UserPrompt    string
	Temperature   float64
	MaxTokens     int
	MaxIterations int
	ToolsJSON     string
	KnowledgeJSON string
	DatabaseJSON  string
	SkillsJSON    string
	WorkflowsJSON string
	AppName       string
	UserID        string
	SessionID     string
	AgentID       int64
	AgentRunID    int64
}

type AutonomousAgentRunResult struct {
	Content      string
	ArtifactRefs []ArtifactRef
	TraceID      string
	SpanID       string
}

type ArtifactRef struct {
	ToolCallID string `json:"tool_call_id,omitempty"`
	Name       string `json:"name,omitempty"`
	Version    int    `json:"version,omitempty"`
	Ref        string `json:"ref,omitempty"`
}

// MultiAgentNode is the stable business projection consumed by the runtime
// graph scheduler. Persisted JSON parsing and concurrency live in infra/agent.
type MultiAgentNode struct {
	ID          string            `json:"id"`
	Type        string            `json:"type"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Prompt      string            `json:"prompt"`
	Model       string            `json:"model"`
	RefAgentID  string            `json:"ref_agent_id"`
	Skills      []MultiAgentSkill `json:"skills"`
}

type MultiAgentSkill struct {
	Name string `json:"name"`
}

type MultiAgentNodeExecution struct {
	Node            MultiAgentNode
	Name            string
	Result          *AutonomousAgentRunResult
	Answer          string
	ModelName       string
	AgentID         int64
	BranchSessionID string
	ParallelLayer   int
	ExecutionIndex  int
}

type MultiAgentNodeExecutor func(context.Context, MultiAgentNode, int, []string) (MultiAgentNodeExecution, error)

type MultiAgentGraphRunner interface {
	Run(context.Context, string, MultiAgentNodeExecutor, func([]MultiAgentNodeExecution) error) ([]MultiAgentNodeExecution, error)
}

func NewAgentUsecase(repo AgentRepo, logger *slog.Logger) *AgentUsecase {
	return &AgentUsecase{repo: repo, log: logger}
}

func NewAgentRunUsecase(agentRepo AgentRepo, agentRun AgentRunRepo, workflow workflowbiz.WorkflowRepo, engine workflowbiz.Engine, sessionUC *biz.SessionUsecase, runner AutonomousAgentRunner, multiAgent MultiAgentGraphRunner, logger *slog.Logger) *AgentRunUsecase {
	return &AgentRunUsecase{agentRepo: agentRepo, agentRun: agentRun, workflow: workflow, engine: engine, sessionUC: sessionUC, runner: runner, multiAgent: multiAgent, log: logger}
}

func (uc *AgentRunUsecase) BuildRuntime(ctx context.Context, agentID int64) (*AgentRuntime, error) {
	if uc == nil || uc.agentRepo == nil {
		return nil, errors.BadRequest("AGENT_RUNTIME", "智能体运行环境未配置")
	}
	return BuildAgentRuntime(ctx, uc.agentRepo, agentID)
}

func (uc *AgentRunUsecase) RunAgent(ctx context.Context, req *v1.RunAgentRequest) (*v1.RunAgentResponse, error) {
	if uc == nil || uc.agentRepo == nil || uc.agentRun == nil || uc.workflow == nil || uc.engine == nil || uc.sessionUC == nil {
		return nil, errors.BadRequest("AGENT_RUNTIME", "智能体运行环境未配置")
	}
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	runtime, err := BuildAgentRuntime(ctx, uc.agentRepo, req.GetAgentId())
	if err != nil {
		return nil, err
	}
	if err := ensureAgentRunnable(claims, runtime.Agent); err != nil {
		return nil, err
	}
	entryWorkflowID := runtime.EntryWorkflowID()
	sessionState := session.StateMap{
		"agent_id":    []byte(fmt.Sprintf("%d", runtime.Agent.ID)),
		"workflow_id": []byte(fmt.Sprintf("%d", entryWorkflowID)),
	}
	sess, err := uc.sessionUC.EnsureSession(ctx, req.GetSessionId(), sessionState)
	if err != nil {
		return nil, err
	}
	sessionID := sess.ID
	content := strings.TrimSpace(req.GetContent())
	if content == "" {
		content = req.GetInputJson()
	}
	if err := uc.sessionUC.AppendTextEvent(ctx, sessionID, "user", content); err != nil {
		return nil, err
	}
	modelOverride := agentRunModelOverride(req)
	runtimeKind := "workflow"
	if agentBotModeFromExtInfo(runtime.Agent.BotExtInfo) == "multi_agent" {
		runtimeKind = "multi_agent"
	} else if entryWorkflowID <= 0 {
		runtimeKind = "autonomous_agent"
	}
	startedAt := time.Now()
	agentRun, err := uc.agentRun.CreateRun(ctx, &ent.AgentRun{
		TenantID:    tenantID,
		AgentID:     runtime.Agent.ID,
		SessionID:   sessionID,
		UserID:      agentRunUserID(claims),
		RuntimeKind: runtimeKind,
		Status:      AgentRunStatusRunning,
		InputJSON:   agentRunInputJSON(req),
	})
	if err != nil {
		return nil, err
	}
	var resp *v1.RunAgentResponse
	if agentBotModeFromExtInfo(runtime.Agent.BotExtInfo) == "multi_agent" {
		resp, err = uc.runMultiAgent(ctx, req, runtime, sess, content, modelOverride, agentRun.ID)
	} else if entryWorkflowID <= 0 {
		resp, err = uc.runAutonomousAgent(ctx, req, runtime, sess, content, modelOverride, agentRun.ID)
	} else {
		resp, err = uc.runWorkflowAgent(ctx, req, runtime, sess, content, modelOverride, agentRun.ID, entryWorkflowID, tenantID)
	}
	return uc.completeAgentRun(ctx, agentRun.ID, startedAt, resp, err)
}

func (uc *AgentRunUsecase) runWorkflowAgent(ctx context.Context, req *v1.RunAgentRequest, runtime *AgentRuntime, sess *session.Session, content, modelOverride string, agentRunID, entryWorkflowID, tenantID int64) (*v1.RunAgentResponse, error) {
	workflow, err := uc.workflow.FindByID(ctx, entryWorkflowID)
	if err != nil {
		uc.appendAgentRunErrorEvent(ctx, sess.ID, "workflow", agentRunID, req.GetAgentId(), entryWorkflowID, err, "")
		return nil, err
	}
	if workflow == nil || workflow.TenantID != tenantID {
		uc.appendAgentRunErrorEvent(ctx, sess.ID, "workflow", agentRunID, req.GetAgentId(), entryWorkflowID, authz.ErrForbidden, "")
		return nil, authz.ErrForbidden
	}
	if workflow.Status != 1 {
		uc.appendAgentRunErrorEvent(ctx, sess.ID, "workflow", agentRunID, req.GetAgentId(), entryWorkflowID, workflowbiz.ErrWorkflowNotRunnable, "")
		return nil, workflowbiz.ErrWorkflowNotRunnable
	}
	inputJSON := agentRunInputJSON(req)
	vars := runtime.ContextVars()
	if vars == nil {
		vars = map[string]any{}
	}
	vars["session_id"] = sess.ID
	vars["trpc_session_id"] = sess.ID
	vars["trpc_session_app_name"] = sess.AppName
	vars["trpc_session_user_id"] = sess.UserID
	vars["agent_run_id"] = agentRunID
	vars["agent_content"] = content
	vars["agent_content_type"] = req.GetContentType()
	if modelOverride != "" {
		applyAgentModelOverride(vars, modelOverride)
	}

	workflowExecutionID, outputJSON, err := uc.engine.RunWorkflowWithContext(ctx, entryWorkflowID, workflow.Canvas, inputJSON, "agent", req.GetAgentId(), vars)
	if err != nil {
		uc.appendAgentRunErrorEvent(ctx, sess.ID, "workflow", agentRunID, req.GetAgentId(), entryWorkflowID, err, "")
		return nil, err
	}
	answer := ExtractAgentAnswer(outputJSON)
	if answer == "" {
		answer = outputJSON
	}
	answer = strings.TrimSpace(answer)
	if err := uc.sessionUC.AppendTextEventWithMetadata(ctx, sess.ID, "assistant", answer, map[string]any{
		"run_id":                agentRunID,
		"agent_run_id":          agentRunID,
		"workflow_execution_id": workflowExecutionID,
		"agent_id":              req.GetAgentId(),
		"workflow_id":           entryWorkflowID,
		"runtime":               "workflow",
	}); err != nil {
		return nil, err
	}
	return &v1.RunAgentResponse{
		SessionId:           sess.ID,
		OutputJson:          outputJSON,
		Answer:              answer,
		WorkflowExecutionId: workflowExecutionID,
		RuntimePayloadJson:  agentRuntimePayloadJSON(runtime, sess, agentRunID, workflowExecutionID, "workflow", modelOverride, vars, nil),
	}, nil
}

func (uc *AgentRunUsecase) completeAgentRun(ctx context.Context, runID int64, startedAt time.Time, resp *v1.RunAgentResponse, runErr error) (*v1.RunAgentResponse, error) {
	completionCtx := context.WithoutCancel(ctx)
	completion := AgentRunCompletion{DurationMs: time.Since(startedAt).Milliseconds()}
	if runErr != nil {
		completion.Status = AgentRunStatusFailed
		completion.ErrorMessage = runErr.Error()
		completion.ErrorCode = errors.FromError(runErr).Reason
		if _, err := uc.agentRun.CompleteRun(completionCtx, runID, completion); err != nil && uc.log != nil {
			uc.log.Error("complete failed agent run", "run_id", runID, "error", err)
		}
		return nil, runErr
	}
	if resp == nil {
		runErr = errors.InternalServer("AGENT_RUN", "智能体运行环境未返回响应")
		completion.Status = AgentRunStatusFailed
		completion.ErrorCode = errors.FromError(runErr).Reason
		completion.ErrorMessage = runErr.Error()
		if _, err := uc.agentRun.CompleteRun(completionCtx, runID, completion); err != nil && uc.log != nil {
			uc.log.Error("complete empty agent run", "run_id", runID, "error", err)
		}
		return nil, runErr
	}
	traceID, spanID, tokenUsageJSON := AgentRunOutputMetadata(resp.GetOutputJson())
	completion.Status = AgentRunStatusSuccess
	completion.WorkflowExecutionID = resp.GetWorkflowExecutionId()
	completion.OutputJSON = resp.GetOutputJson()
	completion.TraceID = traceID
	completion.SpanID = spanID
	completion.TokenUsageJSON = tokenUsageJSON
	if _, err := uc.agentRun.CompleteRun(completionCtx, runID, completion); err != nil {
		return nil, err
	}
	resp.RunId = runID
	return resp, nil
}

func AgentRunOutputMetadata(raw string) (traceID, spanID, tokenUsageJSON string) {
	var output map[string]any
	if json.Unmarshal([]byte(raw), &output) != nil {
		return "", "", ""
	}
	traceID, _ = output["trace_id"].(string)
	spanID, _ = output["span_id"].(string)
	for _, key := range []string{"token_usage", "usage"} {
		if value, ok := output[key]; ok {
			if encoded, err := json.Marshal(value); err == nil {
				tokenUsageJSON = string(encoded)
			}
			break
		}
	}
	return traceID, spanID, tokenUsageJSON
}

type multiAgentProgressEmitter func(eventName, nodeID, content string, data map[string]any) error

func (uc *AgentRunUsecase) runMultiAgent(ctx context.Context, req *v1.RunAgentRequest, runtime *AgentRuntime, sess *session.Session, content string, modelOverride string, agentRunID int64) (*v1.RunAgentResponse, error) {
	return uc.runMultiAgentWithProgress(ctx, req, runtime, sess, content, modelOverride, agentRunID, nil)
}

func (uc *AgentRunUsecase) runMultiAgentWithProgress(ctx context.Context, req *v1.RunAgentRequest, runtime *AgentRuntime, sess *session.Session, content string, modelOverride string, agentRunID int64, onProgress multiAgentProgressEmitter) (*v1.RunAgentResponse, error) {
	if uc.runner == nil {
		err := errors.BadRequest("AGENT_RUNTIME", "多智能体运行环境需要自主运行器")
		uc.appendAgentRunErrorEvent(ctx, sess.ID, "multi_agent", agentRunID, runtime.Agent.ID, 0, err, "")
		return nil, err
	}
	if uc.multiAgent == nil {
		err := errors.BadRequest("AGENT_RUNTIME", "多智能体图运行器未配置")
		uc.appendAgentRunErrorEvent(ctx, sess.ID, "multi_agent", agentRunID, runtime.Agent.ID, 0, err, "")
		return nil, err
	}
	vars := runtime.ContextVars()
	steps := make([]map[string]any, 0)
	finalAnswer := ""
	var artifactRefs []ArtifactRef
	var appendErr error
	_, err := uc.multiAgent.Run(ctx, stringFromRuntime(vars, "multi_agent_info"), func(nodeCtx context.Context, node MultiAgentNode, nodeIndex int, previousOutputs []string) (MultiAgentNodeExecution, error) {
		if onProgress != nil {
			_ = onProgress("node.started", node.ID, "", map[string]any{
				"runtime":    "multi_agent",
				"node_type":  node.Type,
				"node_name":  node.Name,
				"node_index": nodeIndex,
			})
		}
		return uc.runMultiAgentNode(nodeCtx, runtime, vars, sess, content, previousOutputs, modelOverride, agentRunID, node, nodeIndex)
	}, func(layer []MultiAgentNodeExecution) error {
		for _, execution := range layer {
			answer := execution.Answer
			if execution.Result != nil {
				artifactRefs = append(artifactRefs, execution.Result.ArtifactRefs...)
			}
			finalAnswer = answer
			if onProgress != nil {
				if emitErr := onProgress("node.completed", execution.Node.ID, answer, map[string]any{
					"runtime":         "multi_agent",
					"node_type":       execution.Node.Type,
					"node_name":       execution.Name,
					"agent_id":        execution.AgentID,
					"parallel_layer":  execution.ParallelLayer,
					"execution_index": execution.ExecutionIndex,
				}); emitErr != nil {
					return emitErr
				}
			}
			step := map[string]any{
				"node_id":           execution.Node.ID,
				"node_type":         execution.Node.Type,
				"name":              execution.Name,
				"model":             execution.ModelName,
				"answer":            answer,
				"agent_id":          execution.AgentID,
				"execution_index":   execution.ExecutionIndex,
				"parallel_layer":    execution.ParallelLayer,
				"branch_session_id": execution.BranchSessionID,
			}
			metadata := map[string]any{
				"run_id":            agentRunID,
				"agent_run_id":      agentRunID,
				"agent_id":          execution.AgentID,
				"root_agent_id":     runtime.Agent.ID,
				"runtime":           "multi_agent",
				"multi_agent_node":  step["name"],
				"multi_agent_index": execution.ExecutionIndex,
				"parallel_layer":    execution.ParallelLayer,
				"branch_session_id": execution.BranchSessionID,
				"root_session_id":   sess.ID,
			}
			if execution.Result != nil && execution.Result.TraceID != "" {
				step["trace_id"] = execution.Result.TraceID
				step["span_id"] = execution.Result.SpanID
				metadata["trace_id"] = execution.Result.TraceID
				metadata["span_id"] = execution.Result.SpanID
			}
			if execution.Result != nil && len(execution.Result.ArtifactRefs) > 0 {
				step["artifact_refs"] = execution.Result.ArtifactRefs
				metadata["artifact_refs"] = execution.Result.ArtifactRefs
			}
			steps = append(steps, step)
			if err := uc.sessionUC.AppendTextEventWithMetadata(ctx, sess.ID, "assistant", answer, metadata); err != nil {
				appendErr = err
				return err
			}
		}
		return nil
	})
	if err != nil {
		if appendErr == nil {
			uc.appendAgentRunErrorEvent(ctx, sess.ID, "multi_agent", agentRunID, runtime.Agent.ID, 0, err, "")
		}
		return nil, err
	}
	output := map[string]any{
		"answer": finalAnswer,
		"steps":  steps,
	}
	if len(artifactRefs) > 0 {
		output["artifact_refs"] = artifactRefs
	}
	outputJSON := MustJSON(output)
	return &v1.RunAgentResponse{
		SessionId:          sess.ID,
		OutputJson:         outputJSON,
		Answer:             finalAnswer,
		RuntimePayloadJson: agentRuntimePayloadJSON(runtime, sess, agentRunID, 0, "multi_agent", modelOverride, vars, output),
	}, nil
}

func (uc *AgentRunUsecase) runAutonomousAgent(ctx context.Context, req *v1.RunAgentRequest, runtime *AgentRuntime, sess *session.Session, content string, modelOverride string, agentRunID int64) (*v1.RunAgentResponse, error) {
	if uc.runner == nil {
		err := errors.BadRequest("AGENT_RUNTIME", "智能体缺少入口工作流，且自主运行器未配置")
		uc.appendAgentRunErrorEvent(ctx, sess.ID, "autonomous_agent", agentRunID, runtime.Agent.ID, 0, err, "")
		return nil, err
	}
	vars := runtime.ContextVars()
	modelName := stringFromRuntime(vars, "agent_model_ref")
	if modelName == "" {
		modelName = stringFromRuntime(vars, "agent_model")
	}
	if modelOverride != "" {
		modelName = modelOverride
	}
	result, err := uc.runner.Run(ctx, &AutonomousAgentRunRequest{
		ModelName:     modelName,
		SystemPrompt:  stringFromRuntime(vars, "agent_prompt"),
		UserPrompt:    content,
		Temperature:   agentGenerationConfigFromBotExtInfo(runtime.Agent.BotExtInfo).Temperature,
		MaxTokens:     agentGenerationConfigFromBotExtInfo(runtime.Agent.BotExtInfo).MaxTokens,
		MaxIterations: agentGenerationConfigFromBotExtInfo(runtime.Agent.BotExtInfo).MaxIterations,
		ToolsJSON:     runtime.Bindings.PluginJSON,
		KnowledgeJSON: applyAgentKnowledgeOverride(runtime.Bindings.KnowledgeJSON, parseAgentRuntimeOverrides(req)),
		DatabaseJSON:  runtime.Bindings.DatabaseJSON,
		SkillsJSON:    applyAgentBotExtInfoOverrides(runtime.Agent.BotExtInfo, parseAgentRuntimeOverrides(req)),
		WorkflowsJSON: runtime.Bindings.WorkflowJSON,
		AppName:       sess.AppName,
		UserID:        sess.UserID,
		SessionID:     sess.ID,
		AgentID:       runtime.Agent.ID,
		AgentRunID:    agentRunID,
	})
	if err != nil {
		uc.appendAgentRunErrorEvent(ctx, sess.ID, "autonomous_agent", agentRunID, runtime.Agent.ID, 0, err, "")
		return nil, err
	}
	answer := ""
	if result != nil {
		answer = strings.TrimSpace(result.Content)
	}
	output := map[string]any{"answer": answer}
	metadata := map[string]any{
		"run_id":       agentRunID,
		"agent_run_id": agentRunID,
		"agent_id":     runtime.Agent.ID,
		"runtime":      "autonomous_agent",
	}
	if result != nil && len(result.ArtifactRefs) > 0 {
		output["artifact_refs"] = result.ArtifactRefs
		metadata["artifact_refs"] = result.ArtifactRefs
	}
	if result != nil && result.TraceID != "" {
		output["trace_id"] = result.TraceID
		output["span_id"] = result.SpanID
		metadata["trace_id"] = result.TraceID
		metadata["span_id"] = result.SpanID
	}
	if err := uc.sessionUC.AppendTextEventWithMetadata(ctx, sess.ID, "assistant", answer, metadata); err != nil {
		return nil, err
	}
	outputJSON := MustJSON(output)
	return &v1.RunAgentResponse{
		SessionId:          sess.ID,
		OutputJson:         outputJSON,
		Answer:             answer,
		RuntimePayloadJson: agentRuntimePayloadJSON(runtime, sess, agentRunID, 0, "autonomous_agent", modelOverride, vars, output),
	}, nil
}

func (uc *AgentRunUsecase) appendAgentRunErrorEvent(ctx context.Context, sessionID, runtimeKind string, agentRunID, agentID, workflowID int64, runErr error, traceID string) {
	if uc == nil || uc.sessionUC == nil || strings.TrimSpace(sessionID) == "" || runErr == nil {
		return
	}
	metadata := map[string]any{
		"agent_id":      agentID,
		"run_id":        agentRunID,
		"agent_run_id":  agentRunID,
		"runtime":       runtimeKind,
		"status":        "failed",
		"error_message": runErr.Error(),
	}
	if workflowID > 0 {
		metadata["workflow_id"] = workflowID
	}
	if traceID != "" {
		metadata["trace_id"] = traceID
	}
	if err := uc.sessionUC.AppendTextEventWithMetadata(ctx, sessionID, "assistant", runErr.Error(), metadata); err != nil && uc.log != nil {
		uc.log.Warn("append agent runtime error event failed", "session_id", sessionID, "error", err)
	}
}

func (uc *AgentRunUsecase) runMultiAgentNode(ctx context.Context, runtime *AgentRuntime, vars map[string]any, sess *session.Session, content string, previousOutputs []string, modelOverride string, agentRunID int64, node MultiAgentNode, nodeIndex int) (MultiAgentNodeExecution, error) {
	nodeRuntime := runtime
	nodeVars := vars
	if node.Type == "agent_ref" && strings.TrimSpace(node.RefAgentID) != "" {
		refRuntime, err := BuildAgentRuntime(ctx, uc.agentRepo, parseInt64(node.RefAgentID))
		if err != nil {
			return MultiAgentNodeExecution{}, err
		}
		if refRuntime.Agent == nil || refRuntime.Agent.TenantID != runtime.Agent.TenantID {
			return MultiAgentNodeExecution{}, authz.ErrForbidden
		}
		nodeRuntime = refRuntime
		nodeVars = refRuntime.ContextVars()
	}
	basePrompt := stringFromRuntime(nodeVars, "agent_prompt")
	baseModel := stringFromRuntime(nodeVars, "agent_model_ref")
	if baseModel == "" {
		baseModel = stringFromRuntime(nodeVars, "agent_model")
	}
	nodePrompt := multiAgentNodePrompt(basePrompt, node)
	nodeInput := multiAgentNodeInput(content, previousOutputs)
	modelName := normalizeAgentModelName(node.Model)
	if modelName == "" {
		modelName = baseModel
	}
	if modelOverride != "" {
		modelName = modelOverride
	}
	branchSessionID := fmt.Sprintf("%s/multi/%s", sess.ID, node.ID)
	result, err := uc.runner.Run(ctx, &AutonomousAgentRunRequest{
		ModelName:     modelName,
		SystemPrompt:  nodePrompt,
		UserPrompt:    nodeInput,
		Temperature:   agentGenerationConfigFromBotExtInfo(nodeRuntime.Agent.BotExtInfo).Temperature,
		MaxTokens:     agentGenerationConfigFromBotExtInfo(nodeRuntime.Agent.BotExtInfo).MaxTokens,
		MaxIterations: agentGenerationConfigFromBotExtInfo(nodeRuntime.Agent.BotExtInfo).MaxIterations,
		ToolsJSON:     nodeRuntime.Bindings.PluginJSON,
		KnowledgeJSON: nodeRuntime.Bindings.KnowledgeJSON,
		DatabaseJSON:  nodeRuntime.Bindings.DatabaseJSON,
		SkillsJSON:    multiAgentNodeSkillsJSON(nodeRuntime.Agent.BotExtInfo, node),
		WorkflowsJSON: nodeRuntime.Bindings.WorkflowJSON,
		AppName:       sess.AppName,
		UserID:        sess.UserID,
		SessionID:     branchSessionID,
		AgentID:       nodeRuntime.Agent.ID,
		AgentRunID:    agentRunID,
	})
	if err != nil {
		return MultiAgentNodeExecution{}, err
	}
	answer := ""
	if result != nil {
		answer = strings.TrimSpace(result.Content)
	}
	return MultiAgentNodeExecution{Node: node, Name: multiAgentNodeName(node, nodeIndex), Result: result, Answer: answer, ModelName: modelName, AgentID: nodeRuntime.Agent.ID, BranchSessionID: branchSessionID}, nil
}

func multiAgentNodeName(node MultiAgentNode, index int) string {
	name := strings.TrimSpace(node.Name)
	if name != "" {
		return name
	}
	return fmt.Sprintf("Agent %d", index+1)
}

func multiAgentNodePrompt(basePrompt string, node MultiAgentNode) string {
	parts := []string{}
	if strings.TrimSpace(basePrompt) != "" {
		parts = append(parts, strings.TrimSpace(basePrompt))
	}
	parts = append(parts, fmt.Sprintf("你是多 Agent 编排中的节点：%s。", strings.TrimSpace(node.Name)))
	if strings.TrimSpace(node.Description) != "" {
		parts = append(parts, "适用场景："+strings.TrimSpace(node.Description))
	}
	if strings.TrimSpace(node.Prompt) != "" {
		parts = append(parts, "节点指令："+strings.TrimSpace(node.Prompt))
	}
	return strings.Join(parts, "\n\n")
}

func multiAgentNodeInput(content string, previousOutputs []string) string {
	content = strings.TrimSpace(content)
	if len(previousOutputs) == 0 {
		return content
	}
	return fmt.Sprintf("用户输入：\n%s\n\n上游 Agent 输出：\n%s", content, strings.Join(previousOutputs, "\n\n"))
}

func multiAgentNodeSkillsJSON(base string, node MultiAgentNode) string {
	skills := make([]string, 0, len(node.Skills))
	for _, item := range node.Skills {
		if name := strings.TrimSpace(item.Name); name != "" {
			skills = append(skills, name)
		}
	}
	if len(skills) == 0 {
		return base
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(base), &obj); err != nil || obj == nil {
		obj = map[string]any{}
	}
	obj["skills"] = skills
	return MustJSON(obj)
}

func parseInt64(raw string) int64 {
	id, _ := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	return id
}

func (uc *AgentUsecase) CreateAgent(ctx context.Context, req *v1.CreateAgentRequest) (*v1.Agent, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID
	tenantID := claims.TenantID
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return nil, biz.ErrInvalidInput
	}
	bindings, err := parseAgentBindingsForWrite(req.GetPluginInfoList(), req.GetKnowledgeConfig(), req.GetDatabaseList(), req.GetWorkflowInfoList())
	if err != nil {
		return nil, err
	}
	if err := uc.validateBindings(ctx, bindings); err != nil {
		return nil, err
	}
	po := &ent.Agent{
		Name:                   name,
		Description:            req.GetDescription(),
		TenantID:               tenantID,
		CreatorID:              userID,
		SystemPrompt:           req.GetPromptInfo(),
		Model:                  normalizeAgentModelName(req.GetModelInfo()),
		ModelConfig:            normalizeAgentModelName(req.GetModelInfo()),
		AvatarURI:              req.GetIconUri(),
		OpeningMessage:         req.GetOnboardingInfo(),
		SuggestedQuestionsJSON: req.GetSuggestReplyInfo(),
		BotExtInfo:             mergeAgentExtInfo(req.GetBotExtInfo(), req.GetBotMode(), req.GetMultiAgentInfo()),
		Status:                 1,
		IsDefault:              false,
	}
	saved, err := uc.repo.CreateAgent(ctx, po)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.ReplaceAgentBindings(ctx, saved.ID, bindings); err != nil {
		return nil, err
	}
	return uc.convertAgentToProto(ctx, saved)
}

func (uc *AgentUsecase) GetAgent(ctx context.Context, req *v1.GetAgentRequest) (*v1.Agent, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	po, err := uc.repo.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return uc.convertAgentToProto(ctx, po)
}

func (uc *AgentUsecase) UpdateAgent(ctx context.Context, req *v1.UpdateAgentRequest) (*v1.Agent, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	current, err := uc.repo.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		current.Name = strings.TrimSpace(req.GetName())
	}
	if req.Description != nil {
		current.Description = req.GetDescription()
	}
	if req.PromptInfo != nil {
		current.SystemPrompt = req.GetPromptInfo()
	}
	if req.ModelInfo != nil {
		model := normalizeAgentModelName(req.GetModelInfo())
		current.Model = model
		current.ModelConfig = model
	}
	if req.IconUri != nil {
		current.AvatarURI = req.GetIconUri()
	}
	if req.OnboardingInfo != nil {
		current.OpeningMessage = req.GetOnboardingInfo()
	}
	if req.SuggestReplyInfo != nil {
		current.SuggestedQuestionsJSON = req.GetSuggestReplyInfo()
	}
	if req.BotExtInfo != nil || req.BotMode != nil || req.MultiAgentInfo != nil {
		current.BotExtInfo = updateAgentExtInfo(current.BotExtInfo, req)
	}
	updateDefault := req.IsDefault != nil
	if updateDefault {
		if req.GetIsDefault() && (current.Status != 1 || !current.Published) {
			return nil, ErrAgentDefaultNotRunnable
		}
		current.IsDefault = req.GetIsDefault()
	}
	var bindings *AgentBindings
	if req.PluginInfoList != nil || req.KnowledgeConfig != nil || req.DatabaseList != nil || req.WorkflowInfoList != nil {
		currentBindings, err := uc.repo.GetAgentBindings(ctx, current.ID)
		if err != nil {
			return nil, err
		}
		pluginJSON := currentBindings.PluginJSON
		knowledgeConfig := knowledgeConfigToProto(currentBindings.Knowledge)
		databaseJSON := currentBindings.DatabaseJSON
		workflowJSON := currentBindings.WorkflowJSON
		if req.PluginInfoList != nil {
			pluginJSON = req.GetPluginInfoList()
		}
		if req.KnowledgeConfig != nil {
			knowledgeConfig = req.GetKnowledgeConfig()
		}
		if req.DatabaseList != nil {
			databaseJSON = req.GetDatabaseList()
		}
		if req.WorkflowInfoList != nil {
			workflowJSON = req.GetWorkflowInfoList()
		}
		parsed, err := parseAgentBindingsForWrite(pluginJSON, knowledgeConfig, databaseJSON, workflowJSON)
		if err != nil {
			return nil, err
		}
		if err := uc.validateBindings(ctx, parsed); err != nil {
			return nil, err
		}
		bindings = &parsed
	}
	updated, err := uc.repo.UpdateAgent(ctx, current, updateDefault)
	if err != nil {
		return nil, err
	}
	if bindings != nil {
		if err := uc.repo.ReplaceAgentBindings(ctx, updated.ID, *bindings); err != nil {
			return nil, err
		}
	}
	return uc.convertAgentToProto(ctx, updated)
}

func (uc *AgentUsecase) ListAgents(ctx context.Context, req *v1.ListAgentsRequest) (*v1.ListAgentsResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}

	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("description", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("created_at", filtering.TypeTimestamp),
	)
	if err != nil {
		return nil, err
	}
	filter, err := filtering.ParseFilter(req, declarations)
	if err != nil {
		return nil, err
	}
	if orderBy := strings.TrimSpace(req.GetOrderBy()); strings.HasPrefix(orderBy, "-") {
		req.OrderBy = strings.TrimPrefix(orderBy, "-") + " desc"
	}
	orderBy, err := ordering.ParseOrderBy(req)
	if err != nil {
		return nil, err
	}

	opts := []querybiz.ListOption{
		querybiz.ListFilter(filter),
		querybiz.ListOrderBy(orderBy),
		querybiz.ListOffset(int((req.Page - 1) * req.PageSize)),
		querybiz.ListLimit(int(req.PageSize)),
		querybiz.ListFilterByKeyword(strings.TrimSpace(req.GetKeyword())),
	}
	if req.GetStatus() > 0 {
		opts = append(opts, querybiz.ListFilterByStatus(int(req.GetStatus())))
	}
	if strings.TrimSpace(req.GetBotMode()) != "" {
		opts = append(opts, querybiz.ListFilterByBotMode(req.GetBotMode()))
	}
	if req.GetPublishedOnly() {
		opts = append(opts, querybiz.ListFilterByPublished())
	}
	if req.GetDefaultOnly() {
		opts = append(opts, querybiz.ListFilterByDefault())
	}
	items, total, err := uc.repo.ListAgents(ctx, opts...)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.Agent, 0, len(items))
	for _, item := range items {
		pb, err := uc.convertAgentToProto(ctx, item)
		if err != nil {
			return nil, err
		}
		out = append(out, pb)
	}
	return &v1.ListAgentsResponse{Items: out, Total: int32(total)}, nil
}

func (uc *AgentUsecase) PublishAgent(ctx context.Context, req *v1.PublishAgentRequest) (*v1.Agent, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	current, err := uc.repo.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if current.Status != 1 {
		return nil, errors.BadRequest("AGENT_NOT_ACTIVE", "只有已启用的智能体才能发布")
	}
	updated, err := uc.repo.SetPublished(ctx, current.ID, true)
	if err != nil {
		return nil, err
	}
	return uc.convertAgentToProto(ctx, updated)
}

func (uc *AgentUsecase) UnpublishAgent(ctx context.Context, req *v1.UnpublishAgentRequest) (*v1.Agent, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	if _, err := uc.repo.FindByID(ctx, req.GetId()); err != nil {
		return nil, err
	}
	updated, err := uc.repo.SetPublished(ctx, req.GetId(), false)
	if err != nil {
		return nil, err
	}
	return uc.convertAgentToProto(ctx, updated)
}

func (uc *AgentUsecase) DeleteAgent(ctx context.Context, req *v1.DeleteAgentRequest) (*v1.Agent, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	po, err := uc.repo.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	out, err := uc.convertAgentToProto(ctx, po)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.DeleteAgent(ctx, req.GetId()); err != nil {
		return nil, err
	}
	out.Status = 3
	out.IsDefault = false
	return out, nil
}

const maxRecentlyEditAgentsLimit = 50

func (uc *AgentUsecase) GetUserRecentlyEditAgents(ctx context.Context, req *v1.GetUserRecentlyEditAgentsRequest) (*v1.GetUserRecentlyEditAgentsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	limit := req.GetLimit()
	if limit <= 0 {
		limit = 20
	}
	if limit > maxRecentlyEditAgentsLimit {
		limit = maxRecentlyEditAgentsLimit
	}
	resp, err := uc.ListAgents(ctx, &v1.ListAgentsRequest{Page: 1, PageSize: limit, OrderBy: "-updated_at"})
	if err != nil {
		return nil, err
	}
	if claims.IsSuper {
		return &v1.GetUserRecentlyEditAgentsResponse{Items: resp.Items}, nil
	}
	// 非超管仅返回本人创建的智能体，避免全量泄露租户内他人未发布草稿的 SystemPrompt 与配置。
	items := make([]*v1.Agent, 0, len(resp.Items))
	for _, item := range resp.Items {
		if item != nil && item.GetCreatorId() == claims.UserID {
			items = append(items, item)
		}
	}
	return &v1.GetUserRecentlyEditAgentsResponse{Items: items}, nil
}

func (uc *AgentUsecase) convertAgentToProto(ctx context.Context, m *ent.Agent) (*v1.Agent, error) {
	if m == nil {
		return nil, nil
	}
	out := &v1.Agent{
		Id:               m.ID,
		TenantId:         m.TenantID,
		Name:             m.Name,
		Description:      m.Description,
		IconUri:          m.AvatarURI,
		CreatorId:        m.CreatorID,
		CreatedAt:        timestamppb.New(m.CreatedAt),
		UpdatedAt:        timestamppb.New(m.UpdatedAt),
		ModelInfo:        m.ModelConfig,
		PromptInfo:       m.SystemPrompt,
		OnboardingInfo:   m.OpeningMessage,
		SuggestReplyInfo: m.SuggestedQuestionsJSON,
		BotExtInfo:       m.BotExtInfo,
		BotMode:          agentBotModeFromExtInfo(m.BotExtInfo),
		MultiAgentInfo:   agentMultiAgentInfoFromExtInfo(m.BotExtInfo),
		Status:           int32(m.Status),
		Published:        m.Published,
		IsDefault:        m.IsDefault,
	}
	if m.PublishedAt != nil {
		out.PublishedAt = timestamppb.New(*m.PublishedAt)
	}
	bindings, err := uc.repo.GetAgentBindings(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	out.PluginInfoList = bindings.PluginJSON
	out.KnowledgeConfig = knowledgeConfigToProto(bindings.Knowledge)
	out.DatabaseList = bindings.DatabaseJSON
	out.WorkflowInfoList = bindings.WorkflowJSON
	return out, nil
}

type AgentRuntime struct {
	Agent    *ent.Agent
	Bindings AgentBindings
}

func (uc *AgentUsecase) BuildRuntime(ctx context.Context, agentID int64) (*AgentRuntime, error) {
	return BuildAgentRuntime(ctx, uc.repo, agentID)
}

func BuildAgentRuntime(ctx context.Context, repo AgentRepo, agentID int64) (*AgentRuntime, error) {
	agent, err := repo.FindByID(ctx, agentID)
	if err != nil {
		return nil, err
	}
	bindings, err := repo.GetAgentBindings(ctx, agentID)
	if err != nil {
		return nil, err
	}
	return &AgentRuntime{Agent: agent, Bindings: bindings}, nil
}

func agentRunInputJSON(req *v1.RunAgentRequest) string {
	if strings.TrimSpace(req.GetInputJson()) != "" {
		return req.GetInputJson()
	}
	content := req.GetContent()
	payload := map[string]any{
		"content":      content,
		"input":        content,
		"query":        content,
		"content_type": req.GetContentType(),
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func agentRunModelOverride(req *v1.RunAgentRequest) string {
	var obj map[string]any
	if req == nil || strings.TrimSpace(req.GetInputJson()) == "" {
		return ""
	}
	if err := json.Unmarshal([]byte(req.GetInputJson()), &obj); err != nil {
		return ""
	}
	return normalizeAgentModelName(extractRuntimeStringFromValue(obj, "model_override", "agent_model", "model"))
}

// agentRuntimeOverrides 承载工作台 App 对话框下发的单轮动态控制参数，
// 让前端勾选的知识库、技能与 Plan 模式开关在运行期真实生效。
type agentRuntimeOverrides struct {
	HasKnowledgeIDs bool
	KnowledgeIDs    []int64
	HasSkillNames   bool
	SkillNames      []string
	HasPlanMode     bool
	PlanMode        bool
}

func parseAgentRuntimeOverrides(req *v1.RunAgentRequest) agentRuntimeOverrides {
	var out agentRuntimeOverrides
	if req == nil || strings.TrimSpace(req.GetInputJson()) == "" {
		return out
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(req.GetInputJson()), &obj); err != nil || obj == nil {
		return out
	}
	if rawKBs, exists := obj["knowledge_ids"]; exists {
		out.HasKnowledgeIDs = true
		seen := make(map[int64]struct{})
		if list, ok := rawKBs.([]any); ok {
			for _, item := range list {
				id := parseRuntimeInt64Value(item)
				if id <= 0 {
					continue
				}
				if _, dup := seen[id]; dup {
					continue
				}
				seen[id] = struct{}{}
				out.KnowledgeIDs = append(out.KnowledgeIDs, id)
			}
		}
	}
	if rawSkills, exists := obj["skill_names"]; exists {
		out.HasSkillNames = true
		seen := make(map[string]struct{})
		if list, ok := rawSkills.([]any); ok {
			for _, item := range list {
				name := strings.TrimSpace(fmt.Sprint(item))
				if name == "" || name == "<nil>" {
					continue
				}
				if _, dup := seen[name]; dup {
					continue
				}
				seen[name] = struct{}{}
				out.SkillNames = append(out.SkillNames, name)
			}
		}
	}
	if rawPlan, exists := obj["plan_mode"]; exists {
		if b, ok := rawPlan.(bool); ok {
			out.HasPlanMode = true
			out.PlanMode = b
		}
	}
	return out
}

func parseRuntimeInt64Value(v any) int64 {
	switch cur := v.(type) {
	case float64:
		return int64(cur)
	case int:
		return int64(cur)
	case int64:
		return cur
	case json.Number:
		n, _ := cur.Int64()
		return n
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(cur), 10, 64)
		return n
	default:
		return 0
	}
}

func applyAgentKnowledgeOverride(baseJSON string, overrides agentRuntimeOverrides) string {
	if !overrides.HasKnowledgeIDs {
		return baseJSON
	}
	if len(overrides.KnowledgeIDs) == 0 {
		return "[]"
	}
	existingByID := make(map[int64]map[string]any)
	if strings.TrimSpace(baseJSON) != "" {
		var items []map[string]any
		if err := json.Unmarshal([]byte(baseJSON), &items); err == nil {
			for _, item := range items {
				if id := parseRuntimeInt64Value(item["knowledge_id"]); id > 0 {
					existingByID[id] = item
				}
			}
		}
	}
	result := make([]map[string]any, 0, len(overrides.KnowledgeIDs))
	for _, id := range overrides.KnowledgeIDs {
		if existing, ok := existingByID[id]; ok {
			result = append(result, existing)
			continue
		}
		result = append(result, map[string]any{
			"knowledge_id": id,
			"query_mode":   "hybrid",
		})
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return baseJSON
	}
	return string(encoded)
}

func applyAgentBotExtInfoOverrides(baseJSON string, overrides agentRuntimeOverrides) string {
	if !overrides.HasSkillNames && !overrides.HasPlanMode {
		return baseJSON
	}
	root := make(map[string]any)
	if trimmed := strings.TrimSpace(baseJSON); trimmed != "" && trimmed != "null" {
		_ = json.Unmarshal([]byte(trimmed), &root)
	}
	if overrides.HasSkillNames {
		skills := overrides.SkillNames
		if skills == nil {
			skills = []string{}
		}
		root["skills"] = skills
		root["skill_names"] = skills
	}
	if overrides.HasPlanMode {
		plannerObj, ok := root["planner"].(map[string]any)
		if !ok || plannerObj == nil {
			plannerObj = map[string]any{}
		}
		plannerObj["enabled"] = overrides.PlanMode
		root["planner"] = plannerObj
	}
	encoded, err := json.Marshal(root)
	if err != nil {
		return baseJSON
	}
	return string(encoded)
}

func applyAgentModelOverride(vars map[string]any, model string) {
	if vars == nil || model == "" {
		return
	}
	vars["agent_model_ref"] = model
	resolvedName := extractModel(model)
	if resolvedName == "" {
		resolvedName = model
	}
	vars["agent_model"] = resolvedName
	config, ok := vars["agent_config"].(map[string]any)
	if !ok || config == nil {
		return
	}
	config["model_info"] = parseRuntimeJSON(model)
	config["raw_model_info"] = model
}

func ExtractAgentAnswer(raw string) string {
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		return ""
	}
	for _, key := range []string{"answer", "output", "content", "text", "result"} {
		if s, ok := obj[key].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	for _, v := range obj {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func stringFromRuntime(vars map[string]any, key string) string {
	if vars == nil {
		return ""
	}
	v, ok := vars[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func (r *AgentRuntime) EntryWorkflowID() int64 {
	if r == nil {
		return 0
	}
	for _, binding := range r.Bindings.Workflows {
		if binding.WorkflowID > 0 && binding.Role == "entry" {
			return binding.WorkflowID
		}
	}
	return 0
}

func (r *AgentRuntime) ContextVars() map[string]any {
	if r == nil || r.Agent == nil {
		return nil
	}
	agentPrompt := extractPrompt(r.Agent.SystemPrompt)
	agentModel := extractModel(r.Agent.ModelConfig)
	if agentModel == "" {
		agentModel = extractModel(r.Agent.Model)
	}
	agentModelRef := extractModelReference(r.Agent.ModelConfig)
	if agentModelRef == "" {
		agentModelRef = extractModelReference(r.Agent.Model)
	}
	if agentModelRef == "" {
		agentModelRef = agentModel
	}
	vars := map[string]any{
		"agent_id":         r.Agent.ID,
		"agent_bot_mode":   agentBotModeFromExtInfo(r.Agent.BotExtInfo),
		"agent_prompt":     agentPrompt,
		"agent_model":      agentModel,
		"agent_model_ref":  agentModelRef,
		"multi_agent_info": agentMultiAgentInfoFromExtInfo(r.Agent.BotExtInfo),
		"agent_skills":     extractSkillNames(r.Agent.BotExtInfo),
		"agent_runtime":    agentRuntimeOptionsFromBotExtInfo(r.Agent.BotExtInfo),
		"agent_tools":      bindingJSONList(r.Bindings.Tools, func(item AgentToolBinding) string { return item.ConfigJSON }),
		"knowledge_config": parseRuntimeJSON(r.Bindings.KnowledgeJSON),
		"agent_databases":  bindingJSONList(r.Bindings.Databases, func(item AgentDatabaseBinding) string { return item.ConfigJSON }),
		"agent_workflows":  bindingJSONList(r.Bindings.Workflows, func(item AgentWorkflowBinding) string { return item.ConfigJSON }),
	}
	vars["agent_config"] = map[string]any{
		"id":                       r.Agent.ID,
		"name":                     r.Agent.Name,
		"description":              r.Agent.Description,
		"prompt_info":              parseRuntimeJSON(r.Agent.SystemPrompt),
		"model_info":               parseRuntimeJSON(r.Agent.ModelConfig),
		"opening_message":          r.Agent.OpeningMessage,
		"suggested_questions_json": parseRuntimeJSON(r.Agent.SuggestedQuestionsJSON),
		"bot_ext_info":             parseRuntimeJSON(r.Agent.BotExtInfo),
		"bot_mode":                 vars["agent_bot_mode"],
		"multi_agent_info":         parseRuntimeJSON(agentMultiAgentInfoFromExtInfo(r.Agent.BotExtInfo)),
		"skills":                   vars["agent_skills"],
		"runtime_options":          vars["agent_runtime"],
		"plugin_info_list":         vars["agent_tools"],
		"knowledge":                vars["knowledge_config"],
		"database_list":            vars["agent_databases"],
		"workflow_info_list":       vars["agent_workflows"],
		"raw_prompt_info":          r.Agent.SystemPrompt,
		"raw_model_info":           r.Agent.ModelConfig,
		"raw_suggested_questions":  r.Agent.SuggestedQuestionsJSON,
		"raw_bot_ext_info":         r.Agent.BotExtInfo,
		"raw_plugin_info_list":     r.Bindings.PluginJSON,
		"raw_knowledge":            r.Bindings.KnowledgeJSON,
		"raw_database_list":        r.Bindings.DatabaseJSON,
		"raw_workflow_info_list":   r.Bindings.WorkflowJSON,
	}
	return vars
}

func agentRuntimePayloadJSON(runtime *AgentRuntime, sess *session.Session, agentRunID, workflowExecutionID int64, mode string, modelOverride string, vars map[string]any, output map[string]any) string {
	if vars == nil {
		vars = map[string]any{}
	}
	payload := map[string]any{
		"session_context": map[string]any{
			"session_id": sess.ID,
			"app_name":   sess.AppName,
			"user_id":    sess.UserID,
		},
		"runtime_context": map[string]any{
			"entry":                 mode,
			"run_id":                agentRunID,
			"agent_run_id":          agentRunID,
			"workflow_execution_id": workflowExecutionID,
			"agent_id":              vars["agent_id"],
			"agent_bot_mode":        vars["agent_bot_mode"],
			"agent_model":           vars["agent_model"],
			"agent_model_ref":       vars["agent_model_ref"],
			"model_override":        modelOverride,
			"agent_prompt":          vars["agent_prompt"],
			"runtime_options":       vars["agent_runtime"],
		},
		"resource_binding": map[string]any{
			"plugin_count":    len(runtime.Bindings.Tools),
			"knowledge_count": len(runtime.Bindings.Knowledge),
			"database_count":  len(runtime.Bindings.Databases),
			"workflow_count":  len(runtime.Bindings.Workflows),
			"skill_count":     len(extractSkillNames(runtime.Agent.BotExtInfo)),
		},
		"agent_tools":      vars["agent_tools"],
		"knowledge_config": vars["knowledge_config"],
		"agent_databases":  vars["agent_databases"],
		"agent_workflows":  vars["agent_workflows"],
		"agent_skills":     vars["agent_skills"],
	}
	if output != nil {
		if traceID, _ := output["trace_id"].(string); traceID != "" {
			payload["trace_context"] = map[string]any{
				"trace_id": traceID,
				"span_id":  output["span_id"],
			}
		}
		if refs, ok := output["artifact_refs"]; ok {
			payload["artifact_refs"] = refs
		}
		if steps, ok := output["steps"]; ok {
			payload["multi_agent_steps"] = steps
			payload["trace_context"] = map[string]any{
				"trace_ids": collectTraceIDsFromSteps(steps),
			}
		}
	}
	return MustJSON(payload)
}

func collectTraceIDsFromSteps(steps any) []string {
	list, ok := steps.([]map[string]any)
	if !ok {
		return nil
	}
	ids := make([]string, 0, len(list))
	for _, step := range list {
		if id, _ := step["trace_id"].(string); id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

func (uc *AgentUsecase) validateBindings(ctx context.Context, bindings AgentBindings) error {
	for _, item := range bindings.Tools {
		if item.ToolID > 0 {
			if err := uc.repo.EnsureTool(ctx, item.ToolID); err != nil {
				return err
			}
		}
	}
	for _, item := range bindings.Knowledge {
		if item.KnowledgeID > 0 {
			if err := uc.repo.EnsureKnowledge(ctx, item.KnowledgeID); err != nil {
				return err
			}
		}
	}
	for _, item := range bindings.Databases {
		if item.SourceID > 0 || item.TableID > 0 {
			if err := uc.repo.EnsureDatabase(ctx, item.SourceID, item.TableID, item.AccessMode); err != nil {
				return err
			}
		}
	}
	for _, item := range bindings.Workflows {
		if item.WorkflowID > 0 {
			if err := uc.repo.EnsureWorkflow(ctx, item.WorkflowID); err != nil {
				return err
			}
		}
	}
	return nil
}

func parseAgentBindings(pluginJSON, databaseJSON, workflowJSON string, knowledge []AgentKnowledgeBinding) AgentBindings {
	return AgentBindings{
		Tools:         parseToolBindings(pluginJSON),
		Knowledge:     knowledge,
		Databases:     parseDatabaseBindings(databaseJSON),
		Workflows:     parseWorkflowBindings(workflowJSON),
		PluginJSON:    normalizeJSONArray(pluginJSON),
		KnowledgeJSON: knowledgeBindingsJSON(knowledge),
		DatabaseJSON:  normalizeJSONArray(databaseJSON),
		WorkflowJSON:  normalizeJSONArray(workflowJSON),
	}
}

func parseAgentBindingsForWrite(pluginJSON string, knowledgeConfig *v1.AgentKnowledgeConfig, databaseJSON, workflowJSON string) (AgentBindings, error) {
	if err := validateToolBindingsJSON(pluginJSON); err != nil {
		return AgentBindings{}, err
	}
	knowledge, err := knowledgeBindingsFromProto(knowledgeConfig)
	if err != nil {
		return AgentBindings{}, err
	}
	if err := validateBindingJSONArray("database", databaseJSON, func(items []map[string]any) error {
		for i, item := range items {
			if firstInt64(item, "source_id") <= 0 && firstInt64(item, "table_id") <= 0 {
				return invalidAgentBinding("database[%d] 需要 source_id 或 table_id", i)
			}
			mode := firstString(item, "access_mode")
			if mode != "" && mode != "read" && mode != "write" {
				return invalidAgentBinding("database[%d].access_mode 必须是 read 或 write", i)
			}
		}
		return nil
	}); err != nil {
		return AgentBindings{}, err
	}
	if err := validateBindingJSONArray("workflow", workflowJSON, func(items []map[string]any) error {
		entryCount := 0
		for i, item := range items {
			if firstInt64(item, "workflow_id") <= 0 {
				return invalidAgentBinding("workflow[%d] 需要 workflow_id", i)
			}
			role := firstString(item, "role")
			if role == "" {
				return invalidAgentBinding("workflow[%d] 需要 role", i)
			}
			if role != "entry" && role != "tool" {
				return invalidAgentBinding("workflow[%d].role 必须是 entry 或 tool", i)
			}
			if role == "entry" {
				entryCount++
			}
		}
		if entryCount > 1 {
			return invalidAgentBinding("工作流绑定最多只能包含一个入口工作流")
		}
		return nil
	}); err != nil {
		return AgentBindings{}, err
	}
	return parseAgentBindings(pluginJSON, databaseJSON, workflowJSON, knowledge), nil
}

func validateToolBindingsJSON(raw string) error {
	return validateBindingJSONArray("plugin", raw, func(items []map[string]any) error {
		for i, item := range items {
			if firstInt64(item, "plugin_id") <= 0 {
				return invalidAgentBinding("plugin[%d] 需要 plugin_id", i)
			}
			tools, ok := item["tools"].([]any)
			if !ok || len(tools) == 0 {
				return invalidAgentBinding("plugin[%d] 至少需要一个工具", i)
			}
			for j, rawTool := range tools {
				tool, ok := rawTool.(map[string]any)
				if !ok || firstInt64(tool, "tool_id") <= 0 {
					return invalidAgentBinding("plugin[%d].tools[%d] 需要 tool_id", i, j)
				}
			}
		}
		return nil
	})
}

func validateBindingJSONArray(name, raw string, validate func([]map[string]any) error) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var items []map[string]any
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return invalidAgentBinding("%s 必须是 JSON 数组", name)
	}
	if validate == nil {
		return nil
	}
	return validate(items)
}

func invalidAgentBinding(format string, args ...any) error {
	return errors.BadRequest("AGENT_BINDING_INVALID", fmt.Sprintf(format, args...))
}

func bindingJSONList[T any](items []T, get func(T) string) []any {
	out := make([]any, 0, len(items))
	for _, item := range items {
		out = append(out, parseRuntimeJSON(get(item)))
	}
	return out
}

func parseRuntimeJSON(raw string) any {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err == nil {
		return v
	}
	return raw
}

func extractPrompt(raw string) string {
	return extractRuntimeString(raw, "prompt", "system_prompt", "content")
}

func extractModel(raw string) string {
	return normalizeAgentModelName(extractRuntimeString(raw, "model", "model_name", "name"))
}

func extractModelReference(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" || !strings.HasPrefix(value, "{") {
		return ""
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(value), &payload); err != nil {
		return ""
	}
	if payload["integration_id"] == nil || payload["capability_id"] == nil {
		return ""
	}
	return value
}

type agentGenerationConfig struct {
	Temperature   float64
	MaxTokens     int
	MaxIterations int
}

func agentGenerationConfigFromBotExtInfo(raw string) agentGenerationConfig {
	var root map[string]any
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		return agentGenerationConfig{}
	}
	generation, ok := root["generation"].(map[string]any)
	if !ok {
		return agentGenerationConfig{}
	}
	return agentGenerationConfig{
		Temperature:   float64Value(generation["temperature"]),
		MaxTokens:     positiveIntValue(generation["max_tokens"], generation["maxTokens"]),
		MaxIterations: positiveIntValue(generation["max_iterations"], generation["maxIterations"]),
	}
}

func agentRuntimeOptionsFromBotExtInfo(raw string) map[string]any {
	root := parseAgentExtInfoMap(raw)
	options := map[string]any{}
	if planner, ok := root["planner"]; ok {
		options["planner"] = planner
	}
	if generation, ok := root["generation"]; ok {
		options["generation"] = generation
	}
	return options
}

func float64Value(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case json.Number:
		parsed, _ := v.Float64()
		return parsed
	default:
		return 0
	}
}

func positiveIntValue(values ...any) int {
	for _, value := range values {
		var number float64
		switch v := value.(type) {
		case float64:
			number = v
		case float32:
			number = float64(v)
		case int:
			number = float64(v)
		case json.Number:
			number, _ = v.Float64()
		}
		if number > 0 {
			return int(number)
		}
	}
	return 0
}

func normalizeAgentModelName(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "{") {
		return value
	}
	knownPrefixes := []string{
		"openai_compatible/",
		"openai/",
		"azure_openai/",
		"anthropic/",
		"google/",
		"deepseek/",
		"zhipu/",
		"moonshot/",
		"minimax/",
		"baidu_qianfan/",
		"aliyun_dashscope/",
		"siliconflow/",
		"stepfun/",
		"volcengine_ark/",
		"xiaomi_mimo/",
	}
	for _, prefix := range knownPrefixes {
		if strings.HasPrefix(value, prefix) && len(value) > len(prefix) {
			return strings.TrimSpace(strings.TrimPrefix(value, prefix))
		}
	}
	return value
}

func updateAgentExtInfo(current string, req *v1.UpdateAgentRequest) string {
	if req == nil {
		return current
	}
	base := current
	if req.BotExtInfo != nil {
		base = req.GetBotExtInfo()
	}
	mode := ""
	if agentExtInfoHasMode(current) {
		mode = agentBotModeFromExtInfo(current)
	}
	if req.BotMode != nil {
		mode = req.GetBotMode()
	}
	multiAgentInfo := agentMultiAgentInfoFromExtInfo(current)
	if req.MultiAgentInfo != nil {
		multiAgentInfo = req.GetMultiAgentInfo()
	}
	return mergeAgentExtInfo(base, mode, multiAgentInfo)
}

func mergeAgentExtInfo(raw string, botMode string, multiAgentInfo string) string {
	obj := map[string]any{}
	if strings.TrimSpace(raw) != "" {
		if err := json.Unmarshal([]byte(raw), &obj); err != nil {
			obj["raw"] = raw
		}
	}
	mode := normalizeAgentBotMode(botMode)
	if mode != "" {
		obj["bot_mode"] = mode
	}
	if strings.TrimSpace(multiAgentInfo) != "" {
		obj["multi_agent_info"] = multiAgentInfo
	}
	if len(obj) == 0 {
		return ""
	}
	return MustJSON(obj)
}

func agentBotModeFromExtInfo(raw string) string {
	obj := parseAgentExtInfoMap(raw)
	if mode, ok := obj["bot_mode"].(string); ok {
		if normalized := normalizeAgentBotMode(mode); normalized != "" {
			return normalized
		}
	}
	return "single_agent"
}

func agentMultiAgentInfoFromExtInfo(raw string) string {
	obj := parseAgentExtInfoMap(raw)
	switch v := obj["multi_agent_info"].(type) {
	case string:
		return v
	case map[string]any, []any:
		return MustJSON(v)
	default:
		return ""
	}
}

func agentExtInfoHasMode(raw string) bool {
	obj := parseAgentExtInfoMap(raw)
	_, ok := obj["bot_mode"]
	return ok
}

func parseAgentExtInfoMap(raw string) map[string]any {
	obj := map[string]any{}
	if strings.TrimSpace(raw) == "" {
		return obj
	}
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		return map[string]any{}
	}
	return obj
}

func normalizeAgentBotMode(mode string) string {
	switch strings.TrimSpace(mode) {
	case "multi_agent":
		return "multi_agent"
	case "single_agent":
		return "single_agent"
	case "":
		return ""
	default:
		return "single_agent"
	}
}

func extractSkillNames(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err == nil {
		for _, key := range []string{"skills", "skill_names", "skill_list"} {
			if names := extractSkillNamesFromValue(obj[key]); len(names) > 0 {
				return names
			}
		}
	}
	return extractSkillNamesFromValue(parseRuntimeJSON(raw))
}

func extractSkillNamesFromValue(v any) []string {
	switch items := v.(type) {
	case []any:
		out := make([]string, 0, len(items))
		for _, item := range items {
			switch x := item.(type) {
			case string:
				if name := strings.TrimSpace(x); name != "" {
					out = append(out, name)
				}
			case map[string]any:
				for _, key := range []string{"name", "skill", "skill_name", "id"} {
					if name, ok := x[key].(string); ok && strings.TrimSpace(name) != "" {
						out = append(out, strings.TrimSpace(name))
						break
					}
				}
			}
		}
		return out
	case map[string]any:
		for _, key := range []string{"skills", "skill_names", "skill_list"} {
			if names := extractSkillNamesFromValue(items[key]); len(names) > 0 {
				return names
			}
		}
	case string:
		name := strings.TrimSpace(items)
		if name != "" {
			return []string{name}
		}
	}
	return nil
}

func extractRuntimeString(raw string, keys ...string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err == nil {
		for _, key := range keys {
			if s, ok := obj[key].(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return raw
}

func extractRuntimeStringFromValue(obj map[string]any, keys ...string) string {
	if obj == nil {
		return ""
	}
	for _, key := range keys {
		if s, ok := obj[key].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func normalizeJSONArray(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "[]"
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(raw), &arr); err != nil {
		return "[]"
	}
	return raw
}

func parseToolBindings(raw string) []AgentToolBinding {
	items := parseJSONObjects(raw)
	out := make([]AgentToolBinding, 0, len(items))
	for _, item := range items {
		pluginID := firstInt64(item, "plugin_id")
		if pluginID <= 0 {
			continue
		}
		tools, ok := item["tools"].([]any)
		if !ok {
			continue
		}
		for _, rawTool := range tools {
			tool, ok := rawTool.(map[string]any)
			if !ok {
				continue
			}
			toolID := firstInt64(tool, "tool_id")
			if toolID <= 0 {
				continue
			}
			config := map[string]any{}
			for k, v := range item {
				if k != "tools" {
					config[k] = v
				}
			}
			for k, v := range tool {
				config[k] = v
			}
			config["plugin_id"] = pluginID
			config["tool_id"] = toolID
			out = append(out, AgentToolBinding{ToolID: toolID, ConfigJSON: MustJSON(config)})
		}
	}
	return out
}

func knowledgeBindingsFromProto(config *v1.AgentKnowledgeConfig) ([]AgentKnowledgeBinding, error) {
	if config == nil || len(config.GetBindings()) == 0 {
		return nil, nil
	}
	seen := make(map[int64]struct{}, len(config.GetBindings()))
	out := make([]AgentKnowledgeBinding, 0, len(config.GetBindings()))
	for i, item := range config.GetBindings() {
		if item.GetKnowledgeId() <= 0 {
			return nil, invalidAgentBinding("knowledge_config.bindings[%d] 需要 knowledge_id", i)
		}
		if _, exists := seen[item.GetKnowledgeId()]; exists {
			return nil, invalidAgentBinding("knowledge_config 包含重复的 knowledge_id %d", item.GetKnowledgeId())
		}
		seen[item.GetKnowledgeId()] = struct{}{}
		mode := strings.TrimSpace(item.GetQueryMode())
		if mode == "" {
			mode = "hybrid"
		}
		if mode != "vector" && mode != "graph" && mode != "hybrid" {
			return nil, invalidAgentBinding("knowledge_config.bindings[%d].query_mode 必须是 vector、graph 或 hybrid", i)
		}
		vectorTopK, entityTopK := item.GetVectorTopK(), item.GetEntityTopK()
		relationTopK, chunkTopK := item.GetRelationTopK(), item.GetChunkTopK()
		if vectorTopK == 0 {
			vectorTopK = 20
		}
		if entityTopK == 0 {
			entityTopK = 60
		}
		if relationTopK == 0 {
			relationTopK = 60
		}
		if chunkTopK == 0 {
			chunkTopK = 20
		}
		for name, value := range map[string]int32{
			"vector_top_k": vectorTopK, "entity_top_k": entityTopK, "relation_top_k": relationTopK, "chunk_top_k": chunkTopK,
		} {
			if value < 1 || value > 200 {
				return nil, invalidAgentBinding("knowledge_config.bindings[%d].%s 必须在 1 到 200 之间", i, name)
			}
		}
		threshold := item.GetScoreThreshold()
		if threshold < 0 || threshold > 1 {
			return nil, invalidAgentBinding("knowledge_config.bindings[%d].score_threshold 必须在 0 到 1 之间", i)
		}
		graphHops := item.GetGraphHops()
		if graphHops == 0 {
			graphHops = 2
		}
		if graphHops < 1 || graphHops > 5 {
			return nil, invalidAgentBinding("knowledge_config.bindings[%d].graph_hops 必须在 1 到 5 之间", i)
		}
		metadataFilter := map[string]any{}
		if item.GetMetadataFilter() != nil {
			metadataFilter = item.GetMetadataFilter().AsMap()
		}
		rerankModelRef := strings.TrimSpace(item.GetRerankModelRef())
		if item.GetRerankEnabled() && rerankModelRef == "" {
			return nil, invalidAgentBinding("启用重排序时，knowledge_config.bindings[%d].rerank_model_ref 不能为空", i)
		}
		if rerankModelRef != "" {
			if _, err := workflowruntime.ParseModelReference(rerankModelRef); err != nil {
				return nil, invalidAgentBinding("knowledge_config.bindings[%d].rerank_model_ref 必须引用当前租户的集成能力", i)
			}
		}
		visualTopK := item.GetVisualVerificationTopK()
		if visualTopK == 0 {
			visualTopK = 5
		}
		if visualTopK < 1 || visualTopK > 20 {
			return nil, invalidAgentBinding("knowledge_config.bindings[%d].visual_verification_top_k 必须在 1 到 20 之间", i)
		}
		maxEntityTokens, maxRelationTokens := item.GetMaxEntityTokens(), item.GetMaxRelationTokens()
		maxChunkTokens, maxTotalTokens := item.GetMaxChunkTokens(), item.GetMaxTotalTokens()
		if maxEntityTokens == 0 {
			maxEntityTokens = 6000
		}
		if maxRelationTokens == 0 {
			maxRelationTokens = 8000
		}
		if maxChunkTokens == 0 {
			maxChunkTokens = 16000
		}
		if maxTotalTokens == 0 {
			maxTotalTokens = 30000
		}
		if maxEntityTokens < 1 || maxRelationTokens < 1 || maxChunkTokens < 1 || maxTotalTokens < 1 {
			return nil, invalidAgentBinding("knowledge_config.bindings[%d] 的令牌预算必须为正数", i)
		}
		if maxTotalTokens < maxEntityTokens || maxTotalTokens < maxRelationTokens || maxTotalTokens < maxChunkTokens {
			return nil, invalidAgentBinding("knowledge_config.bindings[%d].max_total_tokens 必须覆盖每条路径的预算", i)
		}
		out = append(out, AgentKnowledgeBinding{
			KnowledgeID:               item.GetKnowledgeId(),
			QueryMode:                 mode,
			VectorTopK:                vectorTopK,
			EntityTopK:                entityTopK,
			RelationTopK:              relationTopK,
			ChunkTopK:                 chunkTopK,
			ScoreThreshold:            threshold,
			RerankEnabled:             item.GetRerankEnabled(),
			RerankModelRef:            rerankModelRef,
			VisualVerificationEnabled: item.GetVisualVerificationEnabled(),
			VisualVerificationTopK:    visualTopK,
			GraphHops:                 graphHops,
			MetadataFilter:            metadataFilter,
			MaxEntityTokens:           maxEntityTokens,
			MaxRelationTokens:         maxRelationTokens,
			MaxChunkTokens:            maxChunkTokens,
			MaxTotalTokens:            maxTotalTokens,
		})
	}
	return out, nil
}

func knowledgeConfigToProto(items []AgentKnowledgeBinding) *v1.AgentKnowledgeConfig {
	out := &v1.AgentKnowledgeConfig{Bindings: make([]*v1.AgentKnowledgeBinding, 0, len(items))}
	for _, item := range items {
		if item.KnowledgeID <= 0 {
			continue
		}
		filter, _ := structpb.NewStruct(item.MetadataFilter)
		out.Bindings = append(out.Bindings, &v1.AgentKnowledgeBinding{
			KnowledgeId:               item.KnowledgeID,
			QueryMode:                 item.QueryMode,
			VectorTopK:                item.VectorTopK,
			EntityTopK:                item.EntityTopK,
			RelationTopK:              item.RelationTopK,
			ChunkTopK:                 item.ChunkTopK,
			ScoreThreshold:            item.ScoreThreshold,
			RerankEnabled:             item.RerankEnabled,
			RerankModelRef:            item.RerankModelRef,
			VisualVerificationEnabled: item.VisualVerificationEnabled,
			VisualVerificationTopK:    item.VisualVerificationTopK,
			GraphHops:                 item.GraphHops,
			MetadataFilter:            filter,
			MaxEntityTokens:           item.MaxEntityTokens,
			MaxRelationTokens:         item.MaxRelationTokens,
			MaxChunkTokens:            item.MaxChunkTokens,
			MaxTotalTokens:            item.MaxTotalTokens,
		})
	}
	return out
}

func knowledgeBindingMap(item AgentKnowledgeBinding) map[string]any {
	return map[string]any{
		"knowledge_id":                item.KnowledgeID,
		"query_mode":                  item.QueryMode,
		"vector_top_k":                item.VectorTopK,
		"entity_top_k":                item.EntityTopK,
		"relation_top_k":              item.RelationTopK,
		"chunk_top_k":                 item.ChunkTopK,
		"score_threshold":             item.ScoreThreshold,
		"rerank_enabled":              item.RerankEnabled,
		"rerank_model_ref":            item.RerankModelRef,
		"visual_verification_enabled": item.VisualVerificationEnabled,
		"visual_verification_top_k":   item.VisualVerificationTopK,
		"graph_hops":                  item.GraphHops,
		"metadata_filter":             item.MetadataFilter,
		"max_entity_tokens":           item.MaxEntityTokens,
		"max_relation_tokens":         item.MaxRelationTokens,
		"max_chunk_tokens":            item.MaxChunkTokens,
		"max_total_tokens":            item.MaxTotalTokens,
	}
}

func knowledgeBindingsJSON(items []AgentKnowledgeBinding) string {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if item.KnowledgeID > 0 {
			out = append(out, knowledgeBindingMap(item))
		}
	}
	return MustJSON(out)
}

func parseDatabaseBindings(raw string) []AgentDatabaseBinding {
	items := parseJSONObjects(raw)
	out := make([]AgentDatabaseBinding, 0, len(items))
	for _, item := range items {
		sourceID := firstInt64(item, "source_id")
		tableID := firstInt64(item, "table_id")
		if sourceID <= 0 && tableID <= 0 {
			continue
		}
		mode := firstString(item, "access_mode")
		if mode != "write" {
			mode = "read"
		}
		out = append(out, AgentDatabaseBinding{SourceID: sourceID, TableID: tableID, AccessMode: mode, ConfigJSON: MustJSON(item)})
	}
	return out
}

func parseWorkflowBindings(raw string) []AgentWorkflowBinding {
	items := parseJSONObjects(raw)
	out := make([]AgentWorkflowBinding, 0, len(items))
	for _, item := range items {
		id := firstInt64(item, "workflow_id")
		if id <= 0 {
			continue
		}
		role := firstString(item, "role")
		if role != "entry" && role != "tool" {
			continue
		}
		out = append(out, AgentWorkflowBinding{WorkflowID: id, Role: role, ConfigJSON: MustJSON(item)})
	}
	return out
}

func parseJSONObjects(raw string) []map[string]any {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(raw), &arr); err == nil {
		return arr
	}
	return nil
}

func firstInt64(m map[string]any, keys ...string) int64 {
	for _, key := range keys {
		v, ok := m[key]
		if !ok {
			continue
		}
		switch x := v.(type) {
		case float64:
			return int64(x)
		case int64:
			return x
		case string:
			var n int64
			if _, err := fmt.Sscanf(x, "%d", &n); err == nil {
				return n
			}
		}
	}
	return 0
}

func firstString(m map[string]any, keys ...string) string {
	for _, key := range keys {
		if v, ok := m[key]; ok {
			if s, ok := v.(string); ok {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func MustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// ensureAgentRunnable 校验租户归属、启用状态及外部调用的发布态边界。
func ensureAgentRunnable(claims authn.Claims, ag *ent.Agent) error {
	if ag == nil || ag.TenantID != claims.TenantID {
		return authz.ErrForbidden
	}
	if ag.Status != 1 {
		return ErrAgentNotRunnable
	}
	if (claims.SubjectType == authn.SubjectAPIKey || claims.SubjectType == authn.SubjectOAuthClient) && !ag.Published {
		return ErrAgentNotPublished
	}
	return nil
}

func agentRunUserID(claims authn.Claims) string {
	if claims.SubjectType == authn.SubjectUser || claims.UserID > 0 {
		return strconv.FormatInt(claims.UserID, 10)
	}
	return claims.Subject()
}

var (
	ErrAgentNotFound = errors.NotFound("AGENT", "智能体不存在")

	ErrAgentEntryWorkflow = errors.BadRequest("AGENT_ENTRY_WORKFLOW", "智能体缺少入口工作流")

	ErrAgentDefaultNotRunnable = errors.BadRequest("AGENT_DEFAULT_NOT_RUNNABLE", "只能将已发布且启用的智能体设为默认智能体")

	ErrAgentNotRunnable = errors.BadRequest("AGENT_NOT_RUNNABLE", "智能体已禁用或不可运行")

	ErrAgentNotPublished = errors.Forbidden("AGENT_NOT_PUBLISHED", "外部调用仅允许访问已发布的智能体")
)
