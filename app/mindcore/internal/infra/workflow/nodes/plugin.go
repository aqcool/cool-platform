package nodes

import (
	"context"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// PluginExecutor invokes a plugin tool via external.Plugin provider.
type PluginExecutor struct{}

func (PluginExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.Providers == nil || deps.Providers.Plugin == nil {
		return nil, fmt.Errorf("plugin node %s: Plugin provider not configured", node.ID)
	}
	pluginID, ok := execute.DataInt64(node.Data, "plugin_id")
	if !ok || pluginID == 0 {
		return nil, fmt.Errorf("plugin node %s missing plugin_id", node.ID)
	}
	toolID, _ := execute.DataInt64(node.Data, "tool_id")
	params := map[string]string{}
	if raw, ok := node.Data["parameters"].(map[string]any); ok {
		for k, v := range raw {
			params[k] = execCtx.Substitute(fmt.Sprint(v))
		}
	}
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		outVar = "plugin_result"
	}
	result, err := deps.Providers.Plugin.Invoke(ctx, pluginID, toolID, params)
	if err != nil {
		return nil, err
	}
	execCtx.Set(outVar, result)
	return &Result{}, nil
}
