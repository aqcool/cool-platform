package data

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/toolexecution"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/yitter/idgenerator-go/idgen"
)

type toolExecutionRecorder struct {
	data *Data
	log  *slog.Logger
}

func NewToolExecutionRecorder(data *Data, logger *slog.Logger) *toolExecutionRecorder {
	return &toolExecutionRecorder{data: data, log: logger.With("module", "data/mindcore/tool_execution")}
}

func (r *toolExecutionRecorder) RecordAgentToolCall(ctx context.Context, rec *agent.ToolCallRecord) (int64, error) {
	if r == nil || r.data == nil || r.data.db == nil || rec == nil {
		return 0, nil
	}
	tenantID := TenantIDFromCtx(ctx)
	if tenantID <= 0 {
		return 0, nil
	}
	if meta, ok := workflow.RunMetadataFromContext(ctx); ok {
		if rec.ExecutionID == 0 {
			rec.ExecutionID = meta.RunID
		}
		if rec.WorkflowID == 0 {
			rec.WorkflowID = meta.WorkflowID
		}
		if rec.AgentID == 0 {
			rec.AgentID = meta.AgentID
		}
	}
	return r.recordToolExecution(ctx, toolExecutionAudit{
		PluginID:     rec.PluginID,
		ToolID:       rec.ToolID,
		ToolCallID:   rec.ToolCallID,
		ToolName:     rec.ToolName,
		RequestJSON:  rec.RequestJSON,
		ResponseJSON: rec.ResponseJSON,
		Status:       rec.Status,
		ErrorMessage: rec.ErrorMessage,
		DurationMs:   rec.DurationMs,
		AgentID:      rec.AgentID,
		WorkflowID:   rec.WorkflowID,
		ExecutionID:  rec.ExecutionID,
	})
}

func (r *toolExecutionRecorder) RecordPluginToolCall(ctx context.Context, rec *pluginbiz.PluginToolCallRecord) (int64, error) {
	if rec == nil {
		return 0, nil
	}
	id, err := r.recordToolExecution(ctx, toolExecutionAudit{
		PluginID:     rec.PluginID,
		ToolID:       rec.ToolID,
		ToolName:     rec.ToolName,
		RequestJSON:  rec.RequestJSON,
		ResponseJSON: rec.ResponseJSON,
		Status:       rec.Status,
		ErrorMessage: rec.ErrorMessage,
		DurationMs:   rec.DurationMs,
	})
	if id > 0 {
		rec.ID = id
	}
	return id, err
}

type toolExecutionAudit struct {
	PluginID     int64
	ToolID       int64
	ToolName     string
	RequestJSON  string
	ResponseJSON string
	Status       int
	ErrorMessage string
	DurationMs   int64
	AgentID      int64
	WorkflowID   int64
	ExecutionID  int64
	ToolCallID   string
}

func (r *toolExecutionRecorder) recordToolExecution(ctx context.Context, rec toolExecutionAudit) (int64, error) {
	if r == nil || r.data == nil || r.data.db == nil {
		return 0, nil
	}
	tenantID := TenantIDFromCtx(ctx)
	if tenantID <= 0 {
		return 0, nil
	}
	if meta, ok := workflow.RunMetadataFromContext(ctx); ok {
		if rec.ExecutionID == 0 {
			rec.ExecutionID = meta.RunID
		}
		if rec.WorkflowID == 0 {
			rec.WorkflowID = meta.WorkflowID
		}
		if rec.AgentID == 0 {
			rec.AgentID = meta.AgentID
		}
	}
	id := idgen.NextId()
	executionKey := toolExecutionKey(ctx, rec, id)
	status := rec.Status
	if status == 0 {
		status = 1
	}
	updateExisting := func() (int64, bool, error) {
		existing, err := r.data.db.ToolExecution.Query().Where(
			toolexecution.TenantIDEQ(tenantID),
			toolexecution.ExecutionKeyEQ(executionKey),
		).Only(ctx)
		if ent.IsNotFound(err) {
			return 0, false, nil
		}
		if err != nil {
			return 0, false, err
		}
		update := r.data.db.ToolExecution.UpdateOne(existing).
			SetToolID(rec.ToolID).
			SetPluginID(rec.PluginID).
			SetToolCallID(strings.TrimSpace(rec.ToolCallID)).
			SetToolName(strings.TrimSpace(rec.ToolName)).
			SetRequestJSON(truncateAuditText(rec.RequestJSON)).
			SetResponseJSON(truncateAuditText(rec.ResponseJSON)).
			SetStatus(status).
			SetErrorMessage(truncateAuditText(rec.ErrorMessage)).
			SetDurationMs(rec.DurationMs).
			SetUpdatedAt(time.Now())
		if rec.AgentID > 0 {
			update.SetAgentID(rec.AgentID)
		}
		if rec.WorkflowID > 0 {
			update.SetWorkflowID(rec.WorkflowID)
		}
		if rec.ExecutionID > 0 {
			update.SetExecutionID(rec.ExecutionID)
		}
		if err := update.Exec(ctx); err != nil {
			return 0, true, err
		}
		return existing.ID, true, nil
	}
	if existingID, updated, err := updateExisting(); updated || err != nil {
		return existingID, err
	}
	create := r.data.db.ToolExecution.Create().
		SetID(id).
		SetTenantID(tenantID).
		SetExecutionKey(executionKey).
		SetToolCallID(strings.TrimSpace(rec.ToolCallID)).
		SetToolID(rec.ToolID).
		SetPluginID(rec.PluginID).
		SetToolName(strings.TrimSpace(rec.ToolName)).
		SetRequestJSON(truncateAuditText(rec.RequestJSON)).
		SetResponseJSON(truncateAuditText(rec.ResponseJSON)).
		SetStatus(status).
		SetErrorMessage(truncateAuditText(rec.ErrorMessage)).
		SetDurationMs(rec.DurationMs)
	if rec.AgentID > 0 {
		create.SetAgentID(rec.AgentID)
	}
	if rec.WorkflowID > 0 {
		create.SetWorkflowID(rec.WorkflowID)
	}
	if rec.ExecutionID > 0 {
		create.SetExecutionID(rec.ExecutionID)
	}
	if err := create.Exec(ctx); err != nil {
		if ent.IsConstraintError(err) {
			existingID, _, retryErr := updateExisting()
			return existingID, retryErr
		}
		if r.log != nil {
			r.log.Warn("record tool execution failed", "tool_name", rec.ToolName, "error", err)
		}
		return 0, err
	}
	return id, nil
}

func toolExecutionKey(ctx context.Context, rec toolExecutionAudit, fallbackID int64) string {
	toolCallID := strings.TrimSpace(rec.ToolCallID)
	if identity, ok := workflow.NodeExecutionIdentityFromContext(ctx); ok && identity.ExecutionKey != "" {
		if toolCallID != "" {
			return identity.ExecutionKey + ":tool:" + toolCallID
		}
		toolIdentity := strings.TrimSpace(rec.ToolName)
		if rec.ToolID > 0 {
			toolIdentity = fmt.Sprintf("%d", rec.ToolID)
		}
		return identity.ExecutionKey + ":tool:" + toolIdentity
	}
	if toolCallID != "" {
		return fmt.Sprintf("run:%d:agent:%d:tool:%s", rec.ExecutionID, rec.AgentID, toolCallID)
	}
	return fmt.Sprintf("legacy:%d", fallbackID)
}

func truncateAuditText(s string) string {
	const max = 64 * 1024
	if len(s) <= max {
		return s
	}
	return s[:max]
}

var _ agent.ToolRecorder = (*toolExecutionRecorder)(nil)

var _ pluginbiz.PluginToolCallRecorder = (*toolExecutionRecorder)(nil)
