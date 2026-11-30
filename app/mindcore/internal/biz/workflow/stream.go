package workflow

import (
	"context"
	"fmt"
	"io"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/go-kratos/kratos/v3/errors"
	"trpc.group/trpc-go/trpc-agent-go/session"
)

// WorkflowRunEvent is the client-facing projection of a workflow stream.
// The engine remains the source of truth for execution and trace persistence;
// this envelope only carries live updates to the workflow debug page.
type WorkflowRunEvent struct {
	Event     string         `json:"event"`
	RunID     int64          `json:"run_id,omitempty"`
	SessionID string         `json:"session_id,omitempty"`
	NodeID    string         `json:"node_id,omitempty"`
	Content   string         `json:"content,omitempty"`
	Data      map[string]any `json:"data,omitempty"`
}

type WorkflowRunEmitter func(*WorkflowRunEvent) error

// RunWorkflowStream starts one fixed workflow and projects the engine stream
// as SSE-friendly events. It deliberately shares the same run/session path as
// the synchronous API and does not create a second execution model.
func (uc *WorkflowUsecase) RunWorkflowStream(ctx context.Context, req *v1.RunWorkflowRequest, emit WorkflowRunEmitter) error {
	if uc == nil || uc.repo == nil || uc.engine == nil {
		return errors.BadRequest("WORKFLOW_RUN", "工作流运行环境未配置")
	}
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	wf, err := uc.repo.FindByID(ctx, req.GetId())
	if err != nil {
		return err
	}
	if wf == nil || wf.TenantID != tenantID {
		return authz.ErrForbidden
	}
	if err := ensureWorkflowRunnable(wf); err != nil {
		return err
	}
	if err := uc.validateDefinitionForWrite(ctx, req.GetId(), wf.Canvas); err != nil {
		return err
	}

	sessionID := strings.TrimSpace(req.GetSessionId())
	runtime := map[string]any{}
	if sessionID != "" {
		if uc.sessionUC == nil {
			return errors.BadRequest("SESSION", "会话运行环境未配置")
		}
		sess, ensureErr := uc.sessionUC.EnsureSession(ctx, sessionID, session.StateMap{
			"workflow_id": []byte(fmt.Sprintf("%d", req.GetId())),
		})
		if ensureErr != nil {
			return ensureErr
		}
		sessionID = sess.ID
		runtime["session_id"] = sess.ID
		runtime["trpc_session_id"] = sess.ID
		runtime["trpc_session_app_name"] = sess.AppName
		runtime["trpc_session_user_id"] = sess.UserID
		if err := uc.sessionUC.AppendTextEvent(ctx, sessionID, "user", req.GetInputJson()); err != nil {
			return err
		}
	}

	runID, reader, err := uc.engine.RunWorkflowStreamWithContext(
		ctx, req.GetId(), wf.Canvas, req.GetInputJson(), "debug_stream", 0, runtime,
	)
	if err != nil {
		return err
	}
	if err := emitWorkflowRunEvent(emit, &WorkflowRunEvent{
		Event:     "workflow.started",
		RunID:     runID,
		SessionID: sessionID,
		Data:      map[string]any{"workflow_id": req.GetId()},
	}); err != nil {
		uc.engine.CancelRun(runID)
		return err
	}

	for {
		streamEvent, recvErr := reader.Recv()
		if recvErr == io.EOF {
			break
		}
		if recvErr != nil {
			return recvErr
		}
		if streamEvent == nil {
			continue
		}
		// StreamEventDone 留到会话落库后统一发出唯一的 workflow.completed，避免重复发送两次完成事件。
		if streamEvent.Type == workflow.StreamEventDone {
			continue
		}
		event := &WorkflowRunEvent{
			Event:     workflowRunEventName(streamEvent.Type),
			RunID:     runID,
			SessionID: sessionID,
			NodeID:    streamEvent.NodeID,
			Content:   streamEvent.Content,
			Data:      streamEvent.Data,
		}
		if err := emitWorkflowRunEvent(emit, event); err != nil {
			uc.engine.CancelRun(runID)
			return err
		}
		if streamEvent.Type == workflow.StreamEventInterrupted {
			// 工作流已暂停在安全检查点，直接结束流，绝不继续追加助手消息或误发 workflow.completed(SUCCESS)。
			return nil
		}
		if streamEvent.Type == workflow.StreamEventError {
			message := strings.TrimSpace(streamEvent.Content)
			if message == "" {
				message = "workflow stream failed"
			}
			return fmt.Errorf("%s", message)
		}
	}

	outputJSON := reader.FullContent()
	if sessionID != "" && uc.sessionUC != nil {
		if err := uc.sessionUC.AppendTextEventWithMetadata(ctx, sessionID, "assistant", outputJSON, map[string]any{
			"run_id":      runID,
			"workflow_id": req.GetId(),
			"runtime":     "workflow",
		}); err != nil {
			return err
		}
	}
	if err := emitWorkflowRunEvent(emit, &WorkflowRunEvent{
		Event:     "workflow.completed",
		RunID:     runID,
		SessionID: sessionID,
		Content:   outputJSON,
		Data:      map[string]any{"output_json": outputJSON, "status": v1.WorkflowExeStatus_WORKFLOW_EXE_STATUS_SUCCESS},
	}); err != nil {
		return err
	}
	return nil
}

func workflowRunEventName(eventType string) string {
	switch eventType {
	case workflow.StreamEventMessage:
		return "message.delta"
	case workflow.StreamEventNode:
		return "node.started"
	case workflow.StreamEventError:
		return "workflow.error"
	case workflow.StreamEventInterrupted:
		return "workflow.paused"
	case workflow.StreamEventDone:
		return "workflow.completed"
	default:
		return eventType
	}
}

func emitWorkflowRunEvent(emit WorkflowRunEmitter, event *WorkflowRunEvent) error {
	if emit == nil {
		return nil
	}
	return emit(event)
}
