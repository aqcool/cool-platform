package graph

import (
	"encoding/json"
	"fmt"
	"strings"
)

func normalizeNodeType(t string) string {
	return strings.TrimSpace(t)
}

// Node is a workflow Component node after parsing the current definition.
type Node struct {
	ID            string
	Type          string
	RawType       string
	Title         string
	Data          map[string]any
	InputBindings map[string][]VariableRef
	InputSegments map[string][]TemplateSegment
	OutputPorts   []OutputPort
}

// VariableRef is the stable identity of an upstream node output. DisplayName
// is presentation metadata only; runtime addressing uses SourceNodeID and
// SourcePortID so renaming or parallel branches cannot alias values.
type VariableRef struct {
	SourceNodeID string `json:"source_node_id"`
	SourcePortID string `json:"source_port_id"`
	DisplayName  string `json:"display_name,omitempty"`
	DataType     string `json:"data_type,omitempty"`
}

// TemplateSegment is the persisted authoring representation for a template
// field. Text remains presentation content, while references retain immutable
// node/port identity. Runtime rendering must never recover identity from the
// visible {{.name}} token.
type TemplateSegment struct {
	Kind      string       `json:"kind"`
	Text      string       `json:"text,omitempty"`
	Reference *VariableRef `json:"reference,omitempty"`
}

// OutputPort is a node-owned data channel declared by the authoring layer.
// The ID is immutable identity; DisplayName may change without invalidating
// downstream references or trpc State keys.
type OutputPort struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name,omitempty"`
	DataType    string `json:"data_type,omitempty"`
}

type EdgeKind string

const (
	EdgeKindData    EdgeKind = "data"
	EdgeKindControl EdgeKind = "control"
)

// Edge connects two node ports. Label selects condition branches, while the
// handles preserve VueFlow's concrete input/output binding for data lineage and
// future trpc-agent-go state mapping.
type Edge struct {
	Source       string
	Target       string
	Kind         EdgeKind
	SourceHandle string
	TargetHandle string
	Label        string
}

// Graph is an executable workflow DAG parsed from definition JSON.
type Graph struct {
	Nodes       map[string]*Node
	OutEdges    map[string][]*Edge
	InEdges     map[string][]*Edge
	StartNodeID string
}

type definitionJSON struct {
	Version json.RawMessage `json:"version"`
	Nodes   []struct {
		ID          string          `json:"id"`
		Component   string          `json:"component"`
		DisplayName string          `json:"display_name"`
		Template    json.RawMessage `json:"template"`
		Bindings    struct {
			Inputs   map[string][]VariableRef     `json:"inputs"`
			Segments map[string][]TemplateSegment `json:"segments"`
		} `json:"bindings"`
		Outputs json.RawMessage `json:"outputs"`
	} `json:"nodes"`
	Edges []struct {
		Source       string `json:"source"`
		Target       string `json:"target"`
		Kind         string `json:"kind"`
		SourceHandle string `json:"source_handle"`
		TargetHandle string `json:"target_handle"`
		Label        string `json:"label"`
	} `json:"edges"`
}

// Parse parses the current Component Definition into a Graph.
func Parse(definition string) (*Graph, error) {
	if definition == "" {
		return nil, fmt.Errorf("definition is empty")
	}
	var raw definitionJSON
	if err := json.Unmarshal([]byte(definition), &raw); err != nil {
		return nil, fmt.Errorf("invalid definition JSON: %w", err)
	}
	if len(raw.Version) > 0 {
		return nil, fmt.Errorf("definition must use the current Component shape without a version field")
	}
	if len(raw.Nodes) == 0 {
		return nil, fmt.Errorf("definition has no nodes")
	}
	g := &Graph{
		Nodes:    make(map[string]*Node, len(raw.Nodes)),
		OutEdges: make(map[string][]*Edge),
		InEdges:  make(map[string][]*Edge),
	}

	var startCount int
	for _, n := range raw.Nodes {
		if n.ID == "" {
			return nil, fmt.Errorf("node missing id")
		}
		if _, dup := g.Nodes[n.ID]; dup {
			return nil, fmt.Errorf("duplicate node id: %s", n.ID)
		}
		nodeType := normalizeNodeType(n.Component)
		if nodeType == "" {
			return nil, fmt.Errorf("node %s missing component", n.ID)
		}
		if len(n.Template) == 0 || string(n.Template) == "null" {
			return nil, fmt.Errorf("node %s missing template", n.ID)
		}
		var template map[string]any
		if err := json.Unmarshal(n.Template, &template); err != nil || template == nil {
			return nil, fmt.Errorf("node %s template must be an object", n.ID)
		}
		if len(n.Outputs) == 0 || string(n.Outputs) == "null" {
			return nil, fmt.Errorf("node %s missing outputs", n.ID)
		}
		outputPorts, err := parseOutputPorts(n.Outputs)
		if err != nil {
			return nil, fmt.Errorf("node %s outputs: %w", n.ID, err)
		}
		inputBindings := n.Bindings.Inputs
		inputSegments := n.Bindings.Segments
		if inputBindings == nil {
			inputBindings = make(map[string][]VariableRef)
		}
		if inputSegments == nil {
			inputSegments = make(map[string][]TemplateSegment)
		}
		if len(inputSegments) > 0 && inputBindings == nil {
			inputBindings = make(map[string][]VariableRef, len(inputSegments))
		}
		for field, segments := range inputSegments {
			segmentReferences := templateSegmentReferences(segments)
			if explicit, exists := inputBindings[field]; exists && !sameVariableReferences(explicit, segmentReferences) {
				return nil, fmt.Errorf("node %s input_segments.%s does not match input_bindings.%s", n.ID, field, field)
			}
			inputBindings[field] = segmentReferences
		}
		g.Nodes[n.ID] = &Node{
			ID:            n.ID,
			Type:          nodeType,
			RawType:       strings.TrimSpace(n.Component),
			Title:         n.DisplayName,
			Data:          template,
			InputBindings: inputBindings,
			InputSegments: inputSegments,
			OutputPorts:   outputPorts,
		}
		if nodeType == "start" {
			startCount++
			g.StartNodeID = n.ID
		}
	}
	if startCount != 1 {
		return nil, fmt.Errorf("definition must have exactly one start node, got %d", startCount)
	}

	for _, e := range raw.Edges {
		if e.Source == "" || e.Target == "" {
			return nil, fmt.Errorf("edge missing source or target")
		}
		if g.Nodes[e.Source] == nil || g.Nodes[e.Target] == nil {
			return nil, fmt.Errorf("edge references unknown node: %s -> %s", e.Source, e.Target)
		}
		kind := EdgeKind(strings.TrimSpace(e.Kind))
		if kind == "" {
			return nil, fmt.Errorf("edge %s -> %s missing kind", e.Source, e.Target)
		}
		if kind != EdgeKindData && kind != EdgeKindControl {
			return nil, fmt.Errorf("edge %s -> %s has invalid kind %q", e.Source, e.Target, e.Kind)
		}
		edge := &Edge{
			Source:       e.Source,
			Target:       e.Target,
			Kind:         kind,
			SourceHandle: e.SourceHandle,
			TargetHandle: e.TargetHandle,
			Label:        e.Label,
		}
		g.OutEdges[e.Source] = append(g.OutEdges[e.Source], edge)
		g.InEdges[e.Target] = append(g.InEdges[e.Target], edge)
	}
	for _, node := range g.Nodes {
		for field, references := range node.InputBindings {
			for _, reference := range references {
				if g.Nodes[reference.SourceNodeID] == nil {
					return nil, fmt.Errorf("node %s input %s references unknown source node %s", node.ID, field, reference.SourceNodeID)
				}
				if reference.SourceNodeID == node.ID || (!hasAuthoringUpstreamPath(g, reference.SourceNodeID, node.ID) && !isLoopCarriedBinding(g, node, field, reference)) {
					return nil, fmt.Errorf("node %s input %s source %s is not upstream", node.ID, field, reference.SourceNodeID)
				}
			}
		}
	}

	return g, nil
}

func parseOutputPorts(value any) ([]OutputPort, error) {
	if value == nil {
		return nil, nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var ports []OutputPort
	if err := json.Unmarshal(raw, &ports); err != nil {
		return nil, fmt.Errorf("must be an array: %w", err)
	}
	seen := make(map[string]struct{}, len(ports))
	for index := range ports {
		ports[index].ID = strings.TrimSpace(ports[index].ID)
		ports[index].DisplayName = strings.TrimSpace(ports[index].DisplayName)
		ports[index].DataType = strings.TrimSpace(ports[index].DataType)
		if ports[index].ID == "" {
			return nil, fmt.Errorf("port %d requires id", index)
		}
		if _, duplicate := seen[ports[index].ID]; duplicate {
			return nil, fmt.Errorf("duplicate port id %q", ports[index].ID)
		}
		seen[ports[index].ID] = struct{}{}
		if _, err := normalizeIRDataType(ports[index].DataType); err != nil {
			return nil, fmt.Errorf("port %s: %w", ports[index].ID, err)
		}
	}
	return ports, nil
}

func parseInputBindings(value any) (map[string][]VariableRef, error) {
	if value == nil {
		return nil, nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, fmt.Errorf("must be an object keyed by target field")
	}
	result := make(map[string][]VariableRef, len(fields))
	for field, encoded := range fields {
		field = strings.TrimSpace(field)
		if field == "" {
			return nil, fmt.Errorf("target field is empty")
		}
		var refs []VariableRef
		if len(encoded) > 0 && encoded[0] == '[' {
			if err := json.Unmarshal(encoded, &refs); err != nil {
				return nil, fmt.Errorf("field %s: %w", field, err)
			}
		} else {
			var ref VariableRef
			if err := json.Unmarshal(encoded, &ref); err != nil {
				return nil, fmt.Errorf("field %s: %w", field, err)
			}
			refs = []VariableRef{ref}
		}
		for _, ref := range refs {
			if strings.TrimSpace(ref.SourceNodeID) == "" || strings.TrimSpace(ref.SourcePortID) == "" {
				return nil, fmt.Errorf("field %s requires source_node_id and source_port_id", field)
			}
		}
		result[field] = refs
	}
	return result, nil
}

func parseInputSegments(value any) (map[string][]TemplateSegment, error) {
	if value == nil {
		return nil, nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var result map[string][]TemplateSegment
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("must be an object keyed by target field: %w", err)
	}
	for rawField, segments := range result {
		field := strings.TrimSpace(rawField)
		if field == "" {
			return nil, fmt.Errorf("target field is empty")
		}
		if field != rawField {
			delete(result, rawField)
			result[field] = segments
		}
		for index := range segments {
			segment := &segments[index]
			segment.Kind = strings.TrimSpace(segment.Kind)
			switch segment.Kind {
			case "text":
				if segment.Reference != nil {
					return nil, fmt.Errorf("field %s segment %d text cannot contain reference", field, index)
				}
			case "reference":
				if segment.Reference == nil {
					return nil, fmt.Errorf("field %s segment %d requires reference", field, index)
				}
				segment.Reference.SourceNodeID = strings.TrimSpace(segment.Reference.SourceNodeID)
				segment.Reference.SourcePortID = strings.TrimSpace(segment.Reference.SourcePortID)
				segment.Reference.DisplayName = strings.TrimSpace(segment.Reference.DisplayName)
				segment.Reference.DataType = strings.TrimSpace(segment.Reference.DataType)
				if segment.Reference.SourceNodeID == "" || segment.Reference.SourcePortID == "" {
					return nil, fmt.Errorf("field %s segment %d requires source_node_id and source_port_id", field, index)
				}
				if segment.Text != "" {
					return nil, fmt.Errorf("field %s segment %d reference cannot contain text", field, index)
				}
			default:
				return nil, fmt.Errorf("field %s segment %d has unsupported kind %q", field, index, segment.Kind)
			}
		}
		result[field] = segments
	}
	return result, nil
}

func templateSegmentReferences(segments []TemplateSegment) []VariableRef {
	seen := make(map[string]struct{})
	result := make([]VariableRef, 0)
	for _, segment := range segments {
		if segment.Kind != "reference" || segment.Reference == nil {
			continue
		}
		key := segment.Reference.SourceNodeID + "\x00" + segment.Reference.SourcePortID
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, *segment.Reference)
	}
	return result
}

func sameVariableReferences(left, right []VariableRef) bool {
	normalize := func(values []VariableRef) map[string]VariableRef {
		result := make(map[string]VariableRef, len(values))
		for _, value := range values {
			value.SourceNodeID = strings.TrimSpace(value.SourceNodeID)
			value.SourcePortID = strings.TrimSpace(value.SourcePortID)
			value.DisplayName = strings.TrimSpace(value.DisplayName)
			value.DataType = strings.TrimSpace(value.DataType)
			result[value.SourceNodeID+"\x00"+value.SourcePortID] = value
		}
		return result
	}
	l, r := normalize(left), normalize(right)
	if len(l) != len(r) {
		return false
	}
	for key, value := range l {
		other, exists := r[key]
		if !exists || value != other {
			return false
		}
	}
	return true
}

func hasDirectedPath(g *Graph, source, target string) bool {
	queue := []string{source}
	visited := map[string]bool{source: true}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, edge := range g.OutEdges[current] {
			if edge.Target == target {
				return true
			}
			if !visited[edge.Target] {
				visited[edge.Target] = true
				queue = append(queue, edge.Target)
			}
		}
	}
	return false
}

// hasAuthoringUpstreamPath follows persisted edges plus the virtual
// container-to-child relation represented by parent_id. Loop body
// nodes may consume the container's per-iteration output ports even when the
// canvas stores containment instead of a literal body edge.
func hasAuthoringUpstreamPath(g *Graph, source, target string) bool {
	if g == nil || source == "" || target == "" {
		return false
	}
	queue := []string{source}
	visited := map[string]bool{source: true}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, edge := range g.OutEdges[current] {
			if edge.Target == target {
				return true
			}
			if !visited[edge.Target] {
				visited[edge.Target] = true
				queue = append(queue, edge.Target)
			}
		}
		for childID, child := range g.Nodes {
			if ParentID(child) != current {
				continue
			}
			if childID == target {
				return true
			}
			if !visited[childID] {
				visited[childID] = true
				queue = append(queue, childID)
			}
		}
	}
	return false
}

// NextNode returns the target node id following an edge from fromID.
func (g *Graph) NextNode(fromID, branchLabel string) (string, error) {
	edges := g.OutEdges[fromID]
	if len(edges) == 0 {
		return "", fmt.Errorf("node %s has no outgoing edges", fromID)
	}
	if branchLabel != "" {
		for _, e := range edges {
			if e.Label == branchLabel {
				return e.Target, nil
			}
		}
		return "", fmt.Errorf("no edge with label %q from node %s", branchLabel, fromID)
	}
	return edges[0].Target, nil
}
