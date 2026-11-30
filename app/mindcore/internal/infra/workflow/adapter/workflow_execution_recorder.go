package adapter

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/nodeexecution"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflowexecution"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/pkg/authn"

	"log/slog"

	"github.com/yitter/idgenerator-go/idgen"
)

// executionRecorder persists workflow_execution and node_execution rows.
type executionRecorder struct {
	db       *ent.Client
	tenantID TenantIDFromContext
	log      *slog.Logger
}

var _ workflow.ExecutionRecorder = (*executionRecorder)(nil)

func (r *executionRecorder) BeginExecution(ctx context.Context, workflowID int64, mode int32, inputJSON string, agentID int64) (int64, error) {
	tenantID := r.tenantID(ctx)
	claims, _ := authn.FromContext(ctx)
	operatorID := claims.UserID

	id := idgen.NextId()
	create := r.db.WorkflowExecution.Create().
		SetID(id).
		SetWorkflowID(workflowID).
		SetMode(mode).
		SetOperatorID(operatorID).
		SetStatus(1).
		SetInput(inputJSON).
		SetTenantID(tenantID).
		SetSyncPattern(1)
	if agentID > 0 {
		create.SetAgentID(agentID)
	}
	_, err := create.Save(ctx)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *executionRecorder) PrepareTRPCExecution(
	ctx context.Context,
	runID int64,
	rec workflow.TRPCExecutionRecord,
) error {
	tenantID := r.tenantID(ctx)
	conditions := []predicate.WorkflowExecution{
		workflowexecution.IDEQ(runID),
		workflowexecution.TenantIDEQ(tenantID),
	}
	if rec.Resuming {
		conditions = append(conditions, workflowexecution.RuntimeOwnerEQ(rec.RuntimeOwner))
	} else {
		conditions = append(conditions, workflowexecution.Or(
			workflowexecution.RuntimeOwnerEQ(""),
			workflowexecution.RuntimeOwnerEQ(rec.RuntimeOwner),
		))
	}
	update := r.db.WorkflowExecution.Update().Where(conditions...).
		SetStatus(1).
		SetRuntimeEngine("trpc_graph").
		SetDefinitionHash(rec.DefinitionHash).
		SetDefinitionSnapshot(rec.DefinitionSnapshot).
		SetRuntimeContext(rec.RuntimeContextJSON).
		SetCheckpointLineageID(rec.LineageID).
		SetCheckpointNamespace(rec.CheckpointNamespace).
		SetRuntimeOwner(rec.RuntimeOwner).
		SetUpdatedAt(time.Now())
	if rec.Resuming {
		update.ClearFailReason().ClearErrorCode().ClearOutput()
	}
	affected, err := update.Save(ctx)
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("workflow run %d not found", runID)
	}
	return nil
}

func (r *executionRecorder) RecordEvent(ctx context.Context, runID int64, rec workflow.RunEventRecord) error {
	tenantID := r.tenantID(ctx)
	_, err := r.db.WorkflowRunEvent.Create().
		SetID(idgen.NextId()).
		SetRunID(runID).
		SetEventType(rec.EventType).
		SetNodeID(rec.NodeID).
		SetNodeType(rec.NodeType).
		SetDataJSON(rec.DataJSON).
		SetSequenceNumber(rec.SequenceNum).
		SetTenantID(tenantID).
		Save(ctx)
	return err
}

func (r *executionRecorder) RecordNode(ctx context.Context, runID int64, rec workflow.NodeRecord) error {
	tenantID := r.tenantID(ctx)
	id := idgen.NextId()
	executionKey := strings.TrimSpace(rec.ExecutionKey)
	if executionKey == "" {
		return fmt.Errorf("node execution %s is missing graph execution key", rec.NodeID)
	}
	updateExisting := func() (bool, error) {
		existing, err := r.db.NodeExecution.Query().Where(
			nodeexecution.TenantIDEQ(tenantID),
			nodeexecution.ExecuteIDEQ(runID),
			nodeexecution.ExecutionKeyEQ(executionKey),
		).Only(ctx)
		if ent.IsNotFound(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		_, err = r.db.NodeExecution.UpdateOne(existing).
			SetInvocationID(rec.InvocationID).
			SetGraphStep(rec.GraphStep).
			SetNodeID(rec.NodeID).
			SetNodeName(rec.NodeName).
			SetNodeType(rec.NodeType).
			SetStatus(rec.Status).
			SetInput(rec.InputJSON).
			SetOutput(rec.OutputJSON).
			SetErrorInfo(rec.ErrorInfo).
			SetDuration(rec.DurationMs).
			SetUpdatedAt(time.Now()).
			Save(ctx)
		return true, err
	}
	if updated, err := updateExisting(); updated || err != nil {
		return err
	}
	_, err := r.db.NodeExecution.Create().
		SetID(id).
		SetExecuteID(runID).
		SetExecutionKey(executionKey).
		SetInvocationID(rec.InvocationID).
		SetGraphStep(rec.GraphStep).
		SetNodeID(rec.NodeID).
		SetNodeName(rec.NodeName).
		SetNodeType(rec.NodeType).
		SetStatus(rec.Status).
		SetInput(rec.InputJSON).
		SetOutput(rec.OutputJSON).
		SetErrorInfo(rec.ErrorInfo).
		SetDuration(rec.DurationMs).
		SetTenantID(tenantID).
		Save(ctx)
	if ent.IsConstraintError(err) {
		// A duplicate callback may race the initial insert. Resolve it to the
		// same logical row instead of surfacing a false workflow failure.
		_, retryErr := updateExisting()
		return retryErr
	}
	return err
}

func (r *executionRecorder) CompleteExecution(ctx context.Context, runID int64, status int32, outputJSON string, durationMs int64, failReason string) error {
	tenantID := r.tenantID(ctx)
	conditions := []predicate.WorkflowExecution{
		workflowexecution.IDEQ(runID),
		workflowexecution.TenantIDEQ(tenantID),
	}
	if metadata, ok := workflow.RunMetadataFromContext(ctx); ok && metadata.RuntimeOwner != "" {
		conditions = append(conditions, workflowexecution.Or(
			workflowexecution.RuntimeOwnerEQ(metadata.RuntimeOwner),
			workflowexecution.And(
				workflowexecution.RuntimeOwnerEQ(""),
				workflowexecution.RuntimeEngineNEQ("trpc_graph"),
			),
		))
	}
	upd := r.db.WorkflowExecution.Update().Where(conditions...).
		SetStatus(status).
		AddDuration(durationMs).
		SetUpdatedAt(time.Now()).
		ClearControlRequestedAt().
		ClearRuntimeLeaseExpiresAt().
		SetControlAction("").
		SetRuntimeOwner("").
		SetRuntimeLeaseKind("")
	if outputJSON != "" {
		upd.SetOutput(outputJSON)
	}
	if failReason != "" {
		upd.SetFailReason(failReason)
	}
	affected, err := upd.Save(ctx)
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("workflow run %d not found or runtime lease changed", runID)
	}
	return nil
}

var (
	_ = nodeexecution.Table
	_ = workflowexecution.Table
)
