package nodes

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// JSONStringifyExecutor serializes a variable to JSON string.
type JSONStringifyExecutor struct{}

func (JSONStringifyExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	inVar := execute.DataString(node.Data, "input_variable")
	outVar := execute.DataString(node.Data, "output_variable")
	if inVar == "" || outVar == "" {
		return nil, fmt.Errorf("json_stringify node %s missing input_variable or output_variable", node.ID)
	}
	v, ok := execCtx.Get(inVar)
	if !ok {
		execCtx.Set(outVar, "null")
		return &Result{}, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	execCtx.Set(outVar, string(b))
	return &Result{}, nil
}

// JSONParserExecutor parses a JSON string into a variable.
type JSONParserExecutor struct{}

func (JSONParserExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	inVar := execute.DataString(node.Data, "input_variable")
	outVar := execute.DataString(node.Data, "output_variable")
	if inVar == "" || outVar == "" {
		return nil, fmt.Errorf("json_parser node %s missing input_variable or output_variable", node.ID)
	}
	raw := execCtx.GetString(inVar)
	var parsed any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil, fmt.Errorf("json_parser: invalid JSON: %w", err)
	}
	execCtx.Set(outVar, parsed)
	return &Result{}, nil
}
