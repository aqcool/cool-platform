package external

import "context"

// AgentRunRequest carries the inputs an LLM node needs to run an autonomous
// tool-calling loop via the trpc-agent-go Runner.
//
// All fields are projections of data already available in the workflow node
// (node.Data) or the execution context (agent runtime vars), so nodes can
// populate this without importing any trpc-agent-go types.
type AgentRunRequest struct {
	ModelName     string  // model name (falls back to agent default when empty)
	SystemPrompt  string  // system instruction
	UserPrompt    string  // user message text
	Temperature   float64 // 0 = provider default
	MaxTokens     int     // 0 = provider default
	MaxIterations int     // 0 = framework default
	ToolsJSON     string  // raw agent_tools binding JSON (list of tool configs)
	KnowledgeJSON string  // raw knowledge_config binding JSON (list of knowledge configs)
	DatabaseJSON  string  // raw agent_databases binding JSON (list of database configs)
	SkillsJSON    string  // raw agent bot_ext_info JSON (skills list)
	WorkflowsJSON string  // raw agent_workflows binding JSON; role=tool becomes callable workflow tools
	AppName       string
	UserID        string
	SessionID     string
	AgentID       int64
	AgentRunID    int64
	WorkflowID    int64
	ExecutionID   int64
}

// AgentRunResult is the outcome of an autonomous run.
type AgentRunResult struct {
	Content      string        // final aggregated assistant content
	ArtifactRefs []ArtifactRef // artifact:// refs emitted by trpc tools
	TraceID      string        // OpenTelemetry trace id for the trpc-agent-go root span
	SpanID       string        // OpenTelemetry span id for the trpc-agent-go root span
}

// AgentRuntimeEvent is the framework-neutral projection of one trpc-agent-go
// event. The workflow and public Agent chat surfaces consume the same event
// names, so neither surface needs to understand trpc-agent-go model types.
type AgentRuntimeEvent struct {
	Type    string
	Content string
	Data    map[string]any
}

// AgentRuntimeEventEmitter receives projected runtime events in execution
// order. Content deltas are emitted as message.delta events.
type AgentRuntimeEventEmitter func(*AgentRuntimeEvent) error

// ArtifactRef identifies an artifact produced during an agent run.
type ArtifactRef struct {
	ToolCallID string `json:"tool_call_id,omitempty"`
	Name       string `json:"name,omitempty"`
	Version    int    `json:"version,omitempty"`
	Ref        string `json:"ref,omitempty"`
}

// AgentRunner optionally lets an Agent node delegate to the trpc-agent-go
// autonomous loop instead of a single chat turn. The implementation lives in
// infra/agent; nodes access it via Providers.AgentRunner (nil when disabled).
//
// OnStream is invoked for each incremental content delta so the node can
// surface tokens through the workflow StreamEmit callback.
type AgentRunner interface {
	Run(ctx context.Context, req *AgentRunRequest, onToken func(string) error) (*AgentRunResult, error)
}

// RuntimeEventAgentRunner exposes the full runtime event stream for surfaces
// that need to render tools, knowledge, planning, reasoning, or artifacts.
// AgentRunner remains the execution contract for workflow nodes that only
// need assistant text.
type RuntimeEventAgentRunner interface {
	RunEvents(ctx context.Context, req *AgentRunRequest, emit AgentRuntimeEventEmitter) (*AgentRunResult, error)
}
