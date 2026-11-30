package nodes

import (
	"context"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

// DatabaseExecutor queries Cool table-type databases (records_json).
type DatabaseExecutor struct{}

func (DatabaseExecutor) ExecuteTyped(ctx context.Context, node *graph.Node, invocation TypedInvocation, deps *Deps) (*TypedExecutionResult, error) {
	if deps.Providers == nil || deps.Providers.Database == nil {
		return nil, fmt.Errorf("database node %s: Database provider not configured", node.ID)
	}
	dbID, ok := workflowruntime.DataInt64(node.Data, "database_id")
	if !ok || dbID == 0 {
		dbID, ok = workflowruntime.DataInt64(node.Data, "databaseId")
	}
	if !ok || dbID == 0 {
		return nil, fmt.Errorf("database node %s missing database_id", node.ID)
	}
	operation := workflowruntime.DataString(node.Data, "operation")
	if operation == "" {
		operation = "query"
	}
	limit := 50
	if configured := intFromData(node.Data, "limit"); configured > 0 {
		limit = configured
	}
	if deps.Stream != nil {
		deps.Stream("database.started", "", node.ID, map[string]any{"tool_name": "database", "database_id": dbID, "operation": operation, "limit": limit})
	}
	rows, err := deps.Providers.Database.QueryRecords(
		ctx,
		dbID,
		operation,
		workflowruntime.DataString(node.Data, "filter"),
		limit,
	)
	if err != nil {
		return nil, err
	}
	if deps.Stream != nil {
		deps.Stream("database.completed", "", node.ID, map[string]any{"tool_name": "database", "database_id": dbID, "operation": operation, "count": len(rows), "output": rows})
	}
	outputs, err := typedOutput(invocation, 0, rows)
	if err != nil {
		return nil, fmt.Errorf("database node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}
