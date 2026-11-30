package nodes

import "strings"

// NormalizeType returns the canonical runtime node key.
func NormalizeType(nodeType string) string {
	return strings.TrimSpace(nodeType)
}

// IsTerminal returns true when the node ends workflow execution.
func IsTerminal(nodeType string) bool {
	switch NormalizeType(nodeType) {
	case "end":
		return true
	default:
		return false
	}
}

// IsAnnotation returns true for canvas-only nodes (no execution).
func IsAnnotation(nodeType string) bool {
	switch NormalizeType(nodeType) {
	case "comment", "variable":
		return true
	default:
		return false
	}
}
