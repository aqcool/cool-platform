package external

import "context"

// SubWorkflow runs a nested workflow and returns its output JSON.
type SubWorkflow interface {
	RunSubWorkflow(ctx context.Context, workflowID int64, inputJSON string) (string, error)
}

type workflowToolContextKey struct{}

// WorkflowToolContext carries the parent Agent runtime into a Workflow Tool.
// The child still receives its own WorkflowExecution, but keeps the parent
// Agent and trpc session variables for tenant-safe execution and trace links.
type WorkflowToolContext struct {
	AgentID int64
	Runtime map[string]any
}

func WithWorkflowToolContext(ctx context.Context, value WorkflowToolContext) context.Context {
	return context.WithValue(ctx, workflowToolContextKey{}, value)
}

func WorkflowToolContextFromContext(ctx context.Context) (WorkflowToolContext, bool) {
	value, ok := ctx.Value(workflowToolContextKey{}).(WorkflowToolContext)
	return value, ok
}

// SubWorkflowDefinitionResolver exposes a tenant-scoped workflow definition
// to the typed graph compiler. Typed workflows use this separate contract so
// a sub_workflow node can become a real trpc GraphAgent subgraph instead of
// starting an unrelated nested business run at execution time.
type SubWorkflowDefinitionResolver interface {
	ResolveSubWorkflowDefinition(ctx context.Context, workflowID int64) (string, error)
}
