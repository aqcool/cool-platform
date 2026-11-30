package nodes

import (
	"context"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)
// LLMExecutor calls the LLM provider and stores the response in output_variable.
type LLMExecutor struct{}

func (LLMExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.Providers == nil || deps.Providers.LLM == nil {
		return nil, fmt.Errorf("LLM provider not configured")
	}
	tpl := execute.DataString(node.Data, "user_prompt_template")
	if tpl == "" {
		return nil, fmt.Errorf("LLM node %s missing user_prompt_template", node.ID)
	}
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		return nil, fmt.Errorf("LLM node %s missing output_variable", node.ID)
	}

	userPrompt := execCtx.Substitute(tpl)
	systemPrompt := execCtx.Substitute(execute.DataString(node.Data, "system_prompt"))
	model := execute.DataString(node.Data, "model")

	var temperature float64
	if t, ok := node.Data["temperature"].(float64); ok {
		temperature = t
	}
	maxTokens := 0
	if mt, ok := node.Data["max_tokens"].(float64); ok {
		maxTokens = int(mt)
	}

	chatReq := &external.ChatRequest{
		Model:        model,
		SystemPrompt: systemPrompt,
		UserPrompt:   userPrompt,
		Temperature:  temperature,
		MaxTokens:    maxTokens,
	}

	var resp *external.ChatResponse
	var err error

	if deps.Stream != nil {
		if streamLLM, ok := deps.Providers.LLM.(external.StreamingLLM); ok {
			resp, err = streamLLM.ChatStream(ctx, chatReq, func(token string) error {
				deps.Stream("message", token, node.ID)
				return nil
			})
		}
	}
	if resp == nil && err == nil {
		resp, err = deps.Providers.LLM.Chat(ctx, chatReq)
		if err == nil && deps.Stream != nil && resp.Content != "" {
			deps.Stream("message", resp.Content, node.ID)
		}
	}
	if err != nil {
		return nil, err
	}

	execCtx.Set(outVar, resp.Content)
	return &Result{}, nil
}
