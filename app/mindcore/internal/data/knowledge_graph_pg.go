package data

import (
	"context"
	"fmt"
	knowledgeinfra "github.com/aqcool/cool-platform/app/mindcore/internal/infra/knowledge"
	"math"
	"sort"
	"strings"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledgegraphentity"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledgegraphevidence"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledgegraphrelation"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
)

const pgKnowledgeGraphMaxHops = 2

// knowledgeGraphBackend 统一抽象 LightRAG 图谱存储后端（PostgreSQL 与 Neo4j 共用），
// 同时满足检索扩展、增量入库、按作用域删除和资源关闭契约。
type knowledgeGraphBackend interface {
	knowledgebiz.KnowledgeGraphStore
	UpsertChunk(
		ctx context.Context,
		tenantID, knowledgeID, itemID, chunkID int64,
		entities []knowledgeinfra.GraphEntity,
		relations []knowledgeinfra.GraphRelation,
	) error
	DeleteScope(ctx context.Context, scope knowledgeinfra.IndexScope) error
	Close(ctx context.Context) error
}

var (
	_ knowledgeGraphBackend = (*knowledgeinfra.Neo4jGraphStore)(nil)
	_ knowledgeGraphBackend = (*pgKnowledgeGraphStore)(nil)
)

type pgKnowledgeGraphStore struct {
	client *ent.Client
}

func newPGKnowledgeGraphStore(client *ent.Client) (*pgKnowledgeGraphStore, error) {
	if client == nil {
		return nil, fmt.Errorf("knowledge pg graph store requires ent client")
	}
	return &pgKnowledgeGraphStore{client: client}, nil
}

func (s *pgKnowledgeGraphStore) Close(context.Context) error { return nil }

// UpsertChunk 在单事务内替换指定切片贡献的图谱证据，Upsert 实体与关系，
// 并重算受影响关系的聚合分值、清理失去证据支撑的孤立关系和孤立实体。
func (s *pgKnowledgeGraphStore) UpsertChunk(
	ctx context.Context,
	tenantID, knowledgeID, itemID, chunkID int64,
	entities []knowledgeinfra.GraphEntity,
	relations []knowledgeinfra.GraphRelation,
) error {
	if s == nil || s.client == nil {
		return knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if tenantID <= 0 || knowledgeID <= 0 || itemID <= 0 || chunkID <= 0 {
		return fmt.Errorf("pg knowledge graph upsert requires tenant_id, knowledge_id, item_id and chunk_id")
	}
	normEntities, normRelations, err := normalizePGKnowledgeGraphInput(entities, relations)
	if err != nil {
		return err
	}

	tx, err := s.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin pg knowledge graph tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	oldEvidences, err := tx.KnowledgeGraphEvidence.Query().Where(
		knowledgegraphevidence.TenantIDEQ(tenantID),
		knowledgegraphevidence.KnowledgeIDEQ(knowledgeID),
		knowledgegraphevidence.ItemIDEQ(itemID),
		knowledgegraphevidence.ChunkIDEQ(chunkID),
	).All(ctx)
	if err != nil {
		return fmt.Errorf("query existing pg graph evidence: %w", err)
	}
	affectedKeys := make([]string, 0, len(oldEvidences)+len(normRelations))
	for _, ev := range oldEvidences {
		affectedKeys = append(affectedKeys, ev.RelationKey)
	}

	if _, err := tx.KnowledgeGraphEvidence.Delete().Where(
		knowledgegraphevidence.TenantIDEQ(tenantID),
		knowledgegraphevidence.KnowledgeIDEQ(knowledgeID),
		knowledgegraphevidence.ItemIDEQ(itemID),
		knowledgegraphevidence.ChunkIDEQ(chunkID),
	).Exec(ctx); err != nil {
		return fmt.Errorf("delete old pg graph evidence: %w", err)
	}

	if err := upsertPGKnowledgeEntities(ctx, tx, tenantID, knowledgeID, normEntities); err != nil {
		return err
	}
	if err := upsertPGKnowledgeRelationsAndEvidence(ctx, tx, tenantID, knowledgeID, itemID, chunkID, normRelations); err != nil {
		return err
	}
	for _, rel := range normRelations {
		affectedKeys = append(affectedKeys, rel.Key)
	}

	if err := recomputeAndCleanupPGGraph(ctx, tx, tenantID, knowledgeID, knowledgeinfra.UniqueKeys(affectedKeys)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit pg knowledge graph upsert: %w", err)
	}
	return nil
}

// DeleteScope 按知识库、条目或切片作用域删除图谱数据。
// 整库删除直接清理三张表；细粒度删除仅移除对应证据，并重算或回收受影响的关系与孤立实体。
func (s *pgKnowledgeGraphStore) DeleteScope(ctx context.Context, scope knowledgeinfra.IndexScope) error {
	if s == nil || s.client == nil {
		return knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if scope.TenantID <= 0 || scope.KnowledgeID <= 0 {
		return fmt.Errorf("pg knowledge graph delete requires tenant_id and knowledge_id")
	}

	tx, err := s.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin pg knowledge graph delete tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if scope.ItemID == 0 && scope.ChunkID == 0 {
		if _, err := tx.KnowledgeGraphEvidence.Delete().Where(
			knowledgegraphevidence.TenantIDEQ(scope.TenantID),
			knowledgegraphevidence.KnowledgeIDEQ(scope.KnowledgeID),
		).Exec(ctx); err != nil {
			return fmt.Errorf("delete pg graph evidence by knowledge: %w", err)
		}
		if _, err := tx.KnowledgeGraphRelation.Delete().Where(
			knowledgegraphrelation.TenantIDEQ(scope.TenantID),
			knowledgegraphrelation.KnowledgeIDEQ(scope.KnowledgeID),
		).Exec(ctx); err != nil {
			return fmt.Errorf("delete pg graph relations by knowledge: %w", err)
		}
		if _, err := tx.KnowledgeGraphEntity.Delete().Where(
			knowledgegraphentity.TenantIDEQ(scope.TenantID),
			knowledgegraphentity.KnowledgeIDEQ(scope.KnowledgeID),
		).Exec(ctx); err != nil {
			return fmt.Errorf("delete pg graph entities by knowledge: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit pg knowledge graph delete: %w", err)
		}
		return nil
	}

	predicates := []predicate.KnowledgeGraphEvidence{
		knowledgegraphevidence.TenantIDEQ(scope.TenantID),
		knowledgegraphevidence.KnowledgeIDEQ(scope.KnowledgeID),
	}
	if scope.ItemID > 0 {
		predicates = append(predicates, knowledgegraphevidence.ItemIDEQ(scope.ItemID))
	}
	if scope.ChunkID > 0 {
		predicates = append(predicates, knowledgegraphevidence.ChunkIDEQ(scope.ChunkID))
	}

	evidences, err := tx.KnowledgeGraphEvidence.Query().Where(predicates...).All(ctx)
	if err != nil {
		return fmt.Errorf("query pg graph evidence for delete scope: %w", err)
	}
	affectedKeys := make([]string, 0, len(evidences))
	for _, ev := range evidences {
		affectedKeys = append(affectedKeys, ev.RelationKey)
	}
	if _, err := tx.KnowledgeGraphEvidence.Delete().Where(predicates...).Exec(ctx); err != nil {
		return fmt.Errorf("delete pg graph evidence for scope: %w", err)
	}

	if err := recomputeAndCleanupPGGraph(ctx, tx, scope.TenantID, scope.KnowledgeID, knowledgeinfra.UniqueKeys(affectedKeys)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit pg knowledge graph scope delete: %w", err)
	}
	return nil
}

// Expand 从种子实体或种子关系出发，在 PostgreSQL 中执行 1~2 跳无向邻接扩展，
// 聚合剩余证据分值与 Chunk IDs 并按分降序截断。
func (s *pgKnowledgeGraphStore) Expand(ctx context.Context, req knowledgebiz.KnowledgeGraphSearchRequest) ([]knowledgebiz.KnowledgeGraphHit, error) {
	if s == nil || s.client == nil {
		return nil, knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if req.TenantID <= 0 || req.KnowledgeID <= 0 {
		return nil, fmt.Errorf("pg knowledge search requires tenant_id and knowledge_id")
	}
	if req.Limit < 1 || req.Limit > 200 {
		return nil, fmt.Errorf("pg knowledge search limit must be between 1 and 200")
	}
	if req.Hops < 1 {
		return nil, fmt.Errorf("knowledge graph hops must be at least 1")
	}
	hops := min(req.Hops, pgKnowledgeGraphMaxHops)

	seedEntityKeys := knowledgeinfra.UniqueKeys(req.EntityKeys)
	seedRelationKeys := knowledgeinfra.UniqueKeys(req.RelationKeys)
	if len(seedEntityKeys) == 0 && len(seedRelationKeys) == 0 {
		return []knowledgebiz.KnowledgeGraphHit{}, nil
	}

	collected := make(map[string]*ent.KnowledgeGraphRelation)
	if len(seedRelationKeys) > 0 {
		seedRels, err := s.client.KnowledgeGraphRelation.Query().Where(
			knowledgegraphrelation.TenantIDEQ(req.TenantID),
			knowledgegraphrelation.KnowledgeIDEQ(req.KnowledgeID),
			knowledgegraphrelation.KeyIn(seedRelationKeys...),
		).All(ctx)
		if err != nil {
			return nil, fmt.Errorf("query pg seed graph relations: %w", err)
		}
		for _, rel := range seedRels {
			collected[rel.Key] = rel
		}
	}

	if len(seedEntityKeys) > 0 {
		visited := make(map[string]struct{}, len(seedEntityKeys))
		for _, key := range seedEntityKeys {
			visited[key] = struct{}{}
		}
		frontier := seedEntityKeys
		for hop := 0; hop < hops && len(frontier) > 0; hop++ {
			hopRels, err := s.client.KnowledgeGraphRelation.Query().Where(
				knowledgegraphrelation.TenantIDEQ(req.TenantID),
				knowledgegraphrelation.KnowledgeIDEQ(req.KnowledgeID),
				knowledgegraphrelation.Or(
					knowledgegraphrelation.SourceKeyIn(frontier...),
					knowledgegraphrelation.TargetKeyIn(frontier...),
				),
			).All(ctx)
			if err != nil {
				return nil, fmt.Errorf("expand pg graph relations hop %d: %w", hop+1, err)
			}
			nextFrontier := make([]string, 0)
			for _, rel := range hopRels {
				collected[rel.Key] = rel
				if _, seen := visited[rel.SourceKey]; !seen {
					visited[rel.SourceKey] = struct{}{}
					nextFrontier = append(nextFrontier, rel.SourceKey)
				}
				if _, seen := visited[rel.TargetKey]; !seen {
					visited[rel.TargetKey] = struct{}{}
					nextFrontier = append(nextFrontier, rel.TargetKey)
				}
			}
			sort.Strings(nextFrontier)
			frontier = nextFrontier
		}
	}

	if len(collected) == 0 {
		return []knowledgebiz.KnowledgeGraphHit{}, nil
	}

	relKeys := make([]string, 0, len(collected))
	relations := make([]*ent.KnowledgeGraphRelation, 0, len(collected))
	for key, rel := range collected {
		relKeys = append(relKeys, key)
		relations = append(relations, rel)
	}
	sort.Strings(relKeys)

	evidences, err := s.client.KnowledgeGraphEvidence.Query().Where(
		knowledgegraphevidence.TenantIDEQ(req.TenantID),
		knowledgegraphevidence.KnowledgeIDEQ(req.KnowledgeID),
		knowledgegraphevidence.RelationKeyIn(relKeys...),
	).Order(
		ent.Asc(knowledgegraphevidence.FieldChunkID),
		ent.Asc(knowledgegraphevidence.FieldContributionID),
	).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query pg graph evidences for expand: %w", err)
	}

	return scoreAndBuildPGKnowledgeGraphHits(relations, evidences, req.Limit), nil
}

func normalizePGKnowledgeGraphInput(
	entities []knowledgeinfra.GraphEntity,
	relations []knowledgeinfra.GraphRelation,
) ([]knowledgeinfra.GraphEntity, []knowledgeinfra.GraphRelation, error) {
	entityKeys := make(map[string]struct{}, len(entities))
	normEntities := make([]knowledgeinfra.GraphEntity, 0, len(entities))
	for index, entity := range entities {
		key := strings.TrimSpace(entity.Key)
		name := strings.TrimSpace(entity.Name)
		entityType := strings.TrimSpace(entity.EntityType)
		if key == "" || name == "" || entityType == "" {
			return nil, nil, fmt.Errorf("knowledge graph entity %d requires key, name and entity type", index)
		}
		if _, exists := entityKeys[key]; exists {
			return nil, nil, fmt.Errorf("knowledge graph entity key %q is duplicated", key)
		}
		entityKeys[key] = struct{}{}
		props := cloneKnowledgeMap(entity.Properties)
		if props == nil {
			props = map[string]any{}
		}
		normEntities = append(normEntities, knowledgeinfra.GraphEntity{
			Key:         key,
			Name:        name,
			EntityType:  entityType,
			Description: strings.TrimSpace(entity.Description),
			TokenCount:  max(entity.TokenCount, 0),
			Properties:  props,
		})
	}
	sort.Slice(normEntities, func(i, j int) bool { return normEntities[i].Key < normEntities[j].Key })

	contributionIDs := make(map[string]struct{}, len(relations))
	normRelations := make([]knowledgeinfra.GraphRelation, 0, len(relations))
	for index, rel := range relations {
		key := strings.TrimSpace(rel.Key)
		sourceKey := strings.TrimSpace(rel.SourceKey)
		targetKey := strings.TrimSpace(rel.TargetKey)
		relationType := strings.TrimSpace(rel.RelationType)
		contributionID := strings.TrimSpace(rel.ContributionID)
		if key == "" || sourceKey == "" || targetKey == "" || relationType == "" || contributionID == "" {
			return nil, nil, fmt.Errorf("knowledge graph relation %d requires key, endpoints, relation type and contribution id", index)
		}
		if _, exists := entityKeys[sourceKey]; !exists {
			return nil, nil, fmt.Errorf("knowledge graph relation %q uses unknown source entity %q", key, sourceKey)
		}
		if _, exists := entityKeys[targetKey]; !exists {
			return nil, nil, fmt.Errorf("knowledge graph relation %q uses unknown target entity %q", key, targetKey)
		}
		if _, exists := contributionIDs[contributionID]; exists {
			return nil, nil, fmt.Errorf("knowledge graph contribution id %q is duplicated", contributionID)
		}
		contributionIDs[contributionID] = struct{}{}
		props := cloneKnowledgeMap(rel.Properties)
		if props == nil {
			props = map[string]any{}
		}
		normRelations = append(normRelations, knowledgeinfra.GraphRelation{
			Key:            key,
			SourceKey:      sourceKey,
			TargetKey:      targetKey,
			RelationType:   relationType,
			Description:    strings.TrimSpace(rel.Description),
			ContributionID: contributionID,
			TokenCount:     max(rel.TokenCount, 0),
			Confidence:     knowledgeinfra.ClampFloat(rel.Confidence),
			Strength:       knowledgeinfra.ClampFloat(rel.Strength),
			PriorWeight:    math.Max(0, rel.PriorWeight),
			Properties:     props,
		})
	}
	sort.Slice(normRelations, func(i, j int) bool {
		if normRelations[i].Key == normRelations[j].Key {
			return normRelations[i].ContributionID < normRelations[j].ContributionID
		}
		return normRelations[i].Key < normRelations[j].Key
	})
	return normEntities, normRelations, nil
}

func upsertPGKnowledgeEntities(
	ctx context.Context,
	tx *ent.Tx,
	tenantID, knowledgeID int64,
	entities []knowledgeinfra.GraphEntity,
) error {
	if len(entities) == 0 {
		return nil
	}
	keys := make([]string, 0, len(entities))
	for _, entity := range entities {
		keys = append(keys, entity.Key)
	}
	existingList, err := tx.KnowledgeGraphEntity.Query().Where(
		knowledgegraphentity.TenantIDEQ(tenantID),
		knowledgegraphentity.KnowledgeIDEQ(knowledgeID),
		knowledgegraphentity.KeyIn(keys...),
	).All(ctx)
	if err != nil {
		return fmt.Errorf("query existing pg graph entities: %w", err)
	}
	existingByKey := make(map[string]*ent.KnowledgeGraphEntity, len(existingList))
	for _, item := range existingList {
		existingByKey[item.Key] = item
	}
	for _, entity := range entities {
		if existing, ok := existingByKey[entity.Key]; ok {
			if _, err := tx.KnowledgeGraphEntity.UpdateOneID(existing.ID).
				SetName(entity.Name).
				SetEntityType(entity.EntityType).
				SetDescription(entity.Description).
				SetTokenCount(entity.TokenCount).
				SetPropertiesJSON(entity.Properties).
				Save(ctx); err != nil {
				return fmt.Errorf("update pg graph entity %q: %w", entity.Key, err)
			}
			continue
		}
		if _, err := tx.KnowledgeGraphEntity.Create().
			SetTenantID(tenantID).
			SetKnowledgeID(knowledgeID).
			SetKey(entity.Key).
			SetName(entity.Name).
			SetEntityType(entity.EntityType).
			SetDescription(entity.Description).
			SetTokenCount(entity.TokenCount).
			SetPropertiesJSON(entity.Properties).
			Save(ctx); err != nil {
			return fmt.Errorf("create pg graph entity %q: %w", entity.Key, err)
		}
	}
	return nil
}

func upsertPGKnowledgeRelationsAndEvidence(
	ctx context.Context,
	tx *ent.Tx,
	tenantID, knowledgeID, itemID, chunkID int64,
	relations []knowledgeinfra.GraphRelation,
) error {
	if len(relations) == 0 {
		return nil
	}
	// 同一 chunk 内可能存在指向同一 relation.Key 的多条 contribution，按 key 去重后 Upsert 关系行。
	uniqueRelByKey := make(map[string]knowledgeinfra.GraphRelation, len(relations))
	relKeys := make([]string, 0, len(relations))
	for _, rel := range relations {
		if _, exists := uniqueRelByKey[rel.Key]; !exists {
			relKeys = append(relKeys, rel.Key)
		}
		uniqueRelByKey[rel.Key] = rel
	}
	sort.Strings(relKeys)

	existingList, err := tx.KnowledgeGraphRelation.Query().Where(
		knowledgegraphrelation.TenantIDEQ(tenantID),
		knowledgegraphrelation.KnowledgeIDEQ(knowledgeID),
		knowledgegraphrelation.KeyIn(relKeys...),
	).All(ctx)
	if err != nil {
		return fmt.Errorf("query existing pg graph relations: %w", err)
	}
	existingByKey := make(map[string]*ent.KnowledgeGraphRelation, len(existingList))
	for _, item := range existingList {
		existingByKey[item.Key] = item
	}

	for _, key := range relKeys {
		rel := uniqueRelByKey[key]
		if existing, ok := existingByKey[key]; ok {
			if _, err := tx.KnowledgeGraphRelation.UpdateOneID(existing.ID).
				SetSourceKey(rel.SourceKey).
				SetTargetKey(rel.TargetKey).
				SetRelationType(rel.RelationType).
				SetDescription(rel.Description).
				SetTokenCount(rel.TokenCount).
				SetPriorWeight(rel.PriorWeight).
				SetPropertiesJSON(rel.Properties).
				Save(ctx); err != nil {
				return fmt.Errorf("update pg graph relation %q: %w", key, err)
			}
			continue
		}
		if _, err := tx.KnowledgeGraphRelation.Create().
			SetTenantID(tenantID).
			SetKnowledgeID(knowledgeID).
			SetKey(rel.Key).
			SetSourceKey(rel.SourceKey).
			SetTargetKey(rel.TargetKey).
			SetRelationType(rel.RelationType).
			SetDescription(rel.Description).
			SetTokenCount(rel.TokenCount).
			SetConfidence(rel.Confidence).
			SetStrength(rel.Strength).
			SetPriorWeight(rel.PriorWeight).
			SetPropertiesJSON(rel.Properties).
			Save(ctx); err != nil {
			return fmt.Errorf("create pg graph relation %q: %w", key, err)
		}
	}

	for _, rel := range relations {
		if _, err := tx.KnowledgeGraphEvidence.Create().
			SetTenantID(tenantID).
			SetKnowledgeID(knowledgeID).
			SetItemID(itemID).
			SetChunkID(chunkID).
			SetRelationKey(rel.Key).
			SetContributionID(rel.ContributionID).
			SetConfidence(rel.Confidence).
			SetStrength(rel.Strength).
			SetPriorWeight(rel.PriorWeight).
			Save(ctx); err != nil {
			return fmt.Errorf("create pg graph evidence %q: %w", rel.ContributionID, err)
		}
	}
	return nil
}

func recomputeAndCleanupPGGraph(
	ctx context.Context,
	tx *ent.Tx,
	tenantID, knowledgeID int64,
	affectedRelationKeys []string,
) error {
	if len(affectedRelationKeys) > 0 {
		remainingEvidences, err := tx.KnowledgeGraphEvidence.Query().Where(
			knowledgegraphevidence.TenantIDEQ(tenantID),
			knowledgegraphevidence.KnowledgeIDEQ(knowledgeID),
			knowledgegraphevidence.RelationKeyIn(affectedRelationKeys...),
		).All(ctx)
		if err != nil {
			return fmt.Errorf("query remaining pg graph evidence: %w", err)
		}

		aggByKey, orphanRelKeys := aggregatePGSubgraphEvidence(affectedRelationKeys, remainingEvidences)
		for relKey, agg := range aggByKey {
			if _, err := tx.KnowledgeGraphRelation.Update().Where(
				knowledgegraphrelation.TenantIDEQ(tenantID),
				knowledgegraphrelation.KnowledgeIDEQ(knowledgeID),
				knowledgegraphrelation.KeyEQ(relKey),
			).SetConfidence(agg.confidence).
				SetStrength(agg.strength).
				Save(ctx); err != nil {
				return fmt.Errorf("update aggregated pg graph relation %q: %w", relKey, err)
			}
		}
		if len(orphanRelKeys) > 0 {
			if _, err := tx.KnowledgeGraphRelation.Delete().Where(
				knowledgegraphrelation.TenantIDEQ(tenantID),
				knowledgegraphrelation.KnowledgeIDEQ(knowledgeID),
				knowledgegraphrelation.KeyIn(orphanRelKeys...),
			).Exec(ctx); err != nil {
				return fmt.Errorf("delete orphan pg graph relations: %w", err)
			}
		}
	}

	// 清理不再被任何有效关系引用的孤立实体。
	activeRels, err := tx.KnowledgeGraphRelation.Query().Where(
		knowledgegraphrelation.TenantIDEQ(tenantID),
		knowledgegraphrelation.KnowledgeIDEQ(knowledgeID),
	).Select(knowledgegraphrelation.FieldSourceKey, knowledgegraphrelation.FieldTargetKey).All(ctx)
	if err != nil {
		return fmt.Errorf("query active pg graph relations for entity cleanup: %w", err)
	}
	activeEntityKeys := collectActiveEntityKeys(activeRels)
	deleteQuery := tx.KnowledgeGraphEntity.Delete().Where(
		knowledgegraphentity.TenantIDEQ(tenantID),
		knowledgegraphentity.KnowledgeIDEQ(knowledgeID),
	)
	if len(activeEntityKeys) > 0 {
		deleteQuery = deleteQuery.Where(knowledgegraphentity.KeyNotIn(activeEntityKeys...))
	}
	if _, err := deleteQuery.Exec(ctx); err != nil {
		return fmt.Errorf("delete orphan pg graph entities: %w", err)
	}
	return nil
}

type pgRelationEvidenceAggregate struct {
	supportCount     int
	confidence       float64
	strength         float64
	evidenceChunkIDs []int64
}

func aggregatePGSubgraphEvidence(
	affectedRelationKeys []string,
	evidences []*ent.KnowledgeGraphEvidence,
) (map[string]pgRelationEvidenceAggregate, []string) {
	byRel := make(map[string][]*ent.KnowledgeGraphEvidence, len(affectedRelationKeys))
	for _, ev := range evidences {
		if ev == nil || ev.RelationKey == "" {
			continue
		}
		byRel[ev.RelationKey] = append(byRel[ev.RelationKey], ev)
	}
	agg := make(map[string]pgRelationEvidenceAggregate, len(byRel))
	orphans := make([]string, 0)
	for _, key := range affectedRelationKeys {
		list := byRel[key]
		if len(list) == 0 {
			orphans = append(orphans, key)
			continue
		}
		agg[key] = computePGRelationEvidenceAggregate(list)
	}
	sort.Strings(orphans)
	return agg, orphans
}

func computePGRelationEvidenceAggregate(evidences []*ent.KnowledgeGraphEvidence) pgRelationEvidenceAggregate {
	var sumConfidence, sumStrength float64
	seenChunks := make(map[int64]struct{}, len(evidences))
	chunkIDs := make([]int64, 0, len(evidences))
	for _, ev := range evidences {
		sumConfidence += ev.Confidence
		sumStrength += ev.Strength
		if ev.ChunkID > 0 {
			if _, exists := seenChunks[ev.ChunkID]; !exists {
				seenChunks[ev.ChunkID] = struct{}{}
				chunkIDs = append(chunkIDs, ev.ChunkID)
			}
		}
	}
	count := len(evidences)
	if count == 0 {
		return pgRelationEvidenceAggregate{}
	}
	return pgRelationEvidenceAggregate{
		supportCount:     count,
		confidence:       sumConfidence / float64(count),
		strength:         sumStrength / float64(count),
		evidenceChunkIDs: chunkIDs,
	}
}

func collectActiveEntityKeys(relations []*ent.KnowledgeGraphRelation) []string {
	seen := make(map[string]struct{}, len(relations)*2)
	keys := make([]string, 0, len(relations)*2)
	for _, rel := range relations {
		if rel == nil {
			continue
		}
		for _, k := range []string{rel.SourceKey, rel.TargetKey} {
			if k == "" {
				continue
			}
			if _, ok := seen[k]; !ok {
				seen[k] = struct{}{}
				keys = append(keys, k)
			}
		}
	}
	sort.Strings(keys)
	return keys
}

func pgKnowledgeGraphScore(priorWeight, strength, confidence float64, supportCount int) float64 {
	if supportCount <= 0 {
		return 0
	}
	return math.Max(0, priorWeight) * strength * confidence * (1.0 + math.Log(float64(supportCount)))
}

func scoreAndBuildPGKnowledgeGraphHits(
	relations []*ent.KnowledgeGraphRelation,
	evidences []*ent.KnowledgeGraphEvidence,
	limit int,
) []knowledgebiz.KnowledgeGraphHit {
	evidencesByRel := make(map[string][]*ent.KnowledgeGraphEvidence, len(relations))
	for _, ev := range evidences {
		if ev == nil || ev.RelationKey == "" {
			continue
		}
		evidencesByRel[ev.RelationKey] = append(evidencesByRel[ev.RelationKey], ev)
	}

	hits := make([]knowledgebiz.KnowledgeGraphHit, 0, len(relations))
	for _, rel := range relations {
		if rel == nil || rel.Key == "" {
			continue
		}
		list := evidencesByRel[rel.Key]
		if len(list) == 0 {
			continue
		}
		agg := computePGRelationEvidenceAggregate(list)
		if len(agg.evidenceChunkIDs) == 0 {
			continue
		}
		metadata := map[string]string{}
		if rel.RelationType != "" {
			metadata["relation_type"] = rel.RelationType
		}
		hits = append(hits, knowledgebiz.KnowledgeGraphHit{
			Key:              rel.Key,
			EvidenceChunkIDs: agg.evidenceChunkIDs,
			Score:            pgKnowledgeGraphScore(rel.PriorWeight, agg.strength, agg.confidence, agg.supportCount),
			TokenCount:       rel.TokenCount,
			Metadata:         metadata,
		})
	}

	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return hits[i].Key < hits[j].Key
	})
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}
