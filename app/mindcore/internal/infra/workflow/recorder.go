package workflow

import (
	"context"
	"errors"
	"time"

	trpcgraph "trpc.group/trpc-go/trpc-agent-go/graph"
)

var ErrRunLeaseLost = errors.New("workflow run lease lost")

// NodeRecord captures a single node execution for persistence.
type NodeRecord struct {
	ExecutionKey string
	InvocationID string
	GraphStep    int
	NodeID       string
	NodeType     string
	NodeName     string
	Status       int32
	InputJSON    string
	OutputJSON   string
	ErrorInfo    string
	DurationMs   int64
}

// RunEventRecord is a workflow_run_event row for runtime event streaming.
type RunEventRecord struct {
	EventType   string
	NodeID      string
	NodeType    string
	DataJSON    string
	SequenceNum int64
}

// ExecutionRecorder persists workflow and node executions (Phase 1 minimum).
type ExecutionRecorder interface {
	BeginExecution(ctx context.Context, workflowID int64, mode int32, inputJSON string, agentID int64) (int64, error)
	RecordNode(ctx context.Context, runID int64, rec NodeRecord) error
	RecordEvent(ctx context.Context, runID int64, rec RunEventRecord) error
	CompleteExecution(ctx context.Context, runID int64, status int32, outputJSON string, durationMs int64, failReason string) error
}

// TRPCExecutionRecord is the immutable runtime envelope required to resume a
// graph from a durable checkpoint after the editable workflow asset changes.
type TRPCExecutionRecord struct {
	DefinitionSnapshot  string
	DefinitionHash      string
	RuntimeContextJSON  string
	LineageID           string
	CheckpointNamespace string
	RuntimeOwner        string
	Resuming            bool
}

// TRPCExecutionPreparer is the recorder extension used by the typed graph
// runtime to persist its immutable execution envelope.
type TRPCExecutionPreparer interface {
	PrepareTRPCExecution(ctx context.Context, runID int64, rec TRPCExecutionRecord) error
}

// RunControl coordinates a typed workflow run across MindCore replicas. The
// database-backed lease is authoritative; notifications only reduce pause
// latency and may be lost without affecting correctness.
type RunControl interface {
	Activate(ctx context.Context, runID int64, owner, leaseKind string, leaseUntil time.Time) (pauseRequested bool, err error)
	Heartbeat(ctx context.Context, runID int64, owner string, leaseUntil time.Time) (pauseRequested bool, err error)
	Deactivate(ctx context.Context, runID int64, owner string) error
	WatchPause(runID int64) (<-chan struct{}, func())
	NotifyPause(runID int64) error
}

// IsInterrupted reports whether a typed graph stopped at a resumable trpc
// interrupt checkpoint.
func IsInterrupted(err error) bool {
	_, ok := trpcgraph.GetInterruptError(err)
	return ok
}
