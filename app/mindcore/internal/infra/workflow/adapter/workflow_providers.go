package adapter

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
)

type workflowDatabaseProvider struct {
	repo biz.DatabaseRepo
	log  *slog.Logger
}

func (p *workflowDatabaseProvider) QueryRecords(ctx context.Context, databaseID int64, operation, filter string, limit int) (rows []external.DatabaseRecord, err error) {
	audit := &biz.DatabaseQueryAudit{}
	if meta, ok := workflow.RunMetadataFromContext(ctx); ok {
		audit.ExecutionID = meta.RunID
		audit.WorkflowID = meta.WorkflowID
		audit.AgentID = meta.AgentID
	}
	records, _, err := biz.ExecuteDatabaseRuntimeOperation(ctx, p.repo, audit, databaseID, operation, filter, limit)
	if err != nil {
		return nil, err
	}
	out := make([]external.DatabaseRecord, 0, len(records))
	for _, record := range records {
		if record == nil {
			continue
		}
		out = append(out, external.DatabaseRecord{ID: record.ID, Values: record.Values})
	}
	return out, nil
}

type subWorkflowRunner struct {
	engine *workflow.Engine
	repo   workflowbiz.WorkflowRepo
}

func (r *subWorkflowRunner) ResolveSubWorkflowDefinition(ctx context.Context, workflowID int64) (string, error) {
	w, err := r.repo.FindByID(ctx, workflowID)
	if err != nil {
		return "", err
	}
	if w == nil || w.Canvas == "" {
		return "", fmt.Errorf("sub-workflow %d has no definition", workflowID)
	}
	return w.Canvas, nil
}

func (r *subWorkflowRunner) RunSubWorkflow(ctx context.Context, workflowID int64, inputJSON string) (string, error) {
	definition, err := r.ResolveSubWorkflowDefinition(ctx, workflowID)
	if err != nil {
		return "", err
	}
	agentID := int64(0)
	runtime := map[string]any(nil)
	if parent, ok := external.WorkflowToolContextFromContext(ctx); ok {
		agentID = parent.AgentID
		runtime = parent.Runtime
	}
	_, output, err := r.engine.RunWorkflowWithContext(ctx, workflowID, definition, inputJSON, "agent_workflow_tool", agentID, runtime)
	return output, err
}

func newWorkflowPluginProvider(repo pluginbiz.PluginRepo, exec pluginbiz.PluginToolExecutor, logger *slog.Logger) external.Plugin {
	return &workflowPluginProvider{repo: repo, exec: exec, log: logger}
}

type workflowPluginProvider struct {
	repo     pluginbiz.PluginRepo
	exec     pluginbiz.PluginToolExecutor
	recorder agent.ToolRecorder
	log      *slog.Logger
}

func (p *workflowPluginProvider) Invoke(ctx context.Context, pluginID, toolID int64, params map[string]string) (string, error) {
	if p.exec == nil {
		return "", fmt.Errorf("plugin executor not configured")
	}
	plugin, err := p.repo.FindByID(ctx, pluginID)
	if err != nil {
		return "", err
	}
	if plugin.Status != 1 {
		return "", fmt.Errorf("plugin %d is disabled for runtime calls", pluginID)
	}
	if toolID <= 0 {
		return "", fmt.Errorf("plugin node requires tool_id")
	}
	tool, err := p.repo.FindToolByID(ctx, toolID)
	if err != nil {
		return "", err
	}
	if tool.PluginID != pluginID {
		return "", fmt.Errorf("tool %d does not belong to plugin %d", toolID, pluginID)
	}
	if tool.Status != 1 {
		return "", fmt.Errorf("tool %d is disabled for runtime calls", toolID)
	}
	if tool.ActivatedStatus != 0 {
		return "", fmt.Errorf("tool %d is not activated for runtime calls", toolID)
	}
	requestJSON := pluginbiz.ParametersMapToJSON(params)
	started := time.Now()
	res, err := p.exec.ExecutePluginTool(ctx, plugin, tool, requestJSON)
	p.recordToolExecution(ctx, plugin, tool, requestJSON, res, err, time.Since(started))
	if err != nil {
		return "", err
	}
	if !res.Success {
		if res.Reason != "" {
			return "", fmt.Errorf("%s", res.Reason)
		}
		return "", fmt.Errorf("plugin tool execution failed")
	}
	return res.Resp, nil
}

func (p *workflowPluginProvider) recordToolExecution(ctx context.Context, plugin *ent.Plugin, tool *ent.Tool, requestJSON string, res *pluginbiz.ExecuteToolResult, callErr error, duration time.Duration) {
	if p == nil || p.recorder == nil || plugin == nil || tool == nil {
		return
	}
	status := 1
	errMsg := ""
	responseJSON := "{}"
	if res != nil {
		if res.RawResp != "" && res.RawResp != "{}" {
			responseJSON = res.RawResp
		} else if res.Resp != "" {
			responseJSON = res.Resp
		}
		if !res.Success {
			status = 2
			errMsg = res.Reason
		}
	}
	if callErr != nil {
		status = 2
		errMsg = callErr.Error()
	}
	toolName := tool.FunctionName
	if toolName == "" {
		toolName = tool.Name
	}
	if _, err := p.recorder.RecordAgentToolCall(ctx, &agent.ToolCallRecord{
		ToolName:     toolName,
		PluginID:     plugin.ID,
		ToolID:       tool.ID,
		RequestJSON:  requestJSON,
		ResponseJSON: responseJSON,
		Status:       status,
		ErrorMessage: errMsg,
		DurationMs:   duration.Milliseconds(),
	}); err != nil && p.log != nil {
		p.log.Warn("record workflow plugin tool execution failed", "tool_id", tool.ID, "error", err)
	}
}
