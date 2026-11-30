package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	workflowgraph "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/nodes"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
	"trpc.group/trpc-go/trpc-agent-go/agent"
	"trpc.group/trpc-go/trpc-agent-go/agent/graphagent"
	trpcgraph "trpc.group/trpc-go/trpc-agent-go/graph"
)

// GraphAgentRuntime executes the typed workflow graph with trpc-agent-go
// graph scheduling and MindCore capability providers.
// definitions may include condition and question-classifier routers, typed
// all-of parallel joins, explicit variable-aggregator phi joins and typed Loop
// BSP cycles.
type GraphAgentRuntime struct {
	agent              *graphagent.GraphAgent
	typedIR            *workflowgraph.AuthoringIR
	definitionHash     string
	definitionSnapshot string
}

// GraphAgentRunRequest contains per-run state. Stream belongs to the
// request context rather than the compiled graph so a bridge is concurrency
// safe and can be reused by multiple workflow runs.
type GraphAgentRunRequest struct {
	Variables           map[string]any
	InvocationID        string
	LineageID           string
	CheckpointNamespace string
	CheckpointID        string
	ResumeValue         any
	ResumeMap           map[string]any
	Stream              nodes.StreamEmit
}

// GraphAgentRunResult is reconstructed from trpc-agent-go's terminal graph
// completion event.
type GraphAgentRunResult struct {
	Variables  map[string]any
	PortValues map[string]any
	OutputJSON string
}

type graphAgentRunContext struct {
	stream  nodes.StreamEmit
	runtime nodes.TypedRuntimeContext
}

type graphAgentRunContextKey struct{}
type graphAgentNodeTrackerContextKey struct{}

const trpcSubgraphInputErrorStateKey = "mindcore_subgraph_input_error"

type graphAgentNodeTracker struct {
	mu         sync.RWMutex
	identities map[string]NodeExecutionIdentity
	attempts   map[string]int
}

func newGraphAgentNodeTracker() *graphAgentNodeTracker {
	return &graphAgentNodeTracker{
		identities: make(map[string]NodeExecutionIdentity),
		attempts:   make(map[string]int),
	}
}

func (t *graphAgentNodeTracker) set(scope string, callbackCtx *trpcgraph.NodeCallbackContext) {
	if t == nil || callbackCtx == nil {
		return
	}
	identity := NewNodeExecutionIdentity(callbackCtx.InvocationID, callbackCtx.NodeID, callbackCtx.StepNumber)
	t.mu.Lock()
	t.identities[trpcBridgeNodeTrackerKey(scope, callbackCtx.NodeID)] = identity
	t.mu.Unlock()
}

func (t *graphAgentNodeTracker) next(scope, nodeID string) (NodeExecutionIdentity, bool) {
	if t == nil {
		return NodeExecutionIdentity{}, false
	}
	t.mu.Lock()
	identity, ok := t.identities[trpcBridgeNodeTrackerKey(scope, nodeID)]
	if ok {
		t.attempts[identity.ExecutionKey]++
		identity.Attempt = t.attempts[identity.ExecutionKey]
	}
	t.mu.Unlock()
	return identity, ok
}

func trpcBridgeNodeTrackerKey(scope, nodeID string) string {
	return scope + "\x00" + nodeID
}

func withTRPCBridgeNodeExecutionIdentity(ctx context.Context, scope, nodeID string) context.Context {
	tracker, _ := ctx.Value(graphAgentNodeTrackerContextKey{}).(*graphAgentNodeTracker)
	if identity, ok := tracker.next(scope, nodeID); ok {
		return WithNodeExecutionIdentity(ctx, identity)
	}
	return ctx
}

func startTRPCBridgeNodeSpan(ctx context.Context, node *workflowgraph.Node) (context.Context, oteltrace.Span) {
	identity, _ := NodeExecutionIdentityFromContext(ctx)
	callMetadata, _ := workflowruntime.CallMetadataFromContext(ctx)
	nodeType := ""
	if node != nil {
		nodeType = node.Type
	}
	tracerProvider := otel.GetTracerProvider()
	parentSpan := oteltrace.SpanFromContext(ctx)
	if parentSpan.IsRecording() || parentSpan.SpanContext().IsValid() {
		tracerProvider = parentSpan.TracerProvider()
	}
	return tracerProvider.Tracer("mindcore/workflow").Start(
		ctx,
		"mindcore.workflow.node",
		oteltrace.WithSpanKind(oteltrace.SpanKindInternal),
		oteltrace.WithAttributes(
			attribute.String("mindcore.runtime", "trpc-agent-go"),
			attribute.String("mindcore.workflow.node_id", identity.NodeID),
			attribute.String("mindcore.workflow.node_type", nodeType),
			attribute.String("mindcore.workflow.invocation_id", identity.InvocationID),
			attribute.String("mindcore.workflow.execution_key", identity.ExecutionKey),
			attribute.String("mindcore.workflow.idempotency_key", callMetadata.IdempotencyKey),
			attribute.Int("mindcore.workflow.graph_step", identity.GraphStep),
			attribute.Int("mindcore.workflow.attempt", identity.Attempt),
			attribute.Bool("mindcore.workflow.retry", identity.Attempt > 1),
			attribute.Bool("mindcore.workflow.resume", callMetadata.Resuming),
		),
	)
}

func recordTRPCBridgeSpanError(span oteltrace.Span, err error) {
	if err == nil {
		return
	}
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}

func (e *Engine) CompileGraphAgent(definition string) (*GraphAgentRuntime, error) {
	return e.CompileGraphAgentForWorkflow(context.Background(), 0, definition)
}

// ValidateTRPCDefinition compiles the same GraphAgent tree used by production
// execution without starting a run. Authoring validation must use this path
// rather than stopping at JSON/IR parsing, otherwise unsupported control-flow
// topology or an invalid child workflow contract is only discovered after the
// user presses Run.
func (e *Engine) ValidateTRPCDefinition(ctx context.Context, workflowID int64, definition string) error {
	_, err := e.CompileGraphAgentForWorkflow(ctx, workflowID, definition)
	return err
}

// CompileGraphAgentForWorkflow compiles the root workflow and every
// referenced sub_workflow asset into a GraphAgent tree. A persisted bundle is
// accepted directly during resume, avoiding any lookup of the editable child
// assets after the original run has checkpointed.
func (e *Engine) CompileGraphAgentForWorkflow(ctx context.Context, workflowID int64, definition string) (*GraphAgentRuntime, error) {
	if e == nil || e.registry == nil {
		return nil, fmt.Errorf("workflow engine is not initialized")
	}
	if ctx == nil {
		return nil, fmt.Errorf("workflow compile context is nil")
	}
	snapshot, err := inspectTRPCDefinitionSnapshot(definition, workflowID)
	if err != nil {
		return nil, err
	}
	rootWorkflowID := workflowID
	if snapshot.RootWorkflowID > 0 {
		rootWorkflowID = snapshot.RootWorkflowID
	}
	isFrozenBundle := snapshot.Snapshot != snapshot.RootDefinition
	if !isFrozenBundle {
		var resolveFn func(context.Context, int64) (string, error)
		if e.providers != nil {
			if resolver, ok := e.providers.SubWorkflow.(external.SubWorkflowDefinitionResolver); ok {
				resolveFn = resolver.ResolveSubWorkflowDefinition
			}
		}
		resolvedDefs, resolveErr := resolveTRPCSubWorkflowDefinitions(ctx, rootWorkflowID, snapshot.RootDefinition, resolveFn)
		if resolveErr != nil {
			return nil, resolveErr
		}
		if len(resolvedDefs) > 0 {
			snapshot, err = newTRPCDefinitionSnapshot(rootWorkflowID, snapshot.RootDefinition, resolvedDefs)
			if err != nil {
				return nil, err
			}
		}
	}
	cacheKey := fmt.Sprintf("%d:%s", rootWorkflowID, snapshot.DefinitionHash)
	e.compileCacheMu.RLock()
	cached := e.compileCache[cacheKey]
	e.compileCacheMu.RUnlock()
	if cached != nil {
		return cached, nil
	}
	compileCtx := &trpcBridgeCompileContext{
		ctx:         ctx,
		engine:      e,
		definitions: cloneWorkflowDefinitions(snapshot.Definitions),
		frozen:      isFrozenBundle,
	}
	stack := []int64{}
	if rootWorkflowID > 0 {
		stack = append(stack, rootWorkflowID)
	}
	compiled, err := compileCtx.compileWorkflow("mindcore-workflow", "root", rootWorkflowID, snapshot.RootDefinition, stack)
	if err != nil {
		return nil, err
	}
	if !compileCtx.frozen {
		snapshot, err = newTRPCDefinitionSnapshot(rootWorkflowID, snapshot.RootDefinition, compileCtx.definitions)
		if err != nil {
			return nil, err
		}
	}
	runtime := &GraphAgentRuntime{
		agent:              compiled.agent,
		typedIR:            compiled.typedIR,
		definitionHash:     snapshot.DefinitionHash,
		definitionSnapshot: snapshot.Snapshot,
	}
	e.compileCacheMu.Lock()
	if len(e.compileCache) >= 128 {
		for key := range e.compileCache {
			delete(e.compileCache, key)
			break
		}
	}
	e.compileCache[cacheKey] = runtime
	e.compileCacheMu.Unlock()
	return runtime, nil
}

type trpcBridgeCompileContext struct {
	ctx         context.Context
	engine      *Engine
	definitions map[int64]string
	frozen      bool
}

type compiledTRPCWorkflow struct {
	agent   *graphagent.GraphAgent
	typedIR *workflowgraph.AuthoringIR
}

func (c *trpcBridgeCompileContext) compileWorkflow(agentName, scope string, workflowID int64, definition string, stack []int64) (*compiledTRPCWorkflow, error) {
	g, err := workflowgraph.Parse(definition)
	if err != nil {
		return nil, err
	}
	plan := workflowgraph.AnalyzeTRPCGraphCompile(g)
	if !plan.Compilable {
		return nil, fmt.Errorf("workflow %d is outside the trpc graph bridge subset: %v", workflowID, plan.UnsupportedReasons)
	}

	typedIR, err := workflowgraph.CompileAuthoringIR(g)
	if err != nil {
		return nil, err
	}
	schema := workflowgraph.NewTRPCWorkflowStateSchemaForIR(typedIR)
	loopTopologies := make(map[string]*workflowgraph.LoopTopology)
	for _, nodeID := range sortedBridgeNodeIDs(g) {
		if g.Nodes[nodeID].Type != "loop" {
			continue
		}
		topology, topologyErr := workflowgraph.ResolveLoopTopology(g, nodeID)
		if topologyErr != nil {
			return nil, topologyErr
		}
		loopTopologies[nodeID] = topology
	}

	builder := trpcgraph.NewStateGraph(schema)
	builder.WithNodeCallbacks(trpcgraph.NewNodeCallbacks().RegisterBeforeNode(func(
		ctx context.Context,
		callbackCtx *trpcgraph.NodeCallbackContext,
		_ trpcgraph.State,
	) (any, error) {
		tracker, _ := ctx.Value(graphAgentNodeTrackerContextKey{}).(*graphAgentNodeTracker)
		tracker.set(scope, callbackCtx)
		return nil, nil
	}))
	subAgents := make([]agent.Agent, 0)
	for _, mapping := range plan.NodeMappings {
		node := g.Nodes[mapping.NodeID]
		if nodes.IsAnnotation(node.Type) {
			builder.AddNode(node.ID, func(context.Context, trpcgraph.State) (any, error) {
				return trpcgraph.State{}, nil
			})
			continue
		}
		if topology := loopTopologies[node.ID]; topology != nil {
			builder.AddNode(node.ID, typedLoopControllerNodeFunc(scope, typedIR, node, topology, c.engine.recorder))
			continue
		}
		if parentID := workflowgraph.ParentID(node); parentID != "" {
			if topology := loopTopologies[parentID]; topology != nil {
				switch node.Type {
				case "break":
					builder.AddNode(node.ID, typedLoopControlNodeFunc(scope, node, topology.DoneTarget, c.engine.recorder))
					continue
				case "continue":
					builder.AddNode(node.ID, typedLoopControlNodeFunc(scope, node, topology.ContainerID, c.engine.recorder))
					continue
				}
			}
		}
		if typedIR != nil && node.Type == "sub_workflow" {
			childAgent, childIR, compileErr := c.compileSubWorkflowNode(scope, node, stack)
			if compileErr != nil {
				return nil, compileErr
			}
			childDefinition, _ := c.definitions[mustSubWorkflowID(node)]
			if contractErr := validateTypedSubWorkflowContract(typedIR, childIR, node, childDefinition); contractErr != nil {
				return nil, contractErr
			}
			builder.AddSubgraphNode(node.ID,
				trpcgraph.WithSubgraphInputMapper(typedSubgraphInputMapper(typedIR, childIR, node)),
				trpcgraph.WithSubgraphOutputMapper(typedSubgraphOutputMapper(typedIR, childIR, node)),
				trpcgraph.WithSubgraphIsolatedMessages(true),
				trpcgraph.WithSubgraphEventScope(node.ID),
				trpcgraph.WithNodeCallbacks(typedSubgraphNodeCallbacks(typedIR, node, c.engine.recorder)),
			)
			subAgents = append(subAgents, childAgent)
			continue
		}
		nodeExecutor, getErr := c.engine.registry.Get(node.Type)
		if getErr != nil {
			return nil, fmt.Errorf("resolve workflow node %s: %w", node.ID, getErr)
		}
		builder.AddNode(node.ID, typedBridgeNodeFunc(scope, typedIR, node, nodeExecutor, c.engine.providers, g, c.engine.recorder))
	}
	builder.SetEntryPoint(plan.EntryNodeID)
	for _, source := range sortedBridgeEdgeSources(g) {
		if loopTopologies[source] != nil {
			continue
		}
		if parentID := workflowgraph.ParentID(g.Nodes[source]); parentID != "" {
			if loopTopologies[parentID] != nil && (g.Nodes[source].Type == "break" || g.Nodes[source].Type == "continue") {
				continue
			}
		}
		if workflowgraph.IsConditionalRouter(g.Nodes[source]) {
			paths, pathErr := workflowgraph.ConditionalPathMap(g, source)
			if pathErr != nil {
				return nil, pathErr
			}
			routeKey := workflowgraph.StateKeyForControlRoute(source)
			builder.AddConditionalEdges(source, func(_ context.Context, state trpcgraph.State) (string, error) {
				route, _ := state[routeKey].(string)
				if route == "" {
					return "", fmt.Errorf("conditional node %s did not select a branch", source)
				}
				return route, nil
			}, paths)
			continue
		}
		for _, edge := range workflowgraph.TopologyOutEdges(g, source) {
			if len(workflowgraph.ParallelJoinSources(g, edge.Target)) > 1 {
				if _, conditionalJoin := workflowgraph.ConditionalJoinRouter(g, edge.Target); conditionalJoin {
					builder.AddEdge(edge.Source, edge.Target)
				}
				continue
			}
			builder.AddEdge(edge.Source, edge.Target)
		}
	}
	for _, topology := range loopTopologies {
		for _, tailID := range topology.BodyTailIDs {
			builder.AddEdge(tailID, topology.ContainerID)
		}
	}
	for _, target := range sortedBridgeNodeIDs(g) {
		if sources := workflowgraph.ParallelJoinSources(g, target); len(sources) > 1 {
			if _, conditionalJoin := workflowgraph.ConditionalJoinRouter(g, target); conditionalJoin {
				continue
			}
			builder.AddJoinEdge(sources, target)
		}
	}
	for _, finishNodeID := range plan.FinishNodeIDs {
		builder.SetFinishPoint(finishNodeID)
	}

	compiled, err := builder.Compile()
	if err != nil {
		return nil, fmt.Errorf("compile trpc workflow %d: %w", workflowID, err)
	}
	agentOptions := []graphagent.Option{
		graphagent.WithSubAgents(subAgents),
		graphagent.WithExecutionEngine(trpcgraph.ExecutionEngineBSP),
		graphagent.WithExecutorOptions(trpcgraph.WithMaxSteps(trpcBridgeMaxSteps(g, loopTopologies))),
	}
	if c.engine.checkpointSaver != nil {
		agentOptions = append(agentOptions, graphagent.WithCheckpointSaver(c.engine.checkpointSaver))
	}
	compiledAgent, err := graphagent.New(agentName, compiled, agentOptions...)
	if err != nil {
		return nil, fmt.Errorf("create trpc GraphAgent for workflow %d: %w", workflowID, err)
	}
	return &compiledTRPCWorkflow{agent: compiledAgent, typedIR: typedIR}, nil
}

func (c *trpcBridgeCompileContext) compileSubWorkflowNode(parentScope string, node *workflowgraph.Node, stack []int64) (agent.Agent, *workflowgraph.AuthoringIR, error) {
	workflowID, ok := workflowruntime.DataInt64(node.Data, "workflow_id")
	if !ok || workflowID <= 0 {
		return nil, nil, fmt.Errorf("sub_workflow node %s missing workflow_id", node.ID)
	}
	for _, ancestorID := range stack {
		if ancestorID == workflowID {
			cycle := append(append([]int64{}, stack...), workflowID)
			return nil, nil, fmt.Errorf("sub-workflow cycle detected at node %s: %v", node.ID, cycle)
		}
	}
	definition, exists := c.definitions[workflowID]
	if !exists {
		if c.frozen {
			return nil, nil, fmt.Errorf("workflow definition bundle is missing sub-workflow %d referenced by node %s", workflowID, node.ID)
		}
		resolver, configured := c.engine.providers.SubWorkflow.(external.SubWorkflowDefinitionResolver)
		if !configured {
			return nil, nil, fmt.Errorf("sub_workflow node %s requires a compile-time definition resolver", node.ID)
		}
		var err error
		definition, err = resolver.ResolveSubWorkflowDefinition(c.ctx, workflowID)
		if err != nil {
			return nil, nil, fmt.Errorf("resolve sub-workflow %d for node %s: %w", workflowID, node.ID, err)
		}
		c.definitions[workflowID] = definition
	}
	child, err := c.compileWorkflow(node.ID, parentScope+"/"+node.ID, workflowID, definition, append(append([]int64{}, stack...), workflowID))
	if err != nil {
		return nil, nil, fmt.Errorf("compile sub-workflow %d for node %s: %w", workflowID, node.ID, err)
	}
	if child.typedIR == nil {
		return nil, nil, fmt.Errorf("sub-workflow %d referenced by node %s is not typed authoring IR", workflowID, node.ID)
	}
	return child.agent, child.typedIR, nil
}

func mustSubWorkflowID(node *workflowgraph.Node) int64 {
	workflowID, _ := workflowruntime.DataInt64(node.Data, "workflow_id")
	return workflowID
}

func validateTypedSubWorkflowContract(parentIR, childIR *workflowgraph.AuthoringIR, node *workflowgraph.Node, childDefinition string) error {
	inputMapping, err := subWorkflowVariableMapping(node.Data["input_variables"])
	if err != nil {
		return fmt.Errorf("sub_workflow node %s invalid input_variables: %w", node.ID, err)
	}
	outputMapping, err := subWorkflowVariableMapping(node.Data["output_variables"])
	if err != nil {
		return fmt.Errorf("sub_workflow node %s invalid output_variables: %w", node.ID, err)
	}
	parentNode, exists := typedIRNode(parentIR, node.ID)
	if !exists {
		return fmt.Errorf("sub_workflow node %s is missing from parent typed IR", node.ID)
	}
	childInputs, err := childIR.NodeOutputPorts(childIR.EntryNodeID)
	if err != nil {
		return fmt.Errorf("sub_workflow node %s resolve child inputs: %w", node.ID, err)
	}
	childInputTypes := make(map[string]string, len(childInputs))
	for _, port := range childInputs {
		childInputTypes[port.DisplayName] = port.DataType
	}
	for target := range inputMapping {
		childType, exists := childInputTypes[target]
		if !exists {
			return fmt.Errorf("sub_workflow node %s maps unknown child input %q", node.ID, target)
		}
		bindings := parentNode.InputBindings["input_variables."+target]
		if len(bindings) != 1 {
			return fmt.Errorf("sub_workflow node %s input %q must have exactly one stable binding", node.ID, target)
		}
		if !compatibleSubWorkflowDataTypes(bindings[0].DataType, childType) {
			return fmt.Errorf("sub_workflow node %s input %q has type %s, child expects %s", node.ID, target, bindings[0].DataType, childType)
		}
	}

	childGraph, err := workflowgraph.Parse(childDefinition)
	if err != nil {
		return fmt.Errorf("sub_workflow node %s parse child output contract: %w", node.ID, err)
	}
	childOutputs := make(map[string]string)
	for _, childNode := range childGraph.Nodes {
		if childNode.Type != "end" {
			continue
		}
		outputName := workflowruntime.DataString(childNode.Data, "output_variable")
		if outputName == "" {
			continue
		}
		outputType := "any"
		if childIRNode, found := typedIRNode(childIR, childNode.ID); found {
			if bindings := childIRNode.InputBindings["output_variable"]; len(bindings) == 1 {
				outputType = bindings[0].DataType
			}
		}
		childOutputs[outputName] = outputType
	}
	for _, port := range parentNode.OutputPorts {
		source := port.DisplayName
		if mapped, exists := outputMapping[port.DisplayName]; exists {
			source = strings.TrimSpace(fmt.Sprint(mapped))
		}
		childType, exists := childOutputs[source]
		if !exists {
			return fmt.Errorf("sub_workflow node %s output %q maps unknown child output %q", node.ID, port.DisplayName, source)
		}
		if !compatibleSubWorkflowDataTypes(childType, port.DataType) {
			return fmt.Errorf("sub_workflow node %s output %q has child type %s, parent declares %s", node.ID, port.DisplayName, childType, port.DataType)
		}
	}
	return nil
}

func typedIRNode(ir *workflowgraph.AuthoringIR, nodeID string) (workflowgraph.IRNode, bool) {
	if ir == nil {
		return workflowgraph.IRNode{}, false
	}
	for _, node := range ir.Nodes {
		if node.ID == nodeID {
			return node, true
		}
	}
	return workflowgraph.IRNode{}, false
}

func compatibleSubWorkflowDataTypes(source, target string) bool {
	normalize := func(value string) string {
		value = strings.ToLower(strings.TrimSpace(value))
		switch value {
		case "int", "integer", "float", "double":
			return "number"
		case "bool":
			return "boolean"
		case "map":
			return "object"
		case "list":
			return "array"
		case "text":
			return "string"
		default:
			return value
		}
	}
	source = normalize(source)
	target = normalize(target)
	return source == "" || target == "" || source == "any" || target == "any" || source == target
}

func typedSubgraphInputMapper(parentIR, childIR *workflowgraph.AuthoringIR, node *workflowgraph.Node) trpcgraph.SubgraphInputMapper {
	return func(parent trpcgraph.State) trpcgraph.State {
		inputs := make(map[string]any)
		mapping, _ := subWorkflowVariableMapping(node.Data["input_variables"])
		resolved, err := parentIR.ResolveNodeInputValues(node.ID, parent)
		if err == nil {
			for target := range mapping {
				values := resolved["input_variables."+target]
				if len(values) == 1 {
					inputs[target] = values[0].Value
				}
			}
		}
		childState := map[string]any{}
		if err != nil {
			childState[trpcSubgraphInputErrorStateKey] = fmt.Sprintf("sub_workflow node %s resolve input bindings: %v", node.ID, err)
		} else {
			initialState, stateErr := childIR.InitialState(inputs)
			if stateErr != nil {
				childState[trpcSubgraphInputErrorStateKey] = fmt.Sprintf("sub_workflow node %s initialize child state: %v", node.ID, stateErr)
			} else {
				childState = initialState
			}
		}
		// A custom input mapper replaces the framework's default runtime state,
		// so it also owns the initial child checkpoint namespace. Resume fields
		// are still injected by trpc-agent-go after this mapper returns.
		childState[trpcgraph.CfgKeyCheckpointNS] = node.ID
		if lineageID, ok := parent[trpcgraph.CfgKeyLineageID].(string); ok && lineageID != "" {
			childState[trpcgraph.CfgKeyLineageID] = lineageID
		}
		return trpcgraph.State(childState)
	}
}

func trpcSubgraphInputError(state trpcgraph.State) error {
	if state == nil {
		return nil
	}
	message, _ := state[trpcSubgraphInputErrorStateKey].(string)
	if strings.TrimSpace(message) == "" {
		return nil
	}
	return fmt.Errorf("%s", message)
}

func typedSubgraphOutputMapper(parentIR, _ *workflowgraph.AuthoringIR, node *workflowgraph.Node) trpcgraph.SubgraphOutputMapper {
	return func(_ trpcgraph.State, result trpcgraph.SubgraphResult) trpcgraph.State {
		childState := result.EffectiveState()
		if childState == nil {
			return nil
		}
		output := map[string]any{}
		if raw, exists := childState[workflowgraph.StateKeyWorkflowOutput]; exists {
			switch typed := raw.(type) {
			case string:
				_ = json.Unmarshal([]byte(typed), &output)
			case map[string]any:
				output = typed
			}
		}
		mapping, _ := subWorkflowVariableMapping(node.Data["output_variables"])
		ports, err := parentIR.NodeOutputPorts(node.ID)
		if err != nil {
			return nil
		}
		portValues := make(map[string]any, len(ports))
		for _, port := range ports {
			source := port.DisplayName
			if mapped, exists := mapping[port.DisplayName]; exists {
				source = strings.TrimSpace(fmt.Sprint(mapped))
			}
			value, exists := output[source]
			if !exists {
				return nil
			}
			portValues[port.ID] = value
		}
		update, err := parentIR.NodeStateUpdate(node.ID, portValues)
		if err != nil {
			return nil
		}
		return trpcgraph.State(update)
	}
}

func typedSubgraphNodeCallbacks(ir *workflowgraph.AuthoringIR, node *workflowgraph.Node, recorder ExecutionRecorder) *trpcgraph.NodeCallbacks {
	return trpcgraph.NewNodeCallbacks().
		RegisterBeforeNode(func(ctx context.Context, callbackCtx *trpcgraph.NodeCallbackContext, state trpcgraph.State) (any, error) {
			if callbackCtx != nil {
				ctx = WithNodeExecutionIdentity(ctx, NewNodeExecutionIdentity(callbackCtx.InvocationID, callbackCtx.NodeID, callbackCtx.StepNumber))
			}
			if runContext, ok := ctx.Value(graphAgentRunContextKey{}).(graphAgentRunContext); ok && runContext.stream != nil {
				runContext.stream(StreamEventNode, "running", node.ID)
			}
			return nil, nil
		}).
		RegisterAfterNode(func(ctx context.Context, callbackCtx *trpcgraph.NodeCallbackContext, state trpcgraph.State, result any, nodeErr error) (any, error) {
			if callbackCtx != nil {
				ctx = WithNodeExecutionIdentity(ctx, NewNodeExecutionIdentity(callbackCtx.InvocationID, callbackCtx.NodeID, callbackCtx.StepNumber))
			}
			resolved, _ := ir.ResolveNodeInputValues(node.ID, state)
			outputs := map[string]any{}
			switch typed := result.(type) {
			case trpcgraph.State:
				for key, value := range typed {
					outputs[key] = value
				}
			case map[string]any:
				outputs = typed
			}
			startedAt := time.Now()
			if callbackCtx != nil && !callbackCtx.ExecutionStartTime.IsZero() {
				startedAt = callbackCtx.ExecutionStartTime
			}
			recordBridgeNodeExecution(ctx, recorder, node, flattenResolvedInputValues(resolved), outputs, startedAt, nodeErr)
			if nodeErr != nil {
				if runContext, ok := ctx.Value(graphAgentRunContextKey{}).(graphAgentRunContext); ok && runContext.stream != nil {
					runContext.stream(StreamEventError, nodeErr.Error(), node.ID)
				}
			}
			return nil, nil
		})
}

func subWorkflowVariableMapping(raw any) (map[string]any, error) {
	if raw == nil {
		return map[string]any{}, nil
	}
	switch value := raw.(type) {
	case map[string]any:
		return value, nil
	case map[string]string:
		result := make(map[string]any, len(value))
		for key, item := range value {
			result[key] = item
		}
		return result, nil
	case string:
		if strings.TrimSpace(value) == "" {
			return map[string]any{}, nil
		}
		var result map[string]any
		if err := json.Unmarshal([]byte(value), &result); err != nil {
			return nil, err
		}
		return result, nil
	default:
		return nil, fmt.Errorf("expected object or JSON string, got %T", raw)
	}
}

func typedLoopControllerNodeFunc(
	scope string,
	ir *workflowgraph.AuthoringIR,
	node *workflowgraph.Node,
	topology *workflowgraph.LoopTopology,
	recorder ExecutionRecorder,
) trpcgraph.NodeFunc {
	return func(ctx context.Context, state trpcgraph.State) (any, error) {
		ctx = withTRPCBridgeNodeExecutionIdentity(ctx, scope, node.ID)
		ctx, span := startTRPCBridgeNodeSpan(ctx, node)
		defer span.End()
		startedAt := time.Now()
		if inputErr := trpcSubgraphInputError(state); inputErr != nil {
			recordTRPCBridgeSpanError(span, inputErr)
			recordBridgeNodeExecution(ctx, recorder, node, nil, nil, startedAt, inputErr)
			return nil, inputErr
		}
		before, materializeErr := ir.MaterializeNodeVariables(node.ID, state)
		if materializeErr != nil {
			recordTRPCBridgeSpanError(span, materializeErr)
			recordBridgeNodeExecution(ctx, recorder, node, nil, nil, startedAt, materializeErr)
			return nil, materializeErr
		}
		if runContext, ok := ctx.Value(graphAgentRunContextKey{}).(graphAgentRunContext); ok && runContext.stream != nil {
			runContext.stream(StreamEventNode, "running", node.ID)
		}
		step, err := workflowgraph.NextLoopStep(ir, node, topology, state)
		after := make(map[string]any, len(before)+2)
		for key, value := range before {
			after[key] = value
		}
		if step != nil {
			if value, exists := step.Update[workflowgraph.StateKeyForPort(node.ID, "output:item")]; exists {
				after[dataStringOr(node.Data, "current_item_variable", "loop_item")] = value
			}
			if value, exists := step.Update[workflowgraph.StateKeyForPort(node.ID, "output:index")]; exists {
				after["loop_index"] = value
			}
		}
		recordBridgeNodeExecution(ctx, recorder, node, before, after, startedAt, err)
		if err != nil {
			recordTRPCBridgeSpanError(span, err)
			return nil, err
		}
		return &trpcgraph.Command{Update: trpcgraph.State(step.Update), GoTo: step.GoTo}, nil
	}
}

func typedLoopControlNodeFunc(
	scope string,
	node *workflowgraph.Node,
	target string,
	recorder ExecutionRecorder,
) trpcgraph.NodeFunc {
	return func(ctx context.Context, _ trpcgraph.State) (any, error) {
		ctx = withTRPCBridgeNodeExecutionIdentity(ctx, scope, node.ID)
		ctx, span := startTRPCBridgeNodeSpan(ctx, node)
		defer span.End()
		startedAt := time.Now()
		if runContext, ok := ctx.Value(graphAgentRunContextKey{}).(graphAgentRunContext); ok && runContext.stream != nil {
			runContext.stream(StreamEventNode, "running", node.ID)
		}
		recordBridgeNodeExecution(ctx, recorder, node, map[string]any{}, map[string]any{}, startedAt, nil)
		return &trpcgraph.Command{GoTo: target}, nil
	}
}

func trpcBridgeMaxSteps(g *workflowgraph.Graph, loops map[string]*workflowgraph.LoopTopology) int {
	maxSteps := 512
	for _, topology := range loops {
		candidate := (topology.MaxIterations+1)*(len(topology.BodyNodeIDs)+1) + len(g.Nodes)*2
		if candidate > maxSteps {
			maxSteps = candidate
		}
	}
	if maxSteps > 100000 {
		return 100000
	}
	return maxSteps
}

func dataStringOr(data map[string]any, key, fallback string) string {
	if value, ok := data[key].(string); ok && value != "" {
		return value
	}
	return fallback
}

func typedBridgeNodeFunc(
	scope string,
	ir *workflowgraph.AuthoringIR,
	node *workflowgraph.Node,
	nodeExecutor nodes.TypedExecutor,
	providers *external.Providers,
	g *workflowgraph.Graph,
	recorder ExecutionRecorder,
) trpcgraph.NodeFunc {
	return func(ctx context.Context, state trpcgraph.State) (any, error) {
		ctx = withTRPCBridgeNodeExecutionIdentity(ctx, scope, node.ID)
		ctx, span := startTRPCBridgeNodeSpan(ctx, node)
		defer span.End()
		startedAt := time.Now()
		if inputErr := trpcSubgraphInputError(state); inputErr != nil {
			recordTRPCBridgeSpanError(span, inputErr)
			recordBridgeNodeExecution(ctx, recorder, node, nil, nil, startedAt, inputErr)
			return nil, inputErr
		}
		if err := ctx.Err(); err != nil {
			recordTRPCBridgeSpanError(span, err)
			return nil, err
		}
		resolvedInputs, err := ir.ResolveNodeInputValues(node.ID, state)
		if err != nil {
			recordBridgeNodeExecution(ctx, recorder, node, nil, nil, startedAt, err)
			recordTRPCBridgeSpanError(span, err)
			return nil, err
		}
		recordInputs := flattenResolvedInputValues(resolvedInputs)
		outputPorts, err := ir.NodeOutputPorts(node.ID)
		if err != nil {
			recordBridgeNodeExecution(ctx, recorder, node, recordInputs, nil, startedAt, err)
			recordTRPCBridgeSpanError(span, err)
			return nil, err
		}

		var stream nodes.StreamEmit
		var typedRuntime nodes.TypedRuntimeContext
		if runContext, ok := ctx.Value(graphAgentRunContextKey{}).(graphAgentRunContext); ok {
			stream = runContext.stream
			typedRuntime = runContext.runtime
		}
		if stream != nil {
			stream(StreamEventNode, "running", node.ID)
		}
		deps := &nodes.Deps{Providers: providers, Stream: stream}
		finish := func(result *nodes.Result, portValues map[string]any, executeErr error) (any, error) {
			if executeErr != nil {
				recordBridgeNodeExecution(ctx, recorder, node, recordInputs, portValues, startedAt, executeErr)
				recordTRPCBridgeSpanError(span, executeErr)
				if stream != nil {
					stream(StreamEventError, executeErr.Error(), node.ID)
				}
				return nil, fmt.Errorf("execute workflow node %s (%s): %w", node.ID, node.Type, executeErr)
			}
			if result != nil && result.NextNodeID != "" {
				err := fmt.Errorf("workflow node %s returned direct next-node routing outside the trpc graph bridge", node.ID)
				recordBridgeNodeExecution(ctx, recorder, node, recordInputs, portValues, startedAt, err)
				recordTRPCBridgeSpanError(span, err)
				return nil, err
			}
			update, err := ir.NodeStateUpdate(node.ID, portValues)
			if err != nil {
				recordBridgeNodeExecution(ctx, recorder, node, recordInputs, portValues, startedAt, err)
				recordTRPCBridgeSpanError(span, err)
				return nil, err
			}
			stateUpdate := trpcgraph.State(update)
			if workflowgraph.IsConditionalRouter(node) {
				if result == nil || result.BranchLabel == "" {
					err := fmt.Errorf("conditional node %s did not select a branch", node.ID)
					recordBridgeNodeExecution(ctx, recorder, node, recordInputs, portValues, startedAt, err)
					recordTRPCBridgeSpanError(span, err)
					return nil, err
				}
				stateUpdate[workflowgraph.StateKeyForControlRoute(node.ID)] = result.BranchLabel
			} else if result != nil && result.BranchLabel != "" {
				err := fmt.Errorf("workflow node %s returned a branch outside a conditional router", node.ID)
				recordBridgeNodeExecution(ctx, recorder, node, recordInputs, portValues, startedAt, err)
				recordTRPCBridgeSpanError(span, err)
				return nil, err
			}
			if result != nil && result.OutputJSON != "" {
				stateUpdate[workflowgraph.StateKeyWorkflowOutput] = result.OutputJSON
				stateUpdate[trpcgraph.StateKeyLastResponse] = result.OutputJSON
				if stream != nil {
					stream(StreamEventDone, result.OutputJSON, node.ID)
				}
			}
			recordBridgeNodeExecution(ctx, recorder, node, recordInputs, portValues, startedAt, nil)
			return stateUpdate, nil
		}

		materializedNode := *node
		materializedData, materializeErr := ir.MaterializeNodeData(node.ID, node.Data, state)
		if materializeErr != nil {
			return finish(nil, nil, materializeErr)
		}
		materializedNode.Data = materializedData
		seededOutputs := make(map[string]any)
		if node.ID == ir.EntryNodeID {
			for _, output := range outputPorts {
				if value, exists := state[workflowgraph.StateKeyForPort(node.ID, output.ID)]; exists {
					seededOutputs[output.ID] = value
					recordInputs[output.DisplayName] = value
				}
			}
		}
		typedResult, executeErr := nodeExecutor.ExecuteTyped(ctx, &materializedNode, nodes.TypedInvocation{
			Inputs:        resolvedInputs,
			OutputPorts:   outputPorts,
			SeededOutputs: seededOutputs,
			Runtime:       typedRuntime,
		}, deps)
		if typedResult == nil {
			typedResult = &nodes.TypedExecutionResult{}
		}
		return finish(typedResult.Result, typedResult.PortValues, executeErr)
	}
}

func flattenResolvedInputValues(inputs map[string][]workflowgraph.IRResolvedInput) map[string]any {
	flattened := make(map[string]any, len(inputs))
	for field, values := range inputs {
		switch len(values) {
		case 0:
			continue
		case 1:
			flattened[field] = values[0].Value
		default:
			items := make([]any, 0, len(values))
			for _, value := range values {
				items = append(items, value.Value)
			}
			flattened[field] = items
		}
	}
	return flattened
}

func sortedBridgeEdgeSources(g *workflowgraph.Graph) []string {
	sources := make([]string, 0, len(g.OutEdges))
	for source := range g.OutEdges {
		sources = append(sources, source)
	}
	sort.Strings(sources)
	return sources
}

func sortedBridgeNodeIDs(g *workflowgraph.Graph) []string {
	nodeIDs := make([]string, 0, len(g.Nodes))
	for nodeID := range g.Nodes {
		nodeIDs = append(nodeIDs, nodeID)
	}
	sort.Strings(nodeIDs)
	return nodeIDs
}

func recordBridgeNodeExecution(
	ctx context.Context,
	recorder ExecutionRecorder,
	node *workflowgraph.Node,
	before map[string]any,
	after map[string]any,
	startedAt time.Time,
	executeErr error,
) {
	metadata, ok := RunMetadataFromContext(ctx)
	if !ok || recorder == nil || metadata.RunID <= 0 {
		return
	}
	inputJSON, _ := json.Marshal(before)
	outputJSON, _ := json.Marshal(after)
	status := int32(3)
	errorInfo := ""
	if executeErr != nil {
		status = 4
		errorInfo = executeErr.Error()
	}
	executionIdentity, _ := NodeExecutionIdentityFromContext(ctx)
	_ = recorder.RecordNode(ctx, metadata.RunID, NodeRecord{
		ExecutionKey: executionIdentity.ExecutionKey,
		InvocationID: executionIdentity.InvocationID,
		GraphStep:    executionIdentity.GraphStep,
		NodeID:       node.ID,
		NodeType:     node.Type,
		NodeName:     node.Title,
		Status:       status,
		InputJSON:    string(inputJSON),
		OutputJSON:   string(outputJSON),
		ErrorInfo:    errorInfo,
		DurationMs:   time.Since(startedAt).Milliseconds(),
	})
}

func typedRuntimeContext(values map[string]any) nodes.TypedRuntimeContext {
	return nodes.TypedRuntimeContext{
		AgentPrompt:    typedRuntimeString(values, "agent_prompt"),
		ToolsJSON:      typedRuntimeJSON(values, "agent_tools"),
		KnowledgeJSON:  typedRuntimeJSON(values, "knowledge_config"),
		DatabasesJSON:  typedRuntimeJSON(values, "agent_databases"),
		SkillsJSON:     typedRuntimeJSON(values, "agent_skills"),
		WorkflowsJSON:  typedRuntimeJSON(values, "agent_workflows"),
		SessionAppName: typedRuntimeString(values, "trpc_session_app_name"),
		SessionUserID:  typedRuntimeString(values, "trpc_session_user_id"),
		SessionID:      typedRuntimeString(values, "trpc_session_id"),
		AgentID:        typedRuntimeInt64(values, "agent_id"),
		WorkflowID:     typedRuntimeInt64(values, "workflow_id"),
		ExecutionID:    typedRuntimeInt64(values, "run_id"),
	}
}

func typedRuntimeString(values map[string]any, key string) string {
	value, exists := values[key]
	if !exists || value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}

func typedRuntimeJSON(values map[string]any, key string) string {
	value, exists := values[key]
	if !exists || value == nil {
		return ""
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(encoded)
}

func typedRuntimeInt64(values map[string]any, key string) int64 {
	value, exists := values[key]
	if !exists || value == nil {
		return 0
	}
	switch typed := value.(type) {
	case int64:
		return typed
	case int:
		return int64(typed)
	case float64:
		if typed == float64(int64(typed)) {
			return int64(typed)
		}
	case string:
		var result int64
		if _, err := fmt.Sscan(typed, &result); err == nil {
			return result
		}
	}
	return 0
}

// Run executes the compiled GraphAgent and drains its event stream to
// its terminal state.
func (b *GraphAgentRuntime) Run(ctx context.Context, req GraphAgentRunRequest) (*GraphAgentRunResult, error) {
	if b == nil || b.agent == nil {
		return nil, fmt.Errorf("trpc linear workflow bridge is not initialized")
	}
	if ctx == nil {
		return nil, fmt.Errorf("workflow run context is nil")
	}

	if b.typedIR == nil {
		return nil, fmt.Errorf("graph agent workflow has no typed authoring IR")
	}
	initialVariables := req.Variables
	if initialVariables == nil {
		initialVariables = map[string]any{}
	}
	typedInitialState, err := b.typedIR.InitialState(initialVariables)
	if err != nil {
		return nil, err
	}
	initialState := trpcgraph.State(typedInitialState)
	lineageID := req.LineageID
	if lineageID == "" {
		lineageID = req.InvocationID
	}
	if lineageID != "" {
		initialState[trpcgraph.CfgKeyLineageID] = lineageID
	}
	namespace := req.CheckpointNamespace
	if namespace == "" {
		namespace = b.definitionHash
	}
	if namespace != "" {
		initialState[trpcgraph.CfgKeyCheckpointNS] = namespace
	}
	if req.CheckpointID != "" {
		initialState[trpcgraph.CfgKeyCheckpointID] = req.CheckpointID
	}
	if req.ResumeValue != nil {
		initialState[trpcgraph.ResumeChannel] = req.ResumeValue
	}
	if len(req.ResumeMap) > 0 {
		initialState[trpcgraph.StateKeyResumeMap] = req.ResumeMap
	}
	invocationOptions := make([]agent.InvocationOptions, 0, 1)
	if req.InvocationID != "" {
		invocationOptions = append(invocationOptions, agent.WithInvocationID(req.InvocationID))
	}
	invocation := agent.NewInvocation(invocationOptions...)
	invocation.AgentName = "mindcore-workflow"
	invocation.Branch = invocation.AgentName
	agent.WithRuntimeState(initialState)(&invocation.RunOptions)
	// Debug stream mode is consumed internally by the bridge. trpc deliberately
	// closes the event channel without returning InterruptError from Execute, so
	// the Pregel interrupt event is the authoritative way to reconstruct the
	// resumable interruption for MindCore's business status/API.
	agent.WithStreamMode(agent.StreamModeDebug)(&invocation.RunOptions)

	runCtx := context.WithValue(ctx, graphAgentRunContextKey{}, graphAgentRunContext{
		stream:  req.Stream,
		runtime: typedRuntimeContext(initialVariables),
	})
	runCtx = context.WithValue(runCtx, graphAgentNodeTrackerContextKey{}, newGraphAgentNodeTracker())
	events, err := b.agent.Run(runCtx, invocation)
	if err != nil {
		return nil, err
	}

	var result *GraphAgentRunResult
	var runErr error
	var interruptErr *trpcgraph.InterruptError
	for event := range events {
		if event == nil {
			continue
		}
		if event.Error != nil {
			runErr = event.Error
		}
		if event.Object == trpcgraph.ObjectTypeGraphPregelStep {
			var metadata trpcgraph.PregelStepMetadata
			if raw := event.StateDelta[trpcgraph.MetadataKeyPregel]; len(raw) > 0 && json.Unmarshal(raw, &metadata) == nil && metadata.InterruptKey != "" {
				interruptErr = trpcgraph.NewInterruptError(metadata.InterruptValue)
				interruptErr.Key = metadata.InterruptKey
				interruptErr.TaskID = metadata.InterruptKey
				interruptErr.NodeID = metadata.NodeID
				interruptErr.Step = metadata.StepNumber
			}
		}
		if event.Object == trpcgraph.ObjectTypeGraphCheckpointInterrupt && interruptErr == nil {
			interruptErr = trpcgraph.NewInterruptError("workflow paused")
			interruptErr.Key = trpcgraph.ExternalInterruptKey
			interruptErr.TaskID = trpcgraph.ExternalInterruptKey
			interruptErr.SkipRerun = true
		}
		if event.Done && event.Object == trpcgraph.ObjectTypeGraphExecution {
			decoded, decodeErr := decodeGraphAgentResult(event.StateDelta, b.typedIR)
			if decodeErr != nil {
				return nil, decodeErr
			}
			result = decoded
		}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if interruptErr != nil {
		return nil, interruptErr
	}
	if runErr != nil {
		return nil, runErr
	}
	if result == nil {
		return nil, fmt.Errorf("trpc linear workflow bridge ended without a completion event")
	}
	return result, nil
}

func decodeGraphAgentResult(stateDelta map[string][]byte, ir *workflowgraph.AuthoringIR) (*GraphAgentRunResult, error) {
	result := &GraphAgentRunResult{Variables: map[string]any{}, PortValues: map[string]any{}}
	if raw := stateDelta[workflowgraph.StateKeyWorkflowOutput]; len(raw) > 0 {
		if err := json.Unmarshal(raw, &result.OutputJSON); err != nil {
			return nil, fmt.Errorf("decode trpc workflow output: %w", err)
		}
	}
	if ir != nil {
		for _, field := range ir.StateFields {
			raw := stateDelta[field.Key]
			if len(raw) == 0 {
				continue
			}
			var value any
			if err := json.Unmarshal(raw, &value); err != nil {
				return nil, fmt.Errorf("decode trpc workflow port %s: %w", field.Key, err)
			}
			result.PortValues[field.Key] = value
		}
	}
	return result, nil
}
