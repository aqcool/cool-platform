package nodes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// LoopExecutor runs a loop body chain via Deps.RunChain (set by the engine).
type LoopExecutor struct{}

func (LoopExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.RunChain == nil {
		return nil, fmt.Errorf("loop node %s: RunChain not configured", node.ID)
	}
	bodyStart, mergeTarget := graph.SubgraphBodyStart(deps.Graph, node, "body", "done")
	if bodyStart == "" {
		return nil, fmt.Errorf("loop node %s has no body (connect body handle or set parent_id on child nodes)", node.ID)
	}

	loopType := execute.DataString(node.Data, "loop_type")
	if loopType == "" {
		loopType = "for"
	}
	itemVar := execute.DataString(node.Data, "current_item_variable")
	if itemVar == "" {
		itemVar = "loop_item"
	}
	indexVar := "loop_index"
	maxIter := 1000
	if m, ok := node.Data["max_iterations"].(float64); ok && m > 0 {
		maxIter = int(m)
	}

	runBody := func(i int, item any) (stopAll bool, err error) {
		execCtx.Set(indexVar, i)
		execCtx.Set(itemVar, item)
		err = deps.RunChain(ctx, bodyStart, node.ID)
		if errors.Is(err, ErrSubgraphBreak) {
			return true, nil
		}
		if errors.Is(err, ErrSubgraphContinue) {
			return false, nil
		}
		return false, err
	}

	switch loopType {
	case "while":
		condVar := execute.DataString(node.Data, "condition_variable")
		if condVar == "" {
			return nil, fmt.Errorf("loop node %s: while requires condition_variable", node.ID)
		}
		for i := 0; i < maxIter; i++ {
			if !truthy(execCtx.GetString(condVar)) {
				break
			}
			if stop, err := runBody(i, i); stop || err != nil {
				if err != nil {
					return nil, err
				}
				break
			}
		}
	case "forEach":
		itemsVar := execute.DataString(node.Data, "items_variable")
		raw, ok := execCtx.Get(itemsVar)
		if !ok {
			return nil, fmt.Errorf("loop node %s: items_variable %q not found", node.ID, itemsVar)
		}
		items, err := toSlice(raw)
		if err != nil {
			return nil, err
		}
		if len(items) > maxIter {
			items = items[:maxIter]
		}
		for i, item := range items {
			if stop, err := runBody(i, item); stop || err != nil {
				if err != nil {
					return nil, err
				}
				break
			}
		}
	default:
		iterations := 10
		if n, ok := node.Data["iterations"].(float64); ok && n > 0 {
			iterations = int(n)
		}
		if iterations > maxIter {
			iterations = maxIter
		}
		for i := 0; i < iterations; i++ {
			if stop, err := runBody(i, i); stop || err != nil {
				if err != nil {
					return nil, err
				}
				break
			}
		}
	}

	if mergeTarget != "" {
		return &Result{NextNodeID: mergeTarget}, nil
	}
	return &Result{}, nil
}

func truthy(s string) bool {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" || s == "0" || s == "false" || s == "no" || s == "null" {
		return false
	}
	return true
}

func toSlice(raw any) ([]any, error) {
	switch v := raw.(type) {
	case []any:
		return v, nil
	case string:
		var arr []any
		if err := json.Unmarshal([]byte(v), &arr); err != nil {
			return nil, fmt.Errorf("items_variable is not a JSON array")
		}
		return arr, nil
	default:
		return nil, fmt.Errorf("items_variable must be array")
	}
}
