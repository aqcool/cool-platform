package nodes

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// ConditionExecutor evaluates branches and returns the label for the next edge.
type ConditionExecutor struct{}

func (ConditionExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	conditions, ok := node.Data["conditions"].([]any)
	if !ok || len(conditions) == 0 {
		return nil, fmt.Errorf("condition node %s missing conditions", node.ID)
	}
	for _, item := range conditions {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		varName, _ := m["variable"].(string)
		operator, _ := m["operator"].(string)
		expect := fmt.Sprint(m["value"])
		branch, _ := m["branch"].(string)
		actual := execCtx.GetString(varName)
		if evalCondition(actual, operator, expect) {
			return &Result{BranchLabel: branch}, nil
		}
	}
	defaultBranch := execute.DataString(node.Data, "default_branch")
	if defaultBranch == "" {
		defaultBranch = "default"
	}
	return &Result{BranchLabel: defaultBranch}, nil
}

func evalCondition(actual, operator, expect string) bool {
	switch strings.ToLower(operator) {
	case "eq", "equals", "==":
		return actual == expect
	case "ne", "!=":
		return actual != expect
	case "contains":
		return strings.Contains(actual, expect)
	case "not_contains":
		return !strings.Contains(actual, expect)
	case "gt", ">":
		return compareNumeric(actual, expect) > 0
	case "gte", ">=":
		return compareNumeric(actual, expect) >= 0
	case "lt", "<":
		return compareNumeric(actual, expect) < 0
	case "lte", "<=":
		return compareNumeric(actual, expect) <= 0
	case "empty":
		return actual == ""
	case "not_empty":
		return actual != ""
	default:
		return actual == expect
	}
}

func compareNumeric(a, b string) int {
	af, errA := strconv.ParseFloat(a, 64)
	bf, errB := strconv.ParseFloat(b, 64)
	if errA != nil || errB != nil {
		return strings.Compare(a, b)
	}
	switch {
	case af > bf:
		return 1
	case af < bf:
		return -1
	default:
		return 0
	}
}
