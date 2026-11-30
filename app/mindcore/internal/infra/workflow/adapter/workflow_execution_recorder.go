package adapter

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/nodeexecution"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflowexecution"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/pkg/auth"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

// executionRecorder persists workflow_execution and node_execution rows.
type executionRecorder struct {
	db       *ent.Client
	tenantID TenantIDFromContext
	log      *log.Helper
}

var _ workflow.ExecutionRecorder = (*executionRecorder)(nil)

func (r *executionRecorder) BeginExecution(ctx context.Context, workflowID int64, version string, mode int32, inputJSON string, agentID int64) (int64, error) {
	tenantID := r.tenantID(ctx)
	operatorID := auth.GetUserID(ctx)

	id := idgen.NextId()
	create := r.db.WorkflowExecution.Create().
		SetID(id).
		SetWorkflowID(workflowID).
		SetVersion(version).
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
	_, err := r.db.NodeExecution.Create().
		SetID(idgen.NextId()).
		SetExecuteID(runID).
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
	return err
}

func (r *executionRecorder) CompleteExecution(ctx context.Context, runID int64, status int32, outputJSON string, durationMs int64, failReason string) error {
	upd := r.db.WorkflowExecution.UpdateOneID(runID).
		SetStatus(status).
		SetDuration(durationMs).
		SetUpdatedAt(time.Now())
	if outputJSON != "" {
		upd.SetOutput(outputJSON)
	}
	if failReason != "" {
		upd.SetFailReason(failReason)
	}
	_, err := upd.Save(ctx)
	return err
}

var (
	_ = nodeexecution.Table
	_ = workflowexecution.Table
)
