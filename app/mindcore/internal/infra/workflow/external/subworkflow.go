package external

import "context"

// SubWorkflow runs a nested workflow and returns its output JSON.
type SubWorkflow interface {
	RunSubWorkflow(ctx context.Context, workflowID int64, version int, inputJSON string) (string, error)
}
