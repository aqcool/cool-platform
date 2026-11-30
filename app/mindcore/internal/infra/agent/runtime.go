package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"trpc.group/trpc-go/trpc-agent-go/artifact"
	trpccodeexecutor "trpc.group/trpc-go/trpc-agent-go/codeexecutor"
	"trpc.group/trpc-go/trpc-agent-go/event"
	"trpc.group/trpc-go/trpc-agent-go/model"
	"trpc.group/trpc-go/trpc-agent-go/session"
	"trpc.group/trpc-go/trpc-agent-go/skill"
)

// RuntimeDeps holds the runtime services and repositories needed to resolve an
// Agent's bound capabilities and execute it through trpc-agent-go.
type RuntimeDeps struct {
	PluginRepo                   pluginbiz.PluginRepo
	Plugin                       external.Plugin    // backs plugin tool invocation
	Knowledge                    external.Knowledge // backs knowledge retrieval (also satisfies KnowledgeSearcher)
	DatabaseRepo                 biz.DatabaseRepo
	WorkflowRepo                 workflowbiz.WorkflowRepo
	Database                     external.Database
	TenantID                     func(context.Context) int64
	Session                      session.Service
	CodeExec                     trpccodeexecutor.CodeExecutor
	Artifact                     artifact.Service
	Skills                       skill.Repository
	ToolRecorder                 ToolRecorder
	WorkspaceExecAllowedCommands []string
	WorkspaceExecDeniedCommands  []string
	SkillRunAllowedCommands      []string
	SkillRunDeniedCommands       []string
	ModelResolver                ModelResolver
	WorkflowInvoker              external.SubWorkflow
}

// ModelResolver builds a tenant-scoped model and returns its run timeout.
type ModelResolver interface {
	Resolve(ctx context.Context, modelName string) (model.Model, time.Duration, error)
}

// runtime implements external.AgentRunner: it resolves Agent bindings into
// runtime capabilities, builds a per-run
// trpc-agent-go Runner, executes it, and re-emits streamed tokens.
type runtime struct {
	deps RuntimeDeps
	log  *slog.Logger
}

// NewRuntime builds the shared Agent runtime used by direct Agent runs and
// Workflow Agent nodes. It returns nil when required dependencies are absent.
func NewRuntime(deps RuntimeDeps, logger *slog.Logger) external.AgentRunner {
	if deps.PluginRepo == nil || deps.ModelResolver == nil {
		return nil
	}
	return &runtime{
		deps: deps,
		log:  logger.With("module", "infra/agent/runtime"),
	}
}

// BindWorkflowInvoker attaches the engine-backed Workflow invocation surface
// after provider construction. The engine owns the provider bundle, so this
// late binding avoids a construction cycle while keeping the runner reusable.
func BindWorkflowInvoker(runner external.AgentRunner, invoker external.SubWorkflow) {
	if r, ok := runner.(*runtime); ok {
		r.deps.WorkflowInvoker = invoker
	}
}

func (r *runtime) Run(ctx context.Context, req *external.AgentRunRequest, onToken func(string) error) (*external.AgentRunResult, error) {
	return r.run(ctx, req, func(runtimeEvent *external.AgentRuntimeEvent) error {
		if runtimeEvent == nil || runtimeEvent.Type != "message.delta" || onToken == nil {
			return nil
		}
		return onToken(runtimeEvent.Content)
	})
}

func (r *runtime) RunEvents(ctx context.Context, req *external.AgentRunRequest, emit external.AgentRuntimeEventEmitter) (*external.AgentRunResult, error) {
	return r.run(ctx, req, emit)
}

func (r *runtime) run(ctx context.Context, req *external.AgentRunRequest, emit external.AgentRuntimeEventEmitter) (*external.AgentRunResult, error) {
	cfg, err := r.buildRunnerConfig(ctx, req)
	if err != nil {
		return nil, err
	}
	if req.AgentID > 0 || req.AgentRunID > 0 || req.WorkflowID > 0 || req.ExecutionID > 0 {
		runID := req.ExecutionID
		if runID == 0 {
			runID = req.AgentRunID
		}
		ctx = workflow.WithRunMetadata(ctx, workflow.RunMetadata{
			RunID:      runID,
			WorkflowID: req.WorkflowID,
			AgentID:    req.AgentID,
		})
	}
	// 始终创建可取消子 context，确保 emit 失败或早退时立即中止底层 Runner goroutine。
	var cancel context.CancelFunc
	if cfg.RunTimeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, cfg.RunTimeout)
	} else {
		ctx, cancel = context.WithCancel(ctx)
	}
	defer cancel()
	ar, err := NewRunner(cfg)
	if err != nil {
		return nil, err
	}
	defer ar.Close()
	ctx = external.WithWorkflowToolContext(ctx, external.WorkflowToolContext{
		AgentID: req.AgentID,
		Runtime: map[string]any{
			"trpc_session_id":       req.SessionID,
			"trpc_session_app_name": req.AppName,
			"trpc_session_user_id":  req.UserID,
			"agent_run_id":          req.AgentRunID,
			"agent_workflow_id":     req.WorkflowID,
			"agent_execution_id":    req.ExecutionID,
		},
	})

	var traceID string
	var spanID string
	eventChan, err := ar.Run(ctx, &RunRequest{
		UserID:   req.UserID,
		Session:  req.SessionID,
		UserText: req.UserPrompt,
		TraceStartedFn: func(rootTraceID, rootSpanID string) {
			traceID = rootTraceID
			spanID = rootSpanID
		},
	})
	if err != nil {
		return nil, err
	}

	var contentBuilder strings.Builder
	var artifactRefs []external.ArtifactRef
	for ev := range eventChan {
		// Surface API-level errors carried inside events.
		if ev != nil && ev.Error != nil {
			cancel()
			return nil, fmt.Errorf("agent run: %s", ev.Error.Message)
		}
		artifactRefs = append(artifactRefs, artifactRefsFromEvent(ev)...)
		for _, runtimeEvent := range runtimeEventsFromEvent(ev) {
			if runtimeEvent.Type == "artifact.created" {
				runtimeEvent.Data["session_id"] = req.SessionID
			}
			if emit != nil {
				if err := emit(runtimeEvent); err != nil {
					cancel()
					return nil, err
				}
			}
		}
		if ev != nil && len(ev.Choices) > 0 {
			for _, choice := range ev.Choices {
				delta := choice.Delta.Content
				if delta == "" {
					// End-of-stream aggregated message: capture once for the final result.
					msg := choice.Message
					if msg.Role == model.RoleAssistant && msg.Content != "" {
						contentBuilder.Reset()
						contentBuilder.WriteString(msg.Content)
					}
					continue
				}
				contentBuilder.WriteString(delta)
			}
		}
	}
	if cfg.RunTimeout > 0 && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, fmt.Errorf("agent run timed out after %s", cfg.RunTimeout.Round(time.Second))
	}
	return &external.AgentRunResult{
		Content:      contentBuilder.String(),
		ArtifactRefs: dedupeArtifactRefs(artifactRefs),
		TraceID:      traceID,
		SpanID:       spanID,
	}, nil
}

func runtimeEventsFromEvent(ev *event.Event) []*external.AgentRuntimeEvent {
	if ev == nil {
		return nil
	}
	events := make([]*external.AgentRuntimeEvent, 0, 4)
	for _, ref := range artifactRefsFromEvent(ev) {
		events = append(events, &external.AgentRuntimeEvent{
			Type: "artifact.created",
			Data: map[string]any{
				"tool_call_id": ref.ToolCallID,
				"name":         ref.Name,
				"version":      ref.Version,
				"ref":          ref.Ref,
			},
		})
	}

	if ev.Response == nil {
		return events
	}
	if ev.Object == model.ObjectTypePreprocessingPlanning || ev.Object == model.ObjectTypePostprocessingPlanning {
		content := firstResponseContent(ev)
		events = append(events, &external.AgentRuntimeEvent{
			Type:    "plan.updated",
			Content: content,
			Data: map[string]any{
				"object": ev.Object,
				"tag":    ev.Tag,
			},
		})
	}

	seen := make(map[string]struct{})
	for _, choice := range ev.Choices {
		events = append(events, runtimeMessageEvents(choice.Delta, ev, seen, true)...)
		events = append(events, runtimeMessageEvents(choice.Message, ev, seen, false)...)
	}
	return events
}

func runtimeMessageEvents(message model.Message, ev *event.Event, seen map[string]struct{}, delta bool) []*external.AgentRuntimeEvent {
	if ev == nil {
		return nil
	}
	events := make([]*external.AgentRuntimeEvent, 0, len(message.ToolCalls)+2)
	if message.ReasoningContent != "" && (delta || ev.Object != model.ObjectTypeChatCompletion) {
		events = append(events, &external.AgentRuntimeEvent{
			Type:    "reasoning.delta",
			Content: message.ReasoningContent,
			Data:    map[string]any{"object": ev.Object},
		})
	}
	if delta && message.Content != "" {
		events = append(events, &external.AgentRuntimeEvent{
			Type:    "message.delta",
			Content: message.Content,
			Data:    map[string]any{"object": ev.Object},
		})
	}
	for _, call := range message.ToolCalls {
		key := "call:" + call.ID + ":" + call.Function.Name + ":" + string(call.Function.Arguments)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		eventType := "tool.started"
		if isKnowledgeTool(call.Function.Name) {
			eventType = "knowledge.started"
		} else if isSkillTool(call.Function.Name) {
			eventType = "skill.started"
		}
		events = append(events, &external.AgentRuntimeEvent{
			Type: eventType,
			Data: map[string]any{
				"tool_call_id": call.ID,
				"tool_name":    call.Function.Name,
				"arguments":    string(call.Function.Arguments),
				"stream":       delta,
			},
		})
	}
	if message.ToolID != "" {
		eventType := "tool.completed"
		if isKnowledgeTool(message.ToolName) {
			eventType = "knowledge.retrieved"
		} else if isSkillTool(message.ToolName) {
			eventType = "skill.completed"
		}
		events = append(events, &external.AgentRuntimeEvent{
			Type:    eventType,
			Content: message.Content,
			Data: map[string]any{
				"tool_call_id": message.ToolID,
				"tool_name":    message.ToolName,
				"output":       message.Content,
				"object":       ev.Object,
			},
		})
	}
	return events
}

func firstResponseContent(ev *event.Event) string {
	if ev == nil {
		return ""
	}
	for _, choice := range ev.Choices {
		if choice.Delta.Content != "" {
			return choice.Delta.Content
		}
		if choice.Message.Content != "" {
			return choice.Message.Content
		}
	}
	return ""
}

func isKnowledgeTool(name string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(name)), "knowledge_")
}

func isSkillTool(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.HasPrefix(name, "skill_")
}

func artifactRefsFromEvent(ev *event.Event) []external.ArtifactRef {
	if ev == nil || len(ev.StateDelta) == 0 {
		return nil
	}
	raw := ev.StateDelta[skill.StateKeyArtifacts]
	if len(raw) == 0 {
		return nil
	}
	payload := struct {
		ToolCallID string `json:"tool_call_id"`
		Artifacts  []struct {
			Name    string `json:"name"`
			Version int    `json:"version"`
			Ref     string `json:"ref"`
		} `json:"artifacts"`
	}{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil
	}
	out := make([]external.ArtifactRef, 0, len(payload.Artifacts))
	for _, item := range payload.Artifacts {
		name := strings.TrimSpace(item.Name)
		ref := strings.TrimSpace(item.Ref)
		if name == "" && ref == "" {
			continue
		}
		out = append(out, external.ArtifactRef{
			ToolCallID: strings.TrimSpace(payload.ToolCallID),
			Name:       name,
			Version:    item.Version,
			Ref:        ref,
		})
	}
	return out
}

func dedupeArtifactRefs(in []external.ArtifactRef) []external.ArtifactRef {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]external.ArtifactRef, 0, len(in))
	for _, item := range in {
		key := item.ToolCallID + "\x00" + item.Name + "\x00" + item.Ref
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, item)
	}
	return out
}

// buildRunnerConfig resolves the agent bindings into RunnerConfig.
func (r *runtime) buildRunnerConfig(ctx context.Context, req *external.AgentRunRequest) (RunnerConfig, error) {
	cfg := RunnerConfig{
		SystemPrompt:                 req.SystemPrompt,
		Temperature:                  req.Temperature,
		MaxTokens:                    req.MaxTokens,
		MaxIterations:                req.MaxIterations,
		Planner:                      plannerConfigFromBotExtInfo(req.SkillsJSON),
		Session:                      r.deps.Session,
		CodeExecutor:                 r.deps.CodeExec,
		WorkspaceExecAllowedCommands: r.deps.WorkspaceExecAllowedCommands,
		WorkspaceExecDeniedCommands:  r.deps.WorkspaceExecDeniedCommands,
		Artifact:                     r.deps.Artifact,
		AppName:                      req.AppName,
		AgentID:                      req.AgentID,
		AgentRunID:                   req.AgentRunID,
		WorkflowID:                   req.WorkflowID,
		ExecutionID:                  req.ExecutionID,
		ToolRecorder:                 r.deps.ToolRecorder,
		SkillRunAllowedCommands:      r.deps.SkillRunAllowedCommands,
		SkillRunDeniedCommands:       r.deps.SkillRunDeniedCommands,
	}

	// Resolve the model instance (tenant-scoped).
	m, timeout, err := r.resolveModel(ctx, req.ModelName)
	if err != nil {
		return cfg, err
	}
	cfg.Model = m
	cfg.RunTimeout = timeout

	// Resolve plugin tool bindings into tool specs.
	tools, err := r.resolveTools(ctx, req.ToolsJSON)
	if err != nil {
		return cfg, err
	}
	cfg.PluginTools = tools
	cfg.Plugin = r.deps.Plugin

	workflowTools, err := r.resolveWorkflowTools(ctx, req.WorkflowsJSON)
	if err != nil {
		return cfg, err
	}
	cfg.WorkflowTools = workflowTools
	if r.deps.WorkflowInvoker != nil {
		cfg.WorkflowInvoker = r.deps.WorkflowInvoker.RunSubWorkflow
	}

	databases, err := r.resolveDatabases(ctx, req.DatabaseJSON)
	if err != nil {
		return cfg, err
	}
	cfg.DatabaseTools = databases
	cfg.Database = r.deps.Database

	skills, err := r.resolveSkills(req.SkillsJSON)
	if err != nil {
		return cfg, err
	}
	cfg.Skills = skills

	knowledgeBindings, err := knowledgeBindingsFromJSON(req.KnowledgeJSON)
	if err != nil {
		return cfg, err
	}
	if len(knowledgeBindings) > 0 {
		cfg.KnowledgeBindings = knowledgeBindings
		cfg.Knowledge = r.deps.Knowledge
	}
	return cfg, nil
}

func (r *runtime) resolveWorkflowTools(ctx context.Context, workflowsJSON string) ([]WorkflowToolSpec, error) {
	if strings.TrimSpace(workflowsJSON) == "" {
		return nil, nil
	}
	var rawItems []map[string]any
	if err := json.Unmarshal([]byte(workflowsJSON), &rawItems); err != nil {
		return nil, fmt.Errorf("agent runner: workflow bindings: %w", err)
	}
	tools := make([]WorkflowToolSpec, 0, len(rawItems))
	for _, raw := range rawItems {
		if firstString(raw, "role") != "tool" {
			continue
		}
		workflowID := firstInt64(raw, "workflow_id")
		if workflowID <= 0 {
			continue
		}
		name := firstString(raw, "name", "tool_name")
		description := firstString(raw, "description")
		if r.deps.WorkflowRepo != nil {
			workflow, err := r.deps.WorkflowRepo.FindByID(ctx, workflowID)
			if err != nil {
				return nil, err
			}
			if workflow == nil || (r.deps.TenantID != nil && workflow.TenantID != r.deps.TenantID(ctx)) {
				return nil, fmt.Errorf("agent runner: workflow tool %d is not available", workflowID)
			}
			if name == "" {
				name = workflow.Name
			}
		}
		if name == "" {
			name = fmt.Sprintf("workflow_%d", workflowID)
		}
		parameters, _ := raw["parameters"].(map[string]any)
		tools = append(tools, WorkflowToolSpec{
			WorkflowID:  workflowID,
			Name:        name,
			Description: description,
			Parameters:  parameters,
		})
	}
	return tools, nil
}

func (r *runtime) resolveModel(ctx context.Context, modelName string) (model.Model, time.Duration, error) {
	return r.deps.ModelResolver.Resolve(ctx, modelName)
}

// resolveTools parses the agent_tools binding JSON, looks up each tool entity
// for name/description/parameters + plugin_id, and projects them into tool specs.
func (r *runtime) resolveTools(ctx context.Context, toolsJSON string) ([]ToolSpec, error) {
	type bindingItem struct {
		ToolID int64 `json:"tool_id"`
		// Some configs nest the id under alternative keys; also accept top-level.
	}
	var rawItems []map[string]any
	if toolsJSON != "" {
		if err := json.Unmarshal([]byte(toolsJSON), &rawItems); err != nil {
			// Not a list — try single object.
			var single map[string]any
			if err2 := json.Unmarshal([]byte(toolsJSON), &single); err2 == nil {
				rawItems = []map[string]any{single}
			}
		}
	}
	specs := make([]ToolSpec, 0, len(rawItems))
	for _, raw := range rawItems {
		id := firstInt64(raw, "tool_id", "api_id", "id")
		if id <= 0 {
			continue
		}
		t, err := r.deps.PluginRepo.FindToolByID(ctx, id)
		if err != nil || t == nil {
			r.log.Warn(fmt.Sprintf("agent runner: tool %d not found: %v", id, err))
			continue
		}
		specs = append(specs, ToolSpec{
			Name:        t.Name,
			Description: t.Description,
			Parameters:  t.RequestParams,
			PluginID:    t.PluginID,
			ToolID:      t.ID,
		})
	}
	return specs, nil
}

func (r *runtime) resolveSkills(skillsJSON string) (skill.Repository, error) {
	names := skillNamesFromJSON(skillsJSON)
	if len(names) == 0 {
		return nil, nil
	}
	if r.deps.Skills == nil {
		return nil, fmt.Errorf("agent runner: skills are bound but skill repository is not configured")
	}
	allowed := make(map[string]struct{}, len(names))
	for _, name := range names {
		allowed[name] = struct{}{}
	}
	return skill.NewFilteredRepository(r.deps.Skills, func(ctx context.Context, summary skill.Summary) bool {
		_, ok := allowed[summary.Name]
		return ok
	}), nil
}

func (r *runtime) resolveDatabases(ctx context.Context, databaseJSON string) ([]DatabaseToolSpec, error) {
	var rawItems []map[string]any
	if databaseJSON != "" {
		if err := json.Unmarshal([]byte(databaseJSON), &rawItems); err != nil {
			var single map[string]any
			if err2 := json.Unmarshal([]byte(databaseJSON), &single); err2 == nil {
				rawItems = []map[string]any{single}
			}
		}
	}
	specs := make([]DatabaseToolSpec, 0, len(rawItems))
	for _, raw := range rawItems {
		id := firstInt64(raw, "source_id", "database_id", "id")
		if id <= 0 {
			continue
		}
		spec := DatabaseToolSpec{
			Name:        fmt.Sprintf("database_query_%d", id),
			Description: "Query bound MindCore database records.",
			DatabaseID:  id,
			AccessMode:  firstString(raw, "access_mode", "mode"),
		}
		if r.deps.DatabaseRepo != nil {
			db, err := r.deps.DatabaseRepo.FindByID(ctx, id)
			if err != nil {
				return nil, err
			}
			if db != nil {
				if strings.TrimSpace(db.Name) != "" {
					spec.Name = "database_" + db.Name
				}
				if strings.TrimSpace(db.TableDesc) != "" {
					spec.Description = db.TableDesc
				}
				spec.Fields = databaseFieldsForTool(db.FieldList)
			}
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

func databaseFieldsForTool(fields []*biz.DatabaseField) []DatabaseFieldSpec {
	out := make([]DatabaseFieldSpec, 0, len(fields))
	for _, field := range fields {
		if field == nil {
			continue
		}
		out = append(out, DatabaseFieldSpec{
			Name:        field.Name,
			Description: field.Desc,
			Type:        databaseFieldTypeName(field.Type),
			Required:    field.MustRequired,
			System:      field.IsSystemField,
		})
	}
	return out
}

func databaseFieldTypeName(t biz.DatabaseFieldType) string {
	switch t {
	case biz.DatabaseFieldTypeNumber:
		return "integer"
	case biz.DatabaseFieldTypeFloat:
		return "number"
	case biz.DatabaseFieldTypeBoolean:
		return "boolean"
	case biz.DatabaseFieldTypeDate:
		return "date"
	default:
		return "string"
	}
}

func knowledgeBindingsFromJSON(knowledgeJSON string) ([]KnowledgeBinding, error) {
	var items []map[string]any
	if strings.TrimSpace(knowledgeJSON) == "" {
		return nil, nil
	}
	if err := json.Unmarshal([]byte(knowledgeJSON), &items); err != nil {
		return nil, fmt.Errorf("agent runner: knowledge bindings: %w", err)
	}
	out := make([]KnowledgeBinding, 0, len(items))
	for _, it := range items {
		knowledgeID := firstInt64(it, "knowledge_id")
		if knowledgeID <= 0 {
			return nil, fmt.Errorf("agent runner: knowledge binding requires knowledge_id")
		}
		metadataFilter, _ := it["metadata_filter"].(map[string]any)
		out = append(out, KnowledgeBinding{
			KnowledgeID: knowledgeID,
			Config: external.KnowledgeSearchConfig{
				QueryMode:                 firstString(it, "query_mode"),
				VectorTopK:                int(firstInt64(it, "vector_top_k")),
				EntityTopK:                int(firstInt64(it, "entity_top_k")),
				RelationTopK:              int(firstInt64(it, "relation_top_k")),
				ChunkTopK:                 int(firstInt64(it, "chunk_top_k")),
				ScoreThreshold:            firstFloat64(it, "score_threshold"),
				RerankEnabled:             boolValue(it["rerank_enabled"]),
				RerankModelRef:            firstString(it, "rerank_model_ref"),
				VisualVerificationEnabled: boolValue(it["visual_verification_enabled"]),
				VisualVerificationTopK:    int(firstInt64(it, "visual_verification_top_k")),
				GraphHops:                 int(firstInt64(it, "graph_hops")),
				MetadataFilter:            metadataFilter,
				MaxEntityTokens:           int(firstInt64(it, "max_entity_tokens")),
				MaxRelationTokens:         int(firstInt64(it, "max_relation_tokens")),
				MaxChunkTokens:            int(firstInt64(it, "max_chunk_tokens")),
				MaxTotalTokens:            int(firstInt64(it, "max_total_tokens")),
			},
		})
	}
	return out, nil
}

// firstInt64 reads the first present int-like value for any of the given keys.
func firstInt64(m map[string]any, keys ...string) int64 {
	for _, k := range keys {
		switch v := m[k].(type) {
		case float64:
			if v == float64(int64(v)) {
				return int64(v)
			}
		case int:
			return int64(v)
		case int64:
			return v
		case json.Number:
			if n, err := v.Int64(); err == nil {
				return n
			}
		case string:
			var n int64
			fmt.Sscanf(v, "%d", &n)
			if n > 0 {
				return n
			}
		}
	}
	return 0
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func firstFloat64(m map[string]any, key string) float64 {
	switch value := m[key].(type) {
	case float64:
		return value
	case float32:
		return float64(value)
	case int:
		return float64(value)
	case int64:
		return float64(value)
	case json.Number:
		number, _ := value.Float64()
		return number
	default:
		return 0
	}
}

func skillNamesFromJSON(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return []string{raw}
	}
	return skillNamesFromValue(v)
}

func plannerConfigFromBotExtInfo(raw string) PlannerConfig {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return PlannerConfig{}
	}
	var root map[string]any
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		return PlannerConfig{}
	}
	plannerValue, ok := root["planner"]
	if !ok {
		return PlannerConfig{}
	}
	cfg := PlannerConfig{}
	switch v := plannerValue.(type) {
	case bool:
		cfg.Enabled = v
	case string:
		cfg.Enabled = strings.TrimSpace(v) != "" && !strings.EqualFold(strings.TrimSpace(v), "false")
		cfg.Type = strings.TrimSpace(v)
	case map[string]any:
		cfg.Enabled = boolValue(v["enabled"])
		if cfg.Enabled || v["enabled"] == nil {
			cfg.Enabled = true
		}
		cfg.Type = firstString(v, "type", "mode", "planner_type")
		cfg.ReasoningEffort = firstString(v, "reasoning_effort", "reasoningEffort")
		if enabled, ok := optionalBoolValue(v["thinking_enabled"], v["thinkingEnabled"], v["thinking"]); ok {
			cfg.ThinkingEnabled = &enabled
		}
		cfg.ThinkingTokens = int(firstInt64(v, "thinking_tokens", "thinkingTokens"))
	}
	return cfg
}

func boolValue(v any) bool {
	b, _ := optionalBoolValue(v)
	return b
}

func optionalBoolValue(values ...any) (bool, bool) {
	for _, v := range values {
		switch x := v.(type) {
		case bool:
			return x, true
		case string:
			switch strings.ToLower(strings.TrimSpace(x)) {
			case "true", "1", "yes", "on", "enabled":
				return true, true
			case "false", "0", "no", "off", "disabled":
				return false, true
			}
		}
	}
	return false, false
}

func skillNamesFromValue(v any) []string {
	switch x := v.(type) {
	case []any:
		out := make([]string, 0, len(x))
		seen := map[string]struct{}{}
		for _, item := range x {
			for _, name := range skillNamesFromValue(item) {
				if _, ok := seen[name]; ok {
					continue
				}
				seen[name] = struct{}{}
				out = append(out, name)
			}
		}
		return out
	case map[string]any:
		for _, key := range []string{"skills", "skill_names", "skill_list"} {
			if names := skillNamesFromValue(x[key]); len(names) > 0 {
				return names
			}
		}
		for _, key := range []string{"name", "skill", "skill_name", "id"} {
			if name, ok := x[key].(string); ok && strings.TrimSpace(name) != "" {
				return []string{strings.TrimSpace(name)}
			}
		}
	case string:
		if name := strings.TrimSpace(x); name != "" {
			return []string{name}
		}
	}
	return nil
}

// Compile-time check.
var _ external.AgentRunner = (*runtime)(nil)
