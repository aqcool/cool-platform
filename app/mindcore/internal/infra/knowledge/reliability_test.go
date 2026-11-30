package knowledge

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
)

func TestNeo4jEnsureSchemaRetriesAfterFailure(t *testing.T) {
	var attempts int
	var executed []string
	failOnSecondStatement := true

	store := &Neo4jGraphStore{
		schemaExec: func(_ context.Context, statement string) error {
			attempts++
			executed = append(executed, statement)
			if failOnSecondStatement && attempts == 2 {
				return errors.New("transient neo4j connection reset")
			}
			return nil
		},
	}

	if err := store.ensureSchema(context.Background()); err == nil {
		t.Fatalf("expected first ensureSchema call to fail")
	}
	if store.schemaReady {
		t.Fatalf("expected schemaReady to remain false after failure")
	}

	failOnSecondStatement = false
	beforeRetry := attempts
	if err := store.ensureSchema(context.Background()); err != nil {
		t.Fatalf("expected second ensureSchema call to succeed, got: %v", err)
	}
	if !store.schemaReady {
		t.Fatalf("expected schemaReady to be true after retry succeeds")
	}
	if attempts-beforeRetry != 4 {
		t.Fatalf("expected 4 schema statements executed on retry, got %d", attempts-beforeRetry)
	}

	afterSuccess := attempts
	if err := store.ensureSchema(context.Background()); err != nil {
		t.Fatalf("expected cached ensureSchema call to succeed, got: %v", err)
	}
	if attempts != afterSuccess {
		t.Fatalf("expected no further schema statements after ready, got %d extra calls", attempts-afterSuccess)
	}
}

func TestSplitQdrantPointBatches(t *testing.T) {
	if batches := splitQdrantPointBatches(nil, 100); len(batches) != 0 {
		t.Fatalf("expected 0 batches for empty input, got %d", len(batches))
	}

	points := make([]qdrantPreparedPoint, 205)
	for i := range points {
		points[i] = qdrantPreparedPoint{ID: "id"}
	}
	batches := splitQdrantPointBatches(points, qdrantUpsertBatchSize)
	if len(batches) != 3 {
		t.Fatalf("expected 3 batches for 205 points, got %d", len(batches))
	}
	wantSizes := []int{100, 100, 5}
	for i, want := range wantSizes {
		if len(batches[i]) != want {
			t.Fatalf("batch %d size = %d, want %d", i, len(batches[i]), want)
		}
	}
}

type stubKnowledgeEmbeddingProvider struct {
	capabilityID int64
	vector       []float64
}

func (s stubKnowledgeEmbeddingProvider) Embed(_ context.Context, _, _ int64, _ string) (Embedding, error) {
	return Embedding{CapabilityID: s.capabilityID, Vector: s.vector}, nil
}

func TestQdrantEnsureCollectionIndexesAndBatchedUpsert(t *testing.T) {
	var (
		mu             sync.Mutex
		collectionMade bool
		indexedFields  []string
		batchSizes     []int
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/collections/test_kb_7":
			if !collectionMade {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"status":"not found"}`))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/collections/test_kb_7":
			collectionMade = true
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"result":true}`))
		case r.Method == http.MethodPut && r.URL.Path == "/collections/test_kb_7/index":
			var body struct {
				FieldName   string `json:"field_name"`
				FieldSchema string `json:"field_schema"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode index body: %v", err)
			}
			if body.FieldSchema != "integer" {
				t.Errorf("unexpected field_schema %q for %q", body.FieldSchema, body.FieldName)
			}
			indexedFields = append(indexedFields, body.FieldName)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"result":{"status":"completed"}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/collections/test_kb_7/points":
			var body struct {
				Points []qdrantPreparedPoint `json:"points"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode upsert body: %v", err)
			}
			batchSizes = append(batchSizes, len(body.Points))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"result":{"status":"completed"}}`))
		default:
			t.Errorf("unexpected qdrant request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	store := &QdrantVectorStore{
		endpoint:         server.URL,
		collectionPrefix: "test_kb",
		httpClient:       server.Client(),
		embeddings:       stubKnowledgeEmbeddingProvider{capabilityID: 7, vector: []float64{0.1, 0.2, 0.3}},
	}

	points := make([]VectorPoint, 205)
	for i := range points {
		points[i] = VectorPoint{
			Namespace: knowledgebiz.KnowledgeVectorNamespaceChunk,
			Key:       "chunk:" + string(rune('a'+(i%26))),
			IDSeed:    "seed-" + strings.Repeat("x", 1) + string(rune('0'+(i%10))),
			ChunkID:   int64(i + 1),
			ItemID:    100,
			Text:      "sample text",
		}
	}

	if err := store.Upsert(context.Background(), 1, 2, points); err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}

	if len(indexedFields) != 2 || indexedFields[0] != "tenant_id" || indexedFields[1] != "knowledge_id" {
		t.Fatalf("expected payload indexes [tenant_id knowledge_id], got %v", indexedFields)
	}
	wantBatches := []int{100, 100, 5}
	if len(batchSizes) != len(wantBatches) {
		t.Fatalf("expected %d upsert batches, got %v", len(wantBatches), batchSizes)
	}
	for i, want := range wantBatches {
		if batchSizes[i] != want {
			t.Fatalf("upsert batch %d = %d, want %d", i, batchSizes[i], want)
		}
	}
}
