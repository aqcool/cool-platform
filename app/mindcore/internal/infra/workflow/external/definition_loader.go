package external

import "context"

// DefinitionLoader loads workflow canvas/definition JSON by workflow id and version.
type DefinitionLoader interface {
	LoadDefinition(ctx context.Context, workflowID int64, version int) (string, error)
}
