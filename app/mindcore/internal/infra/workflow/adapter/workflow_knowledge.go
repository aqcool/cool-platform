package adapter

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/chunk"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledgeitem"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
)

type workflowKnowledge struct {
	repo         knowledgebiz.KnowledgeRepo
	retriever    knowledgebiz.KnowledgeRetriever
	tenantID     TenantIDFromContext
	toolRecorder agent.ToolRecorder
}

func newWorkflowKnowledge(repo knowledgebiz.KnowledgeRepo, retriever knowledgebiz.KnowledgeRetriever, tenantID TenantIDFromContext) external.Knowledge {
	return &workflowKnowledge{repo: repo, retriever: retriever, tenantID: tenantID}
}

func (k *workflowKnowledge) Search(ctx context.Context, req external.KnowledgeSearchRequest) ([]*external.RetrievedChunk, error) {
	start := time.Now()
	if err := k.ensureRuntimeKnowledge(ctx, req.KnowledgeID); err != nil {
		k.recordKnowledgeRetrieval(ctx, req, nil, err, time.Since(start))
		return nil, err
	}
	req.TenantID = k.tenantID(ctx)
	results, err := k.retriever.Retrieve(ctx, req)
	k.recordKnowledgeRetrieval(ctx, req, results, err, time.Since(start))
	return results, err
}

func (k *workflowKnowledge) IndexText(ctx context.Context, knowledgeID int64, itemTitle, text string) (int64, int, error) {
	if err := k.ensureRuntimeKnowledge(ctx, knowledgeID); err != nil {
		return 0, 0, err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, 0, fmt.Errorf("knowledge item content is empty")
	}
	if strings.TrimSpace(itemTitle) == "" {
		itemTitle = "工作流写入"
	}
	item, err := k.repo.CreateItem(ctx, &ent.KnowledgeItem{
		TenantID:    k.tenantID(ctx),
		KnowledgeID: knowledgeID,
		Kind:        knowledgeitem.KindManual,
		Title:       itemTitle,
		Content:     text,
		MimeType:    "text/markdown",
		Status:      knowledgeitem.StatusReady,
	})
	if err != nil {
		return 0, 0, err
	}
	parts := chunkWorkflowText(text, 500)
	chunks := make([]*ent.Chunk, 0, len(parts))
	for i, part := range parts {
		digest := sha256.Sum256([]byte(part))
		chunks = append(chunks, &ent.Chunk{
			TenantID:         item.TenantID,
			KnowledgeID:      knowledgeID,
			ItemID:           item.ID,
			Kind:             chunk.KindText,
			Sequence:         i,
			Content:          part,
			EmbeddingContent: part,
			ContentHash:      hex.EncodeToString(digest[:]),
			Metadata:         map[string]any{"source": "workflow"},
			Enabled:          true,
			Status:           chunk.StatusReady,
		})
	}
	if err := k.repo.CreateChunks(ctx, chunks); err != nil {
		_ = k.repo.DeleteItem(ctx, knowledgeID, item.ID)
		return 0, 0, err
	}
	return item.ID, len(chunks), nil
}

func (k *workflowKnowledge) DeleteItem(ctx context.Context, knowledgeID, itemID int64) error {
	if err := k.ensureRuntimeKnowledge(ctx, knowledgeID); err != nil {
		return err
	}
	return k.repo.DeleteItem(ctx, knowledgeID, itemID)
}

func (k *workflowKnowledge) ensureRuntimeKnowledge(ctx context.Context, knowledgeID int64) error {
	po, err := k.repo.FindByID(ctx, knowledgeID)
	if err != nil {
		return err
	}
	if po.Status != knowledge.StatusActive {
		return fmt.Errorf("knowledge %d is disabled for runtime calls", knowledgeID)
	}
	return nil
}

func (k *workflowKnowledge) recordKnowledgeRetrieval(ctx context.Context, req external.KnowledgeSearchRequest, chunks []*external.RetrievedChunk, callErr error, duration time.Duration) {
	if k == nil || k.toolRecorder == nil {
		return
	}
	status, errMsg := 1, ""
	if callErr != nil {
		status, errMsg = 2, callErr.Error()
	}
	_, _ = k.toolRecorder.RecordAgentToolCall(ctx, &agent.ToolCallRecord{
		ToolName: fmt.Sprintf("knowledge_retrieval_%d", req.KnowledgeID),
		RequestJSON: marshalKnowledgeAuditJSON(map[string]any{
			"knowledge_id": req.KnowledgeID, "query": req.Query, "config": req.Config,
		}),
		ResponseJSON: marshalKnowledgeAuditJSON(chunks),
		Status:       status, ErrorMessage: errMsg, DurationMs: duration.Milliseconds(),
	})
}

func marshalKnowledgeAuditJSON(value any) string {
	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(payload)
}

func chunkWorkflowText(text string, maxSize int) []string {
	if maxSize <= 0 {
		maxSize = 500
	}
	paragraphs := strings.Split(text, "\n")
	chunks, current := make([]string, 0), ""
	for _, paragraph := range paragraphs {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}
		if current != "" && len(current)+len(paragraph)+1 > maxSize {
			chunks, current = append(chunks, current), ""
		}
		for len(paragraph) > maxSize {
			chunks = append(chunks, paragraph[:maxSize])
			paragraph = paragraph[maxSize:]
		}
		if current == "" {
			current = paragraph
		} else if paragraph != "" {
			current += "\n" + paragraph
		}
	}
	if current != "" {
		chunks = append(chunks, current)
	}
	if len(chunks) == 0 {
		return []string{text}
	}
	return chunks
}
