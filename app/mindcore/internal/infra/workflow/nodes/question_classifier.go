package nodes

import (
	"context"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

// QuestionClassifierExecutor routes by keyword rules or optional LLM classification.
type QuestionClassifierExecutor struct{}

func (QuestionClassifierExecutor) ExecuteTyped(ctx context.Context, node *graph.Node, invocation TypedInvocation, deps *Deps) (*TypedExecutionResult, error) {
	resolved, err := typedSingleInput(invocation, "question_variable")
	if err != nil {
		return nil, fmt.Errorf("question_classifier node %s: %w", node.ID, err)
	}
	question := typedString(resolved.Value)
	defaultClass := workflowruntime.DataString(node.Data, "default_class")
	if defaultClass == "" {
		defaultClass = "else"
	}

	class := defaultClass
	branch := defaultClass
	if classes, ok := node.Data["classes"].([]any); ok {
		for _, item := range classes {
			candidate, ok := item.(map[string]any)
			if !ok {
				continue
			}
			name, _ := candidate["name"].(string)
			if name == "" {
				name, _ = candidate["class"].(string)
			}
			keyword, _ := candidate["keyword"].(string)
			if keyword == "" {
				keyword, _ = candidate["description"].(string)
			}
			if name != "" && keyword != "" && strings.Contains(strings.ToLower(question), strings.ToLower(keyword)) {
				class = name
				branch = classifierBranchID(candidate, name)
				break
			}
		}
	}

	useLLM, _ := node.Data["use_llm"].(bool)
	if useLLM && deps != nil && deps.Providers != nil && deps.Providers.LLM != nil && class == defaultClass {
		class, branch = classifyWithLLM(ctx, deps.Providers.LLM, node, question, defaultClass)
	}
	outputs, err := typedOutput(invocation, 0, class)
	if err != nil {
		return nil, fmt.Errorf("question_classifier node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{
		Result:     &Result{BranchLabel: branch},
		PortValues: outputs,
	}, nil
}

func classifierBranchID(class map[string]any, fallback string) string {
	for _, key := range []string{"branch", "id", "name"} {
		if value, _ := class[key].(string); strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return fallback
}

func classifyWithLLM(ctx context.Context, llm external.LLM, node *graph.Node, question, defaultClass string) (string, string) {
	var labels []string
	classesByName := make(map[string]map[string]any)
	if classes, ok := node.Data["classes"].([]any); ok {
		for _, item := range classes {
			m, _ := item.(map[string]any)
			if m == nil {
				continue
			}
			if name, _ := m["name"].(string); name != "" {
				labels = append(labels, name)
				classesByName[strings.ToLower(name)] = m
			}
		}
	}
	prompt := fmt.Sprintf("Classify the user question into exactly one label from [%s]. Reply with only the label.\n\nQuestion: %s",
		strings.Join(labels, ", "), question)
	resp, err := llm.Chat(ctx, &external.ChatRequest{UserPrompt: prompt, MaxTokens: 32})
	if err != nil || resp == nil || resp.Content == "" {
		return defaultClass, defaultClass
	}
	answer := strings.TrimSpace(resp.Content)
	for _, l := range labels {
		if strings.EqualFold(answer, l) {
			return l, classifierBranchID(classesByName[strings.ToLower(l)], l)
		}
	}
	return defaultClass, defaultClass
}
