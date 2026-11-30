package nodes

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

// EndExecutor produces the workflow output JSON from output_variable.
type EndExecutor struct{}

// ExecuteTyped returns the explicitly bound value. output_variable is only the
// public response key in this path.
func (EndExecutor) ExecuteTyped(_ context.Context, node *graph.Node, invocation TypedInvocation, _ *Deps) (*TypedExecutionResult, error) {
	resolved, err := typedSingleInput(invocation, "output_variable")
	if err != nil {
		return nil, fmt.Errorf("end node %s: %w", node.ID, err)
	}
	outputKey := workflowruntime.DataString(node.Data, "output_variable")
	if outputKey == "" {
		return nil, fmt.Errorf("end node %s missing output key", node.ID)
	}
	encoded, err := json.Marshal(map[string]any{outputKey: resolved.Value})
	if err != nil {
		return nil, err
	}
	portValues, err := typedOutput(invocation, 0, resolved.Value)
	if err != nil {
		return nil, fmt.Errorf("end node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{Result: &Result{OutputJSON: string(encoded)}, PortValues: portValues}, nil
}
