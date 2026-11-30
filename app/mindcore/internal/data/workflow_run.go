package data

import (
	"context"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/nodeexecution"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflowexecution"
)

type workflowRunRepo struct {
	data *Data
}

// NewWorkflowRunRepo creates a WorkflowRunRepo instance.
func NewWorkflowRunRepo(data *Data) *workflowRunRepo {
	return &workflowRunRepo{data: data}
}

func (r *workflowRunRepo) FindExecutionByID(ctx context.Context, runID int64) (*ent.WorkflowExecution, error) {
	exec, err := r.data.db.WorkflowExecution.Query().
		Where(workflowexecution.IDEQ(runID)).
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
	return r.data.db.NodeExecution.Query().
		Where(nodeexecution.ExecuteIDEQ(runID)).
		Order(ent.Asc(nodeexecution.FieldCreatedAt)).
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
	_, err = r.data.db.WorkflowExecution.UpdateOneID(runID).
		SetStatus(4).
		Save(ctx)
	return err
}
