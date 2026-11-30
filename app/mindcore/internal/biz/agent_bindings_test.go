package biz

import (
	"context"
	"testing"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
)

type syncDBMock struct {
	gotAgentID int64
	gotDBIDs   []int64
}

func (m *syncDBMock) ListDraftRelationsByAgentID(ctx context.Context, agentID int64) ([]*ent.AgentToDatabase, error) {
	return nil, nil
}
func (m *syncDBMock) ReplaceDraftBindings(ctx context.Context, agentID int64, databaseIDs []int64) error {
	m.gotAgentID = agentID
	m.gotDBIDs = append([]int64(nil), databaseIDs...)
	return nil
}
func (m *syncDBMock) PublishDatabasesForAgent(ctx context.Context, agentID int64) ([]*ent.OnlineDatabase, error) {
	return nil, nil
}

type syncToolMock struct {
	gotBindings []AgentToolBinding
}

func (m *syncToolMock) ListDraftsByAgentID(ctx context.Context, agentID int64) ([]*ent.AgentToolDraft, error) {
	return nil, nil
}
func (m *syncToolMock) ReplaceToolDrafts(ctx context.Context, agentID int64, bindings []AgentToolBinding) error {
	m.gotBindings = append([]AgentToolBinding(nil), bindings...)
	return nil
}
func (m *syncToolMock) BatchCreateVersions(ctx context.Context, agentID int64, agentVersion string, drafts []*ent.AgentToolDraft) error {
	return nil
}

func TestParsePluginToolBindings_NestedTools(t *testing.T) {
	raw := `[{"plugin_id":10,"tools":[{"tool_id":101,"tool_name":"search"},{"tool_id":102}]}]`
	got := parsePluginToolBindings(raw)
	if len(got) != 2 {
		t.Fatalf("bindings=%v want 2", got)
	}
	if got[0].PluginID != 10 || got[0].ToolID != 101 || got[0].ToolName != "search" {
		t.Fatalf("first=%+v", got[0])
	}
	if got[1].ToolID != 102 {
		t.Fatalf("second=%+v", got[1])
	}
}

func TestSyncResourceDrafts_FromVersionConfig(t *testing.T) {
	dbMock := &syncDBMock{}
	toolMock := &syncToolMock{}
	orch := &AgentPublishOrchestrator{dbPublish: dbMock, toolPublish: toolMock}
	cfg := &AgentVersionConfig{
		DatabaseConfig: `[{"database_id":55}]`,
		PluginConfig:   `[{"plugin_id":9,"tools":[{"tool_id":77,"tool_name":"run"}]}]`,
	}
	if err := orch.SyncResourceDrafts(context.Background(), 42, cfg); err != nil {
		t.Fatal(err)
	}
	if dbMock.gotAgentID != 42 || len(dbMock.gotDBIDs) != 1 || dbMock.gotDBIDs[0] != 55 {
		t.Fatalf("db sync agent=%d ids=%v", dbMock.gotAgentID, dbMock.gotDBIDs)
	}
	if len(toolMock.gotBindings) != 1 || toolMock.gotBindings[0].ToolID != 77 {
		t.Fatalf("tool sync=%+v", toolMock.gotBindings)
	}
}

func TestApplyAgentVersionConfigToEntity(t *testing.T) {
	wf := int64(801)
	agent := &ent.Agent{Name: "x"}
	cfg := &AgentVersionConfig{
		SystemPrompt: "hi",
		WorkflowID:   &wf,
		DatabaseConfig: `[{"database_id":1}]`,
	}
	applyAgentVersionConfigToEntity(agent, cfg)
	if agent.SystemPrompt != "hi" || agent.WorkflowID == nil || *agent.WorkflowID != 801 {
		t.Fatalf("agent=%+v", agent)
	}
}
