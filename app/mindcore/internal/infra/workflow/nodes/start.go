package nodes

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// StartExecutor maps start node variable config onto the execution context.
type StartExecutor struct{}

func (StartExecutor) ExecuteTyped(_ context.Context, node *graph.Node, invocation TypedInvocation, _ *Deps) (*TypedExecutionResult, error) {
	defaults := startVariableDefaults(node)
	outputs := make(map[string]any, len(invocation.OutputPorts))
	for _, port := range invocation.OutputPorts {
		if value, exists := invocation.SeededOutputs[port.ID]; exists {
			outputs[port.ID] = value
			continue
		}
		if value, exists := defaults[port.DisplayName]; exists {
			outputs[port.ID] = value
			continue
		}
		outputs[port.ID] = nil
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}

func startVariableDefaults(node *graph.Node) map[string]any {
	defaults := map[string]any{}
	if node == nil {
		return defaults
	}
	variables, _ := node.Data["variables"].([]any)
	for _, raw := range variables {
		variable, _ := raw.(map[string]any)
		name, _ := variable["name"].(string)
		if name == "" {
			continue
		}
		if value, exists := variable["default"]; exists && value != nil {
			defaults[name] = value
			continue
		}
		if value, exists := variable["source"]; exists && value != nil {
			defaults[name] = value
		}
	}
	return defaults
}
