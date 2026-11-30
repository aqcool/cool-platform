package data

import (
	"context"
	stdsql "database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"log/slog"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser"
)

func TestSelectKnowledgeGraphBackend(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		want    string
		wantErr bool
	}{
		{name: "empty defaults to postgres", env: "", want: knowledgeGraphBackendPostgres},
		{name: "whitespace defaults to postgres", env: "   ", want: knowledgeGraphBackendPostgres},
		{name: "explicit postgres", env: "postgres", want: knowledgeGraphBackendPostgres},
		{name: "case insensitive postgres", env: "POSTGRES", want: knowledgeGraphBackendPostgres},
		{name: "explicit neo4j", env: "neo4j", want: knowledgeGraphBackendNeo4j},
		{name: "case insensitive neo4j", env: " Neo4j ", want: knowledgeGraphBackendNeo4j},
		{name: "unsupported backend", env: "redisgraph", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := selectKnowledgeGraphBackend(tc.env)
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
				t.Fatalf("selectKnowledgeGraphBackend(%q) = %q, want %q", tc.env, got, tc.want)
			}
		})
	}
}

func TestNewKnowledgeRuntime_DefaultsToPGWithoutNeo4jConfig(t *testing.T) {
	t.Setenv(knowledgeGraphBackendEnv, "")
	client, _ := newGuardedTestClient()
	dataLayer := &Data{db: client}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	knowledges := NewKnowledgeRepo(dataLayer)
	integrations := NewIntegrationRepo(dataLayer, logger)

	cfg := &conf.KnowledgeRuntime{
		Qdrant: &conf.KnowledgeQdrant{
			Endpoint: "http://127.0.0.1:6333",
		},
		Neo4j: nil, // 无 Neo4j 配置也必须能正常启动并默认选择 PG 图谱后端
	}
	rt, cleanup, err := NewKnowledgeRuntime(cfg, knowledges, integrations, &parser.Service{}, logger)
	if err != nil {
		t.Fatalf("NewKnowledgeRuntime without Neo4j config failed: %v", err)
	}
	defer cleanup()

	if _, ok := rt.graph.(*pgKnowledgeGraphStore); !ok {
		t.Fatalf("expected default graph backend to be *pgKnowledgeGraphStore, got %T", rt.graph)
	}
}

func TestShouldEnableOnlineVisualVerify(t *testing.T) {
	t.Setenv(enableOnlineVisualVerifyEnv, "")
	if shouldEnableOnlineVisualVerify() {
		t.Fatalf("expected online visual verify to be disabled by default")
	}

	t.Setenv(enableOnlineVisualVerifyEnv, "false")
	if shouldEnableOnlineVisualVerify() {
		t.Fatalf("expected online visual verify to be disabled when set to false")
	}

	t.Setenv(enableOnlineVisualVerifyEnv, "true")
	if !shouldEnableOnlineVisualVerify() {
		t.Fatalf("expected online visual verify to be enabled when set to true")
	}
}

func TestPGKnowledgeGraphScoreAndHitOrdering(t *testing.T) {
	relations := []*ent.KnowledgeGraphRelation{
		{
			Key:          "rel:a-b",
			SourceKey:    "ent:a",
			TargetKey:    "ent:b",
			RelationType: "DEPENDS_ON",
			TokenCount:   12,
			PriorWeight:  1.5,
		},
		{
			Key:          "rel:b-c",
			SourceKey:    "ent:b",
			TargetKey:    "ent:c",
			RelationType: "CALLS",
			TokenCount:   8,
			PriorWeight:  1.0,
		},
		{
			Key:          "rel:orphan",
			SourceKey:    "ent:x",
			TargetKey:    "ent:y",
			RelationType: "ORPHAN",
			TokenCount:   5,
			PriorWeight:  2.0,
		},
	}
	evidences := []*ent.KnowledgeGraphEvidence{
		{RelationKey: "rel:a-b", ChunkID: 101, Confidence: 0.8, Strength: 0.9},
		{RelationKey: "rel:a-b", ChunkID: 102, Confidence: 0.6, Strength: 0.7},
		{RelationKey: "rel:a-b", ChunkID: 101, Confidence: 1.0, Strength: 0.8}, // 同 chunk 重复贡献，ChunkID 应去重但 supportCount 计为 3
		{RelationKey: "rel:b-c", ChunkID: 201, Confidence: 0.9, Strength: 0.9},
	}

	hits := scoreAndBuildPGKnowledgeGraphHits(relations, evidences, 10)
	if len(hits) != 2 {
		t.Fatalf("expected 2 hits (orphan excluded), got %d", len(hits))
	}
	if hits[0].Key != "rel:a-b" {
		t.Fatalf("expected rel:a-b ranked first, got %q", hits[0].Key)
	}
	// rel:a-b: avgConfidence = (0.8+0.6+1.0)/3 = 0.8, avgStrength = (0.9+0.7+0.8)/3 = 0.8, supportCount = 3
	wantScoreAB := 1.5 * 0.8 * 0.8 * (1.0 + math.Log(3))
	if math.Abs(hits[0].Score-wantScoreAB) > 1e-9 {
		t.Fatalf("rel:a-b score = %.9f, want %.9f", hits[0].Score, wantScoreAB)
	}
	if !reflect.DeepEqual(hits[0].EvidenceChunkIDs, []int64{101, 102}) {
		t.Fatalf("rel:a-b EvidenceChunkIDs = %v, want [101 102]", hits[0].EvidenceChunkIDs)
	}
	if hits[0].Metadata["relation_type"] != "DEPENDS_ON" {
		t.Fatalf("rel:a-b relation_type = %q, want DEPENDS_ON", hits[0].Metadata["relation_type"])
	}

	// 验证 Limit 截断。
	limited := scoreAndBuildPGKnowledgeGraphHits(relations, evidences, 1)
	if len(limited) != 1 || limited[0].Key != "rel:a-b" {
		t.Fatalf("expected limit=1 to return [rel:a-b], got %+v", limited)
	}
}

func TestPGKnowledgeGraphOrphanCleanupCalculation(t *testing.T) {
	affected := []string{"rel:shared", "rel:orphan"}
	remainingEvidences := []*ent.KnowledgeGraphEvidence{
		{RelationKey: "rel:shared", ChunkID: 10, Confidence: 0.6, Strength: 0.5},
		{RelationKey: "rel:shared", ChunkID: 11, Confidence: 0.8, Strength: 0.9},
	}

	agg, orphanRels := aggregatePGSubgraphEvidence(affected, remainingEvidences)
	if !reflect.DeepEqual(orphanRels, []string{"rel:orphan"}) {
		t.Fatalf("orphan relations = %v, want [rel:orphan]", orphanRels)
	}
	sharedAgg, ok := agg["rel:shared"]
	if !ok {
		t.Fatalf("expected rel:shared to remain aggregated")
	}
	if math.Abs(sharedAgg.confidence-0.7) > 1e-9 || math.Abs(sharedAgg.strength-0.7) > 1e-9 {
		t.Fatalf("unexpected shared aggregate: %+v", sharedAgg)
	}

	// 清理孤立关系后，仅 rel:shared 存活，其端点 ent:a/ent:b 为活跃实体，ent:c 成为孤立实体会被删除。
	activeEntities := collectActiveEntityKeys([]*ent.KnowledgeGraphRelation{
		{Key: "rel:shared", SourceKey: "ent:a", TargetKey: "ent:b"},
	})
	if !reflect.DeepEqual(activeEntities, []string{"ent:a", "ent:b"}) {
		t.Fatalf("active entities = %v, want [ent:a ent:b]", activeEntities)
	}
}

// pgGraphExpandMockDriver 为 pgKnowledgeGraphStore.Expand 提供轻量级内存查询驱动，
// 验证 1 跳 / 2 跳扩展与跳数上限截断。
type pgGraphExpandMockDriver struct {
	relations []*ent.KnowledgeGraphRelation
	evidences []*ent.KnowledgeGraphEvidence
	relCalls  int
}

func (d *pgGraphExpandMockDriver) Dialect() string { return dialect.Postgres }
func (d *pgGraphExpandMockDriver) Close() error    { return nil }
func (d *pgGraphExpandMockDriver) Tx(context.Context) (dialect.Tx, error) {
	return nil, errors.New("tx not used")
}
func (d *pgGraphExpandMockDriver) Exec(context.Context, string, any, any) error { return nil }

func (d *pgGraphExpandMockDriver) Query(_ context.Context, query string, args, v any) error {
	rows, ok := v.(*entsql.Rows)
	if !ok {
		return nil
	}
	argSlice, _ := args.([]any)
	strArgs := make(map[string]struct{})
	for _, a := range argSlice {
		if s, ok := a.(string); ok {
			strArgs[s] = struct{}{}
		}
	}

	switch {
	case strings.Contains(query, `"knowledge_graph_relation"`):
		d.relCalls++
		matched := make([][]any, 0)
		now := time.Now()
		for _, rel := range d.relations {
			_, hitKey := strArgs[rel.Key]
			_, hitSrc := strArgs[rel.SourceKey]
			_, hitDst := strArgs[rel.TargetKey]
			if strings.Contains(query, `"key" IN`) && !hitKey {
				continue
			}
			if strings.Contains(query, `"source_key" IN`) && !hitSrc && !hitDst {
				continue
			}
			matched = append(matched, []any{
				rel.ID, now, now, rel.TenantID, rel.KnowledgeID,
				rel.Key, rel.SourceKey, rel.TargetKey, rel.RelationType,
				rel.Description, rel.TokenCount, rel.Confidence, rel.Strength,
				rel.PriorWeight, []byte(`{}`),
			})
		}
		rows.ColumnScanner = &sliceColumnScanner{
			cols: []string{
				"id", "created_at", "updated_at", "tenant_id", "knowledge_id",
				"key", "source_key", "target_key", "relation_type",
				"description", "token_count", "confidence", "strength",
				"prior_weight", "properties_json",
			},
			rows: matched,
		}
	case strings.Contains(query, `"knowledge_graph_evidence"`):
		matched := make([][]any, 0)
		now := time.Now()
		for _, ev := range d.evidences {
			if _, ok := strArgs[ev.RelationKey]; !ok {
				continue
			}
			matched = append(matched, []any{
				ev.ID, ev.TenantID, ev.KnowledgeID, ev.ItemID, ev.ChunkID,
				ev.RelationKey, ev.ContributionID, ev.Confidence, ev.Strength,
				ev.PriorWeight, now,
			})
		}
		rows.ColumnScanner = &sliceColumnScanner{
			cols: []string{
				"id", "tenant_id", "knowledge_id", "item_id", "chunk_id",
				"relation_key", "contribution_id", "confidence", "strength",
				"prior_weight", "created_at",
			},
			rows: matched,
		}
	default:
		rows.ColumnScanner = &emptyColumnScanner{}
	}
	return nil
}

type sliceColumnScanner struct {
	cols []string
	rows [][]any
	idx  int
}

func (s *sliceColumnScanner) Close() error                               { return nil }
func (s *sliceColumnScanner) ColumnTypes() ([]*stdsql.ColumnType, error) { return nil, nil }
func (s *sliceColumnScanner) Columns() ([]string, error)                 { return s.cols, nil }
func (s *sliceColumnScanner) Err() error                                 { return nil }
func (s *sliceColumnScanner) NextResultSet() bool                        { return false }
func (s *sliceColumnScanner) Next() bool {
	if s.idx >= len(s.rows) {
		return false
	}
	s.idx++
	return true
}
func (s *sliceColumnScanner) Scan(dest ...any) error {
	row := s.rows[s.idx-1]
	for i := range dest {
		if i >= len(row) {
			break
		}
		switch target := dest[i].(type) {
		case *stdsql.NullInt64:
			switch val := row[i].(type) {
			case int:
				*target = stdsql.NullInt64{Int64: int64(val), Valid: true}
			case int64:
				*target = stdsql.NullInt64{Int64: val, Valid: true}
			}
		case *stdsql.NullFloat64:
			if val, ok := row[i].(float64); ok {
				*target = stdsql.NullFloat64{Float64: val, Valid: true}
			}
		case *stdsql.NullString:
			if val, ok := row[i].(string); ok {
				*target = stdsql.NullString{String: val, Valid: true}
			}
		case *stdsql.NullTime:
			if val, ok := row[i].(time.Time); ok {
				*target = stdsql.NullTime{Time: val, Valid: true}
			}
		case *[]byte:
			if val, ok := row[i].([]byte); ok {
				*target = slices.Clone(val)
			}
		case driver.Valuer:
		default:
			rv := reflect.ValueOf(dest[i])
			if rv.Kind() == reflect.Ptr && row[i] != nil {
				val := reflect.ValueOf(row[i])
				if val.Type().AssignableTo(rv.Elem().Type()) {
					rv.Elem().Set(val)
				}
			}
		}
	}
	return nil
}

func TestPGKnowledgeGraphStore_ExpandOneAndTwoHops(t *testing.T) {
	// 图拓扑：A --(r1)--> B --(r2)--> C --(r3)--> D
	drv := &pgGraphExpandMockDriver{
		relations: []*ent.KnowledgeGraphRelation{
			{ID: 1, TenantID: 1, KnowledgeID: 10, Key: "r1", SourceKey: "A", TargetKey: "B", RelationType: "LINK", PriorWeight: 1.0, TokenCount: 5},
			{ID: 2, TenantID: 1, KnowledgeID: 10, Key: "r2", SourceKey: "B", TargetKey: "C", RelationType: "LINK", PriorWeight: 1.2, TokenCount: 6},
			{ID: 3, TenantID: 1, KnowledgeID: 10, Key: "r3", SourceKey: "C", TargetKey: "D", RelationType: "LINK", PriorWeight: 2.0, TokenCount: 7},
		},
		evidences: []*ent.KnowledgeGraphEvidence{
			{ID: 1, TenantID: 1, KnowledgeID: 10, ItemID: 1, ChunkID: 11, RelationKey: "r1", ContributionID: "c1", Confidence: 0.8, Strength: 0.8},
			{ID: 2, TenantID: 1, KnowledgeID: 10, ItemID: 1, ChunkID: 22, RelationKey: "r2", ContributionID: "c2", Confidence: 0.9, Strength: 0.9},
			{ID: 3, TenantID: 1, KnowledgeID: 10, ItemID: 1, ChunkID: 33, RelationKey: "r3", ContributionID: "c3", Confidence: 1.0, Strength: 1.0},
		},
	}
	client := ent.NewClient(ent.Driver(drv))
	store, err := newPGKnowledgeGraphStore(client)
	if err != nil {
		t.Fatalf("newPGKnowledgeGraphStore: %v", err)
	}

	// 1 跳扩展：从 A 出发只命中 r1。
	hits1, err := store.Expand(context.Background(), knowledgebiz.KnowledgeGraphSearchRequest{
		TenantID: 1, KnowledgeID: 10, EntityKeys: []string{"A"}, Hops: 1, Limit: 10,
	})
	if err != nil {
		t.Fatalf("Expand 1 hop failed: %v", err)
	}
	if len(hits1) != 1 || hits1[0].Key != "r1" {
		t.Fatalf("1-hop hits = %+v, want only r1", hits1)
	}

	// 请求 4 跳时应截断为上限 2 跳：从 A 出发命中 r1 与 r2，不触达第 3 跳的 r3。
	hits2, err := store.Expand(context.Background(), knowledgebiz.KnowledgeGraphSearchRequest{
		TenantID: 1, KnowledgeID: 10, EntityKeys: []string{"A"}, Hops: 4, Limit: 10,
	})
	if err != nil {
		t.Fatalf("Expand 2 hops failed: %v", err)
	}
	if len(hits2) != 2 {
		t.Fatalf("2-hop hits count = %d, want 2 (r2, r1), got %+v", len(hits2), hits2)
	}
	if hits2[0].Key != "r2" || hits2[1].Key != "r1" {
		t.Fatalf("2-hop ordered keys = [%s, %s], want [r2, r1]", hits2[0].Key, hits2[1].Key)
	}
}

func TestTenantGuard_KnowledgeGraphTables(t *testing.T) {
	client, drv := newGuardedTestClient()
	ctx := tenantUserCtx(1001, false)

	if _, err := client.KnowledgeGraphEntity.Query().All(ctx); err != nil {
		t.Fatalf("query knowledge_graph_entity: %v", err)
	}
	if _, err := client.KnowledgeGraphRelation.Query().All(ctx); err != nil {
		t.Fatalf("query knowledge_graph_relation: %v", err)
	}
	if _, err := client.KnowledgeGraphEvidence.Query().All(ctx); err != nil {
		t.Fatalf("query knowledge_graph_evidence: %v", err)
	}

	if len(drv.queries) != 3 {
		t.Fatalf("expected 3 queries, got %d", len(drv.queries))
	}
	for i, q := range drv.queries {
		if !strings.Contains(q.query, `"tenant_id" =`) {
			t.Fatalf("query %d missing tenant_id predicate: %s", i, q.query)
		}
		if !slices.Contains(q.args, any(int64(1001))) {
			t.Fatalf("query %d missing tenant_id arg 1001: %#v", i, q.args)
		}
	}
}
