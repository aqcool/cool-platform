package nodes

import (
	"context"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

// TextProcessorExecutor applies text transformations inside the workflow runtime.
type TextProcessorExecutor struct{}

func (TextProcessorExecutor) ExecuteTyped(_ context.Context, node *graph.Node, invocation TypedInvocation, _ *Deps) (*TypedExecutionResult, error) {
	op := workflowruntime.DataString(node.Data, "operation")
	if op == "" {
		op = "concat"
	}
	var value any
	switch op {
	case "concat", "join", "template":
		template := workflowruntime.DataString(node.Data, "template")
		if template != "" {
			// The bridge already rendered structured template segments directly
			// from typed State; no variable namespace lookup is needed here.
			value = template
			break
		}
		if op == "template" {
			return nil, fmt.Errorf("text_processor node %s template is empty", node.ID)
		}
		inputs := invocation.Inputs["input_variables"]
		if len(inputs) == 0 {
			return nil, fmt.Errorf("text_processor node %s has no resolved text inputs", node.ID)
		}
		parts := make([]string, 0, len(inputs))
		for _, input := range inputs {
			parts = append(parts, typedString(input.Value))
		}
		separator := workflowruntime.DataString(node.Data, "separator")
		if separator == "" {
			separator = "\n"
		}
		value = strings.Join(parts, separator)
	case "split":
		input, err := typedSingleInput(invocation, "input_variable")
		if err != nil {
			return nil, fmt.Errorf("text_processor node %s: %w", node.ID, err)
		}
		separator := workflowruntime.DataString(node.Data, "separator")
		if separator == "" {
			separator = "\n"
		}
		value = strings.Split(typedString(input.Value), separator)
	case "replace":
		input, err := typedSingleInput(invocation, "input_variable")
		if err != nil {
			return nil, fmt.Errorf("text_processor node %s: %w", node.ID, err)
		}
		search := workflowruntime.DataString(node.Data, "search")
		if search == "" {
			return nil, fmt.Errorf("text_processor node %s replace requires search", node.ID)
		}
		value = strings.ReplaceAll(
			typedString(input.Value),
			search,
			workflowruntime.DataString(node.Data, "replacement"),
		)
	default:
		return nil, fmt.Errorf("text_processor node %s unsupported operation %q", node.ID, op)
	}
	outputs, err := typedOutput(invocation, 0, value)
	if err != nil {
		return nil, fmt.Errorf("text_processor node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}

func firstTextInputVariable(data map[string]any) string {
	if value := workflowruntime.DataString(data, "input_variable"); value != "" {
		return value
	}
	if names, ok := data["input_variables"].([]any); ok && len(names) > 0 {
		return fmt.Sprint(names[0])
	}
	if names, ok := data["input_variables"].([]string); ok && len(names) > 0 {
		return names[0]
	}
	return ""
}
