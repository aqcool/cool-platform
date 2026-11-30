package nodes

import (
	"context"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// DatabaseExecutor queries Cool table-type databases (records_json).
type DatabaseExecutor struct{}

func (DatabaseExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.Providers == nil || deps.Providers.Database == nil {
		return nil, fmt.Errorf("database node %s: Database provider not configured", node.ID)
	}
	dbID, ok := execute.DataInt64(node.Data, "database_id")
	if !ok || dbID == 0 {
		dbID, ok = execute.DataInt64(node.Data, "databaseId")
	}
	if !ok || dbID == 0 {
		return nil, fmt.Errorf("database node %s missing database_id", node.ID)
	}
	op := execute.DataString(node.Data, "operation")
	if op == "" {
		op = "query"
	}
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		outVar = "database_result"
	}
	filter := execCtx.Substitute(execute.DataString(node.Data, "filter"))
	limit := 50
	if l, ok := node.Data["limit"].(float64); ok && l > 0 {
		limit = int(l)
	}
	rows, err := deps.Providers.Database.QueryRecords(ctx, dbID, op, filter, limit)
	if err != nil {
		return nil, err
	}
	execCtx.Set(outVar, rows)
	return &Result{}, nil
}
