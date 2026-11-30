package data

import (
	"context"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	agentbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/agent"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agentrun"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/databasequerylog"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/toolexecution"
	"github.com/yitter/idgenerator-go/idgen"
)

type agentRunRepo struct {
	data *Data
}

func NewAgentRunRepo(data *Data) agentbiz.AgentRunRepo {
	return &agentRunRepo{data: data}
}

func (r *agentRunRepo) CreateRun(ctx context.Context, run *ent.AgentRun) (*ent.AgentRun, error) {
	tenantID := TenantIDFromCtx(ctx)
	if tenantID <= 0 {
		tenantID = run.TenantID
	}
	return r.data.db.AgentRun.Create().
		SetID(idgen.NextId()).
		SetTenantID(tenantID).
		SetAgentID(run.AgentID).
		SetSessionID(strings.TrimSpace(run.SessionID)).
		SetUserID(strings.TrimSpace(run.UserID)).
		SetRuntimeKind(strings.TrimSpace(run.RuntimeKind)).
		SetStatus(run.Status).
		SetInputJSON(truncateAuditText(run.InputJSON)).
		Save(ctx)
}

func (r *agentRunRepo) CompleteRun(ctx context.Context, id int64, completion agentbiz.AgentRunCompletion) (*ent.AgentRun, error) {
	conditions := []predicate.AgentRun{agentrun.IDEQ(id)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, agentrun.TenantIDEQ(tenantID))
	}
	update := r.data.db.AgentRun.Update().Where(conditions...).
		SetStatus(completion.Status).
		SetOutputJSON(truncateAuditText(completion.OutputJSON)).
		SetErrorCode(strings.TrimSpace(completion.ErrorCode)).
		SetErrorMessage(truncateAuditText(completion.ErrorMessage)).
		SetDurationMs(completion.DurationMs).
		SetTokenUsageJSON(truncateAuditText(completion.TokenUsageJSON)).
		SetTraceID(strings.TrimSpace(completion.TraceID)).
		SetSpanID(strings.TrimSpace(completion.SpanID))
	if completion.WorkflowExecutionID > 0 {
		update.SetWorkflowExecutionID(completion.WorkflowExecutionID)
	}
	affected, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	if affected != 1 {
		return nil, biz.ErrResourceNotFound
	}
	return r.GetRun(ctx, id)
}

func (r *agentRunRepo) GetRun(ctx context.Context, id int64) (*ent.AgentRun, error) {
	conditions := []predicate.AgentRun{agentrun.IDEQ(id)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, agentrun.TenantIDEQ(tenantID))
	}
	run, err := r.data.db.AgentRun.Query().Where(conditions...).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, biz.ErrResourceNotFound
	}
	return run, err
}

func (r *agentRunRepo) ListRuns(ctx context.Context, filter agentbiz.AgentRunFilter, opts ...querybiz.ListOption) ([]*ent.AgentRun, int, error) {
	o := querybiz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.AgentRun{agentrun.TenantIDEQ(filter.TenantID)}
	if filter.UserID != "" {
		conditions = append(conditions, agentrun.UserIDEQ(filter.UserID))
	}
	if filter.AgentID > 0 {
		conditions = append(conditions, agentrun.AgentIDEQ(filter.AgentID))
	}
	if filter.SessionID != "" {
		conditions = append(conditions, agentrun.SessionIDEQ(filter.SessionID))
	}
	if filter.RuntimeKind != "" {
		conditions = append(conditions, agentrun.RuntimeKindEQ(filter.RuntimeKind))
	}
	if filter.Status > 0 {
		conditions = append(conditions, agentrun.StatusEQ(filter.Status))
	}
	query := r.data.db.AgentRun.Query().Where(conditions...)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := query.Order(ent.Desc(agentrun.FieldCreatedAt)).Offset(o.Offset).Limit(o.Limit).All(ctx)
	return items, total, err
}

func (r *agentRunRepo) ListToolExecutions(ctx context.Context, executionIDs []int64) ([]*ent.ToolExecution, error) {
	conditions := []predicate.ToolExecution{toolexecution.ExecutionIDIn(executionIDs...)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, toolexecution.TenantIDEQ(tenantID))
	}
	return r.data.db.ToolExecution.Query().
		Where(conditions...).
		Order(ent.Asc(toolexecution.FieldCreatedAt)).
		All(ctx)
}

func (r *agentRunRepo) ListDatabaseQueryLogs(ctx context.Context, executionIDs []int64) ([]*ent.DatabaseQueryLog, error) {
	conditions := []predicate.DatabaseQueryLog{databasequerylog.ExecutionIDIn(executionIDs...)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, databasequerylog.TenantIDEQ(tenantID))
	}
	return r.data.db.DatabaseQueryLog.Query().
		Where(conditions...).
		Order(ent.Asc(databasequerylog.FieldCreatedAt)).
		All(ctx)
}
