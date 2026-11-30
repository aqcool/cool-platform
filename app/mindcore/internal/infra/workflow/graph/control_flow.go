package graph

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

// IsConditionalRouter reports whether a node selects exactly one outgoing
// branch. Loop nodes have parent-scoped scheduling semantics and are not
// included here.
func IsConditionalRouter(node *Node) bool {
	if node == nil {
		return false
	}
	return node.Type == "condition" || node.Type == "question_classifier"
}

// ParallelJoinSources returns the stable, sorted set of immediate predecessors
// for an all-of join. The caller is responsible for rejecting mutually
// exclusive conditional branches before compiling the barrier.
func ParallelJoinSources(g *Graph, nodeID string) []string {
	if g == nil {
		return nil
	}
	seen := make(map[string]struct{})
	for _, edge := range g.InEdges[nodeID] {
		if edge == nil || strings.TrimSpace(edge.Source) == "" || isLoopCarriedDataEdge(g, edge) {
			continue
		}
		seen[edge.Source] = struct{}{}
	}
	if len(seen) < 2 {
		return nil
	}
	sources := make([]string, 0, len(seen))
	for source := range seen {
		sources = append(sources, source)
	}
	sort.Strings(sources)
	return sources
}

// TopologyOutEdges collapses multiple port-level data bindings between the
// same node pair into one scheduling edge. The authoring graph may legitimately
// carry several data edges (for example prompt and system instruction) while a
// trpc graph must execute the downstream node only once.
func TopologyOutEdges(g *Graph, nodeID string) []*Edge {
	if g == nil {
		return nil
	}
	edges := sortedEdges(g.OutEdges[nodeID])
	seen := make(map[string]struct{}, len(edges))
	out := make([]*Edge, 0, len(edges))
	for _, edge := range edges {
		if edge == nil || isLoopCarriedDataEdge(g, edge) {
			continue
		}
		key := edge.Target + "\x00" + edge.Label
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, edge)
	}
	return out
}

// ConditionalJoinRouter returns the single-choice router whose mutually
// exclusive branches converge at nodeID. A conditional join must use normal
// edges rather than an all-of barrier because only one predecessor runs.
func ConditionalJoinRouter(g *Graph, nodeID string) (string, bool) {
	sources := ParallelJoinSources(g, nodeID)
	if len(sources) < 2 {
		return "", false
	}
	for _, routerID := range sortedNodeIDs(g) {
		if !IsConditionalRouter(g.Nodes[routerID]) {
			continue
		}
		usedBranches := make(map[string]struct{}, len(sources))
		matched := true
		for _, sourceID := range sources {
			branchID, ok := conditionalBranchForNode(g, routerID, sourceID)
			if !ok {
				matched = false
				break
			}
			if _, duplicate := usedBranches[branchID]; duplicate {
				matched = false
				break
			}
			usedBranches[branchID] = struct{}{}
		}
		if matched {
			return routerID, true
		}
	}
	return "", false
}

// conditionalBranchForNode resolves nodeID to exactly one branch of routerID.
// Nodes reachable from multiple branch entries are already beyond a merge and
// therefore cannot be used to prove mutual exclusion.
func conditionalBranchForNode(g *Graph, routerID, nodeID string) (string, bool) {
	paths, err := ConditionalPathMap(g, routerID)
	if err != nil {
		return "", false
	}
	matched := ""
	for branchID, entryID := range paths {
		if entryID != nodeID && !hasDirectedPath(g, entryID, nodeID) {
			continue
		}
		if matched != "" {
			return "", false
		}
		matched = branchID
	}
	return matched, matched != ""
}

// ConditionalPathMap validates a conditional node's stable branch IDs against
// its labeled VueFlow edges and returns the path map expected by
// trpc-agent-go StateGraph.AddConditionalEdges.
func ConditionalPathMap(g *Graph, nodeID string) (map[string]string, error) {
	if g == nil {
		return nil, fmt.Errorf("graph is nil")
	}
	node := g.Nodes[nodeID]
	if !IsConditionalRouter(node) {
		return nil, fmt.Errorf("node %s is not a conditional router", nodeID)
	}
	expected, err := conditionalBranchIDs(node)
	if err != nil {
		return nil, err
	}
	paths := make(map[string]string, len(expected))
	for _, edge := range executableOutEdges(g, nodeID) {
		label := strings.TrimSpace(edge.Label)
		if label == "" {
			return nil, fmt.Errorf("conditional edge %s -> %s requires a stable branch label", edge.Source, edge.Target)
		}
		if _, duplicate := paths[label]; duplicate {
			return nil, fmt.Errorf("conditional node %s has duplicate branch edge %q", nodeID, label)
		}
		if _, declared := expected[label]; !declared {
			return nil, fmt.Errorf("conditional node %s edge label %q is not a declared branch", nodeID, label)
		}
		paths[label] = edge.Target
	}
	for branchID := range expected {
		if _, connected := paths[branchID]; !connected {
			return nil, fmt.Errorf("conditional node %s branch %q has no outgoing edge", nodeID, branchID)
		}
	}
	return paths, nil
}

func conditionalBranchIDs(node *Node) (map[string]struct{}, error) {
	result := make(map[string]struct{})
	add := func(value any) error {
		branchID := strings.TrimSpace(fmt.Sprint(value))
		if branchID == "" || branchID == "<nil>" {
			return fmt.Errorf("conditional node %s has an empty branch ID", node.ID)
		}
		if _, duplicate := result[branchID]; duplicate {
			return fmt.Errorf("conditional node %s has duplicate branch ID %q", node.ID, branchID)
		}
		result[branchID] = struct{}{}
		return nil
	}
	rowsKey := "conditions"
	defaultKey := "default_branch"
	if node.Type == "question_classifier" {
		rowsKey = "classes"
		defaultKey = "default_class"
	}
	rows, _ := node.Data[rowsKey].([]any)
	for index, raw := range rows {
		row, _ := raw.(map[string]any)
		if row == nil {
			return nil, fmt.Errorf("conditional node %s %s[%d] is invalid", node.ID, rowsKey, index)
		}
		branchID := row["branch"]
		if strings.TrimSpace(fmt.Sprint(branchID)) == "" || fmt.Sprint(branchID) == "<nil>" {
			branchID = row["id"]
		}
		if strings.TrimSpace(fmt.Sprint(branchID)) == "" || fmt.Sprint(branchID) == "<nil>" {
			branchID = row["name"]
		}
		if err := add(branchID); err != nil {
			return nil, err
		}
	}
	defaultBranch := strings.TrimSpace(dataString(node.Data, defaultKey))
	if defaultBranch == "" {
		defaultBranch = "else"
	}
	if _, duplicate := result[defaultBranch]; !duplicate {
		result[defaultBranch] = struct{}{}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("conditional node %s has no branches", node.ID)
	}
	return result, nil
}

func sortedConditionalPathKeys(paths map[string]string) []string {
	keys := make([]string, 0, len(paths))
	for key := range paths {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// LoopTopology is the normalized authoring-time shape of one scoped Loop.
// The runtime compiler turns the virtual container/body relation into a BSP
// cycle: controller -> body entry -> body tail -> controller.
type LoopTopology struct {
	ContainerID   string
	BodyStart     string
	DoneTarget    string
	BodyNodeIDs   []string
	BodyTailIDs   []string
	BreakNodeIDs  []string
	ContinueIDs   []string
	LoopType      string
	MaxIterations int
	// While loops have two distinct boolean inputs. The initial condition is
	// evaluated before the first body pass; the carried condition is produced
	// by the body and evaluated before every subsequent pass.
	InitialConditionField string
	LoopConditionField    string
}

// ResolveLoopTopology validates a parent-scoped loop. Fixed-count, ForEach,
// and explicitly-carried While loops are supported. While deliberately keeps
// the authoring graph acyclic: the runtime bridge adds the virtual tail ->
// controller edge after this topology has been validated.
func ResolveLoopTopology(g *Graph, nodeID string) (*LoopTopology, error) {
	if g == nil {
		return nil, fmt.Errorf("graph is nil")
	}
	node := g.Nodes[nodeID]
	if node == nil || node.Type != "loop" {
		return nil, fmt.Errorf("node %s is not a loop", nodeID)
	}
	loopType := strings.TrimSpace(dataString(node.Data, "loop_type"))
	if loopType == "" {
		loopType = "for"
	}
	if loopType != "for" && loopType != "forEach" && loopType != "while" {
		return nil, fmt.Errorf("loop node %s has unsupported loop_type %q", nodeID, loopType)
	}
	if itemPort, ok := findOutputPort(node.OutputPorts, "output:item"); !ok {
		return nil, fmt.Errorf("loop node %s must declare output:item", nodeID)
	} else if normalized, err := normalizeIRDataType(itemPort.DataType); err != nil || normalized != "any" {
		return nil, fmt.Errorf("loop node %s output:item must be any", nodeID)
	}
	if indexPort, ok := findOutputPort(node.OutputPorts, "output:index"); !ok {
		return nil, fmt.Errorf("loop node %s must declare output:index", nodeID)
	} else if normalized, err := normalizeIRDataType(indexPort.DataType); err != nil || normalized != "number" {
		return nil, fmt.Errorf("loop node %s output:index must be number", nodeID)
	}

	topology := &LoopTopology{
		ContainerID:   nodeID,
		LoopType:      loopType,
		MaxIterations: positiveNodeInt(node.Data, "max_iterations", 1000),
	}
	if topology.MaxIterations > 10000 {
		return nil, fmt.Errorf("loop node %s max_iterations must not exceed 10000", nodeID)
	}
	for childID, child := range g.Nodes {
		if ParentID(child) != nodeID {
			continue
		}
		if IsContainerType(child.Type) {
			return nil, fmt.Errorf("loop node %s cannot contain nested %s node %s", nodeID, child.Type, childID)
		}
		topology.BodyNodeIDs = append(topology.BodyNodeIDs, childID)
		switch child.Type {
		case "break":
			topology.BreakNodeIDs = append(topology.BreakNodeIDs, childID)
		case "continue":
			topology.ContinueIDs = append(topology.ContinueIDs, childID)
		}
	}
	sort.Strings(topology.BodyNodeIDs)
	sort.Strings(topology.BreakNodeIDs)
	sort.Strings(topology.ContinueIDs)
	if len(topology.BodyNodeIDs) == 0 {
		return nil, fmt.Errorf("loop node %s has no scoped body nodes", nodeID)
	}
	bodySet := make(map[string]bool, len(topology.BodyNodeIDs))
	for _, childID := range topology.BodyNodeIDs {
		bodySet[childID] = true
	}
	entries := make([]string, 0, 1)
	for _, childID := range topology.BodyNodeIDs {
		internalIncoming := 0
		for _, edge := range g.InEdges[childID] {
			if bodySet[edge.Source] {
				internalIncoming++
			}
		}
		if internalIncoming == 0 {
			entries = append(entries, childID)
		}
		internalOutgoing := 0
		for _, edge := range g.OutEdges[childID] {
			// A persisted data edge from the body tail back to the controller is
			// the concrete authoring form of the While carried condition. It is
			// not an ordinary body exit and must not make the tail look non-tail.
			if isLoopCarriedDataEdge(g, edge) {
				continue
			}
			if !bodySet[edge.Target] {
				return nil, fmt.Errorf("loop body node %s must not connect outside loop %s", childID, nodeID)
			}
			internalOutgoing++
		}
		if (g.Nodes[childID].Type == "break" || g.Nodes[childID].Type == "continue") && internalOutgoing > 0 {
			return nil, fmt.Errorf("loop control node %s must not have outgoing edges", childID)
		}
		if internalOutgoing == 0 && g.Nodes[childID].Type != "break" && g.Nodes[childID].Type != "continue" {
			topology.BodyTailIDs = append(topology.BodyTailIDs, childID)
		}
	}
	sort.Strings(entries)
	sort.Strings(topology.BodyTailIDs)
	if len(entries) != 1 {
		return nil, fmt.Errorf("loop node %s requires exactly one body entry, got %d", nodeID, len(entries))
	}
	if len(topology.BodyTailIDs) == 0 && len(topology.BreakNodeIDs) == 0 && len(topology.ContinueIDs) == 0 {
		return nil, fmt.Errorf("loop node %s body has no tail, break or continue", nodeID)
	}
	topology.BodyStart = entries[0]

	for _, edge := range executableOutEdges(g, nodeID) {
		label := strings.TrimSpace(edge.Label)
		if label == "body" {
			if edge.Target != topology.BodyStart {
				return nil, fmt.Errorf("loop node %s body edge must target scoped entry %s", nodeID, topology.BodyStart)
			}
			continue
		}
		if label == "done" || label == "exit" || label == "else" {
			if topology.DoneTarget != "" && topology.DoneTarget != edge.Target {
				return nil, fmt.Errorf("loop node %s has multiple done targets", nodeID)
			}
			topology.DoneTarget = edge.Target
			continue
		}
		return nil, fmt.Errorf("loop node %s edge to %s requires body or done label", nodeID, edge.Target)
	}
	if topology.DoneTarget == "" {
		return nil, fmt.Errorf("loop node %s has no done edge", nodeID)
	}
	if loopType == "forEach" {
		bindings := node.InputBindings["items_variable"]
		if len(bindings) != 1 {
			return nil, fmt.Errorf("loop node %s ForEach requires exactly one items_variable binding", nodeID)
		}
		if normalized, err := normalizeIRDataType(bindings[0].DataType); err != nil || normalized != "array" {
			return nil, fmt.Errorf("loop node %s ForEach items_variable binding must be array", nodeID)
		}
	} else if loopType == "while" {
		initialField := "initial_condition_variable"
		if strings.TrimSpace(dataString(node.Data, initialField)) == "" {
			// condition_variable was used by the pre-carried-condition editor.
			// It remains a valid initial-condition alias while the new field is
			// written by current clients.
			initialField = "condition_variable"
		}
		initial := node.InputBindings[initialField]
		if len(initial) != 1 {
			return nil, fmt.Errorf("loop node %s While requires exactly one initial_condition_variable binding", nodeID)
		}
		if ParentID(g.Nodes[initial[0].SourceNodeID]) == nodeID {
			return nil, fmt.Errorf("loop node %s initial condition must be produced outside the loop body", nodeID)
		}
		if normalized, err := normalizeIRDataType(initial[0].DataType); err != nil || (normalized != "boolean" && normalized != "any") {
			return nil, fmt.Errorf("loop node %s initial condition binding must be boolean or any", nodeID)
		}
		carriedField := "loop_condition_variable"
		carried := node.InputBindings[carriedField]
		if len(carried) != 1 {
			return nil, fmt.Errorf("loop node %s While requires exactly one loop_condition_variable binding", nodeID)
		}
		carriedSource := carried[0].SourceNodeID
		if !bodySet[carriedSource] {
			return nil, fmt.Errorf("loop node %s loop condition must be produced by a node in its body", nodeID)
		}
		if !containsString(topology.BodyTailIDs, carriedSource) {
			return nil, fmt.Errorf("loop node %s loop condition must be produced by a body tail node", nodeID)
		}
		if normalized, err := normalizeIRDataType(carried[0].DataType); err != nil || (normalized != "boolean" && normalized != "any") {
			return nil, fmt.Errorf("loop node %s loop condition binding must be boolean or any", nodeID)
		}
		topology.InitialConditionField = initialField
		topology.LoopConditionField = carriedField
	}
	return topology, nil
}

// LoopStep is the state delta and explicit next node selected by one execution
// of a Loop controller.
type LoopStep struct {
	Update map[string]any
	GoTo   string
}

// StateKeyForLoopInitialized is an internal scheduler channel. A numeric
// output port receives the Go zero value from StateSchema before the first
// iteration, so it cannot by itself distinguish "not started" from index 0.
func StateKeyForLoopInitialized(nodeID string) string {
	return StateKeyForPort(nodeID, "__loop_initialized__")
}

// NextLoopStep advances a fixed-count or ForEach loop by one iteration. The
// item/index values are written to node-owned typed ports, so body nodes can
// consume them without a shared workflow variable map.
func NextLoopStep(ir *AuthoringIR, node *Node, topology *LoopTopology, state map[string]any) (*LoopStep, error) {
	if ir == nil || node == nil || topology == nil {
		return nil, fmt.Errorf("loop runtime is not initialized")
	}
	indexKey := StateKeyForPort(node.ID, "output:index")
	itemKey := StateKeyForPort(node.ID, "output:item")
	nextIndex := 0
	initialized, _ := state[StateKeyForLoopInitialized(node.ID)].(bool)
	if topology.LoopType == "while" {
		if initialized {
			condition, err := resolveLoopBooleanInput(ir, node.ID, topology.LoopConditionField, state, true)
			if err != nil {
				return nil, err
			}
			if !condition {
				return &LoopStep{Update: map[string]any{StateKeyForLoopInitialized(node.ID): true}, GoTo: topology.DoneTarget}, nil
			}
		} else {
			condition, err := resolveLoopBooleanInput(ir, node.ID, topology.InitialConditionField, state, true)
			if err != nil {
				return nil, err
			}
			if !condition {
				return &LoopStep{Update: map[string]any{StateKeyForLoopInitialized(node.ID): true}, GoTo: topology.DoneTarget}, nil
			}
		}
	}
	if initialized {
		raw, exists := state[indexKey]
		if !exists {
			return nil, fmt.Errorf("loop node %s is initialized without index state", node.ID)
		}
		index, ok := numericLoopIndex(raw)
		if !ok {
			return nil, fmt.Errorf("loop node %s index state has type %T", node.ID, raw)
		}
		nextIndex = index + 1
	}
	if nextIndex >= topology.MaxIterations {
		return &LoopStep{GoTo: topology.DoneTarget}, nil
	}

	var item any = float64(nextIndex)
	switch topology.LoopType {
	case "for":
		iterations := positiveNodeInt(node.Data, "iterations", 10)
		if iterations > topology.MaxIterations {
			iterations = topology.MaxIterations
		}
		if nextIndex >= iterations {
			return &LoopStep{GoTo: topology.DoneTarget}, nil
		}
	case "forEach":
		inputs, err := ir.ResolveNodeInputs(node.ID, state)
		if err != nil {
			return nil, err
		}
		values := inputs["items_variable"]
		if len(values) != 1 {
			return nil, fmt.Errorf("loop node %s ForEach requires one materialized items input", node.ID)
		}
		items, err := loopItems(values[0])
		if err != nil {
			return nil, fmt.Errorf("loop node %s: %w", node.ID, err)
		}
		if nextIndex >= len(items) {
			return &LoopStep{GoTo: topology.DoneTarget}, nil
		}
		item = items[nextIndex]
	case "while":
		// While has no list item. Exposing its pass index through output:item
		// keeps the existing loop context contract useful to body nodes while
		// output:index remains the canonical numeric cursor.
		item = float64(nextIndex)
	default:
		return nil, fmt.Errorf("loop node %s has unsupported loop type %q", node.ID, topology.LoopType)
	}
	return &LoopStep{
		Update: map[string]any{
			StateKeyForLoopInitialized(node.ID): true,
			indexKey:                            float64(nextIndex),
			itemKey:                             item,
		},
		GoTo: topology.BodyStart,
	}, nil
}

func resolveLoopBooleanInput(ir *AuthoringIR, nodeID, field string, state map[string]any, required bool) (bool, error) {
	inputs, err := ir.ResolveNodeInputValues(nodeID, state)
	if err != nil {
		return false, err
	}
	values := inputs[field]
	if len(values) == 0 {
		if required {
			return false, fmt.Errorf("loop node %s input %s is missing", nodeID, field)
		}
		return false, nil
	}
	if len(values) != 1 {
		return false, fmt.Errorf("loop node %s input %s requires exactly one boolean binding", nodeID, field)
	}
	switch value := values[0].Value.(type) {
	case bool:
		return value, nil
	case string:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "true":
			return true, nil
		case "false":
			return false, nil
		}
	}
	return false, fmt.Errorf("loop node %s input %s must be boolean, got %T", nodeID, field, values[0].Value)
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

// isLoopCarriedBinding is the one intentional exception to the authoring
// "source must be upstream" rule. A body tail is the producer of the next
// controller condition, so it is downstream in the persisted DAG even though
// it is a valid loop-carried dependency in the runtime graph.
func isLoopCarriedBinding(g *Graph, target *Node, field string, reference VariableRef) bool {
	if g == nil || target == nil || target.Type != "loop" || field != "loop_condition_variable" {
		return false
	}
	source := g.Nodes[reference.SourceNodeID]
	return source != nil && ParentID(source) == target.ID
}

func isLoopCarriedDataEdge(g *Graph, edge *Edge) bool {
	if g == nil || edge == nil || edge.Kind != EdgeKindData || strings.TrimSpace(edge.TargetHandle) != "input:loop_condition_variable" {
		return false
	}
	target := g.Nodes[edge.Target]
	source := g.Nodes[edge.Source]
	return target != nil && source != nil && target.Type == "loop" && dataString(target.Data, "loop_type") == "while" && ParentID(source) == target.ID
}

func positiveNodeInt(data map[string]any, key string, fallback int) int {
	if data == nil {
		return fallback
	}
	switch value := data[key].(type) {
	case float64:
		if value > 0 && value <= float64(maxIntValue()) {
			return int(value)
		}
	case int:
		if value > 0 {
			return value
		}
	case json.Number:
		if parsed, err := value.Int64(); err == nil && parsed > 0 && parsed <= int64(maxIntValue()) {
			return int(parsed)
		}
	}
	return fallback
}

func numericLoopIndex(value any) (int, bool) {
	switch typed := value.(type) {
	case float64:
		if typed >= 0 && typed == math.Trunc(typed) && typed <= float64(maxIntValue()) {
			return int(typed), true
		}
	case int:
		return typed, typed >= 0
	case json.Number:
		parsed, err := typed.Int64()
		return int(parsed), err == nil && parsed >= 0 && parsed <= int64(maxIntValue())
	}
	return 0, false
}

func maxIntValue() int {
	return int(^uint(0) >> 1)
}

func loopItems(value any) ([]any, error) {
	switch typed := value.(type) {
	case []any:
		return typed, nil
	case string:
		var items []any
		if err := json.Unmarshal([]byte(typed), &items); err != nil {
			return nil, fmt.Errorf("items input is not a JSON array")
		}
		return items, nil
	default:
		return nil, fmt.Errorf("items input must be an array, got %T", value)
	}
}
