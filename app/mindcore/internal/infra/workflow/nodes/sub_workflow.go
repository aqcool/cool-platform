package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

const maxSubWorkflowDepth = 8

type subWorkflowDepthKey struct{}

// SubWorkflowExecutor runs another workflow definition via SubWorkflowRunner.
type SubWorkflowExecutor struct{}

func (SubWorkflowExecutor) ExecuteTyped(ctx context.Context, node *graph.Node, invocation TypedInvocation, deps *Deps) (*TypedExecutionResult, error) {
	if deps == nil || deps.Providers == nil || deps.Providers.SubWorkflow == nil {
		return nil, fmt.Errorf("sub_workflow node %s: SubWorkflow provider not configured", node.ID)
	}
	depth, _ := ctx.Value(subWorkflowDepthKey{}).(int)
	if depth >= maxSubWorkflowDepth {
		return nil, fmt.Errorf("sub_workflow node %s: max nesting depth %d exceeded", node.ID, maxSubWorkflowDepth)
	}
	childCtx := context.WithValue(ctx, subWorkflowDepthKey{}, depth+1)
	workflowID, ok := workflowruntime.DataInt64(node.Data, "workflow_id")
	if !ok || workflowID == 0 {
		return nil, fmt.Errorf("sub_workflow node %s missing workflow_id", node.ID)
	}

	inputMapping, _, err := workflowVariableMapping(node.Data["input_variables"])
	if err != nil {
		return nil, fmt.Errorf("sub_workflow node %s invalid input_variables: %w", node.ID, err)
	}
	input := make(map[string]any, len(inputMapping))
	for target := range inputMapping {
		resolved, resolveErr := typedSingleInput(invocation, "input_variables."+target)
		if resolveErr != nil {
			return nil, fmt.Errorf("sub_workflow node %s input %s: %w", node.ID, target, resolveErr)
		}
		input[target] = resolved.Value
	}
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	outputJSON, err := deps.Providers.SubWorkflow.RunSubWorkflow(childCtx, workflowID, string(inputJSON))
	if err != nil {
		return nil, err
	}

	outputMapping, _, err := workflowVariableMapping(node.Data["output_variables"])
	if err != nil {
		return nil, fmt.Errorf("sub_workflow node %s invalid output_variables: %w", node.ID, err)
	}
	var output map[string]any
	parsed := json.Unmarshal([]byte(outputJSON), &output) == nil
	portValues := make(map[string]any, len(invocation.OutputPorts))
	for _, port := range invocation.OutputPorts {
		source := port.DisplayName
		if mapped, exists := outputMapping[port.DisplayName]; exists {
			source = strings.TrimSpace(fmt.Sprint(mapped))
		}
		if parsed {
			value, exists := output[source]
			if !exists {
				return nil, fmt.Errorf("sub_workflow node %s output %s is missing source %q", node.ID, port.DisplayName, source)
			}
			portValues[port.ID] = value
			continue
		}
		if len(invocation.OutputPorts) != 1 {
			return nil, fmt.Errorf("sub_workflow node %s returned non-object output for %d declared ports", node.ID, len(invocation.OutputPorts))
		}
		portValues[port.ID] = outputJSON
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: portValues}, nil
}

func workflowVariableMapping(raw any) (map[string]any, bool, error) {
	if raw == nil {
		return nil, false, nil
	}
	switch value := raw.(type) {
	case map[string]any:
		if len(value) == 0 {
			return nil, false, nil
		}
		return value, true, nil
	case map[string]string:
		if len(value) == 0 {
			return nil, false, nil
		}
		out := make(map[string]any, len(value))
		for k, v := range value {
			out[k] = v
		}
		return out, true, nil
	case string:
		text := strings.TrimSpace(value)
		if text == "" || text == "{}" {
			return nil, false, nil
		}
		var out map[string]any
		if err := json.Unmarshal([]byte(text), &out); err != nil {
			return nil, false, err
		}
		if len(out) == 0 {
			return nil, false, nil
		}
		return out, true, nil
	default:
		return nil, false, fmt.Errorf("expected object or JSON string, got %T", raw)
	}
}
