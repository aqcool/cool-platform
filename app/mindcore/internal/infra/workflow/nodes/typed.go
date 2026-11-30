package nodes

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// TypedInvocation is the native Component node contract. Inputs are already
// resolved from stable graph State references; executors must not look them up
// again through a workflow-wide string variable namespace.
type TypedInvocation struct {
	Inputs        map[string][]graph.IRResolvedInput
	OutputPorts   []graph.OutputPort
	SeededOutputs map[string]any
	Runtime       TypedRuntimeContext
}

// TypedRuntimeContext is the explicit, engine-owned metadata available to a
// typed node. It intentionally does not expose the workflow's arbitrary
// string-keyed variable map.
type TypedRuntimeContext struct {
	AgentPrompt    string
	ToolsJSON      string
	KnowledgeJSON  string
	DatabasesJSON  string
	SkillsJSON     string
	WorkflowsJSON  string
	SessionAppName string
	SessionUserID  string
	SessionID      string
	AgentID        int64
	WorkflowID     int64
	ExecutionID    int64
}

// TypedExecutionResult addresses node outputs by immutable output port ID.
// Result carries control routing or the terminal workflow response.
type TypedExecutionResult struct {
	Result     *Result
	PortValues map[string]any
}

// TypedExecutor is the only node execution contract exposed to GraphAgent.
type TypedExecutor interface {
	ExecuteTyped(ctx context.Context, node *graph.Node, invocation TypedInvocation, deps *Deps) (*TypedExecutionResult, error)
}

func typedSingleInput(invocation TypedInvocation, field string) (graph.IRResolvedInput, error) {
	values := invocation.Inputs[field]
	if len(values) != 1 {
		return graph.IRResolvedInput{}, fmt.Errorf("field %s requires exactly one resolved input, got %d", field, len(values))
	}
	return values[0], nil
}

func typedOutput(invocation TypedInvocation, index int, value any) (map[string]any, error) {
	if index < 0 || index >= len(invocation.OutputPorts) {
		return nil, fmt.Errorf("output index %d is not declared", index)
	}
	return map[string]any{invocation.OutputPorts[index].ID: value}, nil
}

func typedString(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	encoded, err := json.Marshal(value)
	if err == nil {
		return string(encoded)
	}
	return fmt.Sprint(value)
}
