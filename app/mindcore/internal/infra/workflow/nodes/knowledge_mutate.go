package nodes

import (
	"context"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// KnowledgeIndexerExecutor writes text into a knowledge base as chunks.
type KnowledgeIndexerExecutor struct{}

func (KnowledgeIndexerExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.Providers == nil || deps.Providers.Knowledge == nil {
		return nil, fmt.Errorf("knowledge_indexer: Knowledge provider not configured")
	}
	knowledgeID, ok := execute.DataInt64(node.Data, "knowledge_id")
	if !ok || knowledgeID == 0 {
		return nil, fmt.Errorf("knowledge_indexer node %s missing knowledge_id", node.ID)
	}
	contentVar := execute.DataString(node.Data, "content_variable")
	if contentVar == "" {
		contentVar = "content"
	}
	text := execCtx.GetString(contentVar)
	docName := execCtx.Substitute(execute.DataString(node.Data, "document_name"))
	docID, chunkCount, err := deps.Providers.Knowledge.IndexText(ctx, knowledgeID, docName, text)
	if err != nil {
		return nil, err
	}
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		outVar = "index_result"
	}
	execCtx.Set(outVar, map[string]any{
		"document_id": docID,
		"chunk_count": chunkCount,
	})
	execCtx.Set("document_id", docID)
	return &Result{}, nil
}

// KnowledgeDeleterExecutor removes a knowledge document.
type KnowledgeDeleterExecutor struct{}

func (KnowledgeDeleterExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.Providers == nil || deps.Providers.Knowledge == nil {
		return nil, fmt.Errorf("knowledge_deleter: Knowledge provider not configured")
	}
	knowledgeID, ok := execute.DataInt64(node.Data, "knowledge_id")
	if !ok || knowledgeID == 0 {
		return nil, fmt.Errorf("knowledge_deleter node %s missing knowledge_id", node.ID)
	}
	docID, ok := execute.DataInt64(node.Data, "document_id")
	if !ok || docID == 0 {
		if v := execute.DataString(node.Data, "document_id_variable"); v != "" {
			if n, ok := execCtx.Get(v); ok {
				docID, ok = toInt64(n)
			}
		}
	}
	if !ok || docID == 0 {
		return nil, fmt.Errorf("knowledge_deleter node %s missing document_id", node.ID)
	}
	if err := deps.Providers.Knowledge.DeleteDocument(ctx, knowledgeID, docID); err != nil {
		return nil, err
	}
	return &Result{}, nil
}

func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case float64:
		return int64(n), true
	default:
		return 0, false
	}
}
