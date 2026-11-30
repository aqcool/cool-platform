package knowledge

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
)

type countingKnowledgeEmbeddingProvider struct {
	calls atomic.Int32
	delay time.Duration
}

func (p *countingKnowledgeEmbeddingProvider) Embed(_ context.Context, _, _ int64, _ string) (Embedding, error) {
	p.calls.Add(1)
	if p.delay > 0 {
		time.Sleep(p.delay)
	}
	return Embedding{
		CapabilityID: 9,
		Vector:       []float64{0.1, 0.2, 0.3},
	}, nil
}

func TestQdrantSearchSingleflightQueryEmbeddingCache(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"result":{"points":[{"score":0.91,"payload":{"key":"chunk:1","chunk_id":1,"token_count":12}}]}}`))
	}))
	defer server.Close()

	embedder := &countingKnowledgeEmbeddingProvider{delay: 40 * time.Millisecond}
	store := &QdrantVectorStore{
		endpoint:         server.URL,
		collectionPrefix: "test_kb",
		httpClient:       server.Client(),
		embeddings:       embedder,
		queryEmbedTTL:    2 * time.Second,
	}

	namespaces := []knowledgebiz.KnowledgeVectorNamespace{
		knowledgebiz.KnowledgeVectorNamespaceChunk,
		knowledgebiz.KnowledgeVectorNamespaceEntity,
		knowledgebiz.KnowledgeVectorNamespaceRelation,
	}
	var wg sync.WaitGroup
	errs := make(chan error, len(namespaces))
	for _, ns := range namespaces {
		wg.Add(1)
		go func(namespace knowledgebiz.KnowledgeVectorNamespace) {
			defer wg.Done()
			hits, err := store.Search(context.Background(), knowledgebiz.KnowledgeVectorSearchRequest{
				TenantID:    1,
				KnowledgeID: 10,
				Namespace:   namespace,
				Query:       "国发〔2024〕12号 审批流程",
				Limit:       10,
			})
			if err != nil {
				errs <- err
				return
			}
			if len(hits) != 1 {
				t.Errorf("expected 1 hit for namespace %s, got %d", namespace, len(hits))
			}
		}(ns)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent Search failed: %v", err)
	}
	if got := embedder.calls.Load(); got != 1 {
		t.Fatalf("expected 3 parallel Searches with same query to call Embed once, got %d", got)
	}

	// TTL 内再次查询相同 query 命中缓存，不增加 Embed 调用次数。
	if _, err := store.Search(context.Background(), knowledgebiz.KnowledgeVectorSearchRequest{
		TenantID:    1,
		KnowledgeID: 10,
		Namespace:   knowledgebiz.KnowledgeVectorNamespaceChunk,
		Query:       "国发〔2024〕12号 审批流程",
		Limit:       10,
	}); err != nil {
		t.Fatalf("cached Search failed: %v", err)
	}
	if got := embedder.calls.Load(); got != 1 {
		t.Fatalf("expected TTL-cached Search to keep Embed count at 1, got %d", got)
	}

	// 不同 query 触发新的 Embed。
	if _, err := store.Search(context.Background(), knowledgebiz.KnowledgeVectorSearchRequest{
		TenantID:    1,
		KnowledgeID: 10,
		Namespace:   knowledgebiz.KnowledgeVectorNamespaceChunk,
		Query:       "HT-2026-089",
		Limit:       10,
	}); err != nil {
		t.Fatalf("different query Search failed: %v", err)
	}
	if got := embedder.calls.Load(); got != 2 {
		t.Fatalf("expected different query to increment Embed count to 2, got %d", got)
	}
}
