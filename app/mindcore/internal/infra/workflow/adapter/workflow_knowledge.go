package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
)

// workflowKnowledge adapts KnowledgeRepo to external.Knowledge.
type workflowKnowledge struct {
	repo     biz.KnowledgeRepo
	tenantID TenantIDFromContext
}

func newWorkflowKnowledge(repo biz.KnowledgeRepo, tenantID TenantIDFromContext) external.Knowledge {
	return &workflowKnowledge{repo: repo, tenantID: tenantID}
}

func (k *workflowKnowledge) SearchByKnowledgeID(ctx context.Context, knowledgeID int64, query string, topK int) ([]*external.RetrievedChunk, error) {
	chunks, err := k.repo.SearchByKeyword(ctx, knowledgeID, query, topK)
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

func (k *workflowKnowledge) IndexText(ctx context.Context, knowledgeID int64, documentName, text string) (int64, int, error) {
	if _, err := k.repo.FindByID(ctx, knowledgeID); err != nil {
		return 0, 0, err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, 0, fmt.Errorf("index text is empty")
	}
	if documentName == "" {
		documentName = fmt.Sprintf("workflow-index-%d", knowledgeID)
	}
	tenantID := k.tenantID(ctx)
	doc := &ent.KnowledgeDocument{
		TenantID:    tenantID,
		KnowledgeID: knowledgeID,
		Name:        documentName,
		MimeType:    "text/plain",
		Status:      1,
		ParseStatus: 2,
	}
	created, err := k.repo.CreateDocument(ctx, doc)
	if err != nil {
		return 0, 0, err
	}

	parts := chunkWorkflowText(text, 500)
	entChunks := make([]*ent.Chunk, 0, len(parts))
	for i, part := range parts {
		meta, _ := json.Marshal(map[string]any{
			"index":        i,
			"knowledge_id": knowledgeID,
			"source":       "workflow_indexer",
		})
		entChunks = append(entChunks, &ent.Chunk{
			DocumentID:   created.ID,
			Content:      part,
			MetadataJSON: string(meta),
		})
	}
	if err := k.repo.CreateChunks(ctx, entChunks); err != nil {
		return 0, 0, err
	}
	created.ChunkCount = len(entChunks)
	_, _ = k.repo.UpdateDocument(ctx, created)
	return created.ID, len(entChunks), nil
}

func (k *workflowKnowledge) DeleteDocument(ctx context.Context, knowledgeID, documentID int64) error {
	return k.repo.DeleteDocument(ctx, knowledgeID, documentID)
}

func chunkWorkflowText(text string, maxSize int) []string {
	if maxSize <= 0 {
		maxSize = 500
	}
	paragraphs := strings.Split(text, "\n")
	var chunks []string
	var buf string
	for _, p := range paragraphs {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if len(buf) > 0 && len(buf)+len(p)+1 > maxSize {
			chunks = append(chunks, buf)
			buf = ""
		}
		if len(p) > maxSize {
			for len(p) > maxSize {
				chunks = append(chunks, p[:maxSize])
				p = p[maxSize:]
			}
			if p != "" {
				buf = p
			}
			continue
		}
		if buf == "" {
			buf = p
		} else {
			buf += "\n" + p
		}
	}
	if buf != "" {
		chunks = append(chunks, buf)
	}
	if len(chunks) == 0 {
		chunks = []string{text}
	}
	return chunks
}
