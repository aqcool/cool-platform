package data

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"trpc.group/trpc-go/trpc-agent-go/artifact"
)

func TestCodeExecutorFromEnv_LocalBlockedByDefault(t *testing.T) {
	t.Setenv("MINDCORE_AGENT_CODE_EXECUTOR", "local")
	t.Setenv("MINDCORE_WORKFLOW_CODE_EXECUTOR", "local")
	t.Setenv(allowUnsafeLocalCodeExecEnv, "")

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	if exec := newAgentCodeExecutorFromEnv(logger); exec != nil {
		t.Fatalf("expected agent local code executor to be nil without %s=true", allowUnsafeLocalCodeExecEnv)
	}
	if exec := newWorkflowCodeExecutorFromEnv(logger); exec != nil {
		t.Fatalf("expected workflow local code executor to be nil without %s=true", allowUnsafeLocalCodeExecEnv)
	}

	t.Setenv(allowUnsafeLocalCodeExecEnv, "true")
	logBuf.Reset()
	if exec := newAgentCodeExecutorFromEnv(logger); exec == nil {
		t.Fatalf("expected agent local code executor when %s=true", allowUnsafeLocalCodeExecEnv)
	}
	if exec := newWorkflowCodeExecutorFromEnv(logger); exec == nil {
		t.Fatalf("expected workflow local code executor when %s=true", allowUnsafeLocalCodeExecEnv)
	}
	if !strings.Contains(logBuf.String(), "SECURITY WARNING") {
		t.Fatalf("expected security warning log when enabling unsafe local code executor, got: %s", logBuf.String())
	}
}

func TestValidateArtifactSession_PathTraversalBlocked(t *testing.T) {
	validInfo := artifact.SessionInfo{
		AppName:   "mindcore:1",
		UserID:    "42",
		SessionID: "sess-123_abc",
	}
	if err := validateArtifactSession(validInfo); err != nil {
		t.Fatalf("expected valid session info, got: %v", err)
	}
	if err := validateArtifactInput(validInfo, "workflow/exec-1/node-1/report.csv"); err != nil {
		t.Fatalf("expected valid nested filename, got: %v", err)
	}

	invalidSessionIDs := []string{
		"",
		"   ",
		"..",
		".",
		"../other",
		"a/b",
		`a\b`,
		"sess%2f1",
		"sess\x00id",
		"sess\nid",
		" lead",
	}
	for _, sid := range invalidSessionIDs {
		info := validInfo
		info.SessionID = sid
		if err := validateArtifactSession(info); err == nil {
			t.Errorf("expected validateArtifactSession to reject session_id=%q", sid)
		}
		if err := validateArtifactInput(info, "report.txt"); err == nil {
			t.Errorf("expected validateArtifactInput to reject session_id=%q", sid)
		}
	}

	for _, badFile := range []string{"", "../secret", "/etc/passwd", `a\b`, "a%2fb", "bad\x00name"} {
		if err := validateArtifactInput(validInfo, badFile); err == nil {
			t.Errorf("expected validateArtifactInput to reject filename=%q", badFile)
		}
	}
}
