package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"

	"github.com/dop251/goja"
)

// CodeExecutor runs JavaScript in a goja VM (Python is not supported in-process).
type CodeExecutor struct{}

func (CodeExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	lang := execute.DataString(node.Data, "language")
	if lang == "" {
		lang = "javascript"
	}
	if lang != "javascript" && lang != "js" {
		return nil, fmt.Errorf("code node %s: only javascript is supported (got %q)", node.ID, lang)
	}
	code := execute.DataString(node.Data, "code")
	if code == "" {
		return nil, fmt.Errorf("code node %s missing code", node.ID)
	}

	timeout := 30 * time.Second
	if t, ok := node.Data["timeout"].(float64); ok && t > 0 {
		timeout = time.Duration(t) * time.Second
	}

	inputs := map[string]any{}
	if raw, ok := node.Data["input_variables"].(map[string]any); ok {
		for k, v := range raw {
			if src, ok := v.(string); ok {
				if val, ok := execCtx.Get(src); ok {
					inputs[k] = val
				} else {
					inputs[k] = execCtx.GetString(src)
				}
			} else {
				inputs[k] = v
			}
		}
	}

	type result struct {
		out map[string]any
		err error
	}
	ch := make(chan result, 1)
	go func() {
		out, err := runJavaScript(code, inputs)
		ch <- result{out: out, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(timeout):
		return nil, fmt.Errorf("code node %s timed out after %s", node.ID, timeout)
	case res := <-ch:
		if res.err != nil {
			return nil, res.err
		}
		for k, v := range res.out {
			execCtx.Set(k, v)
		}
		if outs, ok := node.Data["output_variables"].([]any); ok {
			for _, item := range outs {
				name := fmt.Sprint(item)
				if name != "" {
					if _, exists := execCtx.Get(name); !exists {
						if v, ok := res.out[name]; ok {
							execCtx.Set(name, v)
						}
					}
				}
			}
		}
		return &Result{}, nil
	}
}

func runJavaScript(code string, inputs map[string]any) (map[string]any, error) {
	vm := goja.New()
	for k, v := range inputs {
		if err := vm.Set(k, v); err != nil {
			return nil, fmt.Errorf("set input %s: %w", k, err)
		}
	}
	val, err := vm.RunString(code)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	if val != nil && !goja.IsUndefined(val) && !goja.IsNull(val) {
		if obj, ok := val.Export().(map[string]any); ok {
			return obj, nil
		}
		var generic any
		if err := json.Unmarshal([]byte(val.String()), &generic); err == nil {
			if m, ok := generic.(map[string]any); ok {
				return m, nil
			}
		}
		out["result"] = val.Export()
	}
	return out, nil
}
