package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// KnowledgeExecutor retrieves chunks and stores them in output_variable.
type KnowledgeExecutor struct{}

func (KnowledgeExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.Providers == nil || deps.Providers.Knowledge == nil {
		return nil, fmt.Errorf("knowledge provider not configured")
	}
	knowledgeID, ok := execute.DataInt64(node.Data, "knowledge_id")
	if !ok || knowledgeID == 0 {
		return nil, fmt.Errorf("knowledge_retrieval node %s missing knowledge_id", node.ID)
	}
	queryVar := execute.DataString(node.Data, "query_variable")
	if queryVar == "" {
		return nil, fmt.Errorf("knowledge_retrieval node %s missing query_variable", node.ID)
	}
	query := execCtx.GetString(queryVar)
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		outVar = "knowledge_result"
	}
	topK := 5
	if tk, ok := node.Data["top_k"].(float64); ok && tk > 0 {
		topK = int(tk)
	}

	chunks, err := deps.Providers.Knowledge.SearchByKnowledgeID(ctx, knowledgeID, query, topK)
	if err != nil {
		return nil, err
	}
	contents := make([]string, 0, len(chunks))
	for _, c := range chunks {
		contents = append(contents, c.Content)
	}
	combined := strings.Join(contents, "\n\n")
	execCtx.Set(outVar, combined)

	// Also store structured chunks for downstream nodes
	if b, err := json.Marshal(chunks); err == nil {
		execCtx.Set(outVar+"_chunks", string(b))
	}

	return &Result{}, nil
}
