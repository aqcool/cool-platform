package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"

	"github.com/go-kratos/kratos/v2/log"
)

type workflowDatabaseProvider struct {
	repo biz.DatabaseRepo
}

func (p *workflowDatabaseProvider) QueryRecords(ctx context.Context, databaseID int64, operation, filter string, limit int) ([]external.DatabaseRecord, error) {
	db, err := p.repo.FindByID(ctx, databaseID)
	if err != nil {
		return nil, err
	}
	records := biz.DecodeDatabaseRecords(db.RecordsJSON)
	out := make([]external.DatabaseRecord, 0, len(records))
	filter = strings.TrimSpace(strings.ToLower(filter))
	for _, r := range records {
		if filter != "" && !recordMatchesFilter(r, filter) {
			continue
		}
		out = append(out, external.DatabaseRecord{ID: r.ID, Values: r.Values})
		if len(out) >= limit {
			break
		}
	}
	switch strings.ToLower(operation) {
	case "insert", "update", "delete":
		return p.applyRecordMutation(ctx, databaseID, operation, parseWorkflowOpParams(filter, limit))
	default:
		return out, nil
	}
}

func parseWorkflowOpParams(filter string, limit int) map[string]string {
	// Workflow nodes pass structured params via filter JSON when present.
	params := map[string]string{}
	filter = strings.TrimSpace(filter)
	if filter != "" && strings.HasPrefix(filter, "{") {
		_ = json.Unmarshal([]byte(filter), &params)
		return params
	}
	if filter != "" {
		params["filter"] = filter
	}
	if limit > 0 {
		params["limit"] = fmt.Sprintf("%d", limit)
	}
	return params
}

func recordMatchesFilter(r *biz.DatabaseRecord, filter string) bool {
	for _, v := range r.Values {
		if strings.Contains(strings.ToLower(v), filter) {
			return true
		}
	}
	return strings.Contains(strings.ToLower(r.ID), filter)
}

type subWorkflowRunner struct {
	engine *workflow.Engine
	repo   biz.WorkflowRepo
}

func (r *subWorkflowRunner) RunSubWorkflow(ctx context.Context, workflowID int64, version int, inputJSON string) (string, error) {
	def := ""
	if version > 0 {
		v, err := r.repo.FindVersionByWorkflowID(ctx, workflowID, version)
		if err != nil {
			return "", err
		}
		def = v.Canvas
	} else {
		v, err := r.repo.FindLatestVersion(ctx, workflowID)
		if err != nil {
			w, err2 := r.repo.FindByID(ctx, workflowID)
			if err2 != nil {
				return "", err
			}
			def = w.DraftDefinition
		} else {
			def = v.Canvas
		}
	}
	_, output, err := r.engine.RunWorkflow(ctx, workflowID, version, def, inputJSON, "sub_workflow", 0, 0)
	return output, err
}

func newWorkflowPluginProvider(repo biz.PluginRepo, exec PluginToolExecutor, logger log.Logger) external.Plugin {
	return &workflowPluginProvider{repo: repo, exec: exec, log: log.NewHelper(logger)}
}

type workflowPluginProvider struct {
	repo biz.PluginRepo
	exec PluginToolExecutor
	log  *log.Helper
}

func (p *workflowPluginProvider) Invoke(ctx context.Context, pluginID, toolID int64, params map[string]string) (string, error) {
	if p.exec == nil {
		return "", fmt.Errorf("plugin executor not configured")
	}
	plugin, err := p.repo.FindByID(ctx, pluginID)
	if err != nil {
		return "", err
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
	res, err := p.exec.ExecutePluginTool(ctx, plugin, tool, biz.ParametersMapToJSON(params))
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
