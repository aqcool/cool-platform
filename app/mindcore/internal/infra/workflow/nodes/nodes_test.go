package nodes_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/nodes"
)

func TestQuestionClassifierKeyword(t *testing.T) {
	execCtx, _ := execute.NewContext(`{"query":"billing issue refund"}`)
	node := &graph.Node{
		ID:   "c1",
		Type: "question_classifier",
		Data: map[string]any{
			"question_variable": "query",
			"default_class":     "other",
			"classes": []any{
				map[string]any{"name": "billing", "keyword": "billing"},
				map[string]any{"name": "tech", "keyword": "bug"},
			},
		},
	}
	res, err := nodes.QuestionClassifierExecutor{}.Execute(context.Background(), node, execCtx, &nodes.Deps{})
	if err != nil {
		t.Fatal(err)
	}
	if res.BranchLabel != "billing" {
		t.Fatalf("branch=%q want billing", res.BranchLabel)
	}
}

func TestCodeJavaScript(t *testing.T) {
	execCtx, _ := execute.NewContext(`{"x":2}`)
	node := &graph.Node{
		ID:   "code1",
		Type: "code",
		Data: map[string]any{
			"language": "javascript",
			"code":     `({ sum: x + 3 })`,
			"input_variables": map[string]any{
				"x": "x",
			},
		},
	}
	_, err := nodes.CodeExecutor{}.Execute(context.Background(), node, execCtx, &nodes.Deps{})
	if err != nil {
		t.Fatal(err)
	}
	v, ok := execCtx.Get("sum")
	if !ok {
		t.Fatal("missing sum output")
	}
	switch n := v.(type) {
	case float64:
		if int(n) != 5 {
			t.Fatalf("sum=%v", v)
		}
	case int64:
		if n != 5 {
			t.Fatalf("sum=%v", v)
		}
	default:
		t.Fatalf("unexpected sum type %T %v", v, v)
	}
}

func TestJSONRoundTrip(t *testing.T) {
	execCtx, _ := execute.NewContext(`{"obj":{"a":1}}`)
	obj, _ := execCtx.Get("obj")
	b, _ := json.Marshal(obj)
	execCtx.Set("raw", string(b))

	strNode := &graph.Node{ID: "j1", Type: "json_stringify", Data: map[string]any{
		"input_variable": "obj", "output_variable": "raw2",
	}}
	strExec := nodes.JSONStringifyExecutor{}
	if _, err := strExec.Execute(context.Background(), strNode, execCtx, &nodes.Deps{}); err != nil {
		t.Fatal(err)
	}
	parseNode := &graph.Node{ID: "j2", Type: "json_parser", Data: map[string]any{
		"input_variable": "raw2", "output_variable": "obj2",
	}}
	parseExec := nodes.JSONParserExecutor{}
	if _, err := parseExec.Execute(context.Background(), parseNode, execCtx, &nodes.Deps{}); err != nil {
		t.Fatal(err)
	}
	if _, ok := execCtx.Get("obj2"); !ok {
		t.Fatal("expected obj2")
	}
}

func TestRegistryCozeAliases(t *testing.T) {
	r := nodes.NewRegistry()
	for _, typ := range []string{"Entry", "Selector", "CodeRunner", "IntentDetector"} {
		if _, err := r.Get(typ); err != nil {
			t.Fatalf("Get(%s): %v", typ, err)
		}
	}
}

type mockLLM struct{}

func (mockLLM) Chat(ctx context.Context, req *external.ChatRequest) (*external.ChatResponse, error) {
	return &external.ChatResponse{Content: "billing"}, nil
}

func TestQuestionClassifierLLM(t *testing.T) {
	execCtx, _ := execute.NewContext(`{"query":"help"}`)
	node := &graph.Node{
		ID:   "c2",
		Type: "question_classifier",
		Data: map[string]any{
			"question_variable": "query",
			"use_llm":           true,
			"default_class":     "other",
			"classes": []any{
				map[string]any{"name": "billing"},
			},
		},
	}
	res, err := nodes.QuestionClassifierExecutor{}.Execute(context.Background(), node, execCtx, &nodes.Deps{
		Providers: &external.Providers{LLM: mockLLM{}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.BranchLabel != "billing" {
		t.Fatalf("branch=%q", res.BranchLabel)
	}
}
