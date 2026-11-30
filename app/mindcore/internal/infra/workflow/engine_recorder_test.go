package workflow_test

import (
	"context"
	"sync"
	"testing"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"

	"github.com/go-kratos/kratos/v2/log"
)

type recordingRecorder struct {
	mu    sync.Mutex
	runID int64
	nodes []workflow.NodeRecord
}

func (r *recordingRecorder) BeginExecution(ctx context.Context, workflowID int64, version string, mode int32, inputJSON string, agentID int64) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.runID = 9001
	return r.runID, nil
}

func (r *recordingRecorder) RecordEvent(ctx context.Context, runID int64, rec workflow.RunEventRecord) error {
	return nil
}

func (r *recordingRecorder) RecordNode(ctx context.Context, runID int64, rec workflow.NodeRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nodes = append(r.nodes, rec)
	return nil
}

func (r *recordingRecorder) CompleteExecution(ctx context.Context, runID int64, status int32, outputJSON string, durationMs int64, failReason string) error {
	return nil
}

func (r *recordingRecorder) nodeCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.nodes)
}

// TestEngine_RecordsNodeExecutions verifies Phase 2 acceptance: node_execution rows are recorded via ExecutionRecorder.
func TestEngine_RecordsNodeExecutions(t *testing.T) {
	def := `{
		"nodes": [
			{"id":"s1","type":"start","data":{}},
			{"id":"a1","type":"variable_assign","data":{"assignments":[{"target_variable":"x","source":"literal","expression":"1"}]}},
			{"id":"e1","type":"end","data":{"output_variable":"x"}}
		],
		"edges": [
			{"source":"s1","target":"a1"},
			{"source":"a1","target":"e1"}
		]
	}`
	rec := &recordingRecorder{}
	eng := workflow.NewEngine(&external.Providers{}, rec, log.DefaultLogger)
	_, output, err := eng.RunWorkflow(context.Background(), 42, 0, def, `{}`, "test", 0, 0)
	if err != nil {
		t.Fatalf("RunWorkflow: %v", err)
	}
	if rec.nodeCount() < 3 {
		t.Fatalf("expected >=3 node records, got %d", rec.nodeCount())
	}
	if output == "" {
		t.Fatal("expected non-empty output")
	}
}
