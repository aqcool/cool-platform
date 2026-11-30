package nodes

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

// ConditionExecutor evaluates branches and returns the label for the next edge.
type ConditionExecutor struct{}

func (ConditionExecutor) ExecuteTyped(_ context.Context, node *graph.Node, invocation TypedInvocation, _ *Deps) (*TypedExecutionResult, error) {
	conditions, ok := node.Data["conditions"].([]any)
	if !ok || len(conditions) == 0 {
		return nil, fmt.Errorf("condition node %s missing conditions", node.ID)
	}
	for index, item := range conditions {
		condition, ok := item.(map[string]any)
		if !ok {
			continue
		}
		conditionID := conditionFieldIdentity(condition, index)
		field := fmt.Sprintf("conditions.%s.variable", conditionID)
		if len(invocation.Inputs[field]) == 0 {
			// Definitions created before stable collection fields used the array
			// index as binding identity. Keep them executable while all new
			// authoring writes the stable condition id.
			field = fmt.Sprintf("conditions[%d].variable", index)
		}
		resolved, err := typedSingleInput(invocation, field)
		if err != nil {
			return nil, fmt.Errorf("condition node %s condition %d: %w", node.ID, index, err)
		}
		operator, _ := condition["operator"].(string)
		expect := fmt.Sprint(condition["value"])
		branch, _ := condition["branch"].(string)
		if branch == "" {
			branch, _ = condition["id"].(string)
		}
		if branch == "" {
			branch, _ = condition["name"].(string)
		}
		if evalCondition(typedString(resolved.Value), operator, expect) {
			return &TypedExecutionResult{Result: &Result{BranchLabel: branch}}, nil
		}
	}
	defaultBranch := workflowruntime.DataString(node.Data, "default_branch")
	if defaultBranch == "" {
		defaultBranch = "default"
	}
	return &TypedExecutionResult{Result: &Result{BranchLabel: defaultBranch}}, nil
}

func conditionFieldIdentity(condition map[string]any, index int) string {
	for _, key := range []string{"id", "branch"} {
		if value := strings.TrimSpace(fmt.Sprint(condition[key])); condition[key] != nil && value != "" {
			return value
		}
	}
	return fmt.Sprintf("condition-%d", index+1)
}

func evalCondition(actual, operator, expect string) bool {
	switch strings.ToLower(operator) {
	case "eq", "equals", "==":
		return actual == expect
	case "ne", "!=", "not_equals":
		return actual != expect
	case "contains":
		return strings.Contains(actual, expect)
	case "not_contains":
		return !strings.Contains(actual, expect)
	case "gt", ">", "greater_than":
		return compareNumeric(actual, expect) > 0
	case "gte", ">=":
		return compareNumeric(actual, expect) >= 0
	case "lt", "<", "less_than":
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
