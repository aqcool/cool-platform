package nodes

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// StartExecutor maps start node variable config onto the execution context.
type StartExecutor struct{}

func (StartExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if vars, ok := node.Data["variables"].([]any); ok {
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
			src, _ := m["default"].(string)
			if src == "" {
				src, _ = m["source"].(string)
			}
			if src != "" {
				execCtx.Set(name, execCtx.Substitute(src))
			}
		}
	}
	// Legacy: single input_variable copies from "input" key if present
	if iv := execute.DataString(node.Data, "input_variable"); iv != "" {
		if v, ok := execCtx.Get("input"); ok {
			execCtx.Set(iv, v)
		} else if v, ok := execCtx.Get(iv); !ok || v == nil {
			// keep as-is
			_ = ok
		}
	}
	return &Result{}, nil
}
