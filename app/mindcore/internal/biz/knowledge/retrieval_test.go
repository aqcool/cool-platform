package knowledge

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
)

type stubVectorStore struct {
	searchFn func(context.Context, KnowledgeVectorSearchRequest) ([]KnowledgeVectorHit, error)
}

func (s stubVectorStore) Search(ctx context.Context, req KnowledgeVectorSearchRequest) ([]KnowledgeVectorHit, error) {
	return s.searchFn(ctx, req)
}

type stubLexicalStore struct {
	searchFn func(context.Context, KnowledgeLexicalSearchRequest) ([]KnowledgeVectorHit, error)
}

func (s stubLexicalStore) SearchLexical(ctx context.Context, req KnowledgeLexicalSearchRequest) ([]KnowledgeVectorHit, error) {
	return s.searchFn(ctx, req)
}

type stubGraphStore struct {
	expandFn func(context.Context, KnowledgeGraphSearchRequest) ([]KnowledgeGraphHit, error)
}

func (s stubGraphStore) Expand(ctx context.Context, req KnowledgeGraphSearchRequest) ([]KnowledgeGraphHit, error) {
	return s.expandFn(ctx, req)
}

type stubChunkStore struct {
	getFn func(context.Context, int64, int64, []int64, map[string]any) ([]*external.RetrievedChunk, error)
}

func (s stubChunkStore) GetChunks(ctx context.Context, tenantID, knowledgeID int64, ids []int64, filter map[string]any) ([]*external.RetrievedChunk, error) {
	return s.getFn(ctx, tenantID, knowledgeID, ids, filter)
}

type stubReranker struct {
	rerankFn func(context.Context, int64, string, []*external.RetrievedChunk, string) ([]*external.RetrievedChunk, error)
}

func (s stubReranker) Rerank(ctx context.Context, tenantID int64, query string, chunks []*external.RetrievedChunk, modelRef string) ([]*external.RetrievedChunk, error) {
	return s.rerankFn(ctx, tenantID, query, chunks, modelRef)
}

func TestHybridRetrieveParallelRRFPreventsGraphDomination(t *testing.T) {
	var inFlight atomic.Int32
	var maxInFlight atomic.Int32
	recordConcurrency := func() {
		cur := inFlight.Add(1)
		for {
			prev := maxInFlight.Load()
			if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
				break
			}
		}
		time.Sleep(25 * time.Millisecond)
		inFlight.Add(-1)
	}

	vectors := stubVectorStore{
		searchFn: func(_ context.Context, req KnowledgeVectorSearchRequest) ([]KnowledgeVectorHit, error) {
			recordConcurrency()
			switch req.Namespace {
			case KnowledgeVectorNamespaceChunk:
				return []KnowledgeVectorHit{
					{Key: "chunk:101", ChunkID: 101, Score: 0.92},
					{Key: "chunk:102", ChunkID: 102, Score: 0.85},
				}, nil
			case KnowledgeVectorNamespaceMedia:
				return nil, nil
			case KnowledgeVectorNamespaceEntity:
				return []KnowledgeVectorHit{{Key: "ent:policy", Score: 0.88, TokenCount: 10}}, nil
			case KnowledgeVectorNamespaceRelation:
				return []KnowledgeVectorHit{{Key: "rel:issued_by", Score: 0.81, TokenCount: 10}}, nil
			default:
				return nil, nil
			}
		},
	}
	lexical := stubLexicalStore{
		searchFn: func(_ context.Context, _ KnowledgeLexicalSearchRequest) ([]KnowledgeVectorHit, error) {
			recordConcurrency()
			return []KnowledgeVectorHit{
				{Key: "chunk:101", ChunkID: 101, Score: 0.95},
				{Key: "chunk:103", ChunkID: 103, Score: 0.72},
			}, nil
		},
	}
	graph := stubGraphStore{
		expandFn: func(_ context.Context, req KnowledgeGraphSearchRequest) ([]KnowledgeGraphHit, error) {
			if len(req.EntityKeys) != 1 || len(req.RelationKeys) != 1 {
				t.Errorf("expected entity & relation keys from parallel vector search, got %v %v", req.EntityKeys, req.RelationKeys)
			}
			// 模拟 Neo4j 返回远大于 1 的无界图谱高分，验证 RRF 融合后不会碾压多路命中的向量/词法结果。
			return []KnowledgeGraphHit{
				{Key: "graph:1", EvidenceChunkIDs: []int64{201}, Score: 42.5},
			}, nil
		},
	}
	chunks := stubChunkStore{
		getFn: func(_ context.Context, _, _ int64, ids []int64, _ map[string]any) ([]*external.RetrievedChunk, error) {
			out := make([]*external.RetrievedChunk, 0, len(ids))
			for _, id := range ids {
				out = append(out, &external.RetrievedChunk{
					ID:         id,
					Content:    "content",
					TokenCount: 20,
					Metadata:   map[string]string{},
				})
			}
			return out, nil
		},
	}

	retriever := NewHybridKnowledgeRetriever(vectors, graph, chunks, nil, WithKnowledgeLexicalStore(lexical))
	results, err := retriever.Retrieve(context.Background(), external.KnowledgeSearchRequest{
		TenantID:    1,
		KnowledgeID: 10,
		Query:       "国发〔2024〕12号",
		Config: external.KnowledgeSearchConfig{
			QueryMode: "hybrid",
			ChunkTopK: 5,
		},
	})
	if err != nil {
		t.Fatalf("Retrieve failed: %v", err)
	}
	if maxInFlight.Load() < 3 {
		t.Fatalf("expected parallel recall across channels (maxInFlight >= 3), got %d", maxInFlight.Load())
	}
	if len(results) != 4 {
		t.Fatalf("expected 4 fused chunks, got %d", len(results))
	}
	// chunk 101 同时命中 text vector 和 lexical 第 1 名，应排在首位，不被 graph 42.5 分的 chunk 201 碾压。
	if results[0].ID != 101 {
		t.Fatalf("expected chunk 101 to rank first after RRF fusion, got chunk %d (score=%f)", results[0].ID, results[0].Score)
	}
	for _, r := range results {
		if r.Score <= 0 || r.Score > 1.0 {
			t.Fatalf("expected normalized RRF score in (0, 1], got %f for chunk %d", r.Score, r.ID)
		}
	}
}

func TestHybridRetrieveSkipsGraphWhenGraphStoreNil(t *testing.T) {
	var calledNamespaces sync.Map
	vectors := stubVectorStore{
		searchFn: func(_ context.Context, req KnowledgeVectorSearchRequest) ([]KnowledgeVectorHit, error) {
			calledNamespaces.Store(req.Namespace, true)
			if req.Namespace == KnowledgeVectorNamespaceChunk {
				return []KnowledgeVectorHit{{Key: "chunk:1", ChunkID: 1, Score: 0.9}}, nil
			}
			return nil, nil
		},
	}
	lexical := stubLexicalStore{
		searchFn: func(_ context.Context, _ KnowledgeLexicalSearchRequest) ([]KnowledgeVectorHit, error) {
			return []KnowledgeVectorHit{{Key: "chunk:2", ChunkID: 2, Score: 0.8}}, nil
		},
	}
	chunks := stubChunkStore{
		getFn: func(_ context.Context, _, _ int64, ids []int64, _ map[string]any) ([]*external.RetrievedChunk, error) {
			out := make([]*external.RetrievedChunk, 0, len(ids))
			for _, id := range ids {
				out = append(out, &external.RetrievedChunk{ID: id, Content: "chunk content", TokenCount: 10})
			}
			return out, nil
		},
	}

	retriever := NewHybridKnowledgeRetriever(vectors, nil, chunks, nil, WithKnowledgeLexicalStore(lexical))
	results, err := retriever.Retrieve(context.Background(), external.KnowledgeSearchRequest{
		TenantID:    1,
		KnowledgeID: 10,
		Query:       "HT-2026-089",
		Config: external.KnowledgeSearchConfig{
			QueryMode: "hybrid",
			ChunkTopK: 5,
		},
	})
	if err != nil {
		t.Fatalf("expected hybrid retrieve with nil graph store to succeed, got: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if _, ok := calledNamespaces.Load(KnowledgeVectorNamespaceEntity); ok {
		t.Fatalf("entity vector search should be skipped when graph store is nil")
	}
	if _, ok := calledNamespaces.Load(KnowledgeVectorNamespaceRelation); ok {
		t.Fatalf("relation vector search should be skipped when graph store is nil")
	}
}

func TestHybridRetrieveReranksChildContentThenRestoresParentAndArtifacts(t *testing.T) {
	longParent1 := "PARENT-1-FULL-CONTEXT: " + strings.Repeat("详细背景段落内容。", 80)
	longParent2 := "PARENT-2-FULL-CONTEXT: " + strings.Repeat("详细条款正文内容。", 80)
	shortChild1 := "子块1：一般背景介绍"
	shortChild2 := "子块2：HT-2026-089 核心审批条款"
	artifactsJSON := `[{"type":"image","object_key":"kb/10/fig1.png"}]`

	vectors := stubVectorStore{
		searchFn: func(_ context.Context, req KnowledgeVectorSearchRequest) ([]KnowledgeVectorHit, error) {
			if req.Namespace == KnowledgeVectorNamespaceChunk {
				return []KnowledgeVectorHit{
					{Key: "chunk:11", ChunkID: 11, Score: 0.90},
					{Key: "chunk:12", ChunkID: 12, Score: 0.80},
				}, nil
			}
			return nil, nil
		},
	}
	chunks := stubChunkStore{
		getFn: func(_ context.Context, _, _ int64, _ []int64, _ map[string]any) ([]*external.RetrievedChunk, error) {
			return []*external.RetrievedChunk{
				{
					ID:         11,
					Content:    longParent1,
					TokenCount: 200,
					Metadata: map[string]string{
						"parent_id":        "1001",
						"context_chunk_id": "1001",
						"child_content":    shortChild1,
						"item_title":       "文档A",
					},
				},
				{
					ID:         12,
					Content:    longParent2,
					TokenCount: 220,
					Metadata: map[string]string{
						"parent_id":        "1002",
						"context_chunk_id": "1002",
						"child_content":    shortChild2,
						"item_title":       "文档B",
						"artifacts":        artifactsJSON,
					},
				},
			}, nil
		},
	}

	var receivedContents []string
	reranker := stubReranker{
		rerankFn: func(_ context.Context, _ int64, _ string, input []*external.RetrievedChunk, _ string) ([]*external.RetrievedChunk, error) {
			for _, c := range input {
				receivedContents = append(receivedContents, c.Content)
			}
			// 反转顺序，将 chunk 12 排到第一位。
			return []*external.RetrievedChunk{
				{ID: 12, Content: input[1].Content, Score: 0.98},
				{ID: 11, Content: input[0].Content, Score: 0.65},
			}, nil
		},
	}

	retriever := NewHybridKnowledgeRetriever(vectors, nil, chunks, reranker)
	results, err := retriever.Retrieve(context.Background(), external.KnowledgeSearchRequest{
		TenantID:    1,
		KnowledgeID: 10,
		Query:       "HT-2026-089 核心审批条款",
		Config: external.KnowledgeSearchConfig{
			QueryMode:      "vector",
			ChunkTopK:      1,
			RerankEnabled:  true,
			RerankModelRef: "rerank-v1",
		},
	})
	if err != nil {
		t.Fatalf("Retrieve failed: %v", err)
	}
	if len(receivedContents) != 2 {
		t.Fatalf("expected reranker to receive 2 candidates, got %d", len(receivedContents))
	}
	if receivedContents[0] != shortChild1 || receivedContents[1] != shortChild2 {
		t.Fatalf("expected reranker to receive child_content, got %q and %q", receivedContents[0], receivedContents[1])
	}
	if len(results) != 1 {
		t.Fatalf("expected ChunkTopK=1 result after rerank, got %d", len(results))
	}
	if results[0].ID != 12 {
		t.Fatalf("expected reranked winner chunk 12, got %d", results[0].ID)
	}
	if results[0].Content != longParent2 {
		t.Fatalf("expected final result to restore full parent content, got %q", results[0].Content)
	}
	if results[0].Metadata["artifacts"] != artifactsJSON {
		t.Fatalf("expected artifacts metadata %s, got %q", artifactsJSON, results[0].Metadata["artifacts"])
	}
	if results[0].Metadata["item_title"] != "文档B" || results[0].Metadata["parent_id"] != "1002" {
		t.Fatalf("expected item_title and parent_id preserved, got %v", results[0].Metadata)
	}
}
