package nodes

import (
	"context"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// QuestionClassifierExecutor routes by keyword rules or optional LLM classification.
type QuestionClassifierExecutor struct{}

func (QuestionClassifierExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	qVar := execute.DataString(node.Data, "question_variable")
	if qVar == "" {
		qVar = "query"
	}
	question := execCtx.GetString(qVar)
	outVar := execute.DataString(node.Data, "output_variable")
	defaultClass := execute.DataString(node.Data, "default_class")
	if defaultClass == "" {
		defaultClass = "else"
	}

	class := defaultClass
	if classes, ok := node.Data["classes"].([]any); ok {
		for _, item := range classes {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			name, _ := m["name"].(string)
			if name == "" {
				name, _ = m["class"].(string)
			}
			keyword, _ := m["keyword"].(string)
			if keyword == "" {
				keyword, _ = m["description"].(string)
			}
			if name != "" && keyword != "" && strings.Contains(strings.ToLower(question), strings.ToLower(keyword)) {
				class = name
				break
			}
		}
	}

	useLLM, _ := node.Data["use_llm"].(bool)
	if useLLM && deps.Providers != nil && deps.Providers.LLM != nil && class == defaultClass {
		class = classifyWithLLM(ctx, deps.Providers.LLM, node, question, defaultClass)
	}

	if outVar != "" {
		execCtx.Set(outVar, class)
	}
	return &Result{BranchLabel: class}, nil
}

func classifyWithLLM(ctx context.Context, llm external.LLM, node *graph.Node, question, defaultClass string) string {
	var labels []string
	if classes, ok := node.Data["classes"].([]any); ok {
		for _, item := range classes {
			m, _ := item.(map[string]any)
			if m == nil {
				continue
			}
			if name, _ := m["name"].(string); name != "" {
				labels = append(labels, name)
			}
		}
	}
	prompt := fmt.Sprintf("Classify the user question into exactly one label from [%s]. Reply with only the label.\n\nQuestion: %s",
		strings.Join(labels, ", "), question)
	resp, err := llm.Chat(ctx, &external.ChatRequest{UserPrompt: prompt, MaxTokens: 32})
	if err != nil || resp == nil || resp.Content == "" {
		return defaultClass
	}
	answer := strings.TrimSpace(resp.Content)
	for _, l := range labels {
		if strings.EqualFold(answer, l) {
			return l
		}
	}
	return defaultClass
}
