package agent

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/go-kratos/kratos/v3/errors"
	"trpc.group/trpc-go/trpc-agent-go/session"
)

// AgentChatEvent is the stable SSE envelope for Agent entry Workflows.
// Workflow execution remains the source of node/tool trace; this envelope is
// only the client-facing conversation projection.
type AgentChatEvent struct {
	Event               string         `json:"event"`
	AgentRunID          int64          `json:"agent_run_id,omitempty"`
	WorkflowExecutionID int64          `json:"workflow_execution_id,omitempty"`
	SessionID           string         `json:"session_id,omitempty"`
	NodeID              string         `json:"node_id,omitempty"`
	Content             string         `json:"content,omitempty"`
	Data                map[string]any `json:"data,omitempty"`
}

type AgentChatEmitter func(*AgentChatEvent) error

// RunAgentChat executes the Agent's single entry Workflow as a conversational
// stream. A Workflow bound with role=tool is exposed to autonomous Agent runs;
// it is not a chat entry and therefore cannot be used by this endpoint.
func (uc *AgentRunUsecase) RunAgentChat(ctx context.Context, req *v1.RunAgentRequest, emit AgentChatEmitter) error {
	if uc == nil || uc.agentRepo == nil || uc.agentRun == nil || uc.workflow == nil || uc.engine == nil || uc.sessionUC == nil {
		return errors.BadRequest("AGENT_CHAT", "智能体对话运行环境未配置")
	}
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	runtime, err := BuildAgentRuntime(ctx, uc.agentRepo, req.GetAgentId())
	if err != nil {
		return err
	}
	if err := ensureAgentRunnable(claims, runtime.Agent); err != nil {
		return err
	}
	entryWorkflowID := runtime.EntryWorkflowID()
	sess, err := uc.sessionUC.EnsureSession(ctx, req.GetSessionId(), session.StateMap{
		"agent_id":    []byte(strconv.FormatInt(runtime.Agent.ID, 10)),
		"workflow_id": []byte(strconv.FormatInt(entryWorkflowID, 10)),
	})
	if err != nil {
		return err
	}
	content := strings.TrimSpace(req.GetContent())
	if content == "" {
		content = strings.TrimSpace(req.GetInputJson())
	}
	if content == "" {
		return errors.BadRequest("AGENT_CHAT", "内容不能为空")
	}
	if err := uc.sessionUC.AppendTextEvent(ctx, sess.ID, "user", content); err != nil {
		return err
	}

	startedAt := time.Now()
	agentRun, err := uc.agentRun.CreateRun(ctx, &ent.AgentRun{
		TenantID:    tenantID,
		AgentID:     runtime.Agent.ID,
		SessionID:   sess.ID,
		UserID:      agentRunUserID(claims),
		RuntimeKind: "chatflow",
		Status:      AgentRunStatusRunning,
		InputJSON:   agentRunInputJSON(req),
	})
	if err != nil {
		return err
	}
	if err := emitAgentChatEvent(emit, &AgentChatEvent{
		Event:      "chat.started",
		AgentRunID: agentRun.ID,
		SessionID:  sess.ID,
		Data: map[string]any{
			"agent_id":    runtime.Agent.ID,
			"workflow_id": entryWorkflowID,
		},
	}); err != nil {
		if _, completeErr := uc.agentRun.CompleteRun(context.WithoutCancel(ctx), agentRun.ID, AgentRunCompletion{Status: AgentRunStatusFailed, ErrorMessage: err.Error(), DurationMs: time.Since(startedAt).Milliseconds()}); completeErr != nil && uc.log != nil {
			uc.log.Error("complete agent chat after start event failure", "agent_run_id", agentRun.ID, "error", completeErr)
		}
		return err
	}
	if agentBotModeFromExtInfo(runtime.Agent.BotExtInfo) == "multi_agent" {
		return uc.runMultiAgentChat(ctx, req, runtime, sess, content, agentRun, startedAt, emit)
	}
	if entryWorkflowID <= 0 {
		return uc.runAutonomousAgentChat(ctx, req, runtime, sess, content, agentRun, startedAt, emit)
	}

	wf, err := uc.workflow.FindByID(ctx, entryWorkflowID)
	if err != nil {
		return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, entryWorkflowID, err)
	}
	if wf == nil || wf.TenantID != tenantID {
		return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, entryWorkflowID, authz.ErrForbidden)
	}
	if wf.Status != 1 {
		return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, entryWorkflowID, workflowbiz.ErrWorkflowNotRunnable)
	}
	vars := runtime.ContextVars()
	if vars == nil {
		vars = map[string]any{}
	}
	vars["session_id"] = sess.ID
	vars["trpc_session_id"] = sess.ID
	vars["trpc_session_app_name"] = sess.AppName
	vars["trpc_session_user_id"] = sess.UserID
	vars["agent_run_id"] = agentRun.ID
	vars["agent_content"] = content
	vars["agent_content_type"] = req.GetContentType()
	if modelOverride := agentRunModelOverride(req); modelOverride != "" {
		applyAgentModelOverride(vars, modelOverride)
	}
	workflowRunID, reader, err := uc.engine.RunWorkflowStreamWithContext(ctx, entryWorkflowID, wf.Canvas, agentRunInputJSON(req), "agent_chat", req.GetAgentId(), vars)
	if err != nil {
		return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, entryWorkflowID, err)
	}
	if err := emitAgentChatEvent(emit, &AgentChatEvent{
		Event:               "workflow.started",
		AgentRunID:          agentRun.ID,
		WorkflowExecutionID: workflowRunID,
		SessionID:           sess.ID,
		Data:                map[string]any{"workflow_id": entryWorkflowID},
	}); err != nil {
		uc.engine.CancelRun(workflowRunID)
		return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, entryWorkflowID, err)
	}
	var reasoning strings.Builder
	for {
		streamEvent, recvErr := reader.Recv()
		if recvErr == io.EOF {
			break
		}
		if recvErr != nil {
			return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, entryWorkflowID, recvErr)
		}
		if streamEvent == nil {
			continue
		}
		if streamEvent.Type == workflow.StreamEventDone {
			continue
		}
		chatEvent := &AgentChatEvent{
			Event:               "node.started",
			AgentRunID:          agentRun.ID,
			WorkflowExecutionID: workflowRunID,
			SessionID:           sess.ID,
			NodeID:              streamEvent.NodeID,
			Data:                map[string]any{"stream_type": streamEvent.Type},
		}
		for key, value := range streamEvent.Data {
			chatEvent.Data[key] = value
		}
		switch streamEvent.Type {
		case workflow.StreamEventMessage:
			chatEvent.Event = "message.delta"
			chatEvent.Content = streamEvent.Content
		case workflow.StreamEventError:
			chatEvent.Event = "chat.error"
			chatEvent.Content = streamEvent.Content
		case workflow.StreamEventInterrupted:
			chatEvent.Event = "workflow.paused"
			chatEvent.Content = streamEvent.Content
		case workflow.StreamEventNode:
			chatEvent.Event = "node.started"
		case "tool.started", "tool.completed", "knowledge.started", "knowledge.retrieved", "skill.started", "skill.completed", "database.started", "database.completed", "reasoning.delta", "plan.updated", "artifact.created":
			chatEvent.Event = streamEvent.Type
		default:
			chatEvent.Event = "workflow.event"
		}
		if chatEvent.Event == "reasoning.delta" {
			reasoning.WriteString(chatEvent.Content)
		}
		if err := emitAgentChatEvent(emit, chatEvent); err != nil {
			uc.engine.CancelRun(workflowRunID)
			return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, entryWorkflowID, err)
		}
		if streamEvent.Type == workflow.StreamEventInterrupted {
			// 工作流已暂停在检查点，标记 AgentRun 为 Interrupted 并结束流，绝不误标成功或补发 chat.completed。
			if _, completeErr := uc.agentRun.CompleteRun(context.WithoutCancel(ctx), agentRun.ID, AgentRunCompletion{
				Status:              AgentRunStatusInterrupted,
				WorkflowExecutionID: workflowRunID,
				ErrorMessage:        strings.TrimSpace(streamEvent.Content),
				DurationMs:          time.Since(startedAt).Milliseconds(),
			}); completeErr != nil && uc.log != nil {
				uc.log.Error("complete interrupted agent chat", "agent_run_id", agentRun.ID, "error", completeErr)
			}
			return nil
		}
		if streamEvent.Type == workflow.StreamEventError {
			message := strings.TrimSpace(streamEvent.Content)
			if message == "" {
				message = "workflow stream failed"
			}
			return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, entryWorkflowID, fmt.Errorf("%s", message), true)
		}
	}

	outputJSON := reader.FullContent()
	answer := strings.TrimSpace(ExtractAgentAnswer(outputJSON))
	if answer == "" {
		answer = strings.TrimSpace(outputJSON)
	}
	metadata := map[string]any{
		"agent_run_id":          agentRun.ID,
		"workflow_execution_id": workflowRunID,
		"agent_id":              req.GetAgentId(),
		"workflow_id":           entryWorkflowID,
		"runtime":               "chatflow",
	}
	if content := strings.TrimSpace(reasoning.String()); content != "" {
		metadata["reasoning"] = content
	}
	if err := uc.sessionUC.AppendTextEventWithMetadata(ctx, sess.ID, "assistant", answer, metadata); err != nil {
		return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, entryWorkflowID, err)
	}
	resp := &v1.RunAgentResponse{
		SessionId:           sess.ID,
		OutputJson:          outputJSON,
		Answer:              answer,
		WorkflowExecutionId: workflowRunID,
	}
	if _, err := uc.completeAgentRun(ctx, agentRun.ID, startedAt, resp, nil); err != nil {
		return err
	}
	if err := emitAgentChatEvent(emit, &AgentChatEvent{
		Event:               "message.completed",
		AgentRunID:          agentRun.ID,
		WorkflowExecutionID: workflowRunID,
		SessionID:           sess.ID,
		Content:             answer,
	}); err != nil {
		return err
	}
	return emitAgentChatEvent(emit, &AgentChatEvent{
		Event:               "chat.completed",
		AgentRunID:          agentRun.ID,
		WorkflowExecutionID: workflowRunID,
		SessionID:           sess.ID,
		Data:                map[string]any{"answer": answer},
	})
}

// runMultiAgentChat keeps the multi-agent graph semantics while projecting its
// result through the same public chat stream. The graph runner currently
// exposes node-level final results, so the final answer is emitted as one
// message delta after the sub-agent sequence completes.
func (uc *AgentRunUsecase) runMultiAgentChat(ctx context.Context, req *v1.RunAgentRequest, runtime *AgentRuntime, sess *session.Session, content string, agentRun *ent.AgentRun, startedAt time.Time, emit AgentChatEmitter) error {
	modelOverride := agentRunModelOverride(req)
	onProgress := func(eventName, nodeID, nodeContent string, data map[string]any) error {
		return emitAgentChatEvent(emit, &AgentChatEvent{
			Event:      eventName,
			AgentRunID: agentRun.ID,
			SessionID:  sess.ID,
			NodeID:     nodeID,
			Content:    nodeContent,
			Data:       data,
		})
	}
	result, err := uc.runMultiAgentWithProgress(ctx, req, runtime, sess, content, modelOverride, agentRun.ID, onProgress)
	if err != nil {
		return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, 0, err)
	}
	if result == nil {
		return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, 0, fmt.Errorf("multi-agent runtime returned no result"))
	}
	if result.Answer != "" {
		if err := emitAgentChatEvent(emit, &AgentChatEvent{
			Event:      "message.delta",
			AgentRunID: agentRun.ID,
			SessionID:  sess.ID,
			Content:    result.Answer,
			Data:       map[string]any{"runtime": "multi_agent"},
		}); err != nil {
			return err
		}
	}
	if _, err := uc.completeAgentRun(ctx, agentRun.ID, startedAt, result, nil); err != nil {
		return err
	}
	if err := emitAgentChatEvent(emit, &AgentChatEvent{Event: "message.completed", AgentRunID: agentRun.ID, SessionID: sess.ID, Content: result.Answer}); err != nil {
		return err
	}
	return emitAgentChatEvent(emit, &AgentChatEvent{
		Event:      "chat.completed",
		AgentRunID: agentRun.ID,
		SessionID:  sess.ID,
		Data:       map[string]any{"answer": result.Answer, "runtime": "multi_agent"},
	})
}

func (uc *AgentRunUsecase) runAutonomousAgentChat(ctx context.Context, req *v1.RunAgentRequest, runtime *AgentRuntime, sess *session.Session, content string, agentRun *ent.AgentRun, startedAt time.Time, emit AgentChatEmitter) error {
	streamRunner, ok := uc.runner.(AutonomousAgentStreamRunner)
	if !ok {
		return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, 0, errors.BadRequest("AGENT_CHAT", "自主智能体流式运行环境未配置"))
	}
	eventRunner, _ := uc.runner.(AutonomousAgentRuntimeEventRunner)
	vars := runtime.ContextVars()
	if vars == nil {
		vars = map[string]any{}
	}
	modelOverride := agentRunModelOverride(req)
	modelName := stringFromRuntime(vars, "agent_model_ref")
	if modelName == "" {
		modelName = stringFromRuntime(vars, "agent_model")
	}
	if modelOverride != "" {
		applyAgentModelOverride(vars, modelOverride)
		modelName = modelOverride
	}
	overrides := parseAgentRuntimeOverrides(req)
	knowledgeJSON := applyAgentKnowledgeOverride(runtime.Bindings.KnowledgeJSON, overrides)
	skillsJSON := applyAgentBotExtInfoOverrides(runtime.Agent.BotExtInfo, overrides)
	var answer strings.Builder
	var reasoning strings.Builder
	runRequest := &AutonomousAgentRunRequest{
		ModelName:     modelName,
		SystemPrompt:  stringFromRuntime(vars, "agent_prompt"),
		UserPrompt:    content,
		Temperature:   agentGenerationConfigFromBotExtInfo(runtime.Agent.BotExtInfo).Temperature,
		MaxTokens:     agentGenerationConfigFromBotExtInfo(runtime.Agent.BotExtInfo).MaxTokens,
		MaxIterations: agentGenerationConfigFromBotExtInfo(runtime.Agent.BotExtInfo).MaxIterations,
		ToolsJSON:     runtime.Bindings.PluginJSON,
		KnowledgeJSON: knowledgeJSON,
		DatabaseJSON:  runtime.Bindings.DatabaseJSON,
		SkillsJSON:    skillsJSON,
		WorkflowsJSON: runtime.Bindings.WorkflowJSON,
		AppName:       sess.AppName,
		UserID:        sess.UserID,
		SessionID:     sess.ID,
		AgentID:       runtime.Agent.ID,
		AgentRunID:    agentRun.ID,
	}
	onToken := func(delta string) error {
		answer.WriteString(delta)
		return emitAgentChatEvent(emit, &AgentChatEvent{
			Event:      "message.delta",
			AgentRunID: agentRun.ID,
			SessionID:  sess.ID,
			Content:    delta,
			Data:       map[string]any{"runtime": "autonomous_agent"},
		})
	}
	var result *AutonomousAgentRunResult
	var err error
	if eventRunner != nil {
		result, err = eventRunner.RunEvents(ctx, runRequest, func(runtimeEvent *AutonomousAgentRuntimeEvent) error {
			if runtimeEvent == nil {
				return nil
			}
			if runtimeEvent.Type == "message.delta" {
				return onToken(runtimeEvent.Content)
			}
			if runtimeEvent.Type == "reasoning.delta" {
				reasoning.WriteString(runtimeEvent.Content)
			}
			return emitAgentChatEvent(emit, &AgentChatEvent{
				Event:      runtimeEvent.Type,
				AgentRunID: agentRun.ID,
				SessionID:  sess.ID,
				Content:    runtimeEvent.Content,
				Data:       runtimeEvent.Data,
			})
		})
	} else {
		result, err = streamRunner.RunStream(ctx, runRequest, onToken)
	}
	if err != nil {
		return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, 0, err)
	}
	if result != nil && answer.Len() == 0 {
		answer.WriteString(result.Content)
	}
	finalAnswer := strings.TrimSpace(answer.String())
	output := map[string]any{"answer": finalAnswer}
	if result != nil {
		if result.TraceID != "" {
			output["trace_id"] = result.TraceID
		}
		if result.SpanID != "" {
			output["span_id"] = result.SpanID
		}
		if len(result.ArtifactRefs) > 0 {
			output["artifact_refs"] = result.ArtifactRefs
		}
	}
	outputJSON := MustJSON(output)
	metadata := map[string]any{
		"agent_run_id": agentRun.ID,
		"agent_id":     runtime.Agent.ID,
		"runtime":      "autonomous_agent",
	}
	if content := strings.TrimSpace(reasoning.String()); content != "" {
		metadata["reasoning"] = content
	}
	if err := uc.sessionUC.AppendTextEventWithMetadata(ctx, sess.ID, "assistant", finalAnswer, metadata); err != nil {
		return uc.finishAgentChatError(ctx, emit, agentRun.ID, startedAt, sess.ID, 0, err)
	}
	resp := &v1.RunAgentResponse{
		SessionId:          sess.ID,
		OutputJson:         outputJSON,
		Answer:             finalAnswer,
		RuntimePayloadJson: agentRuntimePayloadJSON(runtime, sess, agentRun.ID, 0, "autonomous_agent", modelOverride, vars, output),
	}
	if _, err := uc.completeAgentRun(ctx, agentRun.ID, startedAt, resp, nil); err != nil {
		return err
	}
	if err := emitAgentChatEvent(emit, &AgentChatEvent{Event: "message.completed", AgentRunID: agentRun.ID, SessionID: sess.ID, Content: finalAnswer}); err != nil {
		return err
	}
	return emitAgentChatEvent(emit, &AgentChatEvent{Event: "chat.completed", AgentRunID: agentRun.ID, SessionID: sess.ID, Data: map[string]any{"answer": finalAnswer, "runtime": "autonomous_agent"}})
}

func (uc *AgentRunUsecase) finishAgentChatError(ctx context.Context, emit AgentChatEmitter, agentRunID int64, startedAt time.Time, sessionID string, workflowID int64, runErr error, silent ...bool) error {
	if runErr == nil {
		runErr = fmt.Errorf("agent chat failed")
	}
	uc.appendAgentRunErrorEvent(ctx, sessionID, "chatflow", agentRunID, 0, workflowID, runErr, "")
	if _, completeErr := uc.agentRun.CompleteRun(context.WithoutCancel(ctx), agentRunID, AgentRunCompletion{
		Status:       AgentRunStatusFailed,
		ErrorMessage: runErr.Error(),
		ErrorCode:    errors.FromError(runErr).Reason,
		DurationMs:   time.Since(startedAt).Milliseconds(),
	}); completeErr != nil && uc.log != nil {
		uc.log.Error("complete failed agent chat", "agent_run_id", agentRunID, "error", completeErr)
	}
	if len(silent) == 0 || !silent[0] {
		if emitErr := emitAgentChatEvent(emit, &AgentChatEvent{Event: "chat.error", AgentRunID: agentRunID, SessionID: sessionID, Data: map[string]any{"workflow_id": workflowID, "message": runErr.Error()}}); emitErr != nil && uc.log != nil {
			uc.log.Warn("emit agent chat error event", "agent_run_id", agentRunID, "error", emitErr)
		}
	}
	return runErr
}

func emitAgentChatEvent(emit AgentChatEmitter, event *AgentChatEvent) error {
	if emit == nil {
		return nil
	}
	return emit(event)
}
