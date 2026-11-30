package nodes

import (
	"context"
	"encoding/json"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// InputExecutor maps input node variables into the execution context.
type InputExecutor struct{}

func (InputExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if vars, ok := node.Data["input_variables"].([]any); ok {
		for _, item := range vars {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			name, _ := m["name"].(string)
			if name == "" {
				continue
			}
			if _, exists := execCtx.Get(name); exists {
				continue
			}
			if src, _ := m["default"].(string); src != "" {
				execCtx.Set(name, execCtx.Substitute(src))
			}
		}
	}
	return &Result{}, nil
}

// OutputExecutor behaves like end: produces workflow output JSON.
type OutputExecutor struct{}

func (OutputExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	out := make(map[string]any)
	if vars, ok := node.Data["output_variables"].([]any); ok {
		for _, item := range vars {
			name, _ := item.(string)
			if name == "" {
				if m, ok := item.(map[string]any); ok {
					name, _ = m["name"].(string)
				}
			}
			if name == "" {
				continue
			}
			if v, ok := execCtx.Get(name); ok {
				out[name] = v
			} else {
				out[name] = execCtx.GetString(name)
			}
		}
	}
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar != "" {
		if v, ok := execCtx.Get(outVar); ok {
			out[outVar] = v
		} else {
			out[outVar] = execCtx.GetString(outVar)
		}
	}
	if len(out) == 0 {
		out = execCtx.Snapshot()
	}
	b, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	return &Result{OutputJSON: string(b)}, nil
}
