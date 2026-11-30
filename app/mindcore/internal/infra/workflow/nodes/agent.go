package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

// AgentExecutor runs the autonomous trpc-agent-go loop. The node receives
// explicit tool/skill selections when present and otherwise inherits the
// capabilities of the Agent that owns the workflow run.
type AgentExecutor struct{}

func (AgentExecutor) ExecuteTyped(ctx context.Context, node *graph.Node, invocation TypedInvocation, deps *Deps) (*TypedExecutionResult, error) {
	if deps.Providers == nil || deps.Providers.AgentRunner == nil {
		return nil, fmt.Errorf("Agent node %s: Agent provider not configured", node.ID)
	}
	userPrompt := workflowruntime.DataString(node.Data, "user_prompt_template")
	if userPrompt == "" {
		return nil, fmt.Errorf("Agent node %s missing user_prompt_template", node.ID)
	}
	systemPrompt := workflowruntime.DataString(node.Data, "system_prompt")
	if systemPrompt == "" {
		systemPrompt = invocation.Runtime.AgentPrompt
	}
	model := workflowruntime.DataString(node.Data, "model_ref")
	toolsJSON, err := capabilityJSON(node.Data, "tools", invocation.Runtime.ToolsJSON)
	if err != nil {
		return nil, fmt.Errorf("Agent node %s tools: %w", node.ID, err)
	}
	skillsJSON, err := capabilityJSON(node.Data, "skills", invocation.Runtime.SkillsJSON)
	if err != nil {
		return nil, fmt.Errorf("Agent node %s skills: %w", node.ID, err)
	}
	runRequest := &external.AgentRunRequest{
		ModelName:     model,
		SystemPrompt:  systemPrompt,
		UserPrompt:    userPrompt,
		Temperature:   floatFromData(node.Data, "temperature"),
		MaxTokens:     intFromData(node.Data, "max_tokens"),
		MaxIterations: intFromData(node.Data, "max_iterations"),
		ToolsJSON:     toolsJSON,
		KnowledgeJSON: invocation.Runtime.KnowledgeJSON,
		DatabaseJSON:  invocation.Runtime.DatabasesJSON,
		SkillsJSON:    skillsJSON,
		WorkflowsJSON: invocation.Runtime.WorkflowsJSON,
		AppName:       invocation.Runtime.SessionAppName,
		UserID:        invocation.Runtime.SessionUserID,
		SessionID:     invocation.Runtime.SessionID,
		AgentID:       invocation.Runtime.AgentID,
		WorkflowID:    invocation.Runtime.WorkflowID,
		ExecutionID:   invocation.Runtime.ExecutionID,
	}
	var result *external.AgentRunResult
	var runErr error
	if eventRunner, ok := deps.Providers.AgentRunner.(external.RuntimeEventAgentRunner); ok {
		result, runErr = eventRunner.RunEvents(ctx, runRequest, func(runtimeEvent *external.AgentRuntimeEvent) error {
			if runtimeEvent != nil && deps.Stream != nil {
				deps.Stream(runtimeEvent.Type, runtimeEvent.Content, node.ID, runtimeEvent.Data)
			}
			return nil
		})
	} else {
		result, runErr = deps.Providers.AgentRunner.Run(ctx, runRequest, func(token string) error {
			if deps.Stream != nil {
				deps.Stream("message", token, node.ID)
			}
			return nil
		})
	}
	if runErr != nil {
		return nil, runErr
	}
	outputs, err := typedOutput(invocation, 0, result.Content)
	if err != nil {
		return nil, fmt.Errorf("Agent node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}

func capabilityJSON(data map[string]any, key, inherited string) (string, error) {
	value, exists := data[key]
	if !exists || value == nil {
		return inherited, nil
	}
	if raw, ok := value.(string); ok {
		if strings.TrimSpace(raw) == "" {
			return "[]", nil
		}
		var decoded any
		if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
			return "", err
		}
		return raw, nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}
