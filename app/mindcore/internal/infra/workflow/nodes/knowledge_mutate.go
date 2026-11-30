package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

// KnowledgeIndexerExecutor writes text into a knowledge base as chunks.
type KnowledgeIndexerExecutor struct{}

func (KnowledgeIndexerExecutor) ExecuteTyped(ctx context.Context, node *graph.Node, invocation TypedInvocation, deps *Deps) (*TypedExecutionResult, error) {
	if deps.Providers == nil || deps.Providers.Knowledge == nil {
		return nil, fmt.Errorf("knowledge_indexer: Knowledge provider not configured")
	}
	knowledgeID, ok := workflowruntime.DataInt64(node.Data, "knowledge_id")
	if !ok || knowledgeID == 0 {
		return nil, fmt.Errorf("knowledge_indexer node %s missing knowledge_id", node.ID)
	}
	content, err := typedSingleInput(invocation, "content_variable")
	if err != nil {
		return nil, fmt.Errorf("knowledge_indexer node %s: %w", node.ID, err)
	}
	itemTitle := workflowruntime.DataString(node.Data, "item_title")
	itemID, chunkCount, err := deps.Providers.Knowledge.IndexText(
		ctx,
		knowledgeID,
		itemTitle,
		typedString(content.Value),
	)
	if err != nil {
		return nil, err
	}
	outputs, err := typedOutput(invocation, 0, map[string]any{
		"item_id":      itemID,
		"chunk_count":  chunkCount,
		"knowledge_id": knowledgeID,
		"item_title":   itemTitle,
	})
	if err != nil {
		return nil, fmt.Errorf("knowledge_indexer node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}

// KnowledgeDeleterExecutor removes a knowledge item.
type KnowledgeDeleterExecutor struct{}

func (KnowledgeDeleterExecutor) ExecuteTyped(ctx context.Context, node *graph.Node, invocation TypedInvocation, deps *Deps) (*TypedExecutionResult, error) {
	if deps.Providers == nil || deps.Providers.Knowledge == nil {
		return nil, fmt.Errorf("knowledge_deleter: Knowledge provider not configured")
	}
	knowledgeID, ok := workflowruntime.DataInt64(node.Data, "knowledge_id")
	if !ok || knowledgeID == 0 {
		return nil, fmt.Errorf("knowledge_deleter node %s missing knowledge_id", node.ID)
	}
	itemID, fixed := workflowruntime.DataInt64(node.Data, "item_id")
	if !fixed || itemID == 0 {
		input, err := typedSingleInput(invocation, "item_id_variable")
		if err != nil {
			return nil, fmt.Errorf("knowledge_deleter node %s: %w", node.ID, err)
		}
		itemID, ok = toInt64(input.Value)
	}
	if !ok || itemID == 0 {
		return nil, fmt.Errorf("knowledge_deleter node %s missing item_id", node.ID)
	}
	if err := deps.Providers.Knowledge.DeleteItem(ctx, knowledgeID, itemID); err != nil {
		return nil, err
	}
	outputs, err := typedOutput(invocation, 0, map[string]any{
		"deleted":      true,
		"knowledge_id": knowledgeID,
		"item_id":      itemID,
	})
	if err != nil {
		return nil, fmt.Errorf("knowledge_deleter node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}

func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case float64:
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
