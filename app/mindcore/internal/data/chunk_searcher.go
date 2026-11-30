package data

import (
	"context"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
)

// chunkSearcherAdapter adapts KnowledgeRepo for workflow external.Knowledge.
type chunkSearcherAdapter struct {
	retriever knowledgebiz.KnowledgeRetriever
}

// NewChunkSearcherAdapter creates a new chunk searcher adapter.
func NewChunkSearcherAdapter(retriever knowledgebiz.KnowledgeRetriever) *chunkSearcherAdapter {
	return &chunkSearcherAdapter{retriever: retriever}
}

// Search implements external.Knowledge without a PostgreSQL search fallback.
func (a *chunkSearcherAdapter) Search(ctx context.Context, req external.KnowledgeSearchRequest) ([]*external.RetrievedChunk, error) {
	return a.retriever.Retrieve(ctx, req)
}
