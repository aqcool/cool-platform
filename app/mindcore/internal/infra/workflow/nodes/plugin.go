package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

// PluginExecutor invokes a plugin tool via external.Plugin provider.
type PluginExecutor struct{}

func (PluginExecutor) ExecuteTyped(ctx context.Context, node *graph.Node, invocation TypedInvocation, deps *Deps) (*TypedExecutionResult, error) {
	if deps.Providers == nil || deps.Providers.Plugin == nil {
		return nil, fmt.Errorf("plugin node %s: Plugin provider not configured", node.ID)
	}
	pluginID, ok := workflowruntime.DataInt64(node.Data, "plugin_id")
	if !ok || pluginID == 0 {
		return nil, fmt.Errorf("plugin node %s missing plugin_id", node.ID)
	}
	toolID, _ := workflowruntime.DataInt64(node.Data, "tool_id")
	params, err := materializedPluginParams(node.Data["parameters"])
	if err != nil {
		return nil, fmt.Errorf("plugin node %s invalid parameters: %w", node.ID, err)
	}
	if deps.Stream != nil {
		deps.Stream("tool.started", "", node.ID, map[string]any{"tool_name": "plugin", "plugin_id": pluginID, "tool_id": toolID, "arguments": params})
	}
	result, err := deps.Providers.Plugin.Invoke(ctx, pluginID, toolID, params)
	if err != nil {
		return nil, err
	}
	if deps.Stream != nil {
		deps.Stream("tool.completed", result, node.ID, map[string]any{"tool_name": "plugin", "plugin_id": pluginID, "tool_id": toolID, "output": result})
	}
	outputs, err := typedOutput(invocation, 0, result)
	if err != nil {
		return nil, fmt.Errorf("plugin node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}

func materializedPluginParams(raw any) (map[string]string, error) {
	params := map[string]string{}
	if raw == nil {
		return params, nil
	}
	var values map[string]any
	switch typed := raw.(type) {
	case map[string]any:
		values = typed
	case map[string]string:
		for key, value := range typed {
			params[key] = value
		}
		return params, nil
	case string:
		if strings.TrimSpace(typed) == "" {
			return params, nil
		}
		if err := json.Unmarshal([]byte(typed), &values); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("expected object or JSON string, got %T", raw)
	}
	for key, value := range values {
		if text, ok := value.(string); ok {
			params[key] = text
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("parameter %s: %w", key, err)
		}
		params[key] = string(encoded)
	}
	return params, nil
}
