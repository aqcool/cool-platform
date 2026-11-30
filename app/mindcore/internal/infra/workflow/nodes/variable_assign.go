package nodes

import (
	"context"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// VariableAssignExecutor copies or evaluates variable assignments.
type VariableAssignExecutor struct{}

func (VariableAssignExecutor) ExecuteTyped(_ context.Context, node *graph.Node, invocation TypedInvocation, _ *Deps) (*TypedExecutionResult, error) {
	assignments, ok := node.Data["assignments"].([]any)
	if !ok || len(assignments) == 0 {
		return nil, fmt.Errorf("variable_assign node %s missing assignments", node.ID)
	}
	portValues := make(map[string]any, len(invocation.OutputPorts))
	outputIndex := 0
	for index, raw := range assignments {
		assignment, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("variable_assign node %s assignment %d is invalid", node.ID, index+1)
		}
		target := firstNonEmpty(
			fmt.Sprint(assignment["target_variable"]),
			fmt.Sprint(assignment["variable"]),
		)
		if target == "" {
			continue
		}
		if outputIndex >= len(invocation.OutputPorts) {
			return nil, fmt.Errorf("variable_assign node %s target %s has no declared output port", node.ID, target)
		}

		var value any
		switch {
		case assignmentText(assignment, "expression") != "":
			// Structured template references were rendered from typed State by
			// the bridge before entering the executor.
			value = assignmentText(assignment, "expression")
		case assignment["value"] != nil:
			value = assignment["value"]
		case assignmentText(assignment, "source_variable") != "":
			assignmentID := assignmentText(assignment, "id")
			if assignmentID == "" {
				assignmentID = fmt.Sprint(index)
			}
			field := fmt.Sprintf("assignments.%s.source_variable", assignmentID)
			input, err := typedSingleInput(invocation, field)
			if err != nil {
				return nil, fmt.Errorf("variable_assign node %s target %s: %w", node.ID, target, err)
			}
			value = input.Value
		default:
			return nil, fmt.Errorf("variable_assign node %s target %s has no value source", node.ID, target)
		}
		portValues[invocation.OutputPorts[outputIndex].ID] = value
		outputIndex++
	}
	if outputIndex != len(invocation.OutputPorts) {
		return nil, fmt.Errorf("variable_assign node %s produced %d outputs, declared %d", node.ID, outputIndex, len(invocation.OutputPorts))
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: portValues}, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" && v != "<nil>" {
			return v
		}
	}
	return ""
}

func assignmentText(data map[string]any, key string) string {
	if data[key] == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(data[key]))
}
