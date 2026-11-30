package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"

	"trpc.group/trpc-go/trpc-agent-go/agent"
	"trpc.group/trpc-go/trpc-agent-go/agent/llmagent"
	"trpc.group/trpc-go/trpc-agent-go/artifact"
	"trpc.group/trpc-go/trpc-agent-go/codeexecutor"
	"trpc.group/trpc-go/trpc-agent-go/event"
	"trpc.group/trpc-go/trpc-agent-go/model"
	"trpc.group/trpc-go/trpc-agent-go/planner"
	"trpc.group/trpc-go/trpc-agent-go/planner/builtin"
	"trpc.group/trpc-go/trpc-agent-go/planner/react"
	"trpc.group/trpc-go/trpc-agent-go/runner"
	"trpc.group/trpc-go/trpc-agent-go/session"
	"trpc.group/trpc-go/trpc-agent-go/skill"
	"trpc.group/trpc-go/trpc-agent-go/tool"
)

// RunnerConfig assembles everything an Agent "autonomous tool-calling" run needs.
// The LLM node builds this from the agent bindings + integration config and
// passes it to NewRunner to obtain a single-use Runner.
type RunnerConfig struct {
	Model                        model.Model // already tenant-resolved (agent.NewModel)
	SystemPrompt                 string
	Temperature                  float64
	MaxTokens                    int
	RunTimeout                   time.Duration
	PluginTools                  []ToolSpec      // agent-bound plugin tools to expose
	Plugin                       external.Plugin // backing plugin provider (required when PluginTools non-empty)
	WorkflowTools                []WorkflowToolSpec
	WorkflowInvoker              func(context.Context, int64, string) (string, error)
	DatabaseTools                []DatabaseToolSpec
	Database                     external.Database
	KnowledgeBindings            []KnowledgeBinding
	Knowledge                    KnowledgeSearcher
	MaxIterations                int // 0 = framework default
	Planner                      PlannerConfig
	Session                      session.Service
	CodeExecutor                 codeexecutor.CodeExecutor
	WorkspaceExecAllowedCommands []string
	WorkspaceExecDeniedCommands  []string
	Artifact                     artifact.Service
	Skills                       skill.Repository
	SkillRunAllowedCommands      []string
	SkillRunDeniedCommands       []string
	AppName                      string
	AgentID                      int64
	AgentRunID                   int64
	WorkflowID                   int64
	ExecutionID                  int64
	ToolRecorder                 ToolRecorder
}

// PlannerConfig controls trpc-agent-go planning support for a single Agent run.
// It is intentionally opt-in because planners can alter prompts, thinking
// parameters, and token usage.
type PlannerConfig struct {
	Enabled         bool
	Type            string
	ReasoningEffort string
	ThinkingEnabled *bool
	ThinkingTokens  int
}

// RunRequest is a single autonomous run.
type RunRequest struct {
	UserID         string
	Session        string
	UserText       string
	TraceStartedFn func(traceID, spanID string)
}

// Runner runs one autonomous tool-calling loop and returns a channel of events
// the caller drains to surface streamed tokens and tool activity.
type Runner interface {
	Run(ctx context.Context, req *RunRequest) (<-chan *event.Event, error)
	Close() error
}

// ToolCallRecord is a framework-neutral audit record for an agent tool call.
type ToolCallRecord struct {
	ToolCallID   string
	ToolName     string
	PluginID     int64
	ToolID       int64
	AgentID      int64
	WorkflowID   int64
	ExecutionID  int64
	RequestJSON  string
	ResponseJSON string
	Status       int
	ErrorMessage string
	DurationMs   int64
}

// ToolRecorder persists agent tool-call audit records.
type ToolRecorder interface {
	RecordAgentToolCall(context.Context, *ToolCallRecord) (int64, error)
}

// agentRunner wires an LLMAgent into a trpc-agent-go runner.
type agentRunner struct {
	agent          agent.Agent
	runner         runner.Runner
	spanAttributes []attribute.KeyValue
}

// NewRunner builds a one-shot Runner from RunnerConfig. Plugin tools and the
// knowledge retriever are wrapped via agent so the agent loop can call them.
// The returned Runner must be Close()d after the run completes.
func NewRunner(cfg RunnerConfig) (Runner, error) {
	opts := []llmagent.Option{
		llmagent.WithModel(cfg.Model),
		llmagent.WithInstruction(cfg.SystemPrompt),
	}
	gen := model.GenerationConfig{}
	if cfg.Temperature != 0 {
		gen.Temperature = &cfg.Temperature
	}
	if cfg.MaxTokens > 0 {
		gen.MaxTokens = &cfg.MaxTokens
	}
	opts = append(opts, llmagent.WithGenerationConfig(gen))
	if cfg.MaxIterations > 0 {
		opts = append(opts, llmagent.WithMaxToolIterations(cfg.MaxIterations))
	}
	if p := newPlanner(cfg.Planner); p != nil {
		opts = append(opts, llmagent.WithPlanner(p))
	}
	if len(cfg.KnowledgeBindings) > 0 {
		if cfg.Knowledge == nil {
			return nil, fmt.Errorf("agent: knowledge bindings set but Knowledge provider is nil")
		}
		opts = append(opts, llmagent.WithKnowledge(NewKnowledge(cfg.Knowledge, cfg.KnowledgeBindings)))
	}
	if cfg.CodeExecutor != nil {
		opts = append(opts,
			llmagent.WithCodeExecutor(cfg.CodeExecutor),
			llmagent.WithEnableCodeExecutionResponseProcessor(false),
			llmagent.WithWorkspaceExecSurfaceEnabled(true),
		)
		if len(cfg.WorkspaceExecAllowedCommands) > 0 {
			opts = append(opts, llmagent.WithWorkspaceExecAllowedCommands(cfg.WorkspaceExecAllowedCommands...))
		}
		if len(cfg.WorkspaceExecDeniedCommands) > 0 {
			opts = append(opts, llmagent.WithWorkspaceExecDeniedCommands(cfg.WorkspaceExecDeniedCommands...))
		}
	}
	if cfg.Skills != nil {
		opts = append(opts,
			llmagent.WithSkills(cfg.Skills),
			llmagent.WithSkillToolProfile(llmagent.SkillToolProfileFull),
			llmagent.WithSkillLoadMode(llmagent.SkillLoadModeTurn),
			llmagent.WithSkillRunRequireSkillLoaded(false),
			llmagent.WithSkillsLoadedContentInToolResults(true),
		)
		if len(cfg.SkillRunAllowedCommands) > 0 {
			opts = append(opts, llmagent.WithSkillRunAllowedCommands(cfg.SkillRunAllowedCommands...))
		}
		if len(cfg.SkillRunDeniedCommands) > 0 {
			opts = append(opts, llmagent.WithSkillRunDeniedCommands(cfg.SkillRunDeniedCommands...))
		}
	}

	toolIDs := map[string]ToolSpec{}
	allTools := make([]tool.Tool, 0, len(cfg.PluginTools)+len(cfg.WorkflowTools)+len(cfg.DatabaseTools))
	if len(cfg.PluginTools) > 0 {
		if cfg.Plugin == nil {
			return nil, fmt.Errorf("agent: PluginTools set but Plugin provider is nil")
		}
		for _, spec := range cfg.PluginTools {
			ct, err := NewPluginTool(spec, cfg.Plugin)
			if err != nil {
				return nil, err
			}
			if decl := ct.Declaration(); decl != nil {
				toolIDs[decl.Name] = spec
			}
			allTools = append(allTools, ct)
		}
	}
	if len(cfg.WorkflowTools) > 0 {
		if cfg.WorkflowInvoker == nil {
			return nil, fmt.Errorf("agent: workflow tools configured but invoker is nil")
		}
		for _, spec := range cfg.WorkflowTools {
			wt, err := NewWorkflowTool(spec, cfg.WorkflowInvoker)
			if err != nil {
				return nil, err
			}
			allTools = append(allTools, wt)
		}
	}
	if len(cfg.DatabaseTools) > 0 {
		if cfg.Database == nil {
			return nil, fmt.Errorf("agent: DatabaseTools set but Database provider is nil")
		}
		for _, spec := range cfg.DatabaseTools {
			ct, err := NewDatabaseTool(spec, cfg.Database)
			if err != nil {
				return nil, err
			}
			allTools = append(allTools, ct)
		}
	}
	// llmagent.WithTools 会替换已注册工具切片，必须合并后一次性注册，避免多类工具互相覆盖。
	if len(allTools) > 0 {
		opts = append(opts, llmagent.WithTools(allTools))
	}
	if cfg.ToolRecorder != nil {
		opts = append(opts, llmagent.WithToolCallbacks(newToolAuditCallbacks(cfg, toolIDs)))
	}

	ag := llmagent.New("workflow-llm-agent", opts...)
	appName := cfg.AppName
	if appName == "" {
		appName = "cool-platform-mindcore"
	}
	runnerOpts := []runner.Option{}
	if cfg.Session != nil {
		runnerOpts = append(runnerOpts, runner.WithSessionService(cfg.Session))
	}
	if cfg.Artifact != nil {
		runnerOpts = append(runnerOpts, runner.WithArtifactService(cfg.Artifact))
	}
	r := runner.NewRunner(appName, ag, runnerOpts...)
	return &agentRunner{agent: ag, runner: r, spanAttributes: mindcoreSpanAttributes(cfg)}, nil
}

func newPlanner(cfg PlannerConfig) planner.Planner {
	if !cfg.Enabled {
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Type)) {
	case "", "builtin", "thinking":
		opts := builtin.Options{}
		if s := strings.TrimSpace(cfg.ReasoningEffort); s != "" {
			opts.ReasoningEffort = &s
		}
		if cfg.ThinkingEnabled != nil {
			opts.ThinkingEnabled = cfg.ThinkingEnabled
		}
		if cfg.ThinkingTokens > 0 {
			opts.ThinkingTokens = &cfg.ThinkingTokens
		}
		return builtin.New(opts)
	case "react", "re_act", "re-act":
		return react.New()
	default:
		return nil
	}
}

// Run executes one autonomous loop. ctx cancellation propagates to the model
// and tool calls (spec FR-013).
func (a *agentRunner) Run(ctx context.Context, req *RunRequest) (<-chan *event.Event, error) {
	if req == nil {
		return nil, fmt.Errorf("agent: nil RunRequest")
	}
	userID := req.UserID
	if userID == "" {
		userID = "workflow"
	}
	session := req.Session
	if session == "" {
		session = "workflow-session"
	}
	runOpts := []agent.RunOption{
		agent.WithStream(true),
		agent.WithSpanAttributes(append(a.spanAttributes,
			attribute.String("mindcore.session_id", session),
			attribute.String("mindcore.user_id", userID),
		)...),
		agent.WithTraceStartedCallback(func(spanContext oteltrace.SpanContext) {
			if req.TraceStartedFn == nil || !spanContext.IsValid() {
				return
			}
			req.TraceStartedFn(spanContext.TraceID().String(), spanContext.SpanID().String())
		}),
	}
	return a.runner.Run(ctx, userID, session, model.NewUserMessage(req.UserText), runOpts...)
}

func (a *agentRunner) Close() error { return a.runner.Close() }

func mindcoreSpanAttributes(cfg RunnerConfig) []attribute.KeyValue {
	attrs := []attribute.KeyValue{
		attribute.String("mindcore.runtime", "trpc-agent-go"),
	}
	if cfg.AgentID > 0 {
		attrs = append(attrs, attribute.Int64("mindcore.agent_id", cfg.AgentID))
	}
	if cfg.AgentRunID > 0 {
		attrs = append(attrs, attribute.Int64("mindcore.agent_run_id", cfg.AgentRunID))
	}
	if cfg.WorkflowID > 0 {
		attrs = append(attrs, attribute.Int64("mindcore.workflow_id", cfg.WorkflowID))
	}
	if cfg.ExecutionID > 0 {
		attrs = append(attrs, attribute.Int64("mindcore.workflow_execution_id", cfg.ExecutionID))
	}
	return attrs
}

func newToolAuditCallbacks(cfg RunnerConfig, toolIDs map[string]ToolSpec) *tool.Callbacks {
	callbacks := tool.NewCallbacks(tool.WithContinueOnError(true))
	started := sync.Map{}
	callbacks.RegisterBeforeTool(func(ctx context.Context, args *tool.BeforeToolArgs) (*tool.BeforeToolResult, error) {
		if args != nil && args.ToolCallID != "" {
			started.Store(args.ToolCallID, time.Now())
		}
		return nil, nil
	})
	callbacks.RegisterAfterTool(func(ctx context.Context, args *tool.AfterToolArgs) (*tool.AfterToolResult, error) {
		if args == nil || cfg.ToolRecorder == nil {
			return nil, nil
		}
		start := time.Now()
		if v, ok := started.Load(args.ToolCallID); ok {
			if t, ok := v.(time.Time); ok {
				start = t
			}
			started.Delete(args.ToolCallID)
		}
		status := 1
		errMsg := ""
		if args.Error != nil {
			status = 2
			errMsg = args.Error.Error()
		}
		spec := toolIDs[args.ToolName]
		executionID := cfg.ExecutionID
		if executionID == 0 {
			executionID = cfg.AgentRunID
		}
		if _, err := cfg.ToolRecorder.RecordAgentToolCall(ctx, &ToolCallRecord{
			ToolCallID:   args.ToolCallID,
			ToolName:     args.ToolName,
			PluginID:     spec.PluginID,
			ToolID:       spec.ToolID,
			AgentID:      cfg.AgentID,
			WorkflowID:   cfg.WorkflowID,
			ExecutionID:  executionID,
			RequestJSON:  string(args.Arguments),
			ResponseJSON: marshalToolAuditJSON(args.Result),
			Status:       status,
			ErrorMessage: errMsg,
			DurationMs:   time.Since(start).Milliseconds(),
		}); err != nil {
			return nil, nil
		}
		return nil, nil
	})
	return callbacks
}

func marshalToolAuditJSON(v any) string {
	if v == nil {
		return ""
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}
