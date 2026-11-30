package data

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/databasequerylog"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/nodeexecution"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/toolexecution"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflowcheckpoint"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflowexecution"
	trpcgraph "trpc.group/trpc-go/trpc-agent-go/graph"
)

type workflowRunRepo struct {
	data *Data
}

// NewWorkflowRunRepo creates a WorkflowRunRepo instance.
func NewWorkflowRunRepo(data *Data) *workflowRunRepo {
	return &workflowRunRepo{data: data}
}

func (r *workflowRunRepo) FindExecutionByID(ctx context.Context, runID int64) (*ent.WorkflowExecution, error) {
	conditions := []predicate.WorkflowExecution{workflowexecution.IDEQ(runID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflowexecution.TenantIDEQ(tenantID))
	}
	exec, err := r.data.db.WorkflowExecution.Query().
		Where(conditions...).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fmt.Errorf("workflow run %d not found", runID)
		}
		return nil, err
	}
	return exec, nil
}

func (r *workflowRunRepo) ListNodeExecutions(ctx context.Context, runID int64) ([]*ent.NodeExecution, error) {
	conditions := []predicate.NodeExecution{nodeexecution.ExecuteIDEQ(runID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, nodeexecution.TenantIDEQ(tenantID))
	}
	return r.data.db.NodeExecution.Query().
		Where(conditions...).
		Order(ent.Asc(nodeexecution.FieldCreatedAt)).
		All(ctx)
}

func (r *workflowRunRepo) ListToolExecutions(ctx context.Context, runID int64) ([]*ent.ToolExecution, error) {
	conditions := []predicate.ToolExecution{toolexecution.ExecutionIDEQ(runID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, toolexecution.TenantIDEQ(tenantID))
	}
	return r.data.db.ToolExecution.Query().
		Where(conditions...).
		Order(ent.Asc(toolexecution.FieldCreatedAt)).
		All(ctx)
}

func (r *workflowRunRepo) ListDatabaseQueryLogs(ctx context.Context, runID int64) ([]*ent.DatabaseQueryLog, error) {
	conditions := []predicate.DatabaseQueryLog{databasequerylog.ExecutionIDEQ(runID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, databasequerylog.TenantIDEQ(tenantID))
	}
	return r.data.db.DatabaseQueryLog.Query().
		Where(conditions...).
		Order(ent.Asc(databasequerylog.FieldCreatedAt)).
		All(ctx)
}

func (r *workflowRunRepo) CancelExecution(ctx context.Context, runID int64) error {
	exec, err := r.FindExecutionByID(ctx, runID)
	if err != nil {
		return err
	}
	if exec.Status != 1 {
		return fmt.Errorf("workflow run %d is not running (status=%d)", runID, exec.Status)
	}
	conditions := []predicate.WorkflowExecution{workflowexecution.IDEQ(runID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflowexecution.TenantIDEQ(tenantID))
	}
	affected, err := r.data.db.WorkflowExecution.Update().
		Where(conditions...).
		SetStatus(4).
		SetControlAction("").
		ClearControlRequestedAt().
		SetRuntimeOwner("").
		SetRuntimeLeaseKind("").
		ClearRuntimeLeaseExpiresAt().
		Save(ctx)
	if err == nil && affected == 0 {
		return fmt.Errorf("workflow run %d not found", runID)
	}
	return err
}

func (r *workflowRunRepo) RequestPauseExecution(ctx context.Context, runID int64) error {
	conditions := []predicate.WorkflowExecution{
		workflowexecution.IDEQ(runID),
		workflowexecution.StatusEQ(1),
		workflowexecution.RuntimeEngineEQ("trpc_graph"),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflowexecution.TenantIDEQ(tenantID))
	}
	affected, err := r.data.db.WorkflowExecution.Update().Where(conditions...).
		SetControlAction("pause").
		SetControlRequestedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("workflow run %d is no longer pausable", runID)
	}
	return nil
}

func (r *workflowRunRepo) RecoverExpiredResumeExecution(ctx context.Context, runID int64, now time.Time, allowAutomaticCheckpoint bool) (bool, error) {
	conditions := []predicate.WorkflowExecution{
		workflowexecution.IDEQ(runID),
		workflowexecution.StatusEQ(1),
		workflowexecution.RuntimeEngineEQ("trpc_graph"),
		workflowexecution.RuntimeLeaseKindEQ("resume"),
		workflowexecution.RuntimeLeaseExpiresAtNotNil(),
		workflowexecution.RuntimeLeaseExpiresAtLT(now),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflowexecution.TenantIDEQ(tenantID))
	}
	exec, err := r.data.db.WorkflowExecution.Query().Where(conditions...).Only(ctx)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	status := int32(3)
	failReason := "workflow resume lease expired after leaving an interrupt boundary; external side effects require reconciliation"
	if exec.CurrentCheckpointID != "" {
		checkpoint, checkpointErr := r.data.db.WorkflowCheckpoint.Query().Where(
			workflowcheckpoint.TenantIDEQ(exec.TenantID),
			workflowcheckpoint.ExecutionIDEQ(exec.ID),
			workflowcheckpoint.CheckpointIDEQ(exec.CurrentCheckpointID),
		).Only(ctx)
		switch {
		case checkpointErr == nil:
			var metadata trpcgraph.CheckpointMetadata
			if decodeErr := json.Unmarshal(checkpoint.Metadata, &metadata); decodeErr != nil {
				failReason = "workflow resume checkpoint metadata is invalid; manual reconciliation is required"
			} else if metadata.Source == trpcgraph.CheckpointSourceInterrupt || allowAutomaticCheckpoint {
				status = 5
				failReason = ""
			}
		case ent.IsNotFound(checkpointErr):
			failReason = "workflow resume checkpoint is missing; manual reconciliation is required"
		default:
			return false, checkpointErr
		}
	}

	updateConditions := append([]predicate.WorkflowExecution{}, conditions...)
	updateConditions = append(updateConditions,
		workflowexecution.RuntimeOwnerEQ(exec.RuntimeOwner),
		workflowexecution.CurrentCheckpointIDEQ(exec.CurrentCheckpointID),
	)
	update := r.data.db.WorkflowExecution.Update().Where(updateConditions...).
		SetStatus(status).
		SetRuntimeOwner("").
		SetRuntimeLeaseKind("").
		ClearRuntimeLeaseExpiresAt()
	if failReason == "" {
		update.ClearFailReason()
	} else {
		update.SetFailReason(failReason)
	}
	affected, err := update.Save(ctx)
	return affected == 1, err
}

func (r *workflowRunRepo) ClaimResumeExecution(ctx context.Context, runID int64, owner string, leaseUntil time.Time) error {
	if owner == "" {
		return fmt.Errorf("workflow runtime owner is required")
	}
	conditions := []predicate.WorkflowExecution{
		workflowexecution.IDEQ(runID),
		workflowexecution.StatusEQ(5),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflowexecution.TenantIDEQ(tenantID))
	}
	affected, err := r.data.db.WorkflowExecution.Update().
		Where(conditions...).
		SetStatus(1).
		SetRuntimeOwner(owner).
		SetRuntimeLeaseKind("resume").
		SetRuntimeLeaseExpiresAt(leaseUntil).
		Save(ctx)
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("workflow run %d is no longer resumable", runID)
	}
	return nil
}
