package graph

import "fmt"

// ParentID reads optional VueFlow parentNode id from node data.
func ParentID(n *Node) string {
	if n == nil || n.Data == nil {
		return ""
	}
	if p, ok := n.Data["parent_id"].(string); ok && p != "" {
		return p
	}
	return ""
}

// UsesParentScope is true when any node declares parent_id == containerID.
func (g *Graph) UsesParentScope(containerID string) bool {
	if g == nil || containerID == "" {
		return false
	}
	for _, n := range g.Nodes {
		if ParentID(n) == containerID {
			return true
		}
	}
	return false
}

// SubgraphEntry finds the body entry node among children of containerID (parent_id scope).
func (g *Graph) SubgraphEntry(containerID string) string {
	if g == nil {
		return ""
	}
	childSet := make(map[string]bool)
	for id, n := range g.Nodes {
		if ParentID(n) == containerID {
			childSet[id] = true
		}
	}
	if len(childSet) == 0 {
		return ""
	}
	inDegree := make(map[string]int, len(childSet))
	for id := range childSet {
		inDegree[id] = 0
	}
	for id := range childSet {
		for _, e := range g.InEdges[id] {
			if childSet[e.Source] {
				inDegree[id]++
			}
		}
	}
	for id, deg := range inDegree {
		if deg == 0 {
			return id
		}
	}
	for id := range childSet {
		return id
	}
	return ""
}

// InParentScope returns true if node belongs to container's subgraph (or scope not used).
func (g *Graph) InParentScope(node *Node, containerID string) bool {
	if g == nil || node == nil || containerID == "" {
		return true
	}
	if !g.UsesParentScope(containerID) {
		return true
	}
	return ParentID(node) == containerID
}

// SubgraphBodyStart resolves body entry via parent_id scope or labeled edges.
func SubgraphBodyStart(g *Graph, container *Node, bodyLabel, doneLabel string) (bodyStart, mergeTarget string) {
	if g == nil || container == nil {
		return "", ""
	}
	if g.UsesParentScope(container.ID) {
		return g.SubgraphEntry(container.ID), ""
	}
	return subgraphTargets(container, g, bodyLabel, doneLabel)
}

func subgraphTargets(node *Node, g *Graph, bodyLabel, doneLabel string) (bodyStart, mergeTarget string) {
	edges := g.OutEdges[node.ID]
	for _, e := range edges {
		switch e.Label {
		case bodyLabel:
			bodyStart = e.Target
		case doneLabel, "else", "exit":
			mergeTarget = e.Target
		}
	}
	for _, e := range edges {
		if e.Label != "" {
			continue
		}
		if bodyStart == "" {
			bodyStart = e.Target
		} else if mergeTarget == "" {
			mergeTarget = e.Target
		}
	}
	if bodyStart == "" && len(edges) > 0 {
		bodyStart = edges[0].Target
	}
	if mergeTarget == "" && len(edges) > 1 {
		for _, e := range edges {
			if e.Target != bodyStart {
				mergeTarget = e.Target
				break
			}
		}
	}
	if m, ok := node.Data["merge_target"].(string); ok && m != "" {
		mergeTarget = m
	}
	return bodyStart, mergeTarget
}

// ValidateSubgraphScope ensures all scoped nodes reference the container.
func (g *Graph) ValidateSubgraphScope(containerID string) error {
	for id, n := range g.Nodes {
		if ParentID(n) == containerID && IsContainerType(n.Type) {
			return fmt.Errorf("container node %s cannot be its own child", id)
		}
	}
	return nil
}

func IsContainerType(t string) bool {
	switch t {
	case "loop", "batch", "Loop", "Batch":
		return true
	default:
		return false
	}
}
