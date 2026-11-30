package graph

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	trpcgraph "trpc.group/trpc-go/trpc-agent-go/graph"
)

// StateKeyWorkflowOutput stores the End node's serialized output. It remains
// distinct from trpc-agent-go's conversational last_response state while the
// bridge also mirrors it there for graph completion events.
const StateKeyWorkflowOutput = "mindcore_workflow_output"

// RuntimeStrategy describes how a workflow node maps to a GraphAgent capability.
type RuntimeStrategy string

const (
	RuntimeStrategyFunction    RuntimeStrategy = "function"
	RuntimeStrategyLLM         RuntimeStrategy = "llm"
	RuntimeStrategyAgent       RuntimeStrategy = "agent"
	RuntimeStrategyTool        RuntimeStrategy = "tool"
	RuntimeStrategySubgraph    RuntimeStrategy = "subgraph"
	RuntimeStrategyControl     RuntimeStrategy = "control"
	RuntimeStrategyAnnotation  RuntimeStrategy = "annotation"
	RuntimeStrategyUnsupported RuntimeStrategy = "unsupported"
)

// RuntimeEffect describes observable behavior outside the workflow State.
type RuntimeEffect string

const (
	RuntimeEffectDeterministic   RuntimeEffect = "deterministic"
	RuntimeEffectMeteredExternal RuntimeEffect = "metered_external"
	RuntimeEffectExternalRead    RuntimeEffect = "external_read"
	RuntimeEffectSideEffect      RuntimeEffect = "side_effect"
	RuntimeEffectControl         RuntimeEffect = "control"
	RuntimeEffectAnnotation      RuntimeEffect = "annotation"
	RuntimeEffectUnknown         RuntimeEffect = "unknown"
)

// ReplayPolicy controls checkpoint replay safety.
type ReplayPolicy string

const (
	ReplayPolicySafe         ReplayPolicy = "safe"
	ReplayPolicyExplicitOnly ReplayPolicy = "explicit_only"
	ReplayPolicyForbidden    ReplayPolicy = "forbidden"
)

// CrashRecoveryPolicy controls continuation after a process dies while a
// durable GraphAgent task is in flight.
type CrashRecoveryPolicy string

const (
	// CrashRecoveryAutomatic is limited to state-only deterministic nodes.
	CrashRecoveryAutomatic CrashRecoveryPolicy = "automatic"
	// CrashRecoveryInterruptOnly requires a framework interrupt checkpoint.
	CrashRecoveryInterruptOnly CrashRecoveryPolicy = "interrupt_only"
	// CrashRecoveryReconcile refuses automatic continuation because an external
	// mutation may already have committed before the local process died.
	CrashRecoveryReconcile CrashRecoveryPolicy = "reconcile"
)

// RuntimeMapping records the runtime intent for one workflow node.
type RuntimeMapping struct {
	NodeID     string              `json:"node_id"`
	NodeType   string              `json:"node_type"`
	RawType    string              `json:"raw_type,omitempty"`
	Strategy   RuntimeStrategy     `json:"strategy"`
	Capability string              `json:"capability,omitempty"`
	Effect     RuntimeEffect       `json:"effect"`
	Replay     ReplayPolicy        `json:"replay"`
	Recovery   CrashRecoveryPolicy `json:"recovery"`
	Supported  bool                `json:"supported"`
	Reason     string              `json:"reason,omitempty"`
}

// TRPCEdgeMapping records whether a VueFlow edge can be represented by the
// current trpc graph subset compiler.
type TRPCEdgeMapping struct {
	Source       string `json:"source"`
	Target       string `json:"target"`
	Kind         string `json:"kind"`
	SourceHandle string `json:"source_handle,omitempty"`
	TargetHandle string `json:"target_handle,omitempty"`
	Label        string `json:"label,omitempty"`
	Supported    bool   `json:"supported"`
	Reason       string `json:"reason,omitempty"`
}

// TRPCCompilePlan is the compile plan for MindCore's current VueFlow Component DAG
// into a trpc-agent-go GraphAgent.
type TRPCCompilePlan struct {
	DefinitionHash      string              `json:"definition_hash,omitempty"`
	TypedIRReady        bool                `json:"typed_ir_ready"`
	StateFields         []IRStateField      `json:"state_fields,omitempty"`
	EntryNodeID         string              `json:"entry_node_id"`
	FinishNodeIDs       []string            `json:"finish_node_ids"`
	NodeMappings        []RuntimeMapping    `json:"node_mappings"`
	Edges               []TRPCEdgeMapping   `json:"edges"`
	Compilable          bool                `json:"compilable"`
	AutomaticReplaySafe bool                `json:"automatic_replay_safe"`
	HasExternalCalls    bool                `json:"has_external_calls"`
	HasSideEffects      bool                `json:"has_side_effects"`
	CrashRecovery       CrashRecoveryPolicy `json:"crash_recovery"`
	RecoveryWarnings    []string            `json:"recovery_warnings,omitempty"`
	ReplayWarnings      []string            `json:"replay_warnings,omitempty"`
	UnsupportedReasons  []string            `json:"unsupported_reasons,omitempty"`
}

// AnalyzeTRPCGraphDefinition parses a VueFlow definition and returns its
// GraphAgent compile plan.
func AnalyzeTRPCGraphDefinition(definition string) (*TRPCCompilePlan, error) {
	g, err := Parse(definition)
	if err != nil {
		return nil, err
	}
	return AnalyzeTRPCGraphCompile(g), nil
}

// AnalyzeTRPCGraphCompile analyzes the graph without changing the runtime
// execution path.
func AnalyzeTRPCGraphCompile(g *Graph) *TRPCCompilePlan {
	plan := &TRPCCompilePlan{
		AutomaticReplaySafe: true,
		CrashRecovery:       CrashRecoveryAutomatic,
	}
	if g == nil {
		plan.Compilable = false
		plan.AutomaticReplaySafe = false
		plan.addUnsupported("graph is nil")
		return plan
	}

	plan.EntryNodeID = g.StartNodeID
	ir, err := CompileAuthoringIR(g)
	if err != nil {
		plan.addUnsupported(fmt.Sprintf("typed authoring IR: %v", err))
	} else {
		plan.TypedIRReady = true
		plan.DefinitionHash = ir.DefinitionHash
		plan.StateFields = append(plan.StateFields, ir.StateFields...)
	}
	for _, issue := range TypedInputBindingIssues(g) {
		plan.addUnsupported(issue)
	}
	nodeIDs := sortedNodeIDs(g)
	for _, nodeID := range nodeIDs {
		node := g.Nodes[nodeID]
		mapping := runtimeMappingForNode(node)
		plan.NodeMappings = append(plan.NodeMappings, mapping)
		plan.applyReplayMapping(mapping)
		plan.applyCrashRecoveryMapping(mapping)
		if !mapping.Supported {
			plan.addUnsupported(fmt.Sprintf("node %s (%s): %s", node.ID, node.Type, mapping.Reason))
		}
		if isFinishNode(g, nodeID) {
			plan.FinishNodeIDs = append(plan.FinishNodeIDs, nodeID)
		}
	}

	for _, source := range sortedEdgeSources(g) {
		for _, edge := range sortedEdges(g.OutEdges[source]) {
			edgeMapping := TRPCEdgeMapping{
				Source:       edge.Source,
				Target:       edge.Target,
				Kind:         string(edge.Kind),
				SourceHandle: edge.SourceHandle,
				TargetHandle: edge.TargetHandle,
				Label:        edge.Label,
				Supported:    true,
			}
			sourceNode := g.Nodes[edge.Source]
			isLoopEdge := sourceNode != nil && sourceNode.Type == "loop"
			if edge.Label != "" && !IsConditionalRouter(sourceNode) && !isLoopEdge {
				edgeMapping.Supported = false
				edgeMapping.Reason = "labeled edges require a condition, classifier or loop source"
				plan.addUnsupported(fmt.Sprintf("edge %s -> %s uses label %q from a non-conditional node", edge.Source, edge.Target, edge.Label))
			}
			if IsConditionalRouter(sourceNode) && edge.Label == "" {
				edgeMapping.Supported = false
				edgeMapping.Reason = "conditional edges require stable branch labels"
				plan.addUnsupported(fmt.Sprintf("conditional edge %s -> %s has no branch label", edge.Source, edge.Target))
			}
			plan.Edges = append(plan.Edges, edgeMapping)
		}
	}

	reachable := reachableNodeIDs(g)
	parallelFanoutNodeIDs := make([]string, 0)
	for _, nodeID := range nodeIDs {
		if !reachable[nodeID] {
			plan.addUnsupported(fmt.Sprintf("node %s is unreachable from start", nodeID))
		}
		outEdges := executableOutEdges(g, nodeID)
		if g.Nodes[nodeID] != nil && g.Nodes[nodeID].Type == "end" {
			if len(outEdges) > 0 {
				plan.addUnsupported(fmt.Sprintf("end node %s must not have outgoing edges", nodeID))
			}
			continue
		}
		if g.Nodes[nodeID] != nil && g.Nodes[nodeID].Type == "loop" {
			if _, err := ResolveLoopTopology(g, nodeID); err != nil {
				plan.addUnsupported(err.Error())
			}
			continue
		}
		if g.Nodes[nodeID] != nil && (g.Nodes[nodeID].Type == "break" || g.Nodes[nodeID].Type == "continue") {
			parentID := ParentID(g.Nodes[nodeID])
			parent := g.Nodes[parentID]
			if parentID == "" || parent == nil || parent.Type != "loop" {
				plan.addUnsupported(fmt.Sprintf("%s node %s must be scoped by a loop parent", g.Nodes[nodeID].Type, nodeID))
			}
			continue
		}
		if parentID := ParentID(g.Nodes[nodeID]); parentID != "" {
			parent := g.Nodes[parentID]
			if parent == nil {
				plan.addUnsupported(fmt.Sprintf("node %s references missing parent %s", nodeID, parentID))
				continue
			}
			if parent.Type == "loop" {
				if g.Nodes[nodeID].Type == "break" || g.Nodes[nodeID].Type == "continue" || len(outEdges) == 0 {
					continue
				}
			}
		}
		if len(outEdges) == 0 {
			plan.addUnsupported(fmt.Sprintf("node %s has no outgoing edge to an end node", nodeID))
			continue
		}
		if IsConditionalRouter(g.Nodes[nodeID]) {
			if _, err := ConditionalPathMap(g, nodeID); err != nil {
				plan.addUnsupported(err.Error())
			}
			continue
		}
		if len(outEdges) > 1 {
			parallelFanoutNodeIDs = append(parallelFanoutNodeIDs, nodeID)
		}
	}
	for _, nodeID := range nodeIDs {
		joinSources := ParallelJoinSources(g, nodeID)
		if len(joinSources) < 2 {
			continue
		}
		if routerID, conditionalJoin := ConditionalJoinRouter(g, nodeID); conditionalJoin {
			if g.Nodes[nodeID].Type != "variable_aggregator" {
				plan.addUnsupported(fmt.Sprintf(
					"node %s joins mutually exclusive branches from %s; typed phi/join requires a variable_aggregator node before consuming branch values",
					nodeID,
					routerID,
				))
			}
			continue
		}
	}
	for _, fanoutNodeID := range parallelFanoutNodeIDs {
		for _, finishNodeID := range plan.FinishNodeIDs {
			for _, edge := range executableOutEdges(g, fanoutNodeID) {
				if edge.Target == finishNodeID || hasDirectedPath(g, edge.Target, finishNodeID) {
					continue
				}
				plan.addUnsupported(fmt.Sprintf(
					"parallel branch %s -> %s does not converge before finish node %s",
					fanoutNodeID,
					edge.Target,
					finishNodeID,
				))
			}
		}
	}
	if len(plan.FinishNodeIDs) == 0 {
		plan.addUnsupported("trpc graph subset requires at least one end node")
	}
	if hasCycle(g) {
		plan.addUnsupported("graph contains an explicit cycle; Loop must use parent-scoped BSP cycle semantics")
	}
	plan.Compilable = len(plan.UnsupportedReasons) == 0
	return plan
}

func NewTRPCWorkflowStateSchemaForIR(ir *AuthoringIR) *trpcgraph.StateSchema {
	schema := trpcgraph.NewStateSchema().AddField(
		StateKeyWorkflowOutput,
		trpcgraph.StateField{
			Type:    reflect.TypeOf(""),
			Reducer: trpcgraph.DefaultReducer,
			Default: func() any { return "" },
		},
	).AddField(
		trpcgraph.StateKeyLastResponse,
		trpcgraph.StateField{
			Type:    reflect.TypeOf(""),
			Reducer: trpcgraph.DefaultReducer,
			Default: func() any { return "" },
		},
	)
	if ir == nil {
		return schema
	}
	for _, stateField := range ir.StateFields {
		schema.AddField(stateField.Key, trpcgraph.StateField{
			Type:    reflectTypeForIRDataType(stateField.DataType),
			Reducer: trpcgraph.DefaultReducer,
		})
	}
	for _, node := range ir.Nodes {
		switch node.Type {
		case "condition", "question_classifier":
			schema.AddField(StateKeyForControlRoute(node.ID), trpcgraph.StateField{
				Type:    reflect.TypeOf(""),
				Reducer: trpcgraph.DefaultReducer,
			})
		case "loop":
			schema.AddField(StateKeyForLoopInitialized(node.ID), trpcgraph.StateField{
				Type:    reflect.TypeOf(false),
				Reducer: trpcgraph.DefaultReducer,
			})
		}
	}
	return schema
}

func reflectTypeForIRDataType(dataType string) reflect.Type {
	switch dataType {
	case "any":
		return reflect.TypeOf((*any)(nil)).Elem()
	case "string", "model", "tool":
		return reflect.TypeOf("")
	case "number":
		return reflect.TypeOf(float64(0))
	case "boolean":
		return reflect.TypeOf(false)
	case "object":
		return reflect.TypeOf(map[string]any{})
	case "array":
		return reflect.TypeOf([]any{})
	default:
		return reflect.TypeOf((*any)(nil)).Elem()
	}
}

func runtimeMappingForNode(node *Node) RuntimeMapping {
	if node == nil {
		return RuntimeMapping{
			Strategy:  RuntimeStrategyUnsupported,
			Effect:    RuntimeEffectUnknown,
			Replay:    ReplayPolicyForbidden,
			Recovery:  CrashRecoveryReconcile,
			Supported: false,
			Reason:    "node is nil",
		}
	}
	mapping := RuntimeMapping{
		NodeID:    node.ID,
		NodeType:  node.Type,
		RawType:   node.RawType,
		Effect:    RuntimeEffectUnknown,
		Replay:    ReplayPolicyForbidden,
		Recovery:  CrashRecoveryReconcile,
		Supported: true,
	}
	switch node.Type {
	case "start", "end", "variable_assign", "variable_aggregator", "text_processor", "prompt_template", "json_stringify", "json_parser":
		mapping.Strategy = RuntimeStrategyFunction
		mapping.Capability = node.Type
		mapping.Effect = RuntimeEffectDeterministic
		mapping.Replay = ReplayPolicySafe
		mapping.Recovery = CrashRecoveryAutomatic
	case "llm":
		mapping.Strategy = RuntimeStrategyLLM
		mapping.Capability = "model"
		mapping.Effect = RuntimeEffectMeteredExternal
		mapping.Replay = ReplayPolicyExplicitOnly
		mapping.Recovery = CrashRecoveryInterruptOnly
	case "agent":
		mapping.Strategy = RuntimeStrategyAgent
		mapping.Capability = "agent"
		mapping.Effect = RuntimeEffectSideEffect
		mapping.Replay = ReplayPolicyForbidden
		mapping.Recovery = CrashRecoveryReconcile
	case "plugin":
		mapping.Strategy = RuntimeStrategyTool
		mapping.Capability = "plugin"
		mapping.Effect = RuntimeEffectSideEffect
		mapping.Replay = ReplayPolicyForbidden
		mapping.Recovery = CrashRecoveryReconcile
	case "knowledge_retrieval":
		mapping.Strategy = RuntimeStrategyTool
		mapping.Capability = "knowledge"
		mapping.Effect = RuntimeEffectExternalRead
		mapping.Replay = ReplayPolicyExplicitOnly
		mapping.Recovery = CrashRecoveryInterruptOnly
	case "knowledge_indexer", "knowledge_deleter":
		mapping.Strategy = RuntimeStrategyTool
		mapping.Capability = "knowledge"
		mapping.Effect = RuntimeEffectSideEffect
		mapping.Replay = ReplayPolicyForbidden
		mapping.Recovery = CrashRecoveryReconcile
	case "database":
		mapping.Strategy = RuntimeStrategyTool
		mapping.Capability = "database"
		if isReadOnlyDatabaseOperation(dataString(node.Data, "operation")) {
			mapping.Effect = RuntimeEffectExternalRead
			mapping.Replay = ReplayPolicyExplicitOnly
			mapping.Recovery = CrashRecoveryInterruptOnly
		} else {
			mapping.Effect = RuntimeEffectSideEffect
			mapping.Replay = ReplayPolicyForbidden
			mapping.Recovery = CrashRecoveryReconcile
		}
	case "code":
		mapping.Strategy = RuntimeStrategyTool
		mapping.Capability = "codeexecutor"
		mapping.Effect = RuntimeEffectSideEffect
		mapping.Replay = ReplayPolicyForbidden
		mapping.Recovery = CrashRecoveryReconcile
	case "http":
		mapping.Strategy = RuntimeStrategyTool
		mapping.Capability = "http"
		if isReadOnlyHTTPMethod(dataString(node.Data, "method")) {
			mapping.Effect = RuntimeEffectExternalRead
			mapping.Replay = ReplayPolicyExplicitOnly
			mapping.Recovery = CrashRecoveryInterruptOnly
		} else {
			mapping.Effect = RuntimeEffectSideEffect
			mapping.Replay = ReplayPolicyForbidden
			mapping.Recovery = CrashRecoveryReconcile
		}
	case "sub_workflow":
		mapping.Strategy = RuntimeStrategySubgraph
		mapping.Capability = "workflow"
		mapping.Effect = RuntimeEffectSideEffect
		mapping.Replay = ReplayPolicyForbidden
		mapping.Recovery = CrashRecoveryReconcile
	case "condition", "question_classifier":
		mapping.Strategy = RuntimeStrategyControl
		mapping.Capability = node.Type
		mapping.Effect = RuntimeEffectControl
		mapping.Replay = ReplayPolicyForbidden
		mapping.Recovery = CrashRecoveryAutomatic
		if node.Type == "question_classifier" {
			if useLLM, _ := node.Data["use_llm"].(bool); useLLM {
				mapping.Effect = RuntimeEffectMeteredExternal
				mapping.Recovery = CrashRecoveryInterruptOnly
			}
		}
	case "loop", "break", "continue":
		mapping.Strategy = RuntimeStrategyControl
		mapping.Capability = node.Type
		mapping.Effect = RuntimeEffectControl
		mapping.Replay = ReplayPolicyForbidden
		mapping.Recovery = CrashRecoveryAutomatic
	case "comment", "variable":
		mapping.Strategy = RuntimeStrategyAnnotation
		mapping.Capability = "annotation"
		mapping.Effect = RuntimeEffectAnnotation
		mapping.Replay = ReplayPolicyForbidden
		mapping.Recovery = CrashRecoveryAutomatic
		mapping.Supported = false
		mapping.Reason = "annotation nodes do not participate in runtime execution"
	default:
		mapping.Strategy = RuntimeStrategyUnsupported
		mapping.Supported = false
		mapping.Reason = "unknown workflow node type"
	}
	return mapping
}

func (p *TRPCCompilePlan) applyCrashRecoveryMapping(mapping RuntimeMapping) {
	if p == nil {
		return
	}
	if crashRecoverySeverity(mapping.Recovery) > crashRecoverySeverity(p.CrashRecovery) {
		p.CrashRecovery = mapping.Recovery
	}
	if mapping.Recovery == CrashRecoveryAutomatic {
		return
	}
	p.RecoveryWarnings = append(p.RecoveryWarnings, fmt.Sprintf(
		"node %s (%s) crash recovery policy is %s (%s)",
		mapping.NodeID,
		mapping.NodeType,
		mapping.Recovery,
		mapping.Effect,
	))
}

func crashRecoverySeverity(policy CrashRecoveryPolicy) int {
	switch policy {
	case CrashRecoveryAutomatic:
		return 0
	case CrashRecoveryInterruptOnly:
		return 1
	default:
		return 2
	}
}

func (p *TRPCCompilePlan) applyReplayMapping(mapping RuntimeMapping) {
	if mapping.Replay == ReplayPolicySafe {
		return
	}
	p.AutomaticReplaySafe = false
	switch mapping.Effect {
	case RuntimeEffectMeteredExternal, RuntimeEffectExternalRead:
		p.HasExternalCalls = true
	case RuntimeEffectSideEffect:
		p.HasExternalCalls = true
		p.HasSideEffects = true
	}
	p.ReplayWarnings = append(p.ReplayWarnings, fmt.Sprintf(
		"node %s (%s) replay policy is %s (%s)",
		mapping.NodeID,
		mapping.NodeType,
		mapping.Replay,
		mapping.Effect,
	))
}

func dataString(data map[string]any, key string) string {
	if data == nil {
		return ""
	}
	value, ok := data[key]
	if !ok || value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text)
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func isReadOnlyDatabaseOperation(operation string) bool {
	switch strings.ToLower(strings.TrimSpace(operation)) {
	case "", "query", "select", "read", "list", "search":
		return true
	default:
		return false
	}
}

func isReadOnlyHTTPMethod(method string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case "", "GET", "HEAD", "OPTIONS":
		return true
	default:
		return false
	}
}

func sortedNodeIDs(g *Graph) []string {
	ids := make([]string, 0, len(g.Nodes))
	for id := range g.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func sortedEdgeSources(g *Graph) []string {
	sources := make([]string, 0, len(g.OutEdges))
	for source := range g.OutEdges {
		sources = append(sources, source)
	}
	sort.Strings(sources)
	return sources
}

func sortedEdges(edges []*Edge) []*Edge {
	out := append([]*Edge(nil), edges...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Source != out[j].Source {
			return out[i].Source < out[j].Source
		}
		if out[i].Target != out[j].Target {
			return out[i].Target < out[j].Target
		}
		if out[i].SourceHandle != out[j].SourceHandle {
			return out[i].SourceHandle < out[j].SourceHandle
		}
		if out[i].TargetHandle != out[j].TargetHandle {
			return out[i].TargetHandle < out[j].TargetHandle
		}
		return out[i].Label < out[j].Label
	})
	return out
}

func executableOutEdges(g *Graph, nodeID string) []*Edge {
	return TopologyOutEdges(g, nodeID)
}

func isFinishNode(g *Graph, nodeID string) bool {
	node := g.Nodes[nodeID]
	if node == nil {
		return false
	}
	return node.Type == "end"
}

func hasConditionalRouter(g *Graph) bool {
	if g == nil {
		return false
	}
	for _, node := range g.Nodes {
		if IsConditionalRouter(node) {
			return true
		}
	}
	return false
}

func reachableNodeIDs(g *Graph) map[string]bool {
	reachable := make(map[string]bool, len(g.Nodes))
	if g == nil || g.StartNodeID == "" {
		return reachable
	}
	queue := []string{g.StartNodeID}
	reachable[g.StartNodeID] = true
	for len(queue) > 0 {
		nodeID := queue[0]
		queue = queue[1:]
		for _, edge := range g.OutEdges[nodeID] {
			if edge == nil || reachable[edge.Target] {
				continue
			}
			reachable[edge.Target] = true
			queue = append(queue, edge.Target)
		}
		for childID, child := range g.Nodes {
			if ParentID(child) != nodeID || reachable[childID] {
				continue
			}
			reachable[childID] = true
			queue = append(queue, childID)
		}
	}
	return reachable
}

func (p *TRPCCompilePlan) addUnsupported(reason string) {
	if reason == "" {
		return
	}
	for _, existing := range p.UnsupportedReasons {
		if existing == reason {
			return
		}
	}
	p.UnsupportedReasons = append(p.UnsupportedReasons, reason)
}

func hasCycle(g *Graph) bool {
	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)
	state := make(map[string]int, len(g.Nodes))
	var visit func(string) bool
	visit = func(nodeID string) bool {
		switch state[nodeID] {
		case visiting:
			return true
		case visited:
			return false
		}
		state[nodeID] = visiting
		for _, edge := range g.OutEdges[nodeID] {
			if edge == nil || isLoopCarriedDataEdge(g, edge) {
				continue
			}
			if visit(edge.Target) {
				return true
			}
		}
		state[nodeID] = visited
		return false
	}
	for _, nodeID := range sortedNodeIDs(g) {
		if visit(nodeID) {
			return true
		}
	}
	return false
}
