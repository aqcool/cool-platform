package nodes

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"golang.org/x/sync/errgroup"
)

// BatchExecutor runs the body subgraph for each element in an input array.
type BatchExecutor struct{}

func (BatchExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.RunChain == nil {
		return nil, fmt.Errorf("batch node %s: RunChain not configured", node.ID)
	}
	bodyStart, mergeTarget := graph.SubgraphBodyStart(deps.Graph, node, "body", "done")
	if bodyStart == "" {
		return nil, fmt.Errorf("batch node %s has no body (connect body handle or set parent_id on child nodes)", node.ID)
	}

	itemsVar := execute.DataString(node.Data, "items_variable")
	if itemsVar == "" {
		itemsVar = "items"
	}
	raw, ok := execCtx.Get(itemsVar)
	if !ok {
		return nil, fmt.Errorf("batch node %s: items_variable %q not found", node.ID, itemsVar)
	}
	items, err := toSlice(raw)
	if err != nil {
		return nil, err
	}

	maxBatch := 100
	if m, ok := node.Data["max_batch_size"].(float64); ok && m > 0 {
		maxBatch = int(m)
	}
	if len(items) > maxBatch {
		items = items[:maxBatch]
	}

	itemVar := execute.DataString(node.Data, "current_item_variable")
	if itemVar == "" {
		itemVar = "batch_item"
	}
	collectField := execute.DataString(node.Data, "collect_variable")
	if collectField == "" {
		collectField = "answer"
	}

	concurrency := 1
	if c, ok := node.Data["concurrent_size"].(float64); ok && c > 1 {
		concurrency = int(c)
	}
	if concurrency > 8 {
		concurrency = 8
	}

	results := make([]any, len(items))
	var mu sync.Mutex
	g, gctx := errgroup.WithContext(ctx)
	sem := make(chan struct{}, concurrency)

	for i, item := range items {
		i, item := i, item
		sem <- struct{}{}
		g.Go(func() error {
			defer func() { <-sem }()
			if err := gctx.Err(); err != nil {
				return err
			}
			if concurrency == 1 {
				return runBatchItem(gctx, deps, execCtx, &mu, node.ID, bodyStart, i, item, itemVar, collectField, results)
			}
			// Concurrent: clone context vars per item via snapshot merge pattern
			snap := execCtx.Snapshot()
			local, err := execute.NewContext("")
			if err != nil {
				return err
			}
			for k, v := range snap {
				local.Set(k, v)
			}
			return runBatchItem(gctx, deps, local, &mu, node.ID, bodyStart, i, item, itemVar, collectField, results)
		})
	}
	if err := g.Wait(); err != nil {
		if errors.Is(err, ErrSubgraphBreak) {
			// partial results kept
		} else {
			return nil, err
		}
	}

	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		outVar = "batch_output"
	}
	execCtx.Set(outVar, results)
	execCtx.Set("batch_output", results)

	if mergeTarget != "" {
		return &Result{NextNodeID: mergeTarget}, nil
	}
	return &Result{}, nil
}

func runBatchItem(
	ctx context.Context,
	deps *Deps,
	execCtx *execute.Context,
	mu *sync.Mutex,
	containerID, bodyStart string,
	index int,
	item any,
	itemVar, collectField string,
	results []any,
) error {
	mu.Lock()
	execCtx.Set("batch_index", index)
	execCtx.Set(itemVar, item)
	mu.Unlock()

	err := deps.RunChain(ctx, bodyStart, containerID)
	if errors.Is(err, ErrSubgraphBreak) {
		return ErrSubgraphBreak
	}
	if errors.Is(err, ErrSubgraphContinue) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("batch item %d: %w", index, err)
	}
	var collected any
	if v, ok := execCtx.Get(collectField); ok {
		collected = v
	} else {
		collected = execCtx.GetString(collectField)
	}
	mu.Lock()
	results[index] = collected
	mu.Unlock()
	return nil
}
