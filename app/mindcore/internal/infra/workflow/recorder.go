package workflow

import "context"

// NodeRecord captures a single node execution for persistence.
type NodeRecord struct {
	NodeID     string
	NodeType   string
	NodeName   string
	Status     int32
	InputJSON  string
	OutputJSON string
	ErrorInfo  string
	DurationMs int64
}

// RunEventRecord is a workflow_run_event row for RunPanel streaming.
type RunEventRecord struct {
	EventType   string
	NodeID      string
	NodeType    string
	DataJSON    string
	SequenceNum int64
}

// ExecutionRecorder persists workflow and node executions (Phase 1 minimum).
type ExecutionRecorder interface {
	BeginExecution(ctx context.Context, workflowID int64, version string, mode int32, inputJSON string, agentID int64) (int64, error)
	RecordNode(ctx context.Context, runID int64, rec NodeRecord) error
	RecordEvent(ctx context.Context, runID int64, rec RunEventRecord) error
	CompleteExecution(ctx context.Context, runID int64, status int32, outputJSON string, durationMs int64, failReason string) error
}
