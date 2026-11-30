package knowledge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"
)

var qdrantCollectionPrefixPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)

const (
	maxQdrantKnowledgeVectorCandidateLimit = 800
	qdrantUpsertBatchSize                  = 100
	DefaultQueryEmbeddingCacheTTL          = 5 * time.Second
	MaxQueryEmbeddingCacheEntries          = 256
)

type Embedding struct {
	Vector       []float64
	CapabilityID int64
}

type EmbeddingProvider interface {
	Embed(context.Context, int64, int64, string) (Embedding, error)
}

type MediaQueryEmbeddingProvider interface {
	EmbedKnowledgeText(context.Context, int64, int64, string) (MediaEmbedding, error)
}

type VectorPoint struct {
	Namespace  knowledgebiz.KnowledgeVectorNamespace
	Key        string
	IDSeed     string
	ChunkID    int64
	ItemID     int64
	Text       string
	TokenCount int
	Metadata   map[string]any
}

type MediaVectorPoint struct {
	IDSeed       string
	ChunkID      int64
	ItemID       int64
	Modality     string
	Vector       []float64
	CapabilityID int64
	TokenCount   int
	Metadata     map[string]any
}

type IndexScope struct {
	TenantID    int64
	KnowledgeID int64
	ItemID      int64
	ChunkID     int64
	Namespace   knowledgebiz.KnowledgeVectorNamespace
}

type qdrantPreparedPoint struct {
	ID      string         `json:"id"`
	Vector  []float64      `json:"vector"`
	Payload map[string]any `json:"payload"`
}

var knowledgeQdrantPointNamespace = uuid.MustParse("825a88ab-5bc2-4fc0-b8d5-31cf6bc0a13e")

type QueryEmbeddingCacheKey struct {
	TenantID    int64
	KnowledgeID int64
	Query       string
}

type CachedQueryEmbedding struct {
	Embedding Embedding
	ExpiresAt time.Time
}

type QdrantVectorStore struct {
	endpoint         string
	apiKey           string
	collectionPrefix string
	httpClient       *http.Client
	embeddings       EmbeddingProvider
	mediaEmbeddings  MediaQueryEmbeddingProvider

	// 同一查询在 chunk/entity/relation 并发检索间通过 singleflight 与短 TTL 缓存共享 Query Embedding，
	// 消除单次 Hybrid Retrieve 的重复 HTTP Embedding 调用。
	queryEmbedGroup singleflight.Group
	queryEmbedMu    sync.RWMutex
	queryEmbedCache map[QueryEmbeddingCacheKey]CachedQueryEmbedding
	queryEmbedTTL   time.Duration
}

func NewQdrantVectorStore(cfg *conf.KnowledgeQdrant, embeddings EmbeddingProvider, mediaEmbeddings ...MediaQueryEmbeddingProvider) (*QdrantVectorStore, error) {
	if cfg == nil {
		return nil, fmt.Errorf("knowledge qdrant configuration is required")
	}
	endpoint := strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("knowledge qdrant endpoint must be an http(s) URL")
	}
	prefix := strings.TrimSpace(cfg.CollectionPrefix)
	if prefix == "" {
		prefix = "mindcore_knowledge"
	}
	if !qdrantCollectionPrefixPattern.MatchString(prefix) {
		return nil, fmt.Errorf("knowledge qdrant collection_prefix is invalid")
	}
	if embeddings == nil {
		return nil, fmt.Errorf("knowledge embedding provider is required")
	}
	timeout := knowledgeRuntimeTimeout(cfg.TimeoutSeconds)
	apiKey := strings.TrimSpace(os.Getenv("QDRANT_API_KEY"))
	if apiKey == "" {
		apiKey = strings.TrimSpace(cfg.APIKey)
	}
	store := &QdrantVectorStore{
		endpoint: endpoint, apiKey: apiKey, collectionPrefix: prefix,
		httpClient: &http.Client{Timeout: timeout}, embeddings: embeddings,
	}
	if len(mediaEmbeddings) > 0 {
		store.mediaEmbeddings = mediaEmbeddings[0]
	}
	return store, nil
}

func (s *QdrantVectorStore) Search(ctx context.Context, req knowledgebiz.KnowledgeVectorSearchRequest) ([]knowledgebiz.KnowledgeVectorHit, error) {
	if req.TenantID <= 0 || req.KnowledgeID <= 0 {
		return nil, fmt.Errorf("qdrant knowledge search requires tenant_id and knowledge_id")
	}
	if strings.TrimSpace(req.Query) == "" {
		return nil, fmt.Errorf("qdrant knowledge search query is empty")
	}
	if req.Limit < 1 || req.Limit > maxQdrantKnowledgeVectorCandidateLimit {
		return nil, fmt.Errorf("qdrant knowledge search limit must be between 1 and %d", maxQdrantKnowledgeVectorCandidateLimit)
	}
	switch req.Namespace {
	case knowledgebiz.KnowledgeVectorNamespaceChunk, knowledgebiz.KnowledgeVectorNamespaceEntity, knowledgebiz.KnowledgeVectorNamespaceRelation, knowledgebiz.KnowledgeVectorNamespaceMedia:
	default:
		return nil, fmt.Errorf("unsupported knowledge vector namespace %q", req.Namespace)
	}
	embedding := Embedding{}
	mediaSearch := req.Namespace == knowledgebiz.KnowledgeVectorNamespaceMedia
	if mediaSearch {
		if s.mediaEmbeddings == nil {
			return []knowledgebiz.KnowledgeVectorHit{}, nil
		}
		mediaEmbedding, embedErr := s.mediaEmbeddings.EmbedKnowledgeText(ctx, req.TenantID, req.KnowledgeID, req.Query)
		if embedErr != nil {
			return nil, fmt.Errorf("embed media knowledge query: %w", embedErr)
		}
		if len(mediaEmbedding.Vector) == 0 || mediaEmbedding.CapabilityID <= 0 {
			return []knowledgebiz.KnowledgeVectorHit{}, nil
		}
		embedding = Embedding{Vector: mediaEmbedding.Vector, CapabilityID: mediaEmbedding.CapabilityID}
	} else {
		var embedErr error
		embedding, embedErr = s.embedQueryCached(ctx, req.TenantID, req.KnowledgeID, req.Query)
		if embedErr != nil {
			return nil, fmt.Errorf("embed knowledge query: %w", embedErr)
		}
	}
	if len(embedding.Vector) == 0 || embedding.CapabilityID <= 0 {
		return nil, fmt.Errorf("embedding provider returned an empty vector or capability id")
	}

	must := []map[string]any{
		qdrantMatchCondition("tenant_id", req.TenantID),
		qdrantMatchCondition("knowledge_id", req.KnowledgeID),
		qdrantMatchCondition("namespace", string(req.Namespace)),
	}
	filterKeys := make([]string, 0, len(req.MetadataFilter))
	for key := range req.MetadataFilter {
		filterKeys = append(filterKeys, key)
	}
	sort.Strings(filterKeys)
	for _, key := range filterKeys {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		must = append(must, qdrantMatchCondition("metadata."+key, req.MetadataFilter[key]))
	}
	body := map[string]any{
		"query":           embedding.Vector,
		"filter":          map[string]any{"must": must},
		"limit":           req.Limit,
		"score_threshold": req.ScoreThreshold,
		"with_payload":    true,
		"with_vector":     false,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	collection := s.collectionName(embedding.CapabilityID)
	if mediaSearch {
		collection = s.mediaCollectionName(embedding.CapabilityID)
	}
	requestURL := s.endpoint + "/collections/" + url.PathEscape(collection) + "/points/query"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, requestURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if s.apiKey != "" {
		httpReq.Header.Set("api-key", s.apiKey)
	}
	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("query qdrant: %w", err)
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotFound {
		return []knowledgebiz.KnowledgeVectorHit{}, nil
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("qdrant query failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(responseBody)))
	}
	return decodeQdrantKnowledgeHits(responseBody)
}

func (s *QdrantVectorStore) embedQueryCached(ctx context.Context, tenantID, knowledgeID int64, query string) (Embedding, error) {
	key := QueryEmbeddingCacheKey{
		TenantID:    tenantID,
		KnowledgeID: knowledgeID,
		Query:       query,
	}
	now := time.Now()
	if cached, ok := s.getCachedQueryEmbedding(key, now); ok {
		return cached, nil
	}
	flightKey := strconv.FormatInt(tenantID, 10) + ":" + strconv.FormatInt(knowledgeID, 10) + ":" + query
	value, err, _ := s.queryEmbedGroup.Do(flightKey, func() (any, error) {
		if cached, ok := s.getCachedQueryEmbedding(key, time.Now()); ok {
			return cached, nil
		}
		embedding, embedErr := s.embeddings.Embed(ctx, tenantID, knowledgeID, query)
		if embedErr != nil {
			return nil, embedErr
		}
		if len(embedding.Vector) > 0 && embedding.CapabilityID > 0 {
			s.putCachedQueryEmbedding(key, embedding)
		}
		return embedding, nil
	})
	if err != nil {
		return Embedding{}, err
	}
	embedding, _ := value.(Embedding)
	return embedding, nil
}

func (s *QdrantVectorStore) getCachedQueryEmbedding(key QueryEmbeddingCacheKey, now time.Time) (Embedding, bool) {
	s.queryEmbedMu.RLock()
	defer s.queryEmbedMu.RUnlock()
	if s.queryEmbedCache == nil {
		return Embedding{}, false
	}
	entry, ok := s.queryEmbedCache[key]
	if !ok || !now.Before(entry.ExpiresAt) {
		return Embedding{}, false
	}
	return entry.Embedding, true
}

func (s *QdrantVectorStore) putCachedQueryEmbedding(key QueryEmbeddingCacheKey, embedding Embedding) {
	ttl := s.queryEmbedTTL
	if ttl <= 0 {
		ttl = DefaultQueryEmbeddingCacheTTL
	}
	now := time.Now()
	s.queryEmbedMu.Lock()
	defer s.queryEmbedMu.Unlock()
	if s.queryEmbedCache == nil {
		s.queryEmbedCache = make(map[QueryEmbeddingCacheKey]CachedQueryEmbedding)
	}
	if len(s.queryEmbedCache) >= MaxQueryEmbeddingCacheEntries {
		for k, v := range s.queryEmbedCache {
			if !now.Before(v.ExpiresAt) {
				delete(s.queryEmbedCache, k)
			}
		}
		if len(s.queryEmbedCache) >= MaxQueryEmbeddingCacheEntries {
			s.queryEmbedCache = make(map[QueryEmbeddingCacheKey]CachedQueryEmbedding)
		}
	}
	s.queryEmbedCache[key] = CachedQueryEmbedding{
		Embedding: embedding,
		ExpiresAt: now.Add(ttl),
	}
}

// Upsert embeds and persists scoped knowledge points. Qdrant collections are
// partitioned by embedding capability because vector dimensions can differ
// between tenant Integration capabilities.
func (s *QdrantVectorStore) Upsert(
	ctx context.Context,
	tenantID, knowledgeID int64,
	points []VectorPoint,
) error {
	if tenantID <= 0 || knowledgeID <= 0 {
		return fmt.Errorf("qdrant knowledge upsert requires tenant_id and knowledge_id")
	}
	if len(points) == 0 {
		return nil
	}
	byCapability := make(map[int64][]qdrantPreparedPoint)
	for index, point := range points {
		if err := ValidateVectorPoint(point); err != nil {
			return fmt.Errorf("knowledge vector point %d: %w", index, err)
		}
		embedding, err := s.embeddings.Embed(ctx, tenantID, knowledgeID, point.Text)
		if err != nil {
			return fmt.Errorf("embed knowledge vector point %q: %w", point.Key, err)
		}
		if embedding.CapabilityID <= 0 || len(embedding.Vector) == 0 {
			return fmt.Errorf("embedding provider returned an empty vector or capability id for %q", point.Key)
		}
		pointID := uuid.NewSHA1(knowledgeQdrantPointNamespace, []byte(strings.Join([]string{
			strconv.FormatInt(tenantID, 10), strconv.FormatInt(knowledgeID, 10), string(point.Namespace), point.IDSeed,
		}, ":"))).String()
		byCapability[embedding.CapabilityID] = append(byCapability[embedding.CapabilityID], qdrantPreparedPoint{
			ID: pointID, Vector: embedding.Vector,
			Payload: map[string]any{
				"tenant_id": tenantID, "knowledge_id": knowledgeID, "item_id": point.ItemID,
				"chunk_id": point.ChunkID, "namespace": string(point.Namespace), "key": point.Key,
				"token_count": point.TokenCount, "metadata": point.Metadata,
			},
		})
	}

	capabilityIDs := make([]int64, 0, len(byCapability))
	for capabilityID := range byCapability {
		capabilityIDs = append(capabilityIDs, capabilityID)
	}
	sort.Slice(capabilityIDs, func(i, j int) bool { return capabilityIDs[i] < capabilityIDs[j] })
	for _, capabilityID := range capabilityIDs {
		prepared := byCapability[capabilityID]
		dimension := len(prepared[0].Vector)
		for _, point := range prepared {
			if len(point.Vector) != dimension {
				return fmt.Errorf("embedding capability %d returned inconsistent dimensions", capabilityID)
			}
		}
		collection := s.collectionName(capabilityID)
		if err := s.ensureCollection(ctx, collection, dimension); err != nil {
			return err
		}
		for _, batch := range splitQdrantPointBatches(prepared, qdrantUpsertBatchSize) {
			payload, err := json.Marshal(map[string]any{"points": batch})
			if err != nil {
				return err
			}
			if _, status, err := s.doJSON(ctx, http.MethodPut, "/collections/"+url.PathEscape(collection)+"/points?wait=true", payload); err != nil {
				return err
			} else if status >= http.StatusBadRequest {
				return fmt.Errorf("qdrant point upsert failed (%d)", status)
			}
		}
	}
	return nil
}

func (s *QdrantVectorStore) UpsertMedia(ctx context.Context, tenantID, knowledgeID int64, points []MediaVectorPoint) error {
	if tenantID <= 0 || knowledgeID <= 0 {
		return fmt.Errorf("qdrant media upsert requires tenant_id and knowledge_id")
	}
	byCapability := make(map[int64][]qdrantPreparedPoint)
	for index, point := range points {
		if point.ChunkID <= 0 || point.ItemID <= 0 || point.CapabilityID <= 0 || strings.TrimSpace(point.IDSeed) == "" {
			return fmt.Errorf("media vector point %d requires identity, scope and capability", index)
		}
		if point.Modality != "audio" && point.Modality != "image" && point.Modality != "video" {
			return fmt.Errorf("media vector point %d has unsupported modality %q", index, point.Modality)
		}
		if len(point.Vector) == 0 {
			return fmt.Errorf("media vector point %d has empty vector", index)
		}
		for _, value := range point.Vector {
			if value != value || value > 1.7976931348623157e308 || value < -1.7976931348623157e308 {
				return fmt.Errorf("media vector point %d contains non-finite values", index)
			}
		}
		pointID := uuid.NewSHA1(knowledgeQdrantPointNamespace, []byte(strings.Join([]string{
			strconv.FormatInt(tenantID, 10), strconv.FormatInt(knowledgeID, 10), string(knowledgebiz.KnowledgeVectorNamespaceMedia), point.IDSeed,
		}, ":"))).String()
		byCapability[point.CapabilityID] = append(byCapability[point.CapabilityID], qdrantPreparedPoint{
			ID: pointID, Vector: point.Vector,
			Payload: map[string]any{
				"tenant_id": tenantID, "knowledge_id": knowledgeID, "item_id": point.ItemID,
				"chunk_id": point.ChunkID, "namespace": string(knowledgebiz.KnowledgeVectorNamespaceMedia),
				"key": fmt.Sprintf("media:%d:%s", point.ChunkID, point.Modality), "modality": point.Modality,
				"token_count": point.TokenCount, "metadata": point.Metadata,
			},
		})
	}
	capabilityIDs := make([]int64, 0, len(byCapability))
	for capabilityID := range byCapability {
		capabilityIDs = append(capabilityIDs, capabilityID)
	}
	sort.Slice(capabilityIDs, func(i, j int) bool { return capabilityIDs[i] < capabilityIDs[j] })
	for _, capabilityID := range capabilityIDs {
		prepared := byCapability[capabilityID]
		dimension := len(prepared[0].Vector)
		for _, point := range prepared {
			if len(point.Vector) != dimension {
				return fmt.Errorf("media embedding capability %d returned inconsistent dimensions", capabilityID)
			}
		}
		collection := s.mediaCollectionName(capabilityID)
		if err := s.ensureCollection(ctx, collection, dimension); err != nil {
			return err
		}
		for _, batch := range splitQdrantPointBatches(prepared, qdrantUpsertBatchSize) {
			payload, err := json.Marshal(map[string]any{"points": batch})
			if err != nil {
				return err
			}
			body, status, err := s.doJSON(ctx, http.MethodPut, "/collections/"+url.PathEscape(collection)+"/points?wait=true", payload)
			if err != nil {
				return err
			}
			if status >= http.StatusBadRequest {
				return fmt.Errorf("qdrant media point upsert failed (%d): %s", status, strings.TrimSpace(string(body)))
			}
		}
	}
	return nil
}

// DeleteScope removes matching vector contributions from every collection
// owned by this runtime. This also cleans stale collections after an embedding
// model switch; no compatibility collection or PostgreSQL fallback is kept.
func (s *QdrantVectorStore) DeleteScope(ctx context.Context, scope IndexScope) error {
	if scope.TenantID <= 0 || scope.KnowledgeID <= 0 {
		return fmt.Errorf("qdrant knowledge delete requires tenant_id and knowledge_id")
	}
	body, status, err := s.doJSON(ctx, http.MethodGet, "/collections", nil)
	if err != nil {
		return err
	}
	if status >= http.StatusBadRequest {
		return fmt.Errorf("list qdrant collections failed (%d): %s", status, strings.TrimSpace(string(body)))
	}
	var response struct {
		Result struct {
			Collections []struct {
				Name string `json:"name"`
			} `json:"collections"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("decode qdrant collections: %w", err)
	}
	collections := make([]string, 0, len(response.Result.Collections))
	for _, collection := range response.Result.Collections {
		if !strings.HasPrefix(collection.Name, s.collectionPrefix+"_") {
			continue
		}
		suffix := strings.TrimPrefix(collection.Name, s.collectionPrefix+"_")
		if strings.HasPrefix(suffix, "media_") {
			suffix = strings.TrimPrefix(suffix, "media_")
		}
		if _, err := strconv.ParseInt(suffix, 10, 64); err != nil {
			continue
		}
		collections = append(collections, collection.Name)
	}
	sort.Strings(collections)
	must := []map[string]any{
		qdrantMatchCondition("tenant_id", scope.TenantID),
		qdrantMatchCondition("knowledge_id", scope.KnowledgeID),
	}
	if scope.ItemID > 0 {
		must = append(must, qdrantMatchCondition("item_id", scope.ItemID))
	}
	if scope.ChunkID > 0 {
		must = append(must, qdrantMatchCondition("chunk_id", scope.ChunkID))
	}
	if scope.Namespace != "" {
		switch scope.Namespace {
		case knowledgebiz.KnowledgeVectorNamespaceChunk, knowledgebiz.KnowledgeVectorNamespaceEntity, knowledgebiz.KnowledgeVectorNamespaceRelation, knowledgebiz.KnowledgeVectorNamespaceMedia:
			must = append(must, qdrantMatchCondition("namespace", string(scope.Namespace)))
		default:
			return fmt.Errorf("unsupported knowledge vector namespace %q", scope.Namespace)
		}
	}
	payload, err := json.Marshal(map[string]any{"filter": map[string]any{"must": must}})
	if err != nil {
		return err
	}
	for _, collection := range collections {
		body, status, err := s.doJSON(ctx, http.MethodPost, "/collections/"+url.PathEscape(collection)+"/points/delete?wait=true", payload)
		if err != nil {
			return err
		}
		if status >= http.StatusBadRequest && status != http.StatusNotFound {
			return fmt.Errorf("qdrant scoped delete failed (%d): %s", status, strings.TrimSpace(string(body)))
		}
	}
	return nil
}

func ValidateVectorPoint(point VectorPoint) error {
	switch point.Namespace {
	case knowledgebiz.KnowledgeVectorNamespaceChunk, knowledgebiz.KnowledgeVectorNamespaceEntity, knowledgebiz.KnowledgeVectorNamespaceRelation:
	default:
		return fmt.Errorf("unsupported namespace %q", point.Namespace)
	}
	if strings.TrimSpace(point.Key) == "" || strings.TrimSpace(point.IDSeed) == "" || strings.TrimSpace(point.Text) == "" {
		return fmt.Errorf("key, id seed and text are required")
	}
	if point.ChunkID <= 0 || point.ItemID <= 0 {
		return fmt.Errorf("chunk_id and item_id are required")
	}
	return nil
}

func (s *QdrantVectorStore) collectionName(capabilityID int64) string {
	return s.collectionPrefix + "_" + strconv.FormatInt(capabilityID, 10)
}

func (s *QdrantVectorStore) mediaCollectionName(capabilityID int64) string {
	return s.collectionPrefix + "_media_" + strconv.FormatInt(capabilityID, 10)
}

func (s *QdrantVectorStore) ensureCollection(ctx context.Context, collection string, dimension int) error {
	if dimension <= 0 {
		return fmt.Errorf("qdrant collection vector dimension must be positive")
	}
	body, status, err := s.doJSON(ctx, http.MethodGet, "/collections/"+url.PathEscape(collection), nil)
	if err != nil {
		return err
	}
	if status < http.StatusBadRequest {
		return nil
	}
	if status != http.StatusNotFound {
		return fmt.Errorf("inspect qdrant collection failed (%d): %s", status, strings.TrimSpace(string(body)))
	}
	payload, err := json.Marshal(map[string]any{
		"vectors":         map[string]any{"size": dimension, "distance": "Cosine"},
		"on_disk_payload": true,
	})
	if err != nil {
		return err
	}
	body, status, err = s.doJSON(ctx, http.MethodPut, "/collections/"+url.PathEscape(collection), payload)
	if err != nil {
		return err
	}
	if status >= http.StatusBadRequest && status != http.StatusConflict {
		return fmt.Errorf("create qdrant collection failed (%d): %s", status, strings.TrimSpace(string(body)))
	}
	return s.ensurePayloadIndexes(ctx, collection)
}

// ensurePayloadIndexes 为多租户与知识库隔离过滤字段建立 Payload Index，幂等忽略已存在。
func (s *QdrantVectorStore) ensurePayloadIndexes(ctx context.Context, collection string) error {
	for _, field := range []string{"tenant_id", "knowledge_id"} {
		payload, err := json.Marshal(map[string]any{
			"field_name":   field,
			"field_schema": "integer",
		})
		if err != nil {
			return err
		}
		body, status, err := s.doJSON(ctx, http.MethodPut, "/collections/"+url.PathEscape(collection)+"/index?wait=true", payload)
		if err != nil {
			return err
		}
		if status >= http.StatusBadRequest && status != http.StatusConflict {
			return fmt.Errorf("create qdrant payload index %q failed (%d): %s", field, status, strings.TrimSpace(string(body)))
		}
	}
	return nil
}

func splitQdrantPointBatches(points []qdrantPreparedPoint, batchSize int) [][]qdrantPreparedPoint {
	if len(points) == 0 {
		return nil
	}
	if batchSize <= 0 {
		batchSize = qdrantUpsertBatchSize
	}
	batches := make([][]qdrantPreparedPoint, 0, (len(points)+batchSize-1)/batchSize)
	for start := 0; start < len(points); start += batchSize {
		end := min(start+batchSize, len(points))
		batches = append(batches, points[start:end])
	}
	return batches
}

func (s *QdrantVectorStore) doJSON(ctx context.Context, method, path string, payload []byte) ([]byte, int, error) {
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	request, err := http.NewRequestWithContext(ctx, method, s.endpoint+path, body)
	if err != nil {
		return nil, 0, err
	}
	request.Header.Set("Accept", "application/json")
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if s.apiKey != "" {
		request.Header.Set("api-key", s.apiKey)
	}
	response, err := s.httpClient.Do(request)
	if err != nil {
		return nil, 0, fmt.Errorf("qdrant request: %w", err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if err != nil {
		return nil, response.StatusCode, err
	}
	return responseBody, response.StatusCode, nil
}

func qdrantMatchCondition(key string, value any) map[string]any {
	return map[string]any{"key": key, "match": map[string]any{"value": value}}
}

func decodeQdrantKnowledgeHits(payload []byte) ([]knowledgebiz.KnowledgeVectorHit, error) {
	var response struct {
		Result struct {
			Points []struct {
				Score   float64        `json:"score"`
				Payload map[string]any `json:"payload"`
			} `json:"points"`
		} `json:"result"`
	}
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.UseNumber()
	if err := decoder.Decode(&response); err != nil {
		return nil, fmt.Errorf("decode qdrant response: %w", err)
	}
	hits := make([]knowledgebiz.KnowledgeVectorHit, 0, len(response.Result.Points))
	for _, point := range response.Result.Points {
		key := knowledgeString(point.Payload["key"])
		if key == "" {
			continue
		}
		hits = append(hits, knowledgebiz.KnowledgeVectorHit{
			Key: key, ChunkID: knowledgeInt64(point.Payload["chunk_id"]), Score: point.Score,
			TokenCount: int(knowledgeInt64(point.Payload["token_count"])),
			Metadata:   knowledgeMetadataStrings(knowledgeAnyMap(point.Payload["metadata"])),
		})
	}
	return hits, nil
}

func knowledgeAnyMap(value any) map[string]any {
	if result, ok := value.(map[string]any); ok {
		return result
	}
	return map[string]any{}
}

func knowledgeMetadataStrings(metadata map[string]any) map[string]string {
	result := make(map[string]string, len(metadata))
	for key, value := range metadata {
		if strings.TrimSpace(key) == "" || value == nil {
			continue
		}
		switch current := value.(type) {
		case string:
			result[key] = current
		case json.Number:
			result[key] = current.String()
		case float64:
			result[key] = strconv.FormatFloat(current, 'f', -1, 64)
		case float32:
			result[key] = strconv.FormatFloat(float64(current), 'f', -1, 32)
		case int:
			result[key] = strconv.Itoa(current)
		case int64:
			result[key] = strconv.FormatInt(current, 10)
		case bool:
			result[key] = strconv.FormatBool(current)
		default:
			encoded, err := json.Marshal(current)
			if err == nil {
				result[key] = string(encoded)
			}
		}
	}
	return result
}

func knowledgeRuntimeTimeout(seconds int) time.Duration {
	if seconds <= 0 {
		seconds = 30
	}
	if seconds > 300 {
		seconds = 300
	}
	return time.Duration(seconds) * time.Second
}
