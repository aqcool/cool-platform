package tree

import (
	"context"
	"fmt"
	"strings"
)

// NodeAdapter adapts any type to work with tree building operations.
// This allows ent types to be used directly without implementing an interface.
type NodeAdapter[T any] struct {
	Node     *T
	Children []*NodeAdapter[T]
}

// Builder provides common tree building operations for any type.
// Use GetID and GetPID functions to extract the necessary fields from your type.
type Builder[T any] struct {
	GetID  func(*T) int64
	GetPID func(*T) int64
}

// Build constructs a tree structure from a flat list of nodes.
func (tb *Builder[T]) Build(nodes []*T, rootID int64) []*NodeAdapter[T] {
	nodeMap := make(map[int64]*NodeAdapter[T])
	var roots []*NodeAdapter[T]

	// Create adapters for all nodes
	for _, node := range nodes {
		adapter := &NodeAdapter[T]{
			Node:     node,
			Children: []*NodeAdapter[T]{},
		}
		nodeMap[tb.GetID(node)] = adapter
	}

	// Build parent-child relationships
	for _, node := range nodes {
		adapter := nodeMap[tb.GetID(node)]
		if tb.GetPID(node) == rootID {
			roots = append(roots, adapter)
		} else {
			if parent, ok := nodeMap[tb.GetPID(node)]; ok {
				parent.Children = append(parent.Children, adapter)
			}
		}
	}

	return roots
}

// CalculatePath calculates the tree path for a node.
func CalculatePath(parentTree string, nodeID int64) string {
	if parentTree == "" {
		return fmt.Sprintf("%d", nodeID)
	}
	return fmt.Sprintf("%s,%d", parentTree, nodeID)
}

// CalculateLevel calculates the level for a node based on parent level.
func CalculateLevel(parentLevel int) int {
	return parentLevel + 1
}

// ParsePath parses a tree path string into a slice of IDs.
func ParsePath(tree string) []int64 {
	if tree == "" {
		return []int64{}
	}
	parts := strings.Split(tree, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		var id int64
		if _, err := fmt.Sscanf(part, "%d", &id); err != nil {
			continue
		}
		ids = append(ids, id)
	}
	return ids
}

// GetDescendantCondition returns a condition to query all descendants of a node.
func GetDescendantCondition(tree string, nodeID int64) string {
	if tree == "" {
		return fmt.Sprintf("tree starts with \"%d,\",tree!=\"\"", nodeID)
	}
	return fmt.Sprintf("tree starts with \"%s,%d,\"", tree, nodeID)
}

// Repo defines common repository operations for tree-structured entities.
// T is the entity type (e.g., *ent.Menu), ID is the ID type (usually int64).
type Repo[T any] interface {
	FindByID(ctx context.Context, id int64) (T, error)
	ListByPID(ctx context.Context, pid int64) ([]T, error)
	ListByTreePrefix(ctx context.Context, treePrefix string) ([]T, error)
	UpdateTreePath(ctx context.Context, id int64, level int, tree string) error
	DeleteWithDescendants(ctx context.Context, id int64) error
}
