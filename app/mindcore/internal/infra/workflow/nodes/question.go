package nodes

import (
	"context"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// QuestionExecutor asks a question via LLM (Coze QuestionAnswer simplified).
type QuestionExecutor struct{}

func (QuestionExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.Providers == nil || deps.Providers.LLM == nil {
		return nil, fmt.Errorf("question node %s: LLM provider not configured", node.ID)
	}
	tpl := execute.DataString(node.Data, "question")
	if tpl == "" {
		return nil, fmt.Errorf("question node %s missing question", node.ID)
	}
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		outVar = "answer"
	}
	userPrompt := execCtx.Substitute(tpl)
	resp, err := deps.Providers.LLM.Chat(ctx, &external.ChatRequest{UserPrompt: userPrompt})
	if err != nil {
		return nil, err
	}
	execCtx.Set(outVar, resp.Content)
	return &Result{}, nil
}
