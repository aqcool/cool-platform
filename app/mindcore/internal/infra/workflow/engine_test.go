package workflow_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"

	"github.com/go-kratos/kratos/v2/log"
)

type mockLLM struct{}

func (mockLLM) Chat(ctx context.Context, req *external.ChatRequest) (*external.ChatResponse, error) {
	return &external.ChatResponse{Content: "mock-reply for: " + req.UserPrompt}, nil
}

func TestEngine_StartLLMEnd(t *testing.T) {
	def := `{
		"nodes": [
			{"id":"s1","type":"start","data":{}},
			{"id":"l1","type":"llm","data":{
				"user_prompt_template":"Hello {{.query}}",
				"output_variable":"answer"
			}},
			{"id":"e1","type":"end","data":{"output_variable":"answer"}}
		],
		"edges": [
			{"source":"s1","target":"l1"},
			{"source":"l1","target":"e1"}
		]
	}`

	providers := &external.Providers{LLM: mockLLM{}}
	eng := workflow.NewEngine(providers, nil, log.DefaultLogger)
	runID, output, err := eng.RunWorkflow(context.Background(), 1, 0, def, `{"query":"world"}`, "test", 0, 0)
	if err != nil {
		t.Fatalf("RunWorkflow: %v", err)
	}
	if runID == 0 {
		t.Fatal("expected non-zero runID")
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(output), &out); err != nil {
		t.Fatalf("output JSON: %v", err)
	}
	answer, _ := out["answer"].(string)
	if answer == "" {
		t.Fatalf("expected answer in output, got %s", output)
	}
}

func TestEngine_LoopBreakViaParentScope(t *testing.T) {
	def := `{
		"nodes": [
			{"id":"s1","type":"start","data":{}},
			{"id":"loop1","type":"loop","data":{"loop_type":"for","iterations":5}},
			{"id":"assign1","type":"variable_assign","data":{
				"parent_id":"loop1",
				"assignments":[{"variable":"hit","value":"1"}]
			}},
			{"id":"brk1","type":"break","data":{"parent_id":"loop1"}},
			{"id":"e1","type":"end","data":{"output_variable":"hit"}}
		],
		"edges": [
			{"source":"s1","target":"loop1"},
			{"source":"loop1","target":"e1","label":"done"},
			{"source":"assign1","target":"brk1"}
		]
	}`
	eng := workflow.NewEngine(&external.Providers{}, nil, log.DefaultLogger)
	_, output, err := eng.RunWorkflow(context.Background(), 1, 0, def, `{}`, "test", 0, 0)
	if err != nil {
		t.Fatalf("RunWorkflow: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(output), &out); err != nil {
		t.Fatalf("output JSON: %v", err)
	}
	if out["hit"] == nil {
		t.Fatalf("expected hit in output after break, got %s", output)
	}
}
