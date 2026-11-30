package workflowruntime

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var workflowVariableNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func IsValidVariableName(name string) bool {
	return workflowVariableNameRe.MatchString(strings.TrimSpace(name))
}

func DataInt64(data map[string]any, key string) (int64, bool) {
	if data == nil {
		return 0, false
	}
	v, ok := data[key]
	if !ok {
		return 0, false
	}
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case int:
		return int64(n), true
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	case string:
		i, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
		return i, err == nil
	default:
		return 0, false
	}
}

func DataString(data map[string]any, key string) string {
	if data == nil || data[key] == nil {
		return ""
	}
	if value, ok := data[key].(string); ok {
		return value
	}
	return fmt.Sprint(data[key])
}
