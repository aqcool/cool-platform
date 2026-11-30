package nodes

import (
	"context"
	"encoding/json"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// EndExecutor produces the workflow output JSON from output_variable.
type EndExecutor struct{}

func (EndExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	outVar := execute.DataString(node.Data, "output_variable")
	output := make(map[string]any)
	if outVar != "" {
		if v, ok := execCtx.Get(outVar); ok {
			output[outVar] = v
		} else {
			output[outVar] = execCtx.GetString(outVar)
		}
	} else {
		output = execCtx.Snapshot()
	}
	b, err := json.Marshal(output)
	if err != nil {
		return nil, err
	}
	return &Result{OutputJSON: string(b)}, nil
}
