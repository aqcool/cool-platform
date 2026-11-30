package nodes

import (
	"context"
	"strings"
	"testing"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/pkg/security"
)

func TestPerformHTTPRequest_BlocksInternalAndMetadataURLs(t *testing.T) {
	// 即便开启私网出站开关，平台内部服务名、回环地址与云元数据地址也必须始终被拦截。
	t.Setenv(security.AllowPrivateOutboundEnv, "true")

	blockedURLs := []string{
		"http://core:8300/v1/user/list",
		"http://127.0.0.1:8080/health",
		"http://169.254.169.254/latest/meta-data/",
	}

	for _, rawURL := range blockedURLs {
		node := &graph.Node{
			ID: "http-ssrf-test",
			Data: map[string]any{
				"url":    rawURL,
				"method": "GET",
			},
		}
		_, err := performHTTPRequest(context.Background(), node, func(s string) string { return s })
		if err == nil {
			t.Fatalf("expected SSRF block for %s, got nil error", rawURL)
		}
		if !strings.Contains(err.Error(), "not allowed") && !strings.Contains(err.Error(), "non-public") {
			t.Fatalf("expected security validation error for %s, got: %v", rawURL, err)
		}
	}
}

func TestApplyTypedHTTPInputsAndTemplate(t *testing.T) {
	node := &graph.Node{
		ID: "http-1",
		Data: map[string]any{
			"url":    "https://example.com/items/{{item_id}}",
			"method": "POST",
			"body":   "static",
		},
	}
	inv := TypedInvocation{
		Inputs: map[string][]graph.IRResolvedInput{
			"item_id": {{Value: "42"}},
			"body":    {{Value: map[string]any{"name": "archive"}}},
			"headers": {{Value: `{"X-Trace":"abc"}`}},
		},
	}
	resolved := applyTypedHTTPInputs(node, inv)
	if got := resolveHTTPTemplate(resolved.Data["url"].(string), inv); got != "https://example.com/items/42" {
		t.Fatalf("unexpected resolved url: %q", got)
	}
	if got := resolved.Data["body"].(string); !strings.Contains(got, `"name":"archive"`) {
		t.Fatalf("expected connected body to override static body, got %q", got)
	}
	headers, ok := resolved.Data["headers"].(map[string]any)
	if !ok || headers["X-Trace"] != "abc" {
		t.Fatalf("expected connected JSON headers parsed, got %#v", resolved.Data["headers"])
	}
}

func TestSubWorkflowExecutor_MaxNestingDepth(t *testing.T) {
	ctx := context.WithValue(context.Background(), subWorkflowDepthKey{}, maxSubWorkflowDepth)
	node := &graph.Node{
		ID:   "sub-1",
		Data: map[string]any{"workflow_id": int64(99)},
	}
	_, err := (SubWorkflowExecutor{}).ExecuteTyped(ctx, node, TypedInvocation{}, &Deps{
		Providers: &external.Providers{
			SubWorkflow: stubSubWorkflowRunner{},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "max nesting depth") {
		t.Fatalf("expected max nesting depth error, got %v", err)
	}
}

type stubSubWorkflowRunner struct{}

func (stubSubWorkflowRunner) RunSubWorkflow(context.Context, int64, string) (string, error) {
	return `{}`, nil
}
