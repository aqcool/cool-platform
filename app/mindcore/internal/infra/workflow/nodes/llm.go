package nodes

import (
	"context"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

// LLMExecutor performs one model completion. Tool/skill orchestration belongs
// to AgentExecutor and is intentionally not part of this node contract.
type LLMExecutor struct{}

func (LLMExecutor) ExecuteTyped(ctx context.Context, node *graph.Node, invocation TypedInvocation, deps *Deps) (*TypedExecutionResult, error) {
	if deps.Providers == nil || deps.Providers.LLM == nil {
		return nil, fmt.Errorf("LLM provider not configured")
	}
	userPrompt := workflowruntime.DataString(node.Data, "user_prompt_template")
	if userPrompt == "" {
		return nil, fmt.Errorf("LLM node %s missing user_prompt_template", node.ID)
	}
	systemPrompt := workflowruntime.DataString(node.Data, "system_prompt")
	if systemPrompt == "" {
		systemPrompt = invocation.Runtime.AgentPrompt
	}
	model := workflowruntime.DataString(node.Data, "model_ref")
	temperature := floatFromData(node.Data, "temperature")
	maxTokens := intFromData(node.Data, "max_tokens")
	var enableThinking *bool
	if value, ok := node.Data["enable_thinking"].(bool); ok {
		enableThinking = &value
	}

	request := &external.ChatRequest{
		Model:          model,
		SystemPrompt:   systemPrompt,
		UserPrompt:     userPrompt,
		Temperature:    temperature,
		MaxTokens:      maxTokens,
		EnableThinking: enableThinking,
	}
	var response *external.ChatResponse
	var err error
	if deps.Stream != nil {
		if streaming, ok := deps.Providers.LLM.(external.StreamingLLM); ok {
			response, err = streaming.ChatStream(ctx, request, func(token string) error {
				deps.Stream("message", token, node.ID)
				return nil
			})
		}
	}
	if response == nil && err == nil {
		response, err = deps.Providers.LLM.Chat(ctx, request)
		if err == nil && deps.Stream != nil && response.Content != "" {
			deps.Stream("message", response.Content, node.ID)
		}
	}
	if err != nil {
		return nil, err
	}
	outputs, err := typedOutput(invocation, 0, response.Content)
	if err != nil {
		return nil, fmt.Errorf("LLM node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}

// intFromData reads a positive int from node data (JSON numbers arrive as float64).
func intFromData(data map[string]any, key string) int {
	switch value := data[key].(type) {
	case float64:
		if value > 0 {
			return int(value)
		}
	case int:
		if value > 0 {
			return value
		}
	case int64:
		if value > 0 {
			return int(value)
		}
	}
	return 0
}

func floatFromData(data map[string]any, key string) float64 {
	switch value := data[key].(type) {
	case float64:
		return value
	case float32:
		return float64(value)
	case int:
		return float64(value)
	case int64:
		return float64(value)
	default:
		return 0
	}
}
