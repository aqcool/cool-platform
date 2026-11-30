package nodes

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// JSONStringifyExecutor serializes a variable to JSON string.
type JSONStringifyExecutor struct{}

func (JSONStringifyExecutor) ExecuteTyped(_ context.Context, node *graph.Node, invocation TypedInvocation, _ *Deps) (*TypedExecutionResult, error) {
	resolved, err := typedSingleInput(invocation, "input_variable")
	if err != nil {
		return nil, fmt.Errorf("json_stringify node %s: %w", node.ID, err)
	}
	encoded, err := json.Marshal(resolved.Value)
	if err != nil {
		return nil, err
	}
	outputs, err := typedOutput(invocation, 0, string(encoded))
	if err != nil {
		return nil, fmt.Errorf("json_stringify node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}

// JSONParserExecutor parses a JSON string into a variable.
type JSONParserExecutor struct{}

func (JSONParserExecutor) ExecuteTyped(_ context.Context, node *graph.Node, invocation TypedInvocation, _ *Deps) (*TypedExecutionResult, error) {
	resolved, err := typedSingleInput(invocation, "input_variable")
	if err != nil {
		return nil, fmt.Errorf("json_parser node %s: %w", node.ID, err)
	}
	var parsed any
	if err := json.Unmarshal([]byte(typedString(resolved.Value)), &parsed); err != nil {
		return nil, fmt.Errorf("json_parser: invalid JSON: %w", err)
	}
	outputs, err := typedOutput(invocation, 0, parsed)
	if err != nil {
		return nil, fmt.Errorf("json_parser node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}
