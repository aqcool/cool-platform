package nodes

import (
	"context"
	"errors"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// Subgraph control flow signals (loop / batch body).
var (
	ErrSubgraphBreak    = errors.New("workflow subgraph break")
	ErrSubgraphContinue = errors.New("workflow subgraph continue")
)

// BreakExecutor exits the current loop/batch iteration and the whole container.
type BreakExecutor struct{}

func (BreakExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	return nil, ErrSubgraphBreak
}

// ContinueExecutor skips to the next loop/batch iteration.
type ContinueExecutor struct{}

func (ContinueExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	return nil, ErrSubgraphContinue
}

// IsControlNode returns true for break/continue.
func IsControlNode(nodeType string) bool {
	t := NormalizeType(nodeType)
	return t == "break" || t == "continue"
}
