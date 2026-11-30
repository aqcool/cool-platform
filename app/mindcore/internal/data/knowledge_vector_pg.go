package data

import (
	"context"
	stdsql "database/sql"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledgevectorpoint"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	knowledgeinfra "github.com/aqcool/cool-platform/app/mindcore/internal/infra/knowledge"
	"golang.org/x/sync/singleflight"
)

// knowledgeVectorBackend 统一抽象知识库向量存储后端（PostgreSQL 默认与 Qdrant 可选共用），
// 同时满足检索、文本/图谱向量写入、多模态向量写入与按作用域删除契约。
type knowledgeVectorBackend interface {
	knowledgebiz.KnowledgeVectorStore
	Upsert(ctx context.Context, tenantID, knowledgeID int64, points []knowledgeinfra.VectorPoint) error
	UpsertMedia(ctx context.Context, tenantID, knowledgeID int64, points []knowledgeinfra.MediaVectorPoint) error
	DeleteScope(ctx context.Context, scope knowledgeinfra.IndexScope) error
}

var (
	_ knowledgeVectorBackend = (*knowledgeinfra.QdrantVectorStore)(nil)
	_ knowledgeVectorBackend = (*pgKnowledgeVectorStore)(nil)
)

type pgVectorHNSWKey struct {
	capabilityID int64
	dim          int
}

type pgKnowledgeVectorStore struct {
	client          *ent.Client
	sqlDB           *stdsql.DB
	hasPGVector     bool
	hnswIndexed     sync.Map // map[pgVectorHNSWKey]struct{}
	embeddings      knowledgeinfra.EmbeddingProvider
	mediaEmbeddings knowledgeinfra.MediaQueryEmbeddingProvider

	// 同一查询在 chunk/entity/relation 并发检索间通过 singleflight 与短 TTL 缓存共享 Query Embedding，
	// 消除单次 Hybrid Retrieve 的重复 Embedding API 调用。
	queryEmbedGroup singleflight.Group
	queryEmbedMu    sync.RWMutex
	queryEmbedCache map[knowledgeinfra.QueryEmbeddingCacheKey]knowledgeinfra.CachedQueryEmbedding
	queryEmbedTTL   time.Duration
}

func newPGKnowledgeVectorStore(
	client *ent.Client,
	embeddings knowledgeinfra.EmbeddingProvider,
	mediaEmbeddings ...knowledgeinfra.MediaQueryEmbeddingProvider,
) (*pgKnowledgeVectorStore, error) {
	if client == nil {
		return nil, fmt.Errorf("knowledge pg vector store requires ent client")
	}
	if embeddings == nil {
		return nil, fmt.Errorf("knowledge embedding provider is required")
	}
	caps := lookupPGSearchCapabilities(client)
	store := &pgKnowledgeVectorStore{
		client:        client,
		sqlDB:         caps.sqlDB,
		hasPGVector:   caps.hasPGVector,
		embeddings:    embeddings,
		queryEmbedTTL: knowledgeinfra.DefaultQueryEmbeddingCacheTTL,
	}
	if len(mediaEmbeddings) > 0 {
		store.mediaEmbeddings = mediaEmbeddings[0]
	}
	return store, nil
}

type pgPreparedVectorPoint struct {
	capabilityID int64
	namespace    string
	pointKey     string
	chunkID      int64
	itemID       int64
	tokenCount   int
	metadata     map[string]any
	embedding    []float32
}

type pgVectorGroupKey struct {
	capabilityID int64
	namespace    string
}

// Upsert 为文本、实体和关系向量点生成 Embedding，并在单事务内按唯一键 Upsert 到 PostgreSQL。
func (s *pgKnowledgeVectorStore) Upsert(
	ctx context.Context,
	tenantID, knowledgeID int64,
	points []knowledgeinfra.VectorPoint,
) error {
	if s == nil || s.client == nil {
		return knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if tenantID <= 0 || knowledgeID <= 0 {
		return fmt.Errorf("pg knowledge upsert requires tenant_id and knowledge_id")
	}
	if len(points) == 0 {
		return nil
	}

	prepared := make([]pgPreparedVectorPoint, 0, len(points))
	for index, point := range points {
		if err := knowledgeinfra.ValidateVectorPoint(point); err != nil {
			return fmt.Errorf("knowledge vector point %d: %w", index, err)
		}
		embedding, err := s.embeddings.Embed(ctx, tenantID, knowledgeID, point.Text)
		if err != nil {
			return fmt.Errorf("embed knowledge vector point %q: %w", point.Key, err)
		}
		if embedding.CapabilityID <= 0 || len(embedding.Vector) == 0 {
			return fmt.Errorf("embedding provider returned an empty vector or capability id for %q", point.Key)
		}
		vec32, err := float64sToFloat32s(embedding.Vector)
		if err != nil {
			return fmt.Errorf("knowledge vector point %q: %w", point.Key, err)
		}
		meta := cloneKnowledgeMap(point.Metadata)
		if meta == nil {
			meta = map[string]any{}
		}
		prepared = append(prepared, pgPreparedVectorPoint{
			capabilityID: embedding.CapabilityID,
			namespace:    string(point.Namespace),
			pointKey:     strings.TrimSpace(point.Key),
			chunkID:      point.ChunkID,
			itemID:       point.ItemID,
			tokenCount:   max(point.TokenCount, 0),
			metadata:     meta,
			embedding:    vec32,
		})
	}
	return s.upsertPreparedPoints(ctx, tenantID, knowledgeID, prepared)
}

// UpsertMedia 将多模态向量点在单事务内按唯一键 Upsert 到 PostgreSQL。
func (s *pgKnowledgeVectorStore) UpsertMedia(
	ctx context.Context,
	tenantID, knowledgeID int64,
	points []knowledgeinfra.MediaVectorPoint,
) error {
	if s == nil || s.client == nil {
		return knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if tenantID <= 0 || knowledgeID <= 0 {
		return fmt.Errorf("pg media upsert requires tenant_id and knowledge_id")
	}
	if len(points) == 0 {
		return nil
	}

	prepared := make([]pgPreparedVectorPoint, 0, len(points))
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
		vec32, err := float64sToFloat32s(point.Vector)
		if err != nil {
			return fmt.Errorf("media vector point %d: %w", index, err)
		}
		meta := cloneKnowledgeMap(point.Metadata)
		if meta == nil {
			meta = map[string]any{}
		}
		meta["modality"] = point.Modality
		prepared = append(prepared, pgPreparedVectorPoint{
			capabilityID: point.CapabilityID,
			namespace:    string(knowledgebiz.KnowledgeVectorNamespaceMedia),
			pointKey:     fmt.Sprintf("media:%d:%s", point.ChunkID, point.Modality),
			chunkID:      point.ChunkID,
			itemID:       point.ItemID,
			tokenCount:   max(point.TokenCount, 0),
			metadata:     meta,
			embedding:    vec32,
		})
	}
	return s.upsertPreparedPoints(ctx, tenantID, knowledgeID, prepared)
}

func (s *pgKnowledgeVectorStore) upsertPreparedPoints(
	ctx context.Context,
	tenantID, knowledgeID int64,
	points []pgPreparedVectorPoint,
) error {
	if len(points) == 0 {
		return nil
	}
	// 同批次内按 (capability_id, namespace, point_key) 去重，保留最后一次写入，避免同事务重复 Insert 触发唯一约束冲突。
	grouped := make(map[pgVectorGroupKey]map[string]pgPreparedVectorPoint)
	for _, pt := range points {
		gk := pgVectorGroupKey{capabilityID: pt.capabilityID, namespace: pt.namespace}
		if grouped[gk] == nil {
			grouped[gk] = make(map[string]pgPreparedVectorPoint)
		}
		grouped[gk][pt.pointKey] = pt
	}

	groupKeys := make([]pgVectorGroupKey, 0, len(grouped))
	for gk := range grouped {
		groupKeys = append(groupKeys, gk)
	}
	sort.Slice(groupKeys, func(i, j int) bool {
		if groupKeys[i].capabilityID != groupKeys[j].capabilityID {
			return groupKeys[i].capabilityID < groupKeys[j].capabilityID
		}
		return groupKeys[i].namespace < groupKeys[j].namespace
	})

	tx, err := s.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin pg knowledge vector tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, gk := range groupKeys {
		byKey := grouped[gk]
		keys := make([]string, 0, len(byKey))
		for k := range byKey {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		existingList, err := tx.KnowledgeVectorPoint.Query().Where(
			knowledgevectorpoint.TenantIDEQ(tenantID),
			knowledgevectorpoint.KnowledgeIDEQ(knowledgeID),
			knowledgevectorpoint.CapabilityIDEQ(gk.capabilityID),
			knowledgevectorpoint.NamespaceEQ(gk.namespace),
			knowledgevectorpoint.PointKeyIn(keys...),
		).All(ctx)
		if err != nil {
			return fmt.Errorf("query existing pg vector points: %w", err)
		}
		existingByKey := make(map[string]*ent.KnowledgeVectorPoint, len(existingList))
		for _, item := range existingList {
			existingByKey[item.PointKey] = item
		}

		for _, key := range keys {
			pt := byKey[key]
			if existing, ok := existingByKey[key]; ok {
				if _, err := tx.KnowledgeVectorPoint.UpdateOneID(existing.ID).
					SetChunkID(pt.chunkID).
					SetItemID(pt.itemID).
					SetTokenCount(pt.tokenCount).
					SetMetadataJSON(pt.metadata).
					SetEmbedding(pt.embedding).
					Save(ctx); err != nil {
					return fmt.Errorf("update pg vector point %q: %w", key, err)
				}
				continue
			}
			if _, err := tx.KnowledgeVectorPoint.Create().
				SetTenantID(tenantID).
				SetKnowledgeID(knowledgeID).
				SetCapabilityID(pt.capabilityID).
				SetNamespace(pt.namespace).
				SetPointKey(pt.pointKey).
				SetChunkID(pt.chunkID).
				SetItemID(pt.itemID).
				SetTokenCount(pt.tokenCount).
				SetMetadataJSON(pt.metadata).
				SetEmbedding(pt.embedding).
				Save(ctx); err != nil {
				return fmt.Errorf("create pg vector point %q: %w", key, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit pg knowledge vector upsert: %w", err)
	}
	if s.hasPGVector && s.sqlDB != nil {
		if err := s.syncPGVectorColumnAndIndexes(ctx, tenantID, knowledgeID, points); err != nil {
			return err
		}
	}
	return nil
}

// syncPGVectorColumnAndIndexes 将已写入的向量点同步到 pgvector 的 embedding_vec 列，
// 并按 (capability_id, dimension) 懒创建局部 HNSW 索引以支持多模型不同维度共存。
func (s *pgKnowledgeVectorStore) syncPGVectorColumnAndIndexes(
	ctx context.Context,
	tenantID, knowledgeID int64,
	prepared []pgPreparedVectorPoint,
) error {
	if s.sqlDB == nil || !s.hasPGVector || len(prepared) == 0 {
		return nil
	}
	tx, err := s.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin pgvector sync tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
		UPDATE knowledge_vector_point
		SET embedding_vec = $1::vector
		WHERE tenant_id = $2
		  AND knowledge_id = $3
		  AND capability_id = $4
		  AND namespace = $5
		  AND point_key = $6
	`)
	if err != nil {
		return fmt.Errorf("prepare pgvector sync stmt: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	seenDims := make(map[pgVectorHNSWKey]struct{})
	for _, pt := range prepared {
		if len(pt.embedding) == 0 {
			continue
		}
		if _, err := stmt.ExecContext(ctx, formatPGVectorLiteral(pt.embedding), tenantID, knowledgeID, pt.capabilityID, pt.namespace, pt.pointKey); err != nil {
			return fmt.Errorf("sync pgvector embedding_vec for %q: %w", pt.pointKey, err)
		}
		seenDims[pgVectorHNSWKey{capabilityID: pt.capabilityID, dim: len(pt.embedding)}] = struct{}{}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit pgvector sync tx: %w", err)
	}

	for key := range seenDims {
		s.ensureHNSWIndex(ctx, key.capabilityID, key.dim)
	}
	return nil
}

func (s *pgKnowledgeVectorStore) ensureHNSWIndex(ctx context.Context, capabilityID int64, dim int) {
	if s.sqlDB == nil || !s.hasPGVector {
		return
	}
	key := pgVectorHNSWKey{capabilityID: capabilityID, dim: dim}
	if _, ok := s.hnswIndexed.Load(key); ok {
		return
	}
	ddl, ok := buildPGVectorHNSWIndexSQL(capabilityID, dim)
	if !ok {
		s.hnswIndexed.Store(key, struct{}{})
		return
	}
	if _, err := s.sqlDB.ExecContext(ctx, ddl); err == nil {
		s.hnswIndexed.Store(key, struct{}{})
	}
}

// DeleteScope 按租户、知识库及可选的条目/切片/命名空间精准清理向量点。
func (s *pgKnowledgeVectorStore) DeleteScope(ctx context.Context, scope knowledgeinfra.IndexScope) error {
	if s == nil || s.client == nil {
		return knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if scope.TenantID <= 0 || scope.KnowledgeID <= 0 {
		return fmt.Errorf("pg knowledge delete requires tenant_id and knowledge_id")
	}

	predicates := []predicate.KnowledgeVectorPoint{
		knowledgevectorpoint.TenantIDEQ(scope.TenantID),
		knowledgevectorpoint.KnowledgeIDEQ(scope.KnowledgeID),
	}
	if scope.ItemID > 0 {
		predicates = append(predicates, knowledgevectorpoint.ItemIDEQ(scope.ItemID))
	}
	if scope.ChunkID > 0 {
		predicates = append(predicates, knowledgevectorpoint.ChunkIDEQ(scope.ChunkID))
	}
	if scope.Namespace != "" {
		switch scope.Namespace {
		case knowledgebiz.KnowledgeVectorNamespaceChunk, knowledgebiz.KnowledgeVectorNamespaceEntity, knowledgebiz.KnowledgeVectorNamespaceRelation, knowledgebiz.KnowledgeVectorNamespaceMedia:
			predicates = append(predicates, knowledgevectorpoint.NamespaceEQ(string(scope.Namespace)))
		default:
			return fmt.Errorf("unsupported knowledge vector namespace %q", scope.Namespace)
		}
	}

	if _, err := s.client.KnowledgeVectorPoint.Delete().Where(predicates...).Exec(ctx); err != nil {
		return fmt.Errorf("delete pg knowledge vector scope: %w", err)
	}
	return nil
}

// Search 在 PostgreSQL 中查询同作用域与同模型能力的向量点，结合 MetadataFilter 与余弦相似度返回 Top-K 命中。
// 采用纯 Go 精确余弦相似度计算，零外部扩展依赖，兼容原生 PG、pgvector 与国产 PG 发行版。
func (s *pgKnowledgeVectorStore) Search(ctx context.Context, req knowledgebiz.KnowledgeVectorSearchRequest) ([]knowledgebiz.KnowledgeVectorHit, error) {
	if s == nil || s.client == nil {
		return nil, knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if req.TenantID <= 0 || req.KnowledgeID <= 0 {
		return nil, fmt.Errorf("pg knowledge search requires tenant_id and knowledge_id")
	}
	if strings.TrimSpace(req.Query) == "" {
		return nil, fmt.Errorf("pg knowledge search query is empty")
	}
	const maxPGKnowledgeVectorCandidateLimit = 800
	if req.Limit < 1 || req.Limit > maxPGKnowledgeVectorCandidateLimit {
		return nil, fmt.Errorf("pg knowledge search limit must be between 1 and %d", maxPGKnowledgeVectorCandidateLimit)
	}
	switch req.Namespace {
	case knowledgebiz.KnowledgeVectorNamespaceChunk, knowledgebiz.KnowledgeVectorNamespaceEntity, knowledgebiz.KnowledgeVectorNamespaceRelation, knowledgebiz.KnowledgeVectorNamespaceMedia:
	default:
		return nil, fmt.Errorf("unsupported knowledge vector namespace %q", req.Namespace)
	}

	embedding := knowledgeinfra.Embedding{}
	if req.Namespace == knowledgebiz.KnowledgeVectorNamespaceMedia {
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
		embedding = knowledgeinfra.Embedding{Vector: mediaEmbedding.Vector, CapabilityID: mediaEmbedding.CapabilityID}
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

	queryVec, err := float64sToFloat32s(embedding.Vector)
	if err != nil {
		return nil, fmt.Errorf("invalid query embedding: %w", err)
	}

	// PostgreSQL 已启用 pgvector 时，直接将余弦相似度排序下推到数据库内（命中局部 HNSW 索引），
	// 避免把大库全部向量拉回 Go 内存计算；SQLite 或无 pgvector 环境自动回退到精确内存余弦路径。
	if s.hasPGVector && s.sqlDB != nil {
		return s.searchWithPGVector(ctx, req, embedding.CapabilityID, queryVec)
	}

	points, err := s.client.KnowledgeVectorPoint.Query().Where(
		knowledgevectorpoint.TenantIDEQ(req.TenantID),
		knowledgevectorpoint.KnowledgeIDEQ(req.KnowledgeID),
		knowledgevectorpoint.CapabilityIDEQ(embedding.CapabilityID),
		knowledgevectorpoint.NamespaceEQ(string(req.Namespace)),
	).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query pg knowledge vector points: %w", err)
	}

	hits := make([]knowledgebiz.KnowledgeVectorHit, 0, min(len(points), req.Limit))
	for _, pt := range points {
		if pt == nil || pt.PointKey == "" {
			continue
		}
		if !matchesKnowledgeMetadataFilter(pt.MetadataJSON, req.MetadataFilter) {
			continue
		}
		score := cosineSimilarity(queryVec, pt.Embedding)
		if score < req.ScoreThreshold {
			continue
		}
		hits = append(hits, knowledgebiz.KnowledgeVectorHit{
			Key:        pt.PointKey,
			ChunkID:    pt.ChunkID,
			Score:      score,
			TokenCount: pt.TokenCount,
			Metadata:   knowledgeMetadataStrings(pt.MetadataJSON),
		})
	}

	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return hits[i].Key < hits[j].Key
	})
	if len(hits) > req.Limit {
		hits = hits[:req.Limit]
	}
	return hits, nil
}

func (s *pgKnowledgeVectorStore) searchWithPGVector(
	ctx context.Context,
	req knowledgebiz.KnowledgeVectorSearchRequest,
	capabilityID int64,
	queryVec []float32,
) ([]knowledgebiz.KnowledgeVectorHit, error) {
	const maxPGVectorPushdownCandidates = 800
	candidateLimit := req.Limit
	if len(req.MetadataFilter) > 0 {
		candidateLimit = min(max(req.Limit*4, 100), maxPGVectorPushdownCandidates)
	}
	querySQL := buildPGVectorSearchSQL(len(queryVec))
	rows, err := s.sqlDB.QueryContext(
		ctx,
		querySQL,
		formatPGVectorLiteral(queryVec),
		req.TenantID,
		req.KnowledgeID,
		capabilityID,
		string(req.Namespace),
		candidateLimit,
	)
	if err != nil {
		return nil, fmt.Errorf("pgvector search: %w", err)
	}
	defer func() { _ = rows.Close() }()

	hits := make([]knowledgebiz.KnowledgeVectorHit, 0, min(candidateLimit, req.Limit))
	for rows.Next() {
		var (
			pointKey    string
			chunkID     int64
			tokenCount  int
			metadataRaw []byte
			score       float64
		)
		if err := rows.Scan(&pointKey, &chunkID, &tokenCount, &metadataRaw, &score); err != nil {
			return nil, fmt.Errorf("scan pgvector row: %w", err)
		}
		if pointKey == "" || math.IsNaN(score) || math.IsInf(score, 0) || score < req.ScoreThreshold {
			continue
		}
		var metadata map[string]any
		if len(metadataRaw) > 0 {
			_ = json.Unmarshal(metadataRaw, &metadata)
		}
		if !matchesKnowledgeMetadataFilter(metadata, req.MetadataFilter) {
			continue
		}
		hits = append(hits, knowledgebiz.KnowledgeVectorHit{
			Key:        pointKey,
			ChunkID:    chunkID,
			Score:      score,
			TokenCount: tokenCount,
			Metadata:   knowledgeMetadataStrings(metadata),
		})
		if len(hits) >= req.Limit {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate pgvector rows: %w", err)
	}
	return hits, nil
}

func (s *pgKnowledgeVectorStore) embedQueryCached(ctx context.Context, tenantID, knowledgeID int64, query string) (knowledgeinfra.Embedding, error) {
	key := knowledgeinfra.QueryEmbeddingCacheKey{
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
		return knowledgeinfra.Embedding{}, err
	}
	embedding, _ := value.(knowledgeinfra.Embedding)
	return embedding, nil
}

func (s *pgKnowledgeVectorStore) getCachedQueryEmbedding(key knowledgeinfra.QueryEmbeddingCacheKey, now time.Time) (knowledgeinfra.Embedding, bool) {
	s.queryEmbedMu.RLock()
	defer s.queryEmbedMu.RUnlock()
	if s.queryEmbedCache == nil {
		return knowledgeinfra.Embedding{}, false
	}
	entry, ok := s.queryEmbedCache[key]
	if !ok || !now.Before(entry.ExpiresAt) {
		return knowledgeinfra.Embedding{}, false
	}
	return entry.Embedding, true
}

func (s *pgKnowledgeVectorStore) putCachedQueryEmbedding(key knowledgeinfra.QueryEmbeddingCacheKey, embedding knowledgeinfra.Embedding) {
	ttl := s.queryEmbedTTL
	if ttl <= 0 {
		ttl = knowledgeinfra.DefaultQueryEmbeddingCacheTTL
	}
	now := time.Now()
	s.queryEmbedMu.Lock()
	defer s.queryEmbedMu.Unlock()
	if s.queryEmbedCache == nil {
		s.queryEmbedCache = make(map[knowledgeinfra.QueryEmbeddingCacheKey]knowledgeinfra.CachedQueryEmbedding)
	}
	if len(s.queryEmbedCache) >= knowledgeinfra.MaxQueryEmbeddingCacheEntries {
		for k, v := range s.queryEmbedCache {
			if !now.Before(v.ExpiresAt) {
				delete(s.queryEmbedCache, k)
			}
		}
		if len(s.queryEmbedCache) >= knowledgeinfra.MaxQueryEmbeddingCacheEntries {
			s.queryEmbedCache = make(map[knowledgeinfra.QueryEmbeddingCacheKey]knowledgeinfra.CachedQueryEmbedding)
		}
	}
	s.queryEmbedCache[key] = knowledgeinfra.CachedQueryEmbedding{
		Embedding: embedding,
		ExpiresAt: now.Add(ttl),
	}
}

func float64sToFloat32s(src []float64) ([]float32, error) {
	dst := make([]float32, len(src))
	for i, v := range src {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("vector contains non-finite value at index %d", i)
		}
		dst[i] = float32(v)
	}
	return dst, nil
}

func cosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		av := float64(a[i])
		bv := float64(b[i])
		dot += av * bv
		normA += av * av
		normB += bv * bv
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func matchesKnowledgeMetadataFilter(metadata, filter map[string]any) bool {
	if len(filter) == 0 {
		return true
	}
	if len(metadata) == 0 {
		return false
	}
	for rawKey, expected := range filter {
		key := strings.TrimSpace(rawKey)
		if key == "" {
			continue
		}
		actual, ok := metadata[key]
		if !ok {
			return false
		}
		if !knowledgeMetadataValueEqual(actual, expected) {
			return false
		}
	}
	return true
}

func knowledgeMetadataValueEqual(actual, expected any) bool {
	if actual == nil && expected == nil {
		return true
	}
	if actual == nil || expected == nil {
		return false
	}
	if af, okA := asKnowledgeFloat64(actual); okA {
		if ef, okE := asKnowledgeFloat64(expected); okE {
			return af == ef
		}
	}
	if as, okA := actual.(string); okA {
		if es, okE := expected.(string); okE {
			return as == es
		}
	}
	if ab, okA := actual.(bool); okA {
		if eb, okE := expected.(bool); okE {
			return ab == eb
		}
	}
	return reflect.DeepEqual(actual, expected)
}

func asKnowledgeFloat64(value any) (float64, bool) {
	switch v := value.(type) {
	case int:
		return float64(v), true
	case int8:
		return float64(v), true
	case int16:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint8:
		return float64(v), true
	case uint16:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	case float32:
		return float64(v), true
	case float64:
		return v, true
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}
