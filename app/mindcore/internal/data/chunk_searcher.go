package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
)

// chunkSearcherAdapter adapts KnowledgeRepo for workflow external.Knowledge.
type chunkSearcherAdapter struct {
	repo biz.KnowledgeRepo
}

// NewChunkSearcherAdapter creates a new chunk searcher adapter.
func NewChunkSearcherAdapter(repo biz.KnowledgeRepo) *chunkSearcherAdapter {
	return &chunkSearcherAdapter{repo: repo}
}

// SearchByKnowledgeID implements external.Knowledge.
func (a *chunkSearcherAdapter) SearchByKnowledgeID(ctx context.Context, knowledgeID int64, query string, topK int) ([]*external.RetrievedChunk, error) {
	chunks, err := a.repo.SearchByKeyword(ctx, knowledgeID, query, topK)
	if err != nil {
		return nil, err
	}
	results := make([]*external.RetrievedChunk, 0, len(chunks))
	for i, c := range chunks {
		results = append(results, &external.RetrievedChunk{
			ID:      c.ID,
			Content: c.Content,
			Score:   float64(len(chunks) - i),
		})
	}
	return results, nil
}
