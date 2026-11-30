package workflow

import (
	"context"
	"crypto/sha256"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

type contextKey string

const runMetadataContextKey contextKey = "mindcore_workflow_run_metadata"
const nodeExecutionIdentityContextKey contextKey = "mindcore_workflow_node_execution_identity"

// RunMetadata carries execution identifiers to providers that need audit logs.
type RunMetadata struct {
	RunID      int64
	WorkflowID int64
	AgentID    int64
	// RuntimeOwner fences completion writes after a resume lease changes hands.
	RuntimeOwner string
	// Resuming distinguishes a checkpoint continuation from the initial run in
	// provider idempotency metadata and telemetry.
	Resuming bool
}

// NodeExecutionIdentity is the stable logical identity of one graph task.
// trpc-agent-go retries a task within the same invocation/step. Keeping this
// identity in context lets MindCore correlate node, tool and usage records
// without confusing a retry with a new loop iteration.
type NodeExecutionIdentity struct {
	InvocationID string
	NodeID       string
	GraphStep    int
	Attempt      int
	ExecutionKey string
}

func NewNodeExecutionIdentity(invocationID, nodeID string, graphStep int) NodeExecutionIdentity {
	return NodeExecutionIdentity{
		InvocationID: invocationID,
		NodeID:       nodeID,
		GraphStep:    graphStep,
		Attempt:      1,
		ExecutionKey: fmt.Sprintf("%s:%d:%s", invocationID, graphStep, nodeID),
	}
}

// IdempotencyKeyForNodeExecution returns an opaque, stable key for one logical
// graph task. It intentionally excludes the process owner and retry attempt so
// a resumed/retried task reaches the same upstream idempotency slot.
func IdempotencyKeyForNodeExecution(identity NodeExecutionIdentity) string {
	if identity.ExecutionKey == "" {
		return ""
	}
	digest := sha256.Sum256([]byte(identity.ExecutionKey))
	return fmt.Sprintf("mindcore-wf-%x", digest[:16])
}

func WithRunMetadata(ctx context.Context, meta RunMetadata) context.Context {
	return context.WithValue(ctx, runMetadataContextKey, meta)
}

func RunMetadataFromContext(ctx context.Context) (RunMetadata, bool) {
	meta, ok := ctx.Value(runMetadataContextKey).(RunMetadata)
	return meta, ok
}

func WithNodeExecutionIdentity(ctx context.Context, identity NodeExecutionIdentity) context.Context {
	ctx = context.WithValue(ctx, nodeExecutionIdentityContextKey, identity)
	runMetadata, _ := RunMetadataFromContext(ctx)
	return workflowruntime.WithCallMetadata(ctx, workflowruntime.CallMetadata{
		InvocationID:   identity.InvocationID,
		NodeID:         identity.NodeID,
		ExecutionKey:   identity.ExecutionKey,
		IdempotencyKey: IdempotencyKeyForNodeExecution(identity),
		GraphStep:      identity.GraphStep,
		Attempt:        identity.Attempt,
		Resuming:       runMetadata.Resuming,
	})
}

func NodeExecutionIdentityFromContext(ctx context.Context) (NodeExecutionIdentity, bool) {
	identity, ok := ctx.Value(nodeExecutionIdentityContextKey).(NodeExecutionIdentity)
	return identity, ok
}
