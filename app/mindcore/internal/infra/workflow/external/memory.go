package external

import "context"

// Memory loads agent-scoped variables for workflow execution.
type Memory interface {
	LoadMemory(ctx context.Context, agentID int64) (map[string]string, error)
}
