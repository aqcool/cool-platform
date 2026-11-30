package nodes

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// SubWorkflowExecutor runs another workflow definition via SubWorkflowRunner.
type SubWorkflowExecutor struct{}

func (SubWorkflowExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.Providers == nil || deps.Providers.SubWorkflow == nil {
		return nil, fmt.Errorf("sub_workflow node %s: SubWorkflow provider not configured", node.ID)
	}
	workflowID, ok := execute.DataInt64(node.Data, "workflow_id")
	if !ok || workflowID == 0 {
		return nil, fmt.Errorf("sub_workflow node %s missing workflow_id", node.ID)
	}
	version := 0
	if v, ok := node.Data["version"].(float64); ok {
		version = int(v)
	}

	input := map[string]any{}
	if mapping, ok := node.Data["input_variables"].(map[string]any); ok {
		for target, src := range mapping {
			srcKey := fmt.Sprint(src)
			if val, ok := execCtx.Get(srcKey); ok {
				input[target] = val
			} else {
				input[target] = execCtx.GetString(srcKey)
			}
		}
	} else {
		input = execCtx.Snapshot()
	}
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}

	outputJSON, err := deps.Providers.SubWorkflow.RunSubWorkflow(ctx, workflowID, version, string(inputJSON))
	if err != nil {
		return nil, err
	}
	var output map[string]any
	if err := json.Unmarshal([]byte(outputJSON), &output); err != nil {
		execCtx.Set("sub_workflow_output", outputJSON)
		return &Result{}, nil
	}
	if mapping, ok := node.Data["output_variables"].(map[string]any); ok {
		for target, src := range mapping {
			srcKey := fmt.Sprint(src)
			if v, ok := output[srcKey]; ok {
				execCtx.Set(fmt.Sprint(target), v)
			}
		}
	} else {
		for k, v := range output {
			execCtx.Set(k, v)
		}
	}
	return &Result{}, nil
}
