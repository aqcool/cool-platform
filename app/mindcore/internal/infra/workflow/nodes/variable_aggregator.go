package nodes

import (
	"context"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// VariableAggregatorExecutor merges selected runtime variables into one output object.
type VariableAggregatorExecutor struct{}

type variableAggregationEntry struct {
	Field  string
	Key    string
	Source string
}

func (VariableAggregatorExecutor) ExecuteTyped(_ context.Context, node *graph.Node, invocation TypedInvocation, _ *Deps) (*TypedExecutionResult, error) {
	entries, structured, err := variableAggregationEntries(node.Data["variables"])
	if err != nil {
		return nil, fmt.Errorf("variable_aggregator node %s: %w", node.ID, err)
	}
	if !structured || len(entries) == 0 {
		return nil, fmt.Errorf("variable_aggregator node %s requires structured aggregation entries", node.ID)
	}
	merged := make(map[string]any, len(entries))
	for _, entry := range entries {
		if _, duplicate := merged[entry.Key]; duplicate {
			return nil, fmt.Errorf("variable_aggregator node %s has duplicate result key %q", node.ID, entry.Key)
		}
		resolved := invocation.Inputs[entry.Field]
		switch len(resolved) {
		case 0:
			// A conditional phi may legitimately omit the inactive branch.
			merged[entry.Key] = nil
		case 1:
			merged[entry.Key] = resolved[0].Value
		default:
			return nil, fmt.Errorf("variable_aggregator node %s field %s resolved %d values, want one", node.ID, entry.Field, len(resolved))
		}
	}
	outputs, outputErr := typedOutput(invocation, 0, merged)
	if outputErr != nil {
		return nil, fmt.Errorf("variable_aggregator node %s: %w", node.ID, outputErr)
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}

func variableAggregationEntries(value any) ([]variableAggregationEntry, bool, error) {
	values, ok := value.([]any)
	if !ok {
		return nil, false, nil
	}
	entries := make([]variableAggregationEntry, 0, len(values))
	structured := false
	for index, raw := range values {
		entry, entryOK := raw.(map[string]any)
		if !entryOK {
			if structured {
				return nil, true, fmt.Errorf("aggregation entry %d mixes structured formats", index+1)
			}
			continue
		}
		if index > 0 && len(entries) != index {
			return nil, true, fmt.Errorf("aggregation entry %d mixes structured formats", index+1)
		}
		structured = true
		id := strings.TrimSpace(fmt.Sprint(entry["id"]))
		key := strings.TrimSpace(fmt.Sprint(entry["key"]))
		source := strings.TrimSpace(fmt.Sprint(entry["source"]))
		if id == "" || entry["id"] == nil {
			return nil, true, fmt.Errorf("aggregation entry %d has no stable id", index+1)
		}
		if strings.ContainsAny(id, ".[]{}") {
			return nil, true, fmt.Errorf("aggregation entry %d has invalid stable id %q", index+1, id)
		}
		if key == "" || entry["key"] == nil {
			return nil, true, fmt.Errorf("aggregation entry %d has no result key", index+1)
		}
		if source == "" || entry["source"] == nil {
			return nil, true, fmt.Errorf("aggregation entry %d has no selected source", index+1)
		}
		entries = append(entries, variableAggregationEntry{
			Field:  "variables." + id,
			Key:    key,
			Source: source,
		})
	}
	return entries, structured, nil
}
