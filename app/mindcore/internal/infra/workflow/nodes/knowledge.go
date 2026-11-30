package nodes

import (
	"context"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

// KnowledgeExecutor retrieves chunks and stores them in output_variable.
type KnowledgeExecutor struct{}

func (KnowledgeExecutor) ExecuteTyped(ctx context.Context, node *graph.Node, invocation TypedInvocation, deps *Deps) (*TypedExecutionResult, error) {
	if deps.Providers == nil || deps.Providers.Knowledge == nil {
		return nil, fmt.Errorf("knowledge provider not configured")
	}
	knowledgeID, ok := workflowruntime.DataInt64(node.Data, "knowledge_id")
	if !ok || knowledgeID == 0 {
		return nil, fmt.Errorf("knowledge_retrieval node %s missing knowledge_id", node.ID)
	}
	input, err := typedSingleInput(invocation, "query_variable")
	if err != nil {
		return nil, fmt.Errorf("knowledge_retrieval node %s: %w", node.ID, err)
	}
	topK := 5
	if configured := intFromData(node.Data, "top_k"); configured > 0 {
		topK = configured
	}
	// 默认走 hybrid（向量 + pg_trgm/BM25 词法 + LightRAG 图谱），避免写死纯 vector 导致档案文号漏召回。
	queryMode := strings.TrimSpace(workflowruntime.DataString(node.Data, "query_mode"))
	if queryMode == "" {
		queryMode = "hybrid"
	}
	searchCfg := external.KnowledgeSearchConfig{
		QueryMode:      queryMode,
		VectorTopK:     topK,
		ChunkTopK:      topK,
		RerankModelRef: strings.TrimSpace(workflowruntime.DataString(node.Data, "rerank_model_ref")),
	}
	if threshold := floatFromData(node.Data, "score_threshold"); threshold > 0 {
		searchCfg.ScoreThreshold = threshold
	}
	if rerankEnabled, ok := node.Data["rerank_enabled"].(bool); ok {
		searchCfg.RerankEnabled = rerankEnabled
	} else if searchCfg.RerankModelRef != "" {
		searchCfg.RerankEnabled = true
	}
	if metaFilter, ok := node.Data["metadata_filter"].(map[string]any); ok && len(metaFilter) > 0 {
		searchCfg.MetadataFilter = metaFilter
	}
	if deps.Stream != nil {
		deps.Stream("knowledge.started", "", node.ID, map[string]any{"knowledge_id": knowledgeID, "top_k": topK, "query_mode": queryMode})
	}
	chunks, err := deps.Providers.Knowledge.Search(ctx, external.KnowledgeSearchRequest{
		KnowledgeID: knowledgeID,
		Query:       typedString(input.Value),
		Config:      searchCfg,
	})
	if err != nil {
		return nil, err
	}
	contents := make([]string, 0, len(chunks))
	sources := make([]map[string]any, 0, len(chunks))
	for _, chunk := range chunks {
		if chunk == nil {
			continue
		}
		contents = append(contents, chunk.Content)
		sources = append(sources, map[string]any{"id": chunk.ID, "score": chunk.Score, "metadata": chunk.Metadata})
	}
	if deps.Stream != nil {
		deps.Stream("knowledge.retrieved", strings.Join(contents, "\n\n"), node.ID, map[string]any{"knowledge_id": knowledgeID, "count": len(chunks), "sources": sources})
	}
	outputs, err := typedOutput(invocation, 0, strings.Join(contents, "\n\n"))
	if err != nil {
		return nil, fmt.Errorf("knowledge_retrieval node %s: %w", node.ID, err)
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: outputs}, nil
}
