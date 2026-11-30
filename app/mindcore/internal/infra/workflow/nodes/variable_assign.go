package nodes

import (
	"context"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// VariableAssignExecutor copies or evaluates variable assignments.
type VariableAssignExecutor struct{}

func (VariableAssignExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	assignments, ok := node.Data["assignments"].([]any)
	if !ok || len(assignments) == 0 {
		return nil, fmt.Errorf("variable_assign node %s missing assignments", node.ID)
	}
	for _, item := range assignments {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		target := firstNonEmpty(
			fmt.Sprint(m["target_variable"]),
			fmt.Sprint(m["variable"]),
		)
		if target == "" {
			continue
		}
		if expr := fmt.Sprint(m["expression"]); expr != "" {
			execCtx.Set(target, execCtx.Substitute(expr))
			continue
		}
		if val, hasVal := m["value"]; hasVal {
			if s, ok := val.(string); ok {
				execCtx.Set(target, execCtx.Substitute(s))
			} else {
				execCtx.Set(target, val)
			}
			continue
		}
		src := firstNonEmpty(
			fmt.Sprint(m["source_variable"]),
		)
		if src != "" {
			if v, ok := execCtx.Get(src); ok {
				execCtx.Set(target, v)
			} else {
				execCtx.Set(target, execCtx.GetString(src))
			}
		}
	}
	return &Result{}, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" && v != "<nil>" {
			return v
		}
	}
	return ""
}
