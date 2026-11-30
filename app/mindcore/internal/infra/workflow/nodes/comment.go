package nodes

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// CommentExecutor is a no-op for annotation nodes.
type CommentExecutor struct{}

func (CommentExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	return &Result{}, nil
}
