package biz

import "testing"

func TestParseAgentResourceRefs_KnowledgeBaseIDs(t *testing.T) {
	cfg := &AgentVersionConfig{
		KnowledgeConfig: `{"knowledge_base_ids":["42","7"]}`,
	}
	refs := parseAgentResourceRefs(cfg)
	if len(refs.KnowledgeIDs) != 2 {
		t.Fatalf("knowledge ids=%v want 2", refs.KnowledgeIDs)
	}
	if refs.KnowledgeIDs[0] != 42 && refs.KnowledgeIDs[1] != 7 {
		t.Fatalf("knowledge ids=%v", refs.KnowledgeIDs)
	}
}

func TestParseAgentResourceRefs_VariablesMetaNotTool(t *testing.T) {
	cfg := &AgentVersionConfig{
		ToolsConfig: `{"variables_meta_id":811340482392133}`,
	}
	refs := parseAgentResourceRefs(cfg)
	if len(refs.ToolIDs) != 0 {
		t.Fatalf("tool ids=%v want empty", refs.ToolIDs)
	}
	if refs.VariablesMetaID != 811340482392133 {
		t.Fatalf("variables_meta_id=%d", refs.VariablesMetaID)
	}
}

func TestParseShortcutCommandIDList(t *testing.T) {
	cfg := &AgentVersionConfig{ToolsConfig: `["42","7"]`}
	refs := parseAgentResourceRefs(cfg)
	if len(refs.ShortcutCommandIDs) != 2 {
		t.Fatalf("shortcut ids=%v", refs.ShortcutCommandIDs)
	}
}

func TestWorkflowIDFromInfoList(t *testing.T) {
	raw := `[{"workflow_id":801}]`
	if got := workflowIDFromInfoList(raw); got != 801 {
		t.Fatalf("got %d", got)
	}
}
