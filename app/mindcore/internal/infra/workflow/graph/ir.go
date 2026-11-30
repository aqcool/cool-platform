package graph

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// AuthoringIR is the deterministic contract consumed by runtime compilers.
// VueFlow position and other presentation-only fields are deliberately not
// part of this representation; runtime addressing is based on node/port IDs.
type AuthoringIR struct {
	DefinitionHash string         `json:"definition_hash"`
	EntryNodeID    string         `json:"entry_node_id"`
	Nodes          []IRNode       `json:"nodes"`
	Edges          []IREdge       `json:"edges"`
	StateFields    []IRStateField `json:"state_fields"`
}

type IRNode struct {
	ID            string                         `json:"id"`
	Type          string                         `json:"type"`
	InputBindings map[string][]IRInputBinding    `json:"input_bindings,omitempty"`
	InputSegments map[string][]IRTemplateSegment `json:"input_segments,omitempty"`
	OutputPorts   []OutputPort                   `json:"output_ports,omitempty"`
}

type IRInputBinding struct {
	SourceNodeID string `json:"source_node_id"`
	SourcePortID string `json:"source_port_id"`
	StateKey     string `json:"state_key"`
	DisplayName  string `json:"display_name,omitempty"`
	DataType     string `json:"data_type"`
	Optional     bool   `json:"optional,omitempty"`
}

// IRResolvedInput is one concrete value read from typed graph State together
// with the stable authoring reference that selected it. Node executors may use
// DisplayName for result-schema labels, but SourceNodeID/SourcePortID remain
// the runtime identity.
type IRResolvedInput struct {
	Binding IRInputBinding
	Value   any
}

type IRTemplateSegment struct {
	Kind      string          `json:"kind"`
	Text      string          `json:"text,omitempty"`
	Reference *IRInputBinding `json:"reference,omitempty"`
}

type IREdge struct {
	Source       string   `json:"source"`
	Target       string   `json:"target"`
	Kind         EdgeKind `json:"kind"`
	SourceHandle string   `json:"source_handle,omitempty"`
	TargetHandle string   `json:"target_handle,omitempty"`
	Label        string   `json:"label,omitempty"`
}

// IRStateField describes one node-owned output channel in trpc State. The
// state key includes both node and port identity, so two branches may expose
// the same display variable without sharing a reducer slot.
type IRStateField struct {
	Key          string   `json:"key"`
	WriterNodeID string   `json:"writer_node_id"`
	SourcePortID string   `json:"source_port_id"`
	DataType     string   `json:"data_type"`
	Consumers    []string `json:"consumers,omitempty"`
}

// StateKeyForPort returns the canonical trpc State key for one workflow output
// port. Raw IDs are encoded to keep the key unambiguous even when IDs contain
// separators or non-ASCII characters.
func StateKeyForPort(nodeID, portID string) string {
	encode := func(value string) string {
		return base64.RawURLEncoding.EncodeToString([]byte(value))
	}
	return "wf/current/" + encode(nodeID) + "/" + encode(portID)
}

// StateKeyForControlRoute is the internal typed state channel used by a
// conditional node to communicate its selected stable branch ID to the trpc
// scheduler. It is not exposed as a user-selectable data output.
func StateKeyForControlRoute(nodeID string) string {
	return StateKeyForPort(nodeID, "__control_route__")
}

// CompileAuthoringIR converts a parsed Component Definition into the typed,
// deterministic form used by runtime compilers.
func CompileAuthoringIR(g *Graph) (*AuthoringIR, error) {
	if g == nil {
		return nil, fmt.Errorf("graph is nil")
	}
	if err := validateStableDataEdges(g); err != nil {
		return nil, err
	}

	hash, err := DefinitionHash(g)
	if err != nil {
		return nil, err
	}
	ir := &AuthoringIR{
		DefinitionHash: hash,
		EntryNodeID:    g.StartNodeID,
	}

	stateFields := make(map[string]*IRStateField)
	for _, nodeID := range sortedNodeIDs(g) {
		node := g.Nodes[nodeID]
		for _, outputPort := range node.OutputPorts {
			dataType, err := normalizeIRDataType(outputPort.DataType)
			if err != nil {
				return nil, fmt.Errorf("node %s output %s: %w", node.ID, outputPort.ID, err)
			}
			if dataType == "control" {
				continue
			}
			stateKey := StateKeyForPort(node.ID, outputPort.ID)
			stateFields[stateKey] = &IRStateField{
				Key:          stateKey,
				WriterNodeID: node.ID,
				SourcePortID: outputPort.ID,
				DataType:     dataType,
			}
		}
	}
	for _, nodeID := range sortedNodeIDs(g) {
		node := g.Nodes[nodeID]
		phiRouterID, conditionalPhi := ConditionalJoinRouter(g, node.ID)
		conditionalPhi = conditionalPhi && node.Type == "variable_aggregator"
		irNode := IRNode{ID: node.ID, Type: node.Type, OutputPorts: append([]OutputPort(nil), node.OutputPorts...)}
		if len(node.InputBindings) > 0 {
			irNode.InputBindings = make(map[string][]IRInputBinding, len(node.InputBindings))
		}
		bindingFields := make([]string, 0, len(node.InputBindings))
		for field := range node.InputBindings {
			bindingFields = append(bindingFields, field)
		}
		sort.Strings(bindingFields)
		for _, field := range bindingFields {
			references := append([]VariableRef(nil), node.InputBindings[field]...)
			seen := make(map[string]struct{}, len(references))
			for _, reference := range references {
				dataType, err := normalizeIRDataType(reference.DataType)
				if err != nil {
					return nil, fmt.Errorf("node %s input %s: %w", node.ID, field, err)
				}
				if dataType == "control" {
					return nil, fmt.Errorf("node %s input %s cannot bind a control port", node.ID, field)
				}
				stateKey := StateKeyForPort(reference.SourceNodeID, reference.SourcePortID)
				sourceNode := g.Nodes[reference.SourceNodeID]
				if sourceNode != nil && len(sourceNode.OutputPorts) > 0 {
					declared, exists := findOutputPort(sourceNode.OutputPorts, reference.SourcePortID)
					if !exists {
						return nil, fmt.Errorf("node %s input %s references undeclared output port %s/%s", node.ID, field, reference.SourceNodeID, reference.SourcePortID)
					}
					declaredType, err := normalizeIRDataType(declared.DataType)
					if err != nil {
						return nil, fmt.Errorf("source port %s/%s: %w", reference.SourceNodeID, reference.SourcePortID, err)
					}
					if merged, compatible := mergeIRDataType(declaredType, dataType); !compatible {
						return nil, fmt.Errorf("source port %s/%s is declared as %s but referenced as %s", reference.SourceNodeID, reference.SourcePortID, declaredType, dataType)
					} else {
						dataType = merged
					}
				}
				if _, duplicate := seen[stateKey]; duplicate {
					return nil, fmt.Errorf("node %s input %s contains duplicate reference %s/%s", node.ID, field, reference.SourceNodeID, reference.SourcePortID)
				}
				seen[stateKey] = struct{}{}
				stateField, ok := stateFields[stateKey]
				if !ok {
					stateField = &IRStateField{
						Key:          stateKey,
						WriterNodeID: reference.SourceNodeID,
						SourcePortID: reference.SourcePortID,
						DataType:     dataType,
					}
					stateFields[stateKey] = stateField
				} else if merged, compatible := mergeIRDataType(stateField.DataType, dataType); !compatible {
					return nil, fmt.Errorf("source port %s/%s has conflicting data types %s and %s", reference.SourceNodeID, reference.SourcePortID, stateField.DataType, dataType)
				} else {
					stateField.DataType = merged
				}
				stateField.Consumers = appendUniqueSorted(stateField.Consumers, node.ID)
				_, optional := conditionalBranchForNode(g, phiRouterID, reference.SourceNodeID)
				// The carried While condition is absent on the controller's first
				// invocation. Its body-tail producer writes it before the next
				// virtual tail -> controller hop, so it is optional only at the
				// initial controller pass.
				loopCarried := isLoopCarriedBinding(g, node, field, reference)
				if loopCarried {
					optional = true
				}
				irNode.InputBindings[field] = append(irNode.InputBindings[field], IRInputBinding{
					SourceNodeID: reference.SourceNodeID,
					SourcePortID: reference.SourcePortID,
					StateKey:     stateKey,
					DisplayName:  strings.TrimSpace(reference.DisplayName),
					DataType:     dataType,
					Optional:     loopCarried || (conditionalPhi && optional),
				})
			}
		}
		if len(node.InputSegments) > 0 {
			irNode.InputSegments = make(map[string][]IRTemplateSegment, len(node.InputSegments))
			segmentFields := make([]string, 0, len(node.InputSegments))
			for field := range node.InputSegments {
				segmentFields = append(segmentFields, field)
			}
			sort.Strings(segmentFields)
			for _, field := range segmentFields {
				for _, segment := range node.InputSegments[field] {
					converted := IRTemplateSegment{Kind: segment.Kind, Text: segment.Text}
					if segment.Kind == "reference" && segment.Reference != nil {
						binding, exists := findIRInputBinding(irNode.InputBindings[field], *segment.Reference)
						if !exists {
							return nil, fmt.Errorf("node %s input segment %s references an undeclared binding %s/%s", node.ID, field, segment.Reference.SourceNodeID, segment.Reference.SourcePortID)
						}
						bindingCopy := binding
						converted.Reference = &bindingCopy
					}
					irNode.InputSegments[field] = append(irNode.InputSegments[field], converted)
				}
			}
		}
		ir.Nodes = append(ir.Nodes, irNode)
	}

	for _, source := range sortedEdgeSources(g) {
		for _, edge := range sortedEdges(g.OutEdges[source]) {
			ir.Edges = append(ir.Edges, IREdge{
				Source:       edge.Source,
				Target:       edge.Target,
				Kind:         edge.Kind,
				SourceHandle: edge.SourceHandle,
				TargetHandle: edge.TargetHandle,
				Label:        edge.Label,
			})
		}
	}

	stateKeys := make([]string, 0, len(stateFields))
	for key := range stateFields {
		stateKeys = append(stateKeys, key)
	}
	sort.Strings(stateKeys)
	for _, key := range stateKeys {
		ir.StateFields = append(ir.StateFields, *stateFields[key])
	}
	return ir, nil
}

// validateStableDataEdges keeps the canvas edge and the persisted typed input
// binding from describing different data flows. Data edges always
// name both concrete ports; scheduling-only edges must be explicit control
// edges instead of relying on an ambiguous handle-less data edge.
func validateStableDataEdges(g *Graph) error {
	for _, source := range sortedEdgeSources(g) {
		for _, edge := range sortedEdges(g.OutEdges[source]) {
			if edge.Kind != EdgeKindData {
				continue
			}
			sourceHandle := strings.TrimSpace(edge.SourceHandle)
			targetHandle := strings.TrimSpace(edge.TargetHandle)
			if sourceHandle == "" || targetHandle == "" {
				return fmt.Errorf("data edge %s -> %s must declare both source_handle and target_handle", edge.Source, edge.Target)
			}

			sourceNode := g.Nodes[edge.Source]
			if sourceNode == nil {
				return fmt.Errorf("data edge %s -> %s references an unknown source node", edge.Source, edge.Target)
			}
			if _, exists := findOutputPort(sourceNode.OutputPorts, sourceHandle); !exists {
				return fmt.Errorf("data edge %s -> %s references undeclared output port %s/%s", edge.Source, edge.Target, edge.Source, sourceHandle)
			}
			if sourcePort, _ := findOutputPort(sourceNode.OutputPorts, sourceHandle); strings.EqualFold(strings.TrimSpace(sourcePort.DataType), "control") {
				return fmt.Errorf("data edge %s -> %s cannot use control output port %s", edge.Source, edge.Target, sourceHandle)
			}

			const inputPrefix = "input:"
			if !strings.HasPrefix(targetHandle, inputPrefix) || strings.TrimSpace(strings.TrimPrefix(targetHandle, inputPrefix)) == "" {
				return fmt.Errorf("data edge %s -> %s has invalid target_handle %q", edge.Source, edge.Target, targetHandle)
			}
			field := strings.TrimSpace(strings.TrimPrefix(targetHandle, inputPrefix))
			targetNode := g.Nodes[edge.Target]
			matched := false
			for _, reference := range targetNode.InputBindings[field] {
				if reference.SourceNodeID == edge.Source && reference.SourcePortID == sourceHandle {
					matched = true
					break
				}
			}
			if !matched {
				return fmt.Errorf("data edge %s/%s -> %s/%s has no matching stable input binding", edge.Source, sourceHandle, edge.Target, field)
			}
		}
	}
	return nil
}

func findIRInputBinding(bindings []IRInputBinding, reference VariableRef) (IRInputBinding, bool) {
	for _, binding := range bindings {
		if binding.SourceNodeID == reference.SourceNodeID && binding.SourcePortID == reference.SourcePortID {
			return binding, true
		}
	}
	return IRInputBinding{}, false
}

func findOutputPort(ports []OutputPort, portID string) (OutputPort, bool) {
	for _, port := range ports {
		if port.ID == portID {
			return port, true
		}
	}
	return OutputPort{}, false
}

// ResolveNodeInputs materializes only the state channels declared by a node's
// input bindings. Runtime adapters must use this method instead of receiving a
// mutable snapshot of the whole workflow state.
func (ir *AuthoringIR) ResolveNodeInputs(nodeID string, state map[string]any) (map[string][]any, error) {
	resolved, err := ir.ResolveNodeInputValues(nodeID, state)
	if err != nil {
		return nil, err
	}
	inputs := make(map[string][]any, len(resolved))
	for field, values := range resolved {
		for _, value := range values {
			inputs[field] = append(inputs[field], value.Value)
		}
	}
	return inputs, nil
}

// ResolveNodeInputValues resolves declared inputs without collapsing their
// stable source metadata. This is the native contract for typed executors.
func (ir *AuthoringIR) ResolveNodeInputValues(nodeID string, state map[string]any) (map[string][]IRResolvedInput, error) {
	node, ok := ir.node(nodeID)
	if !ok {
		return nil, fmt.Errorf("typed IR node %s not found", nodeID)
	}
	inputs := make(map[string][]IRResolvedInput, len(node.InputBindings))
	for field, bindings := range node.InputBindings {
		for _, binding := range bindings {
			value, exists := state[binding.StateKey]
			if !exists {
				if binding.Optional {
					continue
				}
				return nil, fmt.Errorf("node %s input %s is missing state for %s/%s", nodeID, field, binding.SourceNodeID, binding.SourcePortID)
			}
			inputs[field] = append(inputs[field], IRResolvedInput{Binding: binding, Value: value})
		}
	}
	return inputs, nil
}

// NodeOutputPorts returns a defensive copy of the outputs declared by one IR
// node. Typed executors address results by these immutable port IDs.
func (ir *AuthoringIR) NodeOutputPorts(nodeID string) ([]OutputPort, error) {
	node, ok := ir.node(nodeID)
	if !ok {
		return nil, fmt.Errorf("typed IR node %s not found", nodeID)
	}
	return append([]OutputPort(nil), node.OutputPorts...), nil
}

// MaterializeNodeVariables adapts typed port state to the variable namespace
// expected by the current MindCore node executors. Only explicitly bound
// inputs are exposed. Start additionally receives its own seeded input ports.
func (ir *AuthoringIR) MaterializeNodeVariables(nodeID string, state map[string]any) (map[string]any, error) {
	node, ok := ir.node(nodeID)
	if !ok {
		return nil, fmt.Errorf("typed IR node %s not found", nodeID)
	}
	variables := make(map[string]any)
	assign := func(name string, value any) error {
		name = strings.TrimSpace(name)
		if name == "" {
			return fmt.Errorf("node %s has a binding without display name", nodeID)
		}
		if existing, duplicate := variables[name]; duplicate && !reflect.DeepEqual(existing, value) {
			return fmt.Errorf("node %s has ambiguous bound variable %q", nodeID, name)
		}
		variables[name] = value
		return nil
	}
	for field, bindings := range node.InputBindings {
		if _, materializedBySegments := node.InputSegments[field]; materializedBySegments {
			continue
		}
		for _, binding := range bindings {
			value, exists := state[binding.StateKey]
			if !exists {
				if binding.Optional {
					continue
				}
				return nil, fmt.Errorf("node %s input %s is missing state for %s/%s", nodeID, field, binding.SourceNodeID, binding.SourcePortID)
			}
			name := binding.DisplayName
			if strings.TrimSpace(name) == "" {
				name = field
			}
			if err := assign(name, value); err != nil {
				return nil, err
			}
		}
	}
	if nodeID == ir.EntryNodeID {
		for _, output := range node.OutputPorts {
			value, exists := state[StateKeyForPort(nodeID, output.ID)]
			if !exists {
				continue
			}
			if err := assign(output.DisplayName, value); err != nil {
				return nil, err
			}
		}
	}
	return variables, nil
}

// MaterializeNodeInvocation adapts stable typed bindings to the string-keyed
// contract of the current MindCore executors without using display names as
// runtime lookup keys. Direct input fields are rewritten to deterministic,
// node-private aliases. Template fields are already rendered directly from
// typed State by MaterializeNodeData and therefore expose no variable entry.
func invocationInputAlias(nodeID, field string, index int, stateKey string) string {
	sum := sha256.Sum256([]byte(nodeID + "\x00" + field + "\x00" + strconv.Itoa(index) + "\x00" + stateKey))
	return "__wf_input_" + hex.EncodeToString(sum[:8])
}

func semanticInvocationInputAlias(node IRNode, data map[string]any, field string, index int, binding IRInputBinding) string {
	switch node.Type {
	case "end":
		if field == "output_variable" {
			return strings.TrimSpace(fmt.Sprint(data[field]))
		}
	case "variable_aggregator":
		if field == "variables" {
			if values, ok := data[field].([]any); ok && index >= 0 && index < len(values) {
				if name := strings.TrimSpace(fmt.Sprint(values[index])); name != "" {
					return name
				}
			}
			return strings.TrimSpace(binding.DisplayName)
		}
	}
	return ""
}

func rewriteInvocationInputField(data map[string]any, field string, aliases []string) error {
	if strings.ContainsAny(field, ".[{") {
		if len(aliases) != 1 {
			return fmt.Errorf("field path requires exactly one resolved value, got %d", len(aliases))
		}
		return setNodeDataField(data, field, aliases[0])
	}
	current, exists := data[field]
	if !exists {
		return fmt.Errorf("field does not exist in node data")
	}
	switch current.(type) {
	case []any:
		values := make([]any, len(aliases))
		for index, alias := range aliases {
			values[index] = alias
		}
		data[field] = values
	case []string:
		data[field] = append([]string(nil), aliases...)
	default:
		if len(aliases) != 1 {
			return fmt.Errorf("scalar field requires exactly one resolved value, got %d", len(aliases))
		}
		data[field] = aliases[0]
	}
	return nil
}

// MaterializeNodeData renders structured template segments directly from
// typed trpc State. The visible {{.name}} token is never used for lookup, so
// equal display names from different upstream ports remain unambiguous.
func (ir *AuthoringIR) MaterializeNodeData(nodeID string, raw map[string]any, state map[string]any) (map[string]any, error) {
	node, ok := ir.node(nodeID)
	if !ok {
		return nil, fmt.Errorf("typed IR node %s not found", nodeID)
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("clone node %s data: %w", nodeID, err)
	}
	var result map[string]any
	if err := json.Unmarshal(encoded, &result); err != nil {
		return nil, fmt.Errorf("clone node %s data: %w", nodeID, err)
	}
	fields := make([]string, 0, len(node.InputSegments))
	for field := range node.InputSegments {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	for _, field := range fields {
		segments := node.InputSegments[field]
		value, err := renderIRTemplateSegments(nodeID, field, segments, state)
		if err != nil {
			return nil, err
		}
		if err := setNodeDataField(result, field, value); err != nil {
			return nil, fmt.Errorf("node %s template field %s: %w", nodeID, field, err)
		}
	}
	return result, nil
}

func renderIRTemplateSegments(nodeID, field string, segments []IRTemplateSegment, state map[string]any) (any, error) {
	if len(segments) == 1 && segments[0].Kind == "reference" && segments[0].Reference != nil {
		binding := segments[0].Reference
		value, exists := state[binding.StateKey]
		if !exists {
			if binding.Optional {
				return nil, nil
			}
			return nil, fmt.Errorf("node %s input %s is missing state for %s/%s", nodeID, field, binding.SourceNodeID, binding.SourcePortID)
		}
		return value, nil
	}
	var rendered strings.Builder
	for _, segment := range segments {
		switch segment.Kind {
		case "text":
			rendered.WriteString(segment.Text)
		case "reference":
			if segment.Reference == nil {
				return nil, fmt.Errorf("node %s input %s contains an empty reference segment", nodeID, field)
			}
			value, exists := state[segment.Reference.StateKey]
			if !exists {
				if segment.Reference.Optional {
					continue
				}
				return nil, fmt.Errorf("node %s input %s is missing state for %s/%s", nodeID, field, segment.Reference.SourceNodeID, segment.Reference.SourcePortID)
			}
			rendered.WriteString(templateValueString(value))
		default:
			return nil, fmt.Errorf("node %s input %s contains unsupported segment kind %q", nodeID, field, segment.Kind)
		}
	}
	return rendered.String(), nil
}

func templateValueString(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	encoded, err := json.Marshal(value)
	if err == nil {
		return string(encoded)
	}
	return fmt.Sprint(value)
}

func setNodeDataField(data map[string]any, field string, value any) error {
	parts := strings.FieldsFunc(field, func(r rune) bool {
		return r == '.' || r == '[' || r == ']'
	})
	if len(parts) == 0 {
		return fmt.Errorf("empty field path")
	}
	var current any = data
	for index, part := range parts {
		last := index == len(parts)-1
		switch container := current.(type) {
		case map[string]any:
			if last {
				container[part] = coerceRenderedField(container[part], value)
				return nil
			}
			next, exists := container[part]
			if !exists {
				return fmt.Errorf("path component %q does not exist", part)
			}
			current = next
		case []any:
			arrayIndex, err := arrayPathIndex(container, part)
			if err != nil {
				return fmt.Errorf("invalid array index %q", part)
			}
			if last {
				container[arrayIndex] = coerceRenderedField(container[arrayIndex], value)
				return nil
			}
			current = container[arrayIndex]
		default:
			return fmt.Errorf("path component %q traverses %T", part, current)
		}
	}
	return nil
}

func arrayPathIndex(values []any, part string) (int, error) {
	if index, err := strconv.Atoi(part); err == nil {
		if index >= 0 && index < len(values) {
			return index, nil
		}
		return -1, fmt.Errorf("index out of range")
	}
	for index, raw := range values {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if strings.TrimSpace(fmt.Sprint(entry["id"])) == part {
			return index, nil
		}
	}
	return -1, fmt.Errorf("id not found")
}

func coerceRenderedField(original, value any) any {
	text, isText := value.(string)
	if !isText {
		return value
	}
	switch original.(type) {
	case map[string]any, []any:
		var decoded any
		if json.Unmarshal([]byte(text), &decoded) == nil {
			return decoded
		}
	}
	return value
}

// NodeOutputValues resolves the declared node outputs from an executor's
// isolated variable snapshot and addresses them by immutable port ID.
func (ir *AuthoringIR) NodeOutputValues(nodeID string, variables map[string]any) (map[string]any, error) {
	node, ok := ir.node(nodeID)
	if !ok {
		return nil, fmt.Errorf("typed IR node %s not found", nodeID)
	}
	outputs := make(map[string]any, len(node.OutputPorts))
	for _, port := range node.OutputPorts {
		if strings.EqualFold(strings.TrimSpace(port.DataType), "control") {
			continue
		}
		name := strings.TrimSpace(port.DisplayName)
		if name == "" {
			return nil, fmt.Errorf("node %s output port %s has no display name", nodeID, port.ID)
		}
		value, exists := variables[name]
		if !exists {
			return nil, fmt.Errorf("node %s did not produce declared output %s (%s)", nodeID, port.ID, name)
		}
		outputs[port.ID] = value
	}
	return outputs, nil
}

// InitialState seeds the Start node's declared ports from workflow input and
// normalizes values to the concrete Go types declared by the trpc StateSchema.
func (ir *AuthoringIR) InitialState(inputs map[string]any) (map[string]any, error) {
	state := make(map[string]any)
	node, ok := ir.node(ir.EntryNodeID)
	if !ok {
		return state, nil
	}
	for _, port := range node.OutputPorts {
		if strings.EqualFold(strings.TrimSpace(port.DataType), "control") {
			continue
		}
		if value, exists := inputs[port.DisplayName]; exists {
			normalized, err := normalizeIRStateValue(port.DataType, value)
			if err != nil {
				return nil, fmt.Errorf("workflow input %s (%s): %w", port.DisplayName, port.ID, err)
			}
			state[StateKeyForPort(node.ID, port.ID)] = normalized
		}
	}
	return state, nil
}

// NodeStateUpdate converts port-addressed output values into a trpc State
// delta. A node cannot write another node's channel or an undeclared port.
func (ir *AuthoringIR) NodeStateUpdate(nodeID string, outputs map[string]any) (map[string]any, error) {
	owned := make(map[string]IRStateField)
	for _, field := range ir.StateFields {
		if field.WriterNodeID == nodeID {
			owned[field.SourcePortID] = field
		}
	}
	update := make(map[string]any, len(outputs))
	for portID := range owned {
		if _, exists := outputs[portID]; !exists {
			return nil, fmt.Errorf("node %s did not produce declared output port %s", nodeID, portID)
		}
	}
	for portID, value := range outputs {
		field, ok := owned[portID]
		if !ok {
			return nil, fmt.Errorf("node %s cannot write undeclared output port %s", nodeID, portID)
		}
		normalized, err := normalizeIRStateValue(field.DataType, value)
		if err != nil {
			return nil, fmt.Errorf("node %s output port %s: %w", nodeID, portID, err)
		}
		update[field.Key] = normalized
	}
	return update, nil
}

func normalizeIRStateValue(dataType string, value any) (any, error) {
	normalizedType, err := normalizeIRDataType(dataType)
	if err != nil {
		return nil, err
	}
	if normalizedType == "any" || value == nil {
		return value, nil
	}
	switch normalizedType {
	case "string", "model", "tool":
		text, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("expected %s, got %T", normalizedType, value)
		}
		return text, nil
	case "number":
		if number, ok := value.(json.Number); ok {
			parsed, parseErr := number.Float64()
			if parseErr != nil {
				return nil, fmt.Errorf("invalid number %q: %w", number, parseErr)
			}
			return parsed, nil
		}
		reflected := reflect.ValueOf(value)
		switch reflected.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return float64(reflected.Int()), nil
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return float64(reflected.Uint()), nil
		case reflect.Float32, reflect.Float64:
			return reflected.Convert(reflect.TypeOf(float64(0))).Float(), nil
		default:
			return nil, fmt.Errorf("expected number, got %T", value)
		}
	case "boolean":
		boolean, ok := value.(bool)
		if !ok {
			return nil, fmt.Errorf("expected boolean, got %T", value)
		}
		return boolean, nil
	case "object", "array":
		encoded, encodeErr := json.Marshal(value)
		if encodeErr != nil {
			return nil, fmt.Errorf("encode %s value: %w", normalizedType, encodeErr)
		}
		var decoded any
		if decodeErr := json.Unmarshal(encoded, &decoded); decodeErr != nil {
			return nil, fmt.Errorf("decode %s value: %w", normalizedType, decodeErr)
		}
		if normalizedType == "object" {
			if _, ok := decoded.(map[string]any); !ok {
				return nil, fmt.Errorf("expected object, got %T", value)
			}
		} else if _, ok := decoded.([]any); !ok {
			return nil, fmt.Errorf("expected array, got %T", value)
		}
		return decoded, nil
	default:
		return nil, fmt.Errorf("unsupported state data type %q", normalizedType)
	}
}

func (ir *AuthoringIR) node(nodeID string) (IRNode, bool) {
	if ir == nil {
		return IRNode{}, false
	}
	for _, node := range ir.Nodes {
		if node.ID == nodeID {
			return node, true
		}
	}
	return IRNode{}, false
}

// DefinitionHash returns a stable hash for executable workflow semantics.
// Canvas position and collapsed state do not invalidate compiler caches.
func DefinitionHash(g *Graph) (string, error) {
	if g == nil {
		return "", fmt.Errorf("graph is nil")
	}
	type canonicalNode struct {
		ID   string         `json:"id"`
		Type string         `json:"type"`
		Data map[string]any `json:"data,omitempty"`
	}
	type canonicalGraph struct {
		Nodes []canonicalNode `json:"nodes"`
		Edges []IREdge        `json:"edges"`
	}
	canonical := canonicalGraph{}
	for _, nodeID := range sortedNodeIDs(g) {
		node := g.Nodes[nodeID]
		canonical.Nodes = append(canonical.Nodes, canonicalNode{
			ID:   node.ID,
			Type: node.Type,
			Data: runtimeNodeData(node.Data),
		})
	}
	for _, source := range sortedEdgeSources(g) {
		for _, edge := range sortedEdges(g.OutEdges[source]) {
			canonical.Edges = append(canonical.Edges, IREdge{
				Source:       edge.Source,
				Target:       edge.Target,
				Kind:         edge.Kind,
				SourceHandle: edge.SourceHandle,
				TargetHandle: edge.TargetHandle,
				Label:        edge.Label,
			})
		}
	}
	encoded, err := json.Marshal(canonical)
	if err != nil {
		return "", fmt.Errorf("marshal canonical workflow definition: %w", err)
	}
	sum := sha256.Sum256(encoded)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func runtimeNodeData(data map[string]any) map[string]any {
	if len(data) == 0 {
		return nil
	}
	result := make(map[string]any, len(data))
	for key, value := range data {
		switch key {
		case "position", "ui_collapsed", "description":
			continue
		default:
			result[key] = value
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func normalizeIRDataType(value string) (string, error) {
	switch normalized := strings.ToLower(strings.TrimSpace(value)); normalized {
	case "", "any":
		return "any", nil
	case "string", "number", "boolean", "object", "array", "model", "tool":
		return normalized, nil
	case "control":
		return "control", nil
	default:
		return "", fmt.Errorf("unsupported data type %q", value)
	}
}

func mergeIRDataType(left, right string) (string, bool) {
	if left == right {
		return left, true
	}
	if left == "any" {
		return right, true
	}
	if right == "any" {
		return left, true
	}
	return "", false
}

func appendUniqueSorted(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	values = append(values, value)
	sort.Strings(values)
	return values
}
