package graph

import (
	"encoding/json"
	"fmt"
	"strings"
)

// cozeTypeAliases maps Coze Canvas types to VueFlow canonical types.
var cozeTypeAliases = map[string]string{
	"Entry": "start", "Exit": "end", "Selector": "condition",
	"HTTPRequester": "http", "VariableAssigner": "variable_assign",
	"VariableAssignerWithinLoop": "variable_assign",
	"KnowledgeRetriever": "knowledge_retrieval", "CodeRunner": "code",
	"IntentDetector": "question_classifier", "SubWorkflow": "sub_workflow",
	"TextProcessor": "text_processor", "JsonSerialization": "json_stringify",
	"JsonDeserialization": "json_parser", "QuestionAnswer": "question",
	"OutputEmitter": "output", "InputReceiver": "input", "Plugin": "plugin",
	"DatabaseQuery": "database", "DatabaseCustomSQL": "database",
	"DatabaseInsert": "database", "DatabaseUpdate": "database", "DatabaseDelete": "database",
	"Comment": "comment", "LLM": "llm", "Loop": "loop",
	"VariableAggregator": "variable_aggregator",
	"KnowledgeIndexer": "knowledge_indexer", "KnowledgeDeleter": "knowledge_deleter",
	"CreateConversation": "create_conversation", "ConversationHistory": "conversation_history",
	"ClearConversationHistory": "clear_conversation_history", "CreateMessage": "create_message",
	"Batch": "batch", "Break": "break", "Continue": "continue",
}

func normalizeNodeType(t string) string {
	t = strings.TrimSpace(t)
	if alias, ok := cozeTypeAliases[t]; ok {
		return alias
	}
	if t == "knowledge-retriever" {
		return "knowledge_retrieval"
	}
	return t
}

// Node is a workflow graph node from VueFlow definition JSON.
type Node struct {
	ID    string
	Type  string
	Title string
	Data  map[string]any
}

// Edge connects two nodes; Label selects condition branches.
type Edge struct {
	Source string
	Target string
	Label  string
}

// Graph is an executable workflow DAG parsed from definition JSON.
type Graph struct {
	Nodes       map[string]*Node
	OutEdges    map[string][]*Edge
	InEdges     map[string][]*Edge
	StartNodeID string
}

type definitionJSON struct {
	Nodes []struct {
		ID    string         `json:"id"`
		Type  string         `json:"type"`
		Title string         `json:"title"`
		Data  map[string]any `json:"data"`
	} `json:"nodes"`
	Edges []struct {
		Source string `json:"source"`
		Target string `json:"target"`
		Label  string `json:"label"`
	} `json:"edges"`
}

// Parse parses VueFlow definition JSON into a Graph.
func Parse(definition string) (*Graph, error) {
	if definition == "" {
		return nil, fmt.Errorf("definition is empty")
	}
	var raw definitionJSON
	if err := json.Unmarshal([]byte(definition), &raw); err != nil {
		return nil, fmt.Errorf("invalid definition JSON: %w", err)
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
		g.Nodes[n.ID] = &Node{
			ID:    n.ID,
			Type:  normalizeNodeType(n.Type),
			Title: n.Title,
			Data:  n.Data,
		}
		if n.Type == "start" {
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
		edge := &Edge{Source: e.Source, Target: e.Target, Label: e.Label}
		g.OutEdges[e.Source] = append(g.OutEdges[e.Source], edge)
		g.InEdges[e.Target] = append(g.InEdges[e.Target], edge)
	}

	return g, nil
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
