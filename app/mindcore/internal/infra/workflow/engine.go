package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/nodes"

	"github.com/go-kratos/kratos/v2/log"
)

// Engine executes VueFlow workflow definitions.
type Engine struct {
	providers *external.Providers
	registry  *nodes.Registry
	recorder  ExecutionRecorder
	log       *log.Helper
	active    sync.Map // runID -> context.CancelFunc
}

// NewEngine creates a workflow engine. providers must be a stable pointer (SubWorkflow may be set after construction).
func NewEngine(providers *external.Providers, recorder ExecutionRecorder, logger log.Logger) *Engine {
	if providers == nil {
		providers = &external.Providers{}
	}
	return &Engine{
		providers: providers,
		registry:  nodes.NewRegistry(),
		recorder:  recorder,
		log:       log.NewHelper(logger),
	}
}

// RunParams holds execution parameters.
type RunParams struct {
	WorkflowID      int64
	Version         int
	VersionLabel    string
	Definition      string
	InputJSON       string
	TriggerSource   string
	ConversationID  int64
	AgentID         int64
	Mode            int32 // 1=debug 2=release
}

// RunWorkflow executes a workflow synchronously.
func (e *Engine) RunWorkflow(ctx context.Context, workflowID int64, version int, definition string, inputJSON string, triggerSource string, conversationID int64, agentID int64) (int64, string, error) {
	mode := int32(2)
	if version == 0 {
		mode = 1
	}
	versionLabel := ""
	if version > 0 {
		versionLabel = fmt.Sprintf("v%d", version)
	}
	runID, err := e.allocateRunID(ctx, RunParams{
		WorkflowID: workflowID, VersionLabel: versionLabel, Mode: mode,
		InputJSON: inputJSON, AgentID: agentID,
	})
	if err != nil {
		return 0, "", err
	}
	runCtx, cancel := context.WithCancel(ctx)
	e.registerCancel(runID, cancel)
	defer e.unregisterCancel(runID)

	return e.runWithRunID(runCtx, RunParams{
		WorkflowID:     workflowID,
		Version:        version,
		VersionLabel:   versionLabel,
		Definition:     definition,
		InputJSON:      inputJSON,
		TriggerSource:  triggerSource,
		ConversationID: conversationID,
		AgentID:        agentID,
		Mode:           mode,
	}, runID, nil)
}

func (e *Engine) runWithRunID(ctx context.Context, p RunParams, runID int64, stream *StreamReader) (int64, string, error) {
	return e.run(ctx, p, runID, stream)
}

// RunWorkflowStream executes a workflow asynchronously and returns a stream reader.
func (e *Engine) RunWorkflowStream(ctx context.Context, workflowID int64, version int, definition string, inputJSON string, triggerSource string, conversationID int64, agentID int64) (int64, *StreamReader, error) {
	mode := int32(2)
	if version == 0 {
		mode = 1
	}
	versionLabel := ""
	if version > 0 {
		versionLabel = fmt.Sprintf("v%d", version)
	}

	p := RunParams{
		WorkflowID:     workflowID,
		Version:        version,
		VersionLabel:   versionLabel,
		Definition:     definition,
		InputJSON:      inputJSON,
		TriggerSource:  triggerSource,
		ConversationID: conversationID,
		AgentID:        agentID,
		Mode:           mode,
	}

	runID, err := e.allocateRunID(ctx, p)
	if err != nil {
		return 0, nil, err
	}

	reader := NewStreamReader(true)
	go func() {
		runCtx, cancel := context.WithCancel(ctx)
		e.registerCancel(runID, cancel)
		defer e.unregisterCancel(runID)
		_, output, runErr := e.runWithRunID(runCtx, p, runID, reader)
		reader.complete(output, runErr)
	}()
	return runID, reader, nil
}

// CancelRun cancels an in-flight workflow run by ID.
func (e *Engine) CancelRun(runID int64) bool {
	if v, ok := e.active.Load(runID); ok {
		if cancel, ok := v.(context.CancelFunc); ok {
			cancel()
			return true
		}
	}
	return false
}

func (e *Engine) registerCancel(runID int64, cancel context.CancelFunc) {
	if runID > 0 && cancel != nil {
		e.active.Store(runID, cancel)
	}
}

func (e *Engine) unregisterCancel(runID int64) {
	if runID > 0 {
		e.active.Delete(runID)
	}
}

func (e *Engine) allocateRunID(ctx context.Context, p RunParams) (int64, error) {
	if e.recorder != nil {
		return e.recorder.BeginExecution(ctx, p.WorkflowID, p.VersionLabel, p.Mode, p.InputJSON, p.AgentID)
	}
	return time.Now().UnixNano(), nil
}

func (e *Engine) run(ctx context.Context, p RunParams, runID int64, stream *StreamReader) (int64, string, error) {
	start := time.Now()

	def := p.Definition
	if def == "" && e.providers != nil && e.providers.DefinitionLoader != nil {
		loaded, err := e.providers.DefinitionLoader.LoadDefinition(ctx, p.WorkflowID, p.Version)
		if err != nil {
			return 0, "", err
		}
		def = loaded
	}
	if def == "" {
		return 0, "", fmt.Errorf("workflow definition is empty")
	}

	g, err := graph.Parse(def)
	if err != nil {
		return 0, "", err
	}

	execCtx, err := execute.NewContext(p.InputJSON)
	if err != nil {
		return 0, "", err
	}

	if p.ConversationID > 0 {
		execCtx.Set("conversation_id", p.ConversationID)
	}
	if p.AgentID > 0 {
		execCtx.Set("agent_id", p.AgentID)
	}
	if p.WorkflowID > 0 {
		execCtx.Set("workflow_id", p.WorkflowID)
	}
	if e.providers != nil && e.providers.Memory != nil && p.AgentID > 0 {
		if mem, err := e.providers.Memory.LoadMemory(ctx, p.AgentID); err == nil {
			execCtx.MergeMemory(mem)
		}
	}

	if runID == 0 {
		runID = time.Now().UnixNano()
	}

	var eventSeq int64
	emit := func(eventType, content, nodeID string) {
		if stream != nil {
			stream.Push(&StreamEvent{Type: eventType, Content: content, NodeID: nodeID})
		}
		if e.recorder != nil && runID > 0 {
			eventSeq++
			nodeType := ""
			if g.Nodes[nodeID] != nil {
				nodeType = g.Nodes[nodeID].Type
			}
			dataJSON, _ := json.Marshal(map[string]string{"content": content})
			_ = e.recorder.RecordEvent(ctx, runID, RunEventRecord{
				EventType:   eventType,
				NodeID:      nodeID,
				NodeType:    nodeType,
				DataJSON:    string(dataJSON),
				SequenceNum: eventSeq,
			})
		}
	}

	nodeDeps := &nodes.Deps{
		Providers: e.providers,
		Stream:    emit,
		Graph:     g,
	}
	nodeDeps.RunChain = func(chainCtx context.Context, startID, stopBeforeID string) error {
		return e.runChain(chainCtx, g, execCtx, nodeDeps, emit, runID, startID, stopBeforeID)
	}

	var finalOutput string
	var runErr error
	status := int32(2) // success

	currentID := g.StartNodeID
	visited := 0
	const maxSteps = 512

	for visited < maxSteps {
		visited++
		if err := ctx.Err(); err != nil {
			runErr = fmt.Errorf("workflow run cancelled")
			status = 4
			break
		}

		node := g.Nodes[currentID]
		if node == nil {
			runErr = fmt.Errorf("unknown node %s", currentID)
			status = 3
			break
		}

		if nodes.IsAnnotation(node.Type) {
			nextID, err := g.NextNode(currentID, "")
			if err != nil {
				runErr = err
				status = 3
				break
			}
			currentID = nextID
			continue
		}

		nodeStart := time.Now()
		inputSnap, _ := json.Marshal(execCtx.Snapshot())

		executor, err := e.registry.Get(node.Type)
		if err != nil {
			runErr = err
			status = 3
			break
		}

		emit(StreamEventNode, "running", node.ID)

		result, err := executor.Execute(ctx, node, execCtx, nodeDeps)
		duration := time.Since(nodeStart).Milliseconds()

		outSnap, _ := json.Marshal(execCtx.Snapshot())
		nodeStatus := int32(3)
		errInfo := ""
		if err != nil {
			runErr = err
			status = 3
			nodeStatus = 4
			errInfo = err.Error()
		}

		if e.recorder != nil && runID > 0 {
			_ = e.recorder.RecordNode(ctx, runID, NodeRecord{
				NodeID:     node.ID,
				NodeType:   node.Type,
				NodeName:   node.Title,
				Status:     nodeStatus,
				InputJSON:  string(inputSnap),
				OutputJSON: string(outSnap),
				ErrorInfo:  errInfo,
				DurationMs: duration,
			})
		}

		if err != nil {
			break
		}

		if nodes.IsTerminal(node.Type) {
			if result != nil && result.OutputJSON != "" {
				finalOutput = result.OutputJSON
			}
			emit(StreamEventDone, finalOutput, node.ID)
			break
		}

		if result != nil && result.NextNodeID != "" {
			currentID = result.NextNodeID
			continue
		}

		branch := ""
		if result != nil {
			branch = result.BranchLabel
		}
		nextID, err := g.NextNode(currentID, branch)
		if err != nil {
			runErr = err
			status = 3
			break
		}
		currentID = nextID
	}

	if visited >= maxSteps && runErr == nil {
		runErr = fmt.Errorf("workflow exceeded max steps")
		status = 3
	}

	if finalOutput == "" && runErr == nil {
		b, _ := json.Marshal(execCtx.Snapshot())
		finalOutput = string(b)
	}

	durationMs := time.Since(start).Milliseconds()
	failReason := ""
	if runErr != nil {
		failReason = runErr.Error()
	}
	if e.recorder != nil && runID > 0 {
		_ = e.recorder.CompleteExecution(ctx, runID, status, finalOutput, durationMs, failReason)
	}

	if runErr != nil {
		emit(StreamEventError, runErr.Error(), "")
		return runID, finalOutput, runErr
	}
	return runID, finalOutput, nil
}

// runChain executes nodes from startID until stopBeforeID (loop body) without nested loops.
func (e *Engine) runChain(
	ctx context.Context,
	g *graph.Graph,
	execCtx *execute.Context,
	deps *nodes.Deps,
	emit func(eventType, content, nodeID string),
	runID int64,
	startID, stopBeforeID string,
) error {
	currentID := startID
	for step := 0; step < 128; step++ {
		if currentID == stopBeforeID || currentID == "" {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		node := g.Nodes[currentID]
		if node == nil {
			return fmt.Errorf("unknown node %s in loop body", currentID)
		}
		if stopBeforeID != "" && !g.InParentScope(node, stopBeforeID) {
			return nil
		}
		if node.Type == "loop" || node.Type == "batch" {
			return fmt.Errorf("nested %s node %s is not supported", node.Type, node.ID)
		}
		if nodes.IsControlNode(node.Type) {
			executor, err := e.registry.Get(node.Type)
			if err != nil {
				return err
			}
			_, err = executor.Execute(ctx, node, execCtx, deps)
			return err
		}
		if nodes.IsAnnotation(node.Type) {
			nextID, err := g.NextNode(currentID, "")
			if err != nil {
				return err
			}
			currentID = nextID
			continue
		}
		executor, err := e.registry.Get(node.Type)
		if err != nil {
			return err
		}
		emit(StreamEventNode, "running", node.ID)
		result, err := executor.Execute(ctx, node, execCtx, deps)
		if err != nil {
			return err
		}
		if nodes.IsTerminal(node.Type) {
			return nil
		}
		if result != nil && result.NextNodeID != "" {
			currentID = result.NextNodeID
			continue
		}
		branch := ""
		if result != nil {
			branch = result.BranchLabel
		}
		nextID, err := g.NextNode(currentID, branch)
		if err != nil {
			return nil
		}
		currentID = nextID
	}
	return fmt.Errorf("loop body exceeded max steps")
}

// DebugNode executes a single node from a workflow definition (canvas node debug).
func (e *Engine) DebugNode(ctx context.Context, definition, nodeID, inputJSON string) (string, int64, error) {
	if nodeID == "" {
		return "", 0, fmt.Errorf("node_id is required")
	}
	g, err := graph.Parse(definition)
	if err != nil {
		return "", 0, err
	}
	node := g.Nodes[nodeID]
	if node == nil {
		return "", 0, fmt.Errorf("node %s not found in definition", nodeID)
	}
	execCtx, err := execute.NewContext(inputJSON)
	if err != nil {
		return "", 0, err
	}
	executor, err := e.registry.Get(node.Type)
	if err != nil {
		return "", 0, err
	}
	start := time.Now()
	result, err := executor.Execute(ctx, node, execCtx, &nodes.Deps{Providers: e.providers})
	durationMs := time.Since(start).Milliseconds()
	if err != nil {
		return "", durationMs, err
	}
	if result != nil && result.OutputJSON != "" {
		return result.OutputJSON, durationMs, nil
	}
	b, _ := json.Marshal(execCtx.Snapshot())
	return string(b), durationMs, nil
}
