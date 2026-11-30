package nodes

import (
	"context"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// TextProcessorExecutor concatenates or splits text (Coze TextProcessor subset).
type TextProcessorExecutor struct{}

func (TextProcessorExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	op := execute.DataString(node.Data, "operation")
	if op == "" {
		op = "concat"
	}
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		return nil, fmt.Errorf("text_processor node %s missing output_variable", node.ID)
	}

	switch op {
	case "concat", "join":
		tpl := execute.DataString(node.Data, "template")
		if tpl == "" {
			parts := make([]string, 0)
			if names, ok := node.Data["input_variables"].([]any); ok {
				for _, item := range names {
					name := fmt.Sprint(item)
					if name != "" {
						parts = append(parts, execCtx.GetString(name))
					}
				}
			}
			sep := execute.DataString(node.Data, "separator")
			if sep == "" {
				sep = "\n"
			}
			execCtx.Set(outVar, strings.Join(parts, sep))
		} else {
			execCtx.Set(outVar, execCtx.Substitute(tpl))
		}
	case "split":
		srcVar := execute.DataString(node.Data, "input_variable")
		if srcVar == "" {
			if names, ok := node.Data["input_variables"].([]any); ok && len(names) > 0 {
				srcVar = fmt.Sprint(names[0])
			}
		}
		text := execCtx.GetString(srcVar)
		sep := execute.DataString(node.Data, "separator")
		if sep == "" {
			sep = "\n"
		}
		parts := strings.Split(text, sep)
		execCtx.Set(outVar, parts)
	default:
		return nil, fmt.Errorf("text_processor node %s unsupported operation %q", node.ID, op)
	}
	return &Result{}, nil
}
