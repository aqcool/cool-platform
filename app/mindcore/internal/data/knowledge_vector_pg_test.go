package data

import (
	"context"
	"encoding/json"
	"errors"
	knowledgeinfra "github.com/aqcool/cool-platform/app/mindcore/internal/infra/knowledge"
	"io"
	"log/slog"
	"math"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser"
)

type countingKnowledgeEmbeddingProvider struct {
	calls atomic.Int32
	delay time.Duration
}

func (p *countingKnowledgeEmbeddingProvider) Embed(_ context.Context, _, _ int64, _ string) (knowledgeinfra.Embedding, error) {
	p.calls.Add(1)
	if p.delay > 0 {
		time.Sleep(p.delay)
	}
	return knowledgeinfra.Embedding{
		CapabilityID: 9,
		Vector:       []float64{0.1, 0.2, 0.3},
	}, nil
}

func TestSelectKnowledgeVectorBackend(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		want    string
		wantErr bool
	}{
		{name: "empty defaults to postgres", env: "", want: knowledgeVectorBackendPostgres},
		{name: "whitespace defaults to postgres", env: "   ", want: knowledgeVectorBackendPostgres},
		{name: "explicit postgres", env: "postgres", want: knowledgeVectorBackendPostgres},
		{name: "case insensitive postgres", env: "POSTGRES", want: knowledgeVectorBackendPostgres},
		{name: "explicit qdrant", env: "qdrant", want: knowledgeVectorBackendQdrant},
		{name: "case insensitive qdrant", env: " Qdrant ", want: knowledgeVectorBackendQdrant},
		{name: "unsupported backend", env: "milvus", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := selectKnowledgeVectorBackend(tc.env)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for env %q, got nil", tc.env)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for env %q: %v", tc.env, err)
			}
			if got != tc.want {
				t.Fatalf("selectKnowledgeVectorBackend(%q) = %q, want %q", tc.env, got, tc.want)
			}
		})
	}
}

func TestNewKnowledgeRuntime_PurePGWithoutQdrantAndNeo4j(t *testing.T) {
	t.Setenv(knowledgeVectorBackendEnv, "")
	t.Setenv(knowledgeGraphBackendEnv, "")

	client, _ := newGuardedTestClient()
	dataLayer := &Data{db: client}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	knowledges := NewKnowledgeRepo(dataLayer)
	integrations := NewIntegrationRepo(dataLayer, logger)

	for _, cfg := range []*conf.KnowledgeRuntime{nil, {Qdrant: nil, Neo4j: nil}} {
		rt, cleanup, err := NewKnowledgeRuntime(cfg, knowledges, integrations, &parser.Service{}, logger)
		if err != nil {
			t.Fatalf("NewKnowledgeRuntime with cfg=%+v failed: %v", cfg, err)
		}
		if _, ok := rt.vectors.(*pgKnowledgeVectorStore); !ok {
			cleanup()
			t.Fatalf("expected default vector backend to be *pgKnowledgeVectorStore, got %T", rt.vectors)
		}
		if _, ok := rt.graph.(*pgKnowledgeGraphStore); !ok {
			cleanup()
			t.Fatalf("expected default graph backend to be *pgKnowledgeGraphStore, got %T", rt.graph)
		}
		cleanup()
	}
}

func TestNewKnowledgeRuntime_ExplicitQdrantBackend(t *testing.T) {
	t.Setenv(knowledgeVectorBackendEnv, "qdrant")
	t.Setenv(knowledgeGraphBackendEnv, "postgres")

	client, _ := newGuardedTestClient()
	dataLayer := &Data{db: client}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	knowledges := NewKnowledgeRepo(dataLayer)
	integrations := NewIntegrationRepo(dataLayer, logger)

	if _, _, err := NewKnowledgeRuntime(&conf.KnowledgeRuntime{Qdrant: nil}, knowledges, integrations, &parser.Service{}, logger); err == nil {
		t.Fatalf("expected error when KNOWLEDGE_VECTOR_BACKEND=qdrant without cfg.Qdrant")
	}

	rt, cleanup, err := NewKnowledgeRuntime(&conf.KnowledgeRuntime{
		Qdrant: &conf.KnowledgeQdrant{Endpoint: "http://127.0.0.1:6333"},
	}, knowledges, integrations, &parser.Service{}, logger)
	if err != nil {
		t.Fatalf("NewKnowledgeRuntime with explicit qdrant failed: %v", err)
	}
	defer cleanup()

	if _, ok := rt.vectors.(*knowledgeinfra.QdrantVectorStore); !ok {
		t.Fatalf("expected *knowledgeinfra.QdrantVectorStore when KNOWLEDGE_VECTOR_BACKEND=qdrant, got %T", rt.vectors)
	}
}

func TestCosineSimilarity(t *testing.T) {
	if got := cosineSimilarity([]float32{1, 2, 3}, []float32{1, 2, 3}); math.Abs(got-1.0) > 1e-6 {
		t.Fatalf("identical vectors cosine = %f, want 1.0", got)
	}
	if got := cosineSimilarity([]float32{1, 0}, []float32{0, 1}); math.Abs(got) > 1e-6 {
		t.Fatalf("orthogonal vectors cosine = %f, want 0.0", got)
	}
	if got := cosineSimilarity([]float32{1, 0}, []float32{-1, 0}); math.Abs(got+1.0) > 1e-6 {
		t.Fatalf("opposite vectors cosine = %f, want -1.0", got)
	}
	if got := cosineSimilarity([]float32{1, 2}, []float32{1}); got != 0 {
		t.Fatalf("dimension mismatch cosine = %f, want 0", got)
	}
	if got := cosineSimilarity([]float32{0, 0}, []float32{1, 2}); got != 0 {
		t.Fatalf("zero-norm vector cosine = %f, want 0", got)
	}
	if got := cosineSimilarity(nil, nil); got != 0 {
		t.Fatalf("empty vectors cosine = %f, want 0", got)
	}
}

func TestMatchesKnowledgeMetadataFilter(t *testing.T) {
	metadata := map[string]any{
		"source_type": "pdf",
		"page":        float64(3),
		"verified":    true,
		"tag":         "policy",
	}

	if !matchesKnowledgeMetadataFilter(metadata, nil) {
		t.Fatalf("empty filter should match")
	}
	if !matchesKnowledgeMetadataFilter(metadata, map[string]any{"source_type": "pdf", "page": int64(3), "verified": true}) {
		t.Fatalf("matching string/numeric/bool filter should pass")
	}
	if !matchesKnowledgeMetadataFilter(metadata, map[string]any{"page": json.Number("3")}) {
		t.Fatalf("json.Number matching float64 metadata should pass")
	}
	if matchesKnowledgeMetadataFilter(metadata, map[string]any{"source_type": "docx"}) {
		t.Fatalf("mismatched value should fail")
	}
	if matchesKnowledgeMetadataFilter(metadata, map[string]any{"missing_key": "x"}) {
		t.Fatalf("missing key should fail")
	}
	if matchesKnowledgeMetadataFilter(nil, map[string]any{"source_type": "pdf"}) {
		t.Fatalf("nil metadata should fail non-empty filter")
	}
}

type pgVectorSearchMockDriver struct {
	points []*ent.KnowledgeVectorPoint
}

func (d *pgVectorSearchMockDriver) Dialect() string { return dialect.Postgres }
func (d *pgVectorSearchMockDriver) Close() error    { return nil }
func (d *pgVectorSearchMockDriver) Tx(context.Context) (dialect.Tx, error) {
	return nil, errors.New("tx not used")
}
func (d *pgVectorSearchMockDriver) Exec(context.Context, string, any, any) error { return nil }

func (d *pgVectorSearchMockDriver) Query(_ context.Context, query string, args, v any) error {
	rows, ok := v.(*entsql.Rows)
	if !ok {
		return nil
	}
	if !strings.Contains(query, `"knowledge_vector_point"`) {
		rows.ColumnScanner = &emptyColumnScanner{}
		return nil
	}
	argSlice, _ := args.([]any)
	nsFilter := ""
	for _, a := range argSlice {
		if s, ok := a.(string); ok {
			nsFilter = s
		}
	}
	now := time.Now()
	matched := make([][]any, 0, len(d.points))
	for _, pt := range d.points {
		if nsFilter != "" && pt.Namespace != nsFilter {
			continue
		}
		metaBytes, _ := json.Marshal(pt.MetadataJSON)
		embBytes, _ := json.Marshal(pt.Embedding)
		matched = append(matched, []any{
			pt.ID, now, now, pt.TenantID, pt.KnowledgeID,
			pt.CapabilityID, pt.Namespace, pt.PointKey,
			pt.ChunkID, pt.ItemID, pt.TokenCount,
			metaBytes, embBytes,
		})
	}
	rows.ColumnScanner = &sliceColumnScanner{
		cols: []string{
			"id", "created_at", "updated_at", "tenant_id", "knowledge_id",
			"capability_id", "namespace", "point_key",
			"chunk_id", "item_id", "token_count",
			"metadata_json", "embedding",
		},
		rows: matched,
	}
	return nil
}

func TestPGKnowledgeVectorStore_SearchFilterRankingAndSingleflightCache(t *testing.T) {
	drv := &pgVectorSearchMockDriver{
		points: []*ent.KnowledgeVectorPoint{
			{
				ID: 1, TenantID: 1, KnowledgeID: 10, CapabilityID: 9,
				Namespace: string(knowledgebiz.KnowledgeVectorNamespaceChunk), PointKey: "chunk:1",
				ChunkID: 1, ItemID: 100, TokenCount: 20,
				MetadataJSON: map[string]any{"category": "policy"},
				Embedding:    []float32{0.1, 0.2, 0.3}, // 与 query [0.1, 0.2, 0.3] 余弦相似度 = 1.0
			},
			{
				ID: 2, TenantID: 1, KnowledgeID: 10, CapabilityID: 9,
				Namespace: string(knowledgebiz.KnowledgeVectorNamespaceChunk), PointKey: "chunk:2",
				ChunkID: 2, ItemID: 100, TokenCount: 15,
				MetadataJSON: map[string]any{"category": "policy"},
				Embedding:    []float32{0.1, 0.15, 0.2}, // 次高相似度
			},
			{
				ID: 3, TenantID: 1, KnowledgeID: 10, CapabilityID: 9,
				Namespace: string(knowledgebiz.KnowledgeVectorNamespaceChunk), PointKey: "chunk:3",
				ChunkID: 3, ItemID: 100, TokenCount: 10,
				MetadataJSON: map[string]any{"category": "other"},
				Embedding:    []float32{0.1, 0.2, 0.3}, // 应被 MetadataFilter 过滤
			},
			{
				ID: 4, TenantID: 1, KnowledgeID: 10, CapabilityID: 9,
				Namespace: string(knowledgebiz.KnowledgeVectorNamespaceChunk), PointKey: "chunk:4",
				ChunkID: 4, ItemID: 100, TokenCount: 10,
				MetadataJSON: map[string]any{"category": "policy"},
				Embedding:    []float32{-0.1, -0.2, -0.3}, // 负相似度，应被 ScoreThreshold 过滤
			},
			{
				ID: 5, TenantID: 1, KnowledgeID: 10, CapabilityID: 9,
				Namespace: string(knowledgebiz.KnowledgeVectorNamespaceEntity), PointKey: "ent:approval",
				ChunkID: 1, ItemID: 100, TokenCount: 8,
				MetadataJSON: map[string]any{"entity_type": "process"},
				Embedding:    []float32{0.1, 0.2, 0.3},
			},
			{
				ID: 6, TenantID: 1, KnowledgeID: 10, CapabilityID: 9,
				Namespace: string(knowledgebiz.KnowledgeVectorNamespaceRelation), PointKey: "rel:approves",
				ChunkID: 1, ItemID: 100, TokenCount: 9,
				MetadataJSON: map[string]any{"relation_type": "APPROVES"},
				Embedding:    []float32{0.1, 0.2, 0.3},
			},
		},
	}
	client := ent.NewClient(ent.Driver(drv))
	embedder := &countingKnowledgeEmbeddingProvider{delay: 40 * time.Millisecond}
	store, err := newPGKnowledgeVectorStore(client, embedder)
	if err != nil {
		t.Fatalf("newPGKnowledgeVectorStore: %v", err)
	}
	store.queryEmbedTTL = 2 * time.Second

	// 并发执行 chunk/entity/relation 三路检索，验证 singleflight 合并为 1 次 Embed 调用。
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
			hits, searchErr := store.Search(context.Background(), knowledgebiz.KnowledgeVectorSearchRequest{
				TenantID:       1,
				KnowledgeID:    10,
				Namespace:      namespace,
				Query:          "审批流程规范",
				Limit:          5,
				ScoreThreshold: 0.5,
			})
			if searchErr != nil {
				errs <- searchErr
				return
			}
			if len(hits) == 0 {
				t.Errorf("expected hits for namespace %s, got 0", namespace)
			}
		}(ns)
	}
	wg.Wait()
	close(errs)
	for searchErr := range errs {
		t.Fatalf("concurrent PG Search failed: %v", searchErr)
	}
	if got := embedder.calls.Load(); got != 1 {
		t.Fatalf("expected 3 concurrent PG Searches to call Embed once via singleflight, got %d", got)
	}

	// 验证 MetadataFilter、ScoreThreshold、排序与 TTL 缓存命中。
	hits, err := store.Search(context.Background(), knowledgebiz.KnowledgeVectorSearchRequest{
		TenantID:       1,
		KnowledgeID:    10,
		Namespace:      knowledgebiz.KnowledgeVectorNamespaceChunk,
		Query:          "审批流程规范",
		Limit:          10,
		ScoreThreshold: 0.5,
		MetadataFilter: map[string]any{"category": "policy"},
	})
	if err != nil {
		t.Fatalf("filtered PG Search failed: %v", err)
	}
	if len(hits) != 2 {
		t.Fatalf("expected 2 filtered hits, got %d (%+v)", len(hits), hits)
	}
	if hits[0].Key != "chunk:1" || hits[1].Key != "chunk:2" {
		t.Fatalf("unexpected hit ordering: %+v", hits)
	}
	if got := embedder.calls.Load(); got != 1 {
		t.Fatalf("expected TTL cache hit to keep Embed count at 1, got %d", got)
	}

	// 验证 Limit 截断。
	limited, err := store.Search(context.Background(), knowledgebiz.KnowledgeVectorSearchRequest{
		TenantID:       1,
		KnowledgeID:    10,
		Namespace:      knowledgebiz.KnowledgeVectorNamespaceChunk,
		Query:          "审批流程规范",
		Limit:          1,
		ScoreThreshold: 0.5,
		MetadataFilter: map[string]any{"category": "policy"},
	})
	if err != nil {
		t.Fatalf("limited PG Search failed: %v", err)
	}
	if len(limited) != 1 || limited[0].Key != "chunk:1" {
		t.Fatalf("expected limit=1 to return [chunk:1], got %+v", limited)
	}
}

func TestTenantGuard_KnowledgeVectorPointTable(t *testing.T) {
	client, drv := newGuardedTestClient()
	ctx := tenantUserCtx(2002, false)

	if _, err := client.KnowledgeVectorPoint.Query().All(ctx); err != nil {
		t.Fatalf("query knowledge_vector_point: %v", err)
	}
	if len(drv.queries) != 1 {
		t.Fatalf("expected 1 query, got %d", len(drv.queries))
	}
	if !strings.Contains(drv.queries[0].query, `"tenant_id" =`) {
		t.Fatalf("query missing tenant_id predicate: %s", drv.queries[0].query)
	}
	if !slices.Contains(drv.queries[0].args, any(int64(2002))) {
		t.Fatalf("query missing tenant_id arg 2002: %#v", drv.queries[0].args)
	}
}

func TestExtractAndScoreKnowledgeLexicalTerms(t *testing.T) {
	exact, terms := extractKnowledgeLexicalTerms("国发〔2024〕12号 合同 HT-2026-089")
	if exact != "国发〔2024〕12号 合同 HT-2026-089" {
		t.Fatalf("unexpected exact term: %q", exact)
	}
	if len(terms) < 3 {
		t.Fatalf("expected extracted terms for document codes, got %v", terms)
	}
	exactScore := scoreKnowledgeLexicalMatch("依据 国发〔2024〕12号 合同 HT-2026-089 执行", exact, terms)
	partialScore := scoreKnowledgeLexicalMatch("仅提及 HT-2026-089 的说明", exact, terms)
	missScore := scoreKnowledgeLexicalMatch("完全无关的文档段落", exact, terms)
	if exactScore <= partialScore || partialScore <= 0 || missScore != 0 {
		t.Fatalf("unexpected lexical scores: exact=%f partial=%f miss=%f", exactScore, partialScore, missScore)
	}
}

func TestPGVectorDDLAndQueryBuilders(t *testing.T) {
	if got := formatPGVectorLiteral([]float32{0.5, -0.25, 1}); got != "[0.5,-0.25,1]" {
		t.Fatalf("unexpected pgvector literal: %q", got)
	}

	ddl1536, ok := buildPGVectorHNSWIndexSQL(7, 1536)
	if !ok || !strings.Contains(ddl1536, "vector(1536)") || !strings.Contains(ddl1536, "vector_cosine_ops") || !strings.Contains(ddl1536, "WHERE capability_id = 7") {
		t.Fatalf("unexpected float32 HNSW DDL: ok=%v ddl=%s", ok, ddl1536)
	}

	ddl3072, ok := buildPGVectorHNSWIndexSQL(9, 3072)
	if !ok || !strings.Contains(ddl3072, "halfvec(3072)") || !strings.Contains(ddl3072, "halfvec_cosine_ops") {
		t.Fatalf("unexpected halfvec HNSW DDL for >2000 dims: ok=%v ddl=%s", ok, ddl3072)
	}

	if _, ok := buildPGVectorHNSWIndexSQL(9, 5000); ok {
		t.Fatalf("expected HNSW DDL to be skipped for dims > 4000")
	}

	sql1536 := buildPGVectorSearchSQL(1536)
	if !strings.Contains(sql1536, "embedding_vec::vector(1536)") || !strings.Contains(sql1536, "<=>") {
		t.Fatalf("unexpected pgvector search SQL for 1536 dims: %s", sql1536)
	}

	sql3072 := buildPGVectorSearchSQL(3072)
	if !strings.Contains(sql3072, "embedding_vec::halfvec(3072)") || !strings.Contains(sql3072, "<=>") {
		t.Fatalf("unexpected pgvector search SQL for 3072 dims: %s", sql3072)
	}
}

func TestArchivalLexicalTokenizationAndBM25Ranking(t *testing.T) {
	exact, terms := extractKnowledgeLexicalTerms("2023年财务报销规定")
	if exact != "2023年财务报销规定" {
		t.Fatalf("unexpected exact query: %q", exact)
	}
	if !slices.Contains(terms, "2023") || !slices.Contains(terms, "财务报销规定") {
		t.Fatalf("expected mixed year + CJK terms, got %v", terms)
	}

	// 验证 BM25 的 IDF 区分度：稀有档案编号命中应明显高于仅命中高频通用词的文档。
	docs := []string{
		"公司 规定 通知 通用管理制度说明",
		"公司 规定 通知 通用管理制度补充",
		"公司 规定 通知 通用管理制度附录",
		"公司 档案 编号 HT-2026-089 专项合同归档说明",
		"公司 规定 依据 HT-2026-089 合同执行，精确匹配",
	}
	qExact, qTerms := extractKnowledgeLexicalTerms("规定 HT-2026-089")
	scores := scoreKnowledgeLexicalBM25Batch(docs, qExact, qTerms)

	if scores[3] <= scores[0] || scores[3] <= scores[1] || scores[3] <= scores[2] {
		t.Fatalf("expected rare code HT-2026-089 hit (%.4f) to outrank common-word docs (%.4f, %.4f, %.4f)", scores[3], scores[0], scores[1], scores[2])
	}
	if scores[4] <= scores[3] {
		t.Fatalf("expected dual-term hit (%.4f) to outrank single-term hit (%.4f)", scores[4], scores[3])
	}
}

func TestBuildKnowledgeEmbeddingContent_ArchivalPrefix(t *testing.T) {
	item := &ent.KnowledgeItem{Title: "2023年财务报销管理办法.pdf"}
	got := buildKnowledgeEmbeddingContent(
		item,
		"同意按上述标准执行，特此批复。",
		map[string]any{"page": 4},
		map[string]any{"section_path": "第三章 差旅费"},
	)
	want := "[档案: 2023年财务报销管理办法.pdf | 章节: 第三章 差旅费 | 第4页]\n同意按上述标准执行，特此批复。"
	if got != want {
		t.Fatalf("unexpected archival embedding content:\ngot:  %q\nwant: %q", got, want)
	}

	// 幂等性：已有前缀时不重复叠加。
	if again := buildKnowledgeEmbeddingContent(item, got, map[string]any{"page": 4}, nil); again != got {
		t.Fatalf("expected idempotent archival prefix, got %q", again)
	}

	// 无元信息时保持原样。
	if plain := buildKnowledgeEmbeddingContent(nil, "纯文本片段", nil, nil); plain != "纯文本片段" {
		t.Fatalf("expected unchanged plain content, got %q", plain)
	}
}
