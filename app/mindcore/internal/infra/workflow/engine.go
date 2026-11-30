package workflow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/nodes"

	"log/slog"
	trpcgraph "trpc.group/trpc-go/trpc-agent-go/graph"
)

// Engine executes VueFlow workflow definitions.
type Engine struct {
	providers       *external.Providers
	registry        *nodes.Registry
	recorder        ExecutionRecorder
	checkpointSaver trpcgraph.CheckpointSaver
	runControl      RunControl
	runtimeOwner    string
	log             *slog.Logger
	active          sync.Map // runID -> *activeRunControl
	compileCacheMu  sync.RWMutex
	compileCache    map[string]*GraphAgentRuntime
}

type activeRunControl struct {
	cancel context.CancelFunc

	mu        sync.RWMutex
	interrupt func(...trpcgraph.GraphInterruptOption)
	pause     bool
}

func (c *activeRunControl) cancelRun() bool {
	if c == nil || c.cancel == nil {
		return false
	}
	c.cancel()
	return true
}

func (c *activeRunControl) setInterrupt(interrupt func(...trpcgraph.GraphInterruptOption)) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.interrupt = interrupt
	pauseRequested := c.pause
	c.mu.Unlock()
	if pauseRequested && interrupt != nil {
		interrupt()
	}
}

func (c *activeRunControl) clearInterrupt() {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.interrupt = nil
	c.mu.Unlock()
}

func (c *activeRunControl) requestPause() bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	c.pause = true
	interrupt := c.interrupt
	c.mu.Unlock()
	if interrupt == nil {
		// Latch requests received before trpc installs its interrupt function.
		return true
	}
	// Deliberately do not set a forced-interrupt timeout. The runtime waits for
	// the current BSP step to finish and checkpoints before the next one. This
	// avoids turning a pause request into cancellation of an in-flight side
	// effect whose upstream result may already have committed.
	interrupt()
	return true
}

// WithCheckpointSaver enables durable trpc StateGraph checkpoints. The saver
// is stateless and resolves tenant/run scope from context plus lineage and
// namespace from the graph checkpoint config.
func (e *Engine) WithCheckpointSaver(saver trpcgraph.CheckpointSaver) *Engine {
	if e != nil {
		e.checkpointSaver = saver
	}
	return e
}

// WithRunControl enables cross-replica pause delivery and execution leases.
func (e *Engine) WithRunControl(control RunControl) *Engine {
	if e != nil {
		e.runControl = control
	}
	return e
}

// NewEngine creates a workflow engine. providers must be a stable pointer (SubWorkflow may be set after construction).
func NewEngine(providers *external.Providers, recorder ExecutionRecorder, logger *slog.Logger) *Engine {
	if providers == nil {
		providers = &external.Providers{}
	}
	return &Engine{
		providers:    providers,
		registry:     nodes.NewRegistry(),
		recorder:     recorder,
		runtimeOwner: newRuntimeOwner(),
		compileCache: make(map[string]*GraphAgentRuntime),
		log:          logger,
	}
}

func newRuntimeOwner() string {
	hostname, err := os.Hostname()
	if err != nil || hostname == "" {
		hostname = "mindcore"
	}
	return fmt.Sprintf("%s:%d:%d", hostname, os.Getpid(), time.Now().UnixNano())
}

// RuntimeOwner identifies this MindCore process for resume lease claims.
func (e *Engine) RuntimeOwner() string {
	if e == nil {
		return ""
	}
	return e.runtimeOwner
}

// RunParams holds execution parameters.
type RunParams struct {
	WorkflowID    int64
	Definition    string
	InputJSON     string
	TriggerSource string
	AgentID       int64
	Runtime       map[string]any
	Mode          int32 // 1=debug 2=release

	// Resume fields are only valid for typed trpc graph executions. They keep
	// the same business run, invocation and checkpoint lineage.
	LineageID                string
	CheckpointNamespace      string
	CheckpointID             string
	ResumeValue              any
	ResumeMap                map[string]any
	Resuming                 bool
	AllowAutomaticCheckpoint bool
	AllowSideEffectReplay    bool
}

// ResumeParams identifies a durable trpc graph execution to continue.
type ResumeParams struct {
	RunID                    int64
	WorkflowID               int64
	Definition               string
	InputJSON                string
	AgentID                  int64
	Runtime                  map[string]any
	LineageID                string
	CheckpointNamespace      string
	CheckpointID             string
	ResumeValue              any
	ResumeMap                map[string]any
	AllowAutomaticCheckpoint bool
	AllowSideEffectReplay    bool
}

// RunWorkflow executes a workflow synchronously.
func (e *Engine) RunWorkflow(ctx context.Context, workflowID int64, definition string, inputJSON string, triggerSource string, agentID int64) (int64, string, error) {
	return e.RunWorkflowWithContext(ctx, workflowID, definition, inputJSON, triggerSource, agentID, nil)
}

// RunWorkflowWithContext executes a workflow synchronously with runtime variables.
func (e *Engine) RunWorkflowWithContext(ctx context.Context, workflowID int64, definition string, inputJSON string, triggerSource string, agentID int64, runtime map[string]any) (int64, string, error) {
	mode := int32(1)
	runID, err := e.allocateRunID(ctx, RunParams{
		WorkflowID: workflowID, Mode: mode,
		InputJSON: inputJSON, AgentID: agentID,
	})
	if err != nil {
		return 0, "", err
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	e.registerRun(runID, cancel)
	defer e.unregisterRun(runID)

	return e.runWithRunID(runCtx, RunParams{
		WorkflowID:    workflowID,
		Definition:    definition,
		InputJSON:     inputJSON,
		TriggerSource: triggerSource,
		AgentID:       agentID,
		Runtime:       runtime,
		Mode:          mode,
	}, runID, nil)
}

func (e *Engine) runWithRunID(ctx context.Context, p RunParams, runID int64, stream *StreamReader) (int64, string, error) {
	return e.run(ctx, p, runID, stream)
}

// RunWorkflowStream executes a workflow asynchronously and returns a stream reader.
func (e *Engine) RunWorkflowStream(ctx context.Context, workflowID int64, definition string, inputJSON string, triggerSource string, agentID int64) (int64, *StreamReader, error) {
	return e.RunWorkflowStreamWithContext(ctx, workflowID, definition, inputJSON, triggerSource, agentID, nil)
}

// RunWorkflowStreamWithContext executes a workflow asynchronously with runtime variables.
func (e *Engine) RunWorkflowStreamWithContext(ctx context.Context, workflowID int64, definition string, inputJSON string, triggerSource string, agentID int64, runtime map[string]any) (int64, *StreamReader, error) {
	p := RunParams{
		WorkflowID:    workflowID,
		Definition:    definition,
		InputJSON:     inputJSON,
		TriggerSource: triggerSource,
		AgentID:       agentID,
		Runtime:       runtime,
		Mode:          1,
	}

	runID, err := e.allocateRunID(ctx, p)
	if err != nil {
		return 0, nil, err
	}

	reader := NewStreamReaderWithContext(ctx, true)
	go func() {
		runCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		e.registerRun(runID, cancel)
		defer e.unregisterRun(runID)
		_, output, runErr := e.runWithRunID(runCtx, p, runID, reader)
		reader.complete(output, runErr)
	}()
	return runID, reader, nil
}

// CancelRun cancels an in-flight workflow run by ID.
func (e *Engine) CancelRun(runID int64) bool {
	if v, ok := e.active.Load(runID); ok {
		if control, ok := v.(*activeRunControl); ok {
			return control.cancelRun()
		}
	}
	return false
}

// PauseRun asks a typed trpc graph run to stop at the next safe BSP boundary
// and save an interrupt checkpoint.
func (e *Engine) PauseRun(runID int64) bool {
	if e == nil || e.checkpointSaver == nil {
		return false
	}
	notified := false
	if e.runControl != nil {
		if err := e.runControl.NotifyPause(runID); err != nil {
			if e.log != nil {
				e.log.Warn("publish workflow pause notification", "run_id", runID, "error", err)
			}
		} else {
			notified = true
		}
	}
	if v, ok := e.active.Load(runID); ok {
		if control, ok := v.(*activeRunControl); ok {
			return control.requestPause() || notified
		}
	}
	return notified
}

func (e *Engine) registerRun(runID int64, cancel context.CancelFunc) {
	if runID > 0 && cancel != nil {
		e.active.Store(runID, &activeRunControl{cancel: cancel})
	}
}

func (e *Engine) unregisterRun(runID int64) {
	if runID > 0 {
		e.active.Delete(runID)
	}
}

func (e *Engine) setRunInterrupt(runID int64, interrupt func(...trpcgraph.GraphInterruptOption)) bool {
	v, ok := e.active.Load(runID)
	if !ok {
		return false
	}
	control, ok := v.(*activeRunControl)
	if !ok {
		return false
	}
	control.setInterrupt(interrupt)
	return true
}

func (e *Engine) clearRunInterrupt(runID int64) {
	if v, ok := e.active.Load(runID); ok {
		if control, ok := v.(*activeRunControl); ok {
			control.clearInterrupt()
		}
	}
}

const (
	runLeaseDuration  = 30 * time.Second
	runHeartbeatEvery = 10 * time.Second
)

func (e *Engine) activateRunControl(ctx context.Context, runID int64, resuming bool) (func(), error) {
	if e == nil || e.runControl == nil || runID <= 0 {
		return func() {}, nil
	}
	leaseKind := "initial"
	if resuming {
		leaseKind = "resume"
	}
	pauseRequested, err := e.runControl.Activate(
		ctx,
		runID,
		e.runtimeOwner,
		leaseKind,
		time.Now().Add(runLeaseDuration),
	)
	if err != nil {
		return nil, err
	}
	pauseEvents, unwatch := e.runControl.WatchPause(runID)
	controlCtx, cancel := context.WithCancel(ctx)
	if pauseRequested {
		if v, ok := e.active.Load(runID); ok {
			if control, ok := v.(*activeRunControl); ok {
				control.requestPause()
			}
		}
	}
	go e.maintainRunControl(controlCtx, runID, pauseEvents)
	return func() {
		cancel()
		unwatch()
		deactivateCtx, deactivateCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer deactivateCancel()
		if err := e.runControl.Deactivate(deactivateCtx, runID, e.runtimeOwner); err != nil && e.log != nil {
			e.log.Warn("deactivate workflow run lease", "run_id", runID, "error", err)
		}
	}, nil
}

func (e *Engine) maintainRunControl(ctx context.Context, runID int64, pauseEvents <-chan struct{}) {
	ticker := time.NewTicker(runHeartbeatEvery)
	defer ticker.Stop()
	requestPause := func() {
		if v, ok := e.active.Load(runID); ok {
			if control, ok := v.(*activeRunControl); ok {
				control.requestPause()
			}
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-pauseEvents:
			requestPause()
		case <-ticker.C:
			pauseRequested, err := e.runControl.Heartbeat(
				ctx,
				runID,
				e.runtimeOwner,
				time.Now().Add(runLeaseDuration),
			)
			if err != nil {
				if errors.Is(err, ErrRunLeaseLost) {
					if e.log != nil {
						e.log.Error("workflow run lease lost; cancelling local executor", "run_id", runID)
					}
					if v, ok := e.active.Load(runID); ok {
						if control, ok := v.(*activeRunControl); ok {
							control.cancelRun()
						}
					}
					return
				}
				if e.log != nil {
					e.log.Warn("heartbeat workflow run lease", "run_id", runID, "error", err)
				}
				continue
			}
			if pauseRequested {
				requestPause()
			}
		}
	}
}

// ResumeWorkflow continues an interrupted typed trpc graph execution without
// allocating a second business run ID.
func (e *Engine) ResumeWorkflow(ctx context.Context, p ResumeParams) (int64, string, error) {
	if p.RunID <= 0 {
		return 0, "", fmt.Errorf("workflow run_id is required")
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	e.registerRun(p.RunID, cancel)
	defer e.unregisterRun(p.RunID)
	return e.runWithRunID(runCtx, RunParams{
		WorkflowID:               p.WorkflowID,
		Definition:               p.Definition,
		InputJSON:                p.InputJSON,
		TriggerSource:            "resume",
		AgentID:                  p.AgentID,
		Runtime:                  p.Runtime,
		Mode:                     1,
		LineageID:                p.LineageID,
		CheckpointNamespace:      p.CheckpointNamespace,
		CheckpointID:             p.CheckpointID,
		ResumeValue:              p.ResumeValue,
		ResumeMap:                p.ResumeMap,
		Resuming:                 true,
		AllowAutomaticCheckpoint: p.AllowAutomaticCheckpoint,
		AllowSideEffectReplay:    p.AllowSideEffectReplay,
	}, p.RunID, nil)
}

func (e *Engine) allocateRunID(ctx context.Context, p RunParams) (int64, error) {
	if e.recorder != nil {
		return e.recorder.BeginExecution(ctx, p.WorkflowID, p.Mode, p.InputJSON, p.AgentID)
	}
	return time.Now().UnixNano(), nil
}

func (e *Engine) run(ctx context.Context, p RunParams, runID int64, stream *StreamReader) (int64, string, error) {
	start := time.Now()

	def := p.Definition
	if def == "" {
		return 0, "", fmt.Errorf("workflow definition is empty")
	}

	rootDefinition, err := RootTRPCDefinitionSnapshot(def)
	if err != nil {
		return 0, "", err
	}
	g, err := graph.Parse(rootDefinition)
	if err != nil {
		return 0, "", err
	}

	variables := map[string]any{}
	if p.InputJSON != "" {
		if err := json.Unmarshal([]byte(p.InputJSON), &variables); err != nil {
			return 0, "", fmt.Errorf("workflow input must be a JSON object: %w", err)
		}
	}
	for k, v := range p.Runtime {
		if k != "" && v != nil {
			variables[k] = v
		}
	}
	if runID == 0 {
		runID = time.Now().UnixNano()
	}
	variables["run_id"] = runID
	if p.AgentID > 0 {
		variables["agent_id"] = p.AgentID
	}
	if p.WorkflowID > 0 {
		variables["workflow_id"] = p.WorkflowID
	}
	runMetadata := RunMetadata{
		RunID:      runID,
		WorkflowID: p.WorkflowID,
		AgentID:    p.AgentID,
		Resuming:   p.Resuming,
	}
	runMetadata.RuntimeOwner = e.runtimeOwner
	ctx = WithRunMetadata(ctx, runMetadata)

	var eventSeq atomic.Int64
	emit := func(eventType, content, nodeID string, data ...map[string]any) {
		var eventData map[string]any
		if len(data) > 0 {
			eventData = data[0]
		}
		if stream != nil {
			stream.Push(&StreamEvent{Type: eventType, Content: content, NodeID: nodeID, Data: eventData})
		}
		if e.recorder != nil && runID > 0 {
			seq := eventSeq.Add(1)
			nodeType := ""
			if g.Nodes[nodeID] != nil {
				nodeType = g.Nodes[nodeID].Type
			}
			recordData := map[string]any{"content": content}
			for key, value := range eventData {
				recordData[key] = value
			}
			dataJSON, _ := json.Marshal(recordData)
			_ = e.recorder.RecordEvent(ctx, runID, RunEventRecord{
				EventType:   eventType,
				NodeID:      nodeID,
				NodeType:    nodeType,
				DataJSON:    string(dataJSON),
				SequenceNum: seq,
			})
		}
	}

	return e.runTypedTRPC(ctx, runID, def, variables, emit, start, p)

}

func (e *Engine) runTypedTRPC(
	ctx context.Context,
	runID int64,
	definition string,
	variables map[string]any,
	emit nodes.StreamEmit,
	startedAt time.Time,
	p RunParams,
) (int64, string, error) {
	bridge, err := e.CompileGraphAgentForWorkflow(ctx, p.WorkflowID, definition)
	if err != nil {
		return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, err)
	}
	if bridge.typedIR == nil {
		return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, fmt.Errorf("resumable workflow requires typed authoring IR"))
	}
	if p.Resuming && !p.AllowSideEffectReplay {
		plan, planErr := AnalyzeTRPCDefinitionSnapshot(bridge.definitionSnapshot)
		if planErr != nil {
			return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, fmt.Errorf("analyze workflow resume recovery policy: %w", planErr))
		}
		if plan.CrashRecovery == graph.CrashRecoveryReconcile {
			return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, fmt.Errorf("workflow resume requires explicit side-effect replay confirmation"))
		}
	}
	if p.Resuming && (p.LineageID == "" || p.CheckpointNamespace == "" || p.CheckpointID == "") {
		return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, fmt.Errorf("workflow resume lineage, namespace and checkpoint id are required"))
	}

	lineageID := p.LineageID
	if lineageID == "" {
		lineageID = fmt.Sprintf("workflow:%d", runID)
	}
	namespace := p.CheckpointNamespace
	if namespace == "" {
		namespace = bridge.definitionHash
	}
	if namespace != bridge.definitionHash {
		return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, fmt.Errorf("workflow checkpoint namespace does not match definition hash"))
	}
	if p.Resuming {
		if e.checkpointSaver == nil {
			return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, fmt.Errorf("workflow checkpoint saver is not configured"))
		}
		checkpointConfig := trpcgraph.CreateCheckpointConfig(lineageID, p.CheckpointID, namespace)
		tuple, checkpointErr := e.checkpointSaver.GetTuple(ctx, checkpointConfig)
		if checkpointErr != nil {
			return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, fmt.Errorf("load workflow resume checkpoint: %w", checkpointErr))
		}
		if tuple == nil || tuple.Checkpoint == nil || tuple.Metadata == nil {
			return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, fmt.Errorf("workflow resume checkpoint is incomplete"))
		}
		if tuple.Metadata.Source != trpcgraph.CheckpointSourceInterrupt {
			plan, analyzeErr := AnalyzeTRPCDefinitionSnapshot(bridge.definitionSnapshot)
			if !p.AllowAutomaticCheckpoint || analyzeErr != nil || !plan.Compilable || plan.CrashRecovery != graph.CrashRecoveryAutomatic {
				return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, fmt.Errorf("workflow checkpoint is not an interrupt boundary and cannot be resumed automatically"))
			}
		}
	}
	if preparer, ok := e.recorder.(TRPCExecutionPreparer); ok {
		runtimeJSON, marshalErr := json.Marshal(p.Runtime)
		if marshalErr != nil {
			return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, fmt.Errorf("encode workflow runtime context: %w", marshalErr))
		}
		if err := preparer.PrepareTRPCExecution(ctx, runID, TRPCExecutionRecord{
			DefinitionSnapshot:  bridge.definitionSnapshot,
			DefinitionHash:      namespace,
			RuntimeContextJSON:  string(runtimeJSON),
			LineageID:           lineageID,
			CheckpointNamespace: namespace,
			RuntimeOwner:        e.runtimeOwner,
			Resuming:            p.Resuming,
		}); err != nil {
			return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, err)
		}
	}
	stopRunControl, controlErr := e.activateRunControl(ctx, runID, p.Resuming)
	if controlErr != nil {
		return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, controlErr)
	}
	defer stopRunControl()

	runCtx, interrupt := trpcgraph.WithGraphInterrupt(ctx)
	e.setRunInterrupt(runID, interrupt)
	defer e.clearRunInterrupt(runID)

	result, err := bridge.Run(runCtx, GraphAgentRunRequest{
		Variables:           variables,
		InvocationID:        fmt.Sprintf("workflow:%d", runID),
		LineageID:           lineageID,
		CheckpointNamespace: namespace,
		CheckpointID:        p.CheckpointID,
		ResumeValue:         p.ResumeValue,
		ResumeMap:           p.ResumeMap,
		Stream:              emit,
	})
	if err != nil {
		return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, err)
	}

	finalOutput := result.OutputJSON
	if finalOutput == "" {
		fallback := result.PortValues
		if len(fallback) == 0 {
			fallback = result.Variables
		}
		encoded, marshalErr := json.Marshal(fallback)
		if marshalErr != nil {
			return e.completeTypedTRPCRun(ctx, runID, "", startedAt, emit, marshalErr)
		}
		finalOutput = string(encoded)
	}

	e.completeExecution(ctx, runID, 2, finalOutput, time.Since(startedAt).Milliseconds(), "")
	return runID, finalOutput, nil
}

func (e *Engine) completeExecution(ctx context.Context, runID int64, status int32, output string, durationMs int64, errMsg string) {
	if e.recorder == nil || runID <= 0 {
		return
	}
	// 脱离运行期取消信号，保留租户等上下文，避免取消或超时后 DB 终态更新失败导致卡死 RUNNING。
	completeCtx, completeCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer completeCancel()
	if err := e.recorder.CompleteExecution(completeCtx, runID, status, output, durationMs, errMsg); err != nil && e.log != nil {
		e.log.Error("complete workflow execution", "run_id", runID, "status", status, "error", err)
	}
}

func (e *Engine) completeTypedTRPCRun(
	ctx context.Context,
	runID int64,
	output string,
	startedAt time.Time,
	emit nodes.StreamEmit,
	runErr error,
) (int64, string, error) {
	status := int32(3)
	eventType := StreamEventError
	if _, interrupted := trpcgraph.GetInterruptError(runErr); interrupted {
		status = 5
		eventType = StreamEventInterrupted
	} else if errors.Is(runErr, context.Canceled) || errors.Is(runErr, context.DeadlineExceeded) {
		status = 4
	}
	e.completeExecution(ctx, runID, status, output, time.Since(startedAt).Milliseconds(), runErr.Error())
	if emit != nil {
		emit(eventType, runErr.Error(), "")
	}
	return runID, output, runErr
}
