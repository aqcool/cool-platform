package nodes

import (
	"context"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// VariableAggregatorExecutor merges multiple variables into one output (Coze VariableAggregator subset).
type VariableAggregatorExecutor struct{}

func (VariableAggregatorExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		outVar = "aggregated"
	}
	merged := make(map[string]any)
	if names, ok := node.Data["variables"].([]any); ok {
		for _, item := range names {
			name := fmt.Sprint(item)
			if name == "" {
				continue
			}
			if v, ok := execCtx.Get(name); ok {
				merged[name] = v
			} else {
				merged[name] = execCtx.GetString(name)
			}
		}
	}
	execCtx.Set(outVar, merged)
	return &Result{}, nil
}
