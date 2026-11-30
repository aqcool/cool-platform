package agent

import (
	"context"
	"testing"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"trpc.group/trpc-go/trpc-agent-go/model"
)

type stubModel struct{}

func (stubModel) GenerateContent(context.Context, *model.Request) (<-chan *model.Response, error) {
	ch := make(chan *model.Response)
	close(ch)
	return ch, nil
}

func (stubModel) Info() model.Info {
	return model.Info{Name: "stub-model"}
}

type stubPlugin struct{}

func (stubPlugin) Invoke(context.Context, int64, int64, map[string]string) (string, error) {
	return `{"ok":true}`, nil
}

type stubDatabase struct{}

func (stubDatabase) QueryRecords(context.Context, int64, string, string, int) ([]external.DatabaseRecord, error) {
	return nil, nil
}

func TestNewRunnerMergesAllToolCategories(t *testing.T) {
	r, err := NewRunner(RunnerConfig{
		Model: stubModel{},
		PluginTools: []ToolSpec{
			{Name: "plugin_weather", Description: "weather", PluginID: 1, ToolID: 10},
		},
		Plugin: stubPlugin{},
		WorkflowTools: []WorkflowToolSpec{
			{WorkflowID: 2, Name: "workflow_report", Description: "report"},
		},
		WorkflowInvoker: func(context.Context, int64, string) (string, error) {
			return `{"done":true}`, nil
		},
		DatabaseTools: []DatabaseToolSpec{
			{DatabaseID: 3, Name: "database_orders", Description: "orders"},
		},
		Database: stubDatabase{},
	})
	if err != nil {
		t.Fatalf("NewRunner returned error: %v", err)
	}
	defer r.Close()

	ar, ok := r.(*agentRunner)
	if !ok {
		t.Fatalf("expected *agentRunner, got %T", r)
	}

	got := make(map[string]bool)
	for _, tl := range ar.agent.Tools() {
		if decl := tl.Declaration(); decl != nil {
			got[decl.Name] = true
		}
	}

	for _, want := range []string{"plugin_weather_10", "workflow_report_2", "database_orders_3"} {
		if !got[want] {
			t.Fatalf("expected tool %q to be registered, got %v", want, got)
		}
	}
}
