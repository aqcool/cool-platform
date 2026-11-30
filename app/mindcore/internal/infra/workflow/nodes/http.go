package nodes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// HTTPExecutor performs an HTTP request and stores the response body.
type HTTPExecutor struct{}

func (HTTPExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	url := execCtx.Substitute(execute.DataString(node.Data, "url"))
	if url == "" {
		return nil, fmt.Errorf("http node %s missing url", node.ID)
	}
	method := strings.ToUpper(execute.DataString(node.Data, "method"))
	if method == "" {
		method = http.MethodGet
	}
	body := execCtx.Substitute(execute.DataString(node.Data, "body"))
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		outVar = "http_response"
	}

	timeout := 30 * time.Second
	if t, ok := node.Data["timeout"].(float64); ok && t > 0 {
		timeout = time.Duration(t) * time.Second
	}

	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(reqCtx, method, url, bodyReader)
	if err != nil {
		return nil, err
	}
	if headers, ok := node.Data["headers"].(map[string]any); ok {
		for k, v := range headers {
			req.Header.Set(k, fmt.Sprint(v))
		}
	} else if headers, ok := node.Data["headers"].([]any); ok {
		for _, h := range headers {
			if m, ok := h.(map[string]any); ok {
				req.Header.Set(fmt.Sprint(m["key"]), fmt.Sprint(m["value"]))
			}
		}
	}
	if body != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	const maxBody = 1 << 20 // 1MB
	buf := bytes.NewBuffer(nil)
	_, _ = io.Copy(buf, io.LimitReader(resp.Body, maxBody))
	respBody := buf.String()

	result := map[string]any{
		"status_code": resp.StatusCode,
		"body":        respBody,
	}
	if b, err := json.Marshal(result); err == nil {
		execCtx.Set(outVar, string(b))
	} else {
		execCtx.Set(outVar, respBody)
	}

	return &Result{}, nil
}
