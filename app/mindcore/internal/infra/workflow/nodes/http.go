package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
	"github.com/aqcool/cool-platform/pkg/security"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

// HTTPExecutor performs an HTTP request and stores the response body.
type HTTPExecutor struct{}

func (HTTPExecutor) ExecuteTyped(ctx context.Context, node *graph.Node, invocation TypedInvocation, _ *Deps) (*TypedExecutionResult, error) {
	resolvedNode := applyTypedHTTPInputs(node, invocation)
	value, err := performHTTPRequest(ctx, resolvedNode, func(text string) string {
		return resolveHTTPTemplate(text, invocation)
	})
	if err != nil {
		return nil, err
	}
	outputs, err := typedOutput(invocation, 0, value)
	if err != nil {
		return nil, fmt.Errorf("http node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}

// applyTypedHTTPInputs 将上游连线解析到的 url/body/headers 注入到节点数据副本中，
// 确保在 component.go 声明 AllowConnection=true 的输入端口在运行期真实生效。
func applyTypedHTTPInputs(node *graph.Node, invocation TypedInvocation) *graph.Node {
	if node == nil || len(invocation.Inputs) == 0 {
		return node
	}
	clonedData := make(map[string]any, len(node.Data)+3)
	for k, v := range node.Data {
		clonedData[k] = v
	}
	if vals := invocation.Inputs["url"]; len(vals) == 1 && vals[0].Value != nil {
		if s := strings.TrimSpace(typedString(vals[0].Value)); s != "" {
			clonedData["url"] = s
		}
	}
	if vals := invocation.Inputs["body"]; len(vals) == 1 && vals[0].Value != nil {
		clonedData["body"] = typedString(vals[0].Value)
	}
	if vals := invocation.Inputs["headers"]; len(vals) == 1 && vals[0].Value != nil {
		switch h := vals[0].Value.(type) {
		case map[string]any:
			clonedData["headers"] = h
		case map[string]string:
			m := make(map[string]any, len(h))
			for k, v := range h {
				m[k] = v
			}
			clonedData["headers"] = m
		case string:
			var parsed map[string]any
			if err := json.Unmarshal([]byte(h), &parsed); err == nil {
				clonedData["headers"] = parsed
			}
		case []any:
			clonedData["headers"] = h
		}
	}
	copied := *node
	copied.Data = clonedData
	return &copied
}

func resolveHTTPTemplate(text string, invocation TypedInvocation) string {
	if !strings.Contains(text, "{{") || len(invocation.Inputs) == 0 {
		return text
	}
	result := text
	for field, vals := range invocation.Inputs {
		if len(vals) != 1 {
			continue
		}
		placeholder := "{{" + field + "}}"
		if strings.Contains(result, placeholder) {
			result = strings.ReplaceAll(result, placeholder, typedString(vals[0].Value))
		}
	}
	return result
}

func performHTTPRequest(ctx context.Context, node *graph.Node, resolveText func(string) string) (string, error) {
	url := resolveText(workflowruntime.DataString(node.Data, "url"))
	if url == "" {
		return "", fmt.Errorf("http node %s missing url", node.ID)
	}
	method := strings.ToUpper(workflowruntime.DataString(node.Data, "method"))
	if method == "" {
		method = http.MethodGet
	}
	body := resolveText(workflowruntime.DataString(node.Data, "body"))

	timeout := 30 * time.Second
	if t, ok := node.Data["timeout"].(float64); ok && t > 0 {
		timeout = time.Duration(t) * time.Second
	}

	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	allowPrivate := security.DefaultAllowPrivateOutbound()
	if err := security.ValidateOutboundURL(reqCtx, url, allowPrivate); err != nil {
		return "", fmt.Errorf("http node %s: %w", node.ID, err)
	}

	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(reqCtx, method, url, bodyReader)
	if err != nil {
		return "", err
	}
	if headers, ok := node.Data["headers"].(map[string]any); ok {
		for k, v := range headers {
			req.Header.Set(k, resolveText(fmt.Sprint(v)))
		}
	} else if headers, ok := node.Data["headers"].([]any); ok {
		for _, h := range headers {
			if m, ok := h.(map[string]any); ok {
				req.Header.Set(fmt.Sprint(m["key"]), resolveText(fmt.Sprint(m["value"])))
			}
		}
	}
	if body != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if !isReadOnlyHTTPMethod(method) && req.Header.Get("Idempotency-Key") == "" {
		if metadata, ok := workflowruntime.CallMetadataFromContext(ctx); ok && metadata.IdempotencyKey != "" {
			req.Header.Set("Idempotency-Key", metadata.IdempotencyKey)
		}
	}
	otel.GetTextMapPropagator().Inject(req.Context(), propagation.HeaderCarrier(req.Header))

	client := security.NewOutboundHTTPClientWithOptions(security.OutboundOptions{
		AllowPrivate: allowPrivate,
		Timeout:      timeout,
	})
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	rawBody, err := security.ReadBodyWithLimit(resp.Body, security.DefaultMaxOutboundBodyBytes)
	if err != nil {
		return "", fmt.Errorf("http node %s: %w", node.ID, err)
	}
	respBody := string(rawBody)

	result := map[string]any{
		"status_code": resp.StatusCode,
		"body":        respBody,
	}
	if encoded, err := json.Marshal(result); err == nil {
		return string(encoded), nil
	}
	return respBody, nil
}

func isReadOnlyHTTPMethod(method string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}
