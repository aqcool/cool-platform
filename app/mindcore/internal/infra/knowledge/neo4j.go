package knowledge

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/neo4j/neo4j-go-driver/v6/neo4j"
	neo4jconfig "github.com/neo4j/neo4j-go-driver/v6/neo4j/config"
)

const knowledgeRelationshipType = "KNOWLEDGE_RELATION"

type GraphEntity struct {
	Key         string
	Name        string
	EntityType  string
	Description string
	TokenCount  int
	Properties  map[string]any
}

type GraphRelation struct {
	Key            string
	SourceKey      string
	TargetKey      string
	RelationType   string
	Description    string
	ContributionID string
	TokenCount     int
	Confidence     float64
	Strength       float64
	PriorWeight    float64
	Properties     map[string]any
}

const knowledgeGraphReplaceChunkEvidenceQuery = `
OPTIONAL MATCH (evidence:KnowledgeEvidence)-[:SUPPORTS]->(relation:KnowledgeRelation)
WHERE evidence.tenant_id = $tenant_id
  AND evidence.knowledge_id = $knowledge_id
  AND ($item_id = 0 OR evidence.item_id = $item_id)
  AND ($chunk_id = 0 OR evidence.chunk_id = $chunk_id)
WITH collect(DISTINCT relation.key) AS relation_keys,
     collect(DISTINCT evidence) AS evidence_nodes
FOREACH (evidence IN evidence_nodes | DETACH DELETE evidence)
RETURN relation_keys`

const knowledgeGraphUpsertEntitiesQuery = `
UNWIND $entities AS row
MERGE (entity:KnowledgeEntity {
  tenant_id: $tenant_id,
  knowledge_id: $knowledge_id,
  key: row.key
})
SET entity.name = row.name,
    entity.entity_type = row.entity_type,
    entity.description = row.description,
    entity.token_count = row.token_count,
    entity.custom_properties_json = row.properties_json,
    entity.updated_at = datetime()`

const knowledgeGraphUpsertRelationsQuery = `
UNWIND $relations AS row
MATCH (source:KnowledgeEntity {
  tenant_id: $tenant_id,
  knowledge_id: $knowledge_id,
  key: row.source_key
})
MATCH (target:KnowledgeEntity {
  tenant_id: $tenant_id,
  knowledge_id: $knowledge_id,
  key: row.target_key
})
MERGE (relation:KnowledgeRelation {
  tenant_id: $tenant_id,
  knowledge_id: $knowledge_id,
  key: row.key
})
SET relation.source_key = row.source_key,
    relation.target_key = row.target_key,
    relation.relation_type = row.relation_type,
    relation.description = row.description,
    relation.token_count = row.token_count,
    relation.prior_weight = row.prior_weight,
    relation.custom_properties_json = row.properties_json,
    relation.updated_at = datetime()
MERGE (evidence:KnowledgeEvidence {
  tenant_id: $tenant_id,
  knowledge_id: $knowledge_id,
  contribution_id: row.contribution_id
})
SET evidence.item_id = $item_id,
    evidence.chunk_id = $chunk_id,
    evidence.confidence = row.confidence,
    evidence.strength = row.relation_strength,
    evidence.updated_at = datetime()
MERGE (evidence)-[:SUPPORTS]->(relation)`

const knowledgeGraphAggregateRelationsQuery = `
UNWIND $relation_keys AS relation_key
MATCH (relation:KnowledgeRelation {
  tenant_id: $tenant_id,
  knowledge_id: $knowledge_id,
  key: relation_key
})
OPTIONAL MATCH (evidence:KnowledgeEvidence)-[:SUPPORTS]->(relation)
WHERE evidence.tenant_id = $tenant_id
  AND evidence.knowledge_id = $knowledge_id
WITH relation, evidence
ORDER BY evidence.chunk_id ASC, evidence.contribution_id ASC
WITH relation, [value IN collect(evidence) WHERE value IS NOT NULL] AS evidences
WITH relation, evidences, size(evidences) AS support_count,
     CASE WHEN size(evidences) = 0 THEN 0.0
          ELSE reduce(total = 0.0, value IN evidences | total + coalesce(value.confidence, 0.0)) / toFloat(size(evidences))
     END AS confidence,
     CASE WHEN size(evidences) = 0 THEN 0.0
          ELSE reduce(total = 0.0, value IN evidences | total + coalesce(value.strength, 0.0)) / toFloat(size(evidences))
     END AS relation_strength,
     reduce(chunk_ids = [], value IN evidences |
       CASE WHEN value.chunk_id IN chunk_ids THEN chunk_ids ELSE chunk_ids + value.chunk_id END
     ) AS evidence_chunk_ids
WHERE support_count > 0
MATCH (source:KnowledgeEntity {
  tenant_id: $tenant_id,
  knowledge_id: $knowledge_id,
  key: relation.source_key
})
MATCH (target:KnowledgeEntity {
  tenant_id: $tenant_id,
  knowledge_id: $knowledge_id,
  key: relation.target_key
})
WITH relation, source, target, support_count, confidence, relation_strength, evidence_chunk_ids,
     coalesce(relation.prior_weight, 1.0) AS prior_weight
MERGE (source)-[edge:KNOWLEDGE_RELATION {
  tenant_id: $tenant_id,
  knowledge_id: $knowledge_id,
  key: relation.key
}]->(target)
SET relation.support_count = support_count,
    relation.evidence_chunk_ids = evidence_chunk_ids,
    relation.confidence = confidence,
    relation.relation_strength = relation_strength,
    relation.weight = prior_weight * relation_strength * confidence * (1.0 + log(toFloat(support_count))),
    edge.relation_type = relation.relation_type,
    edge.description = relation.description,
    edge.token_count = relation.token_count,
    edge.support_count = support_count,
    edge.evidence_chunk_ids = evidence_chunk_ids,
    edge.confidence = confidence,
    edge.relation_strength = relation_strength,
    edge.weight = prior_weight * relation_strength * confidence * (1.0 + log(toFloat(support_count))),
    edge.updated_at = datetime()`

const knowledgeGraphDeleteOrphanRelationsQuery = `
UNWIND $relation_keys AS relation_key
MATCH (relation:KnowledgeRelation {
  tenant_id: $tenant_id,
  knowledge_id: $knowledge_id,
  key: relation_key
})
WHERE NOT EXISTS { MATCH (:KnowledgeEvidence)-[:SUPPORTS]->(relation) }
OPTIONAL MATCH (:KnowledgeEntity)-[edge:KNOWLEDGE_RELATION {
  tenant_id: $tenant_id,
  knowledge_id: $knowledge_id,
  key: relation.key
}]->(:KnowledgeEntity)
DELETE edge
DETACH DELETE relation`

const knowledgeGraphDeleteOrphanEntitiesQuery = `
MATCH (entity:KnowledgeEntity)
WHERE entity.tenant_id = $tenant_id
  AND entity.knowledge_id = $knowledge_id
  AND NOT (entity)-[:KNOWLEDGE_RELATION]-()
DELETE entity`

const knowledgeGraphDeleteKnowledgeQuery = `
MATCH (node)
WHERE node.tenant_id = $tenant_id
  AND node.knowledge_id = $knowledge_id
  AND (node:KnowledgeEntity OR node:KnowledgeRelation OR node:KnowledgeEvidence)
DETACH DELETE node`

type Neo4jGraphStore struct {
	driver   neo4j.Driver
	database string
	timeout  time.Duration

	schemaMu    sync.Mutex
	schemaReady bool
	schemaExec  func(context.Context, string) error
}

func NewNeo4jGraphStore(cfg *conf.KnowledgeNeo4j) (*Neo4jGraphStore, error) {
	if cfg == nil {
		return nil, fmt.Errorf("knowledge neo4j configuration is required")
	}
	uri := strings.TrimSpace(cfg.URI)
	parsed, err := url.Parse(uri)
	if err != nil || parsed.Host == "" {
		return nil, fmt.Errorf("knowledge neo4j uri is invalid")
	}
	switch parsed.Scheme {
	case "neo4j", "neo4j+s", "neo4j+ssc", "bolt", "bolt+s", "bolt+ssc":
	default:
		return nil, fmt.Errorf("knowledge neo4j uri uses unsupported scheme %q", parsed.Scheme)
	}
	username := strings.TrimSpace(cfg.Username)
	password := strings.TrimSpace(os.Getenv("NEO4J_PASSWORD"))
	if password == "" {
		password = strings.TrimSpace(cfg.Password)
	}
	if username == "" || password == "" {
		return nil, fmt.Errorf("knowledge neo4j username and password are required")
	}
	timeout := knowledgeRuntimeTimeout(cfg.TimeoutSeconds)
	driver, err := neo4j.NewDriver(uri, neo4j.BasicAuth(username, password, ""), func(driverConfig *neo4jconfig.Config) {
		driverConfig.MaxTransactionRetryTime = timeout
		driverConfig.ConnectionAcquisitionTimeout = timeout
	})
	if err != nil {
		return nil, fmt.Errorf("create neo4j knowledge driver: %w", err)
	}
	database := strings.TrimSpace(cfg.Database)
	if database == "" {
		database = "neo4j"
	}
	return &Neo4jGraphStore{driver: driver, database: database, timeout: timeout}, nil
}

func (s *Neo4jGraphStore) Close(ctx context.Context) error {
	if s == nil || s.driver == nil {
		return nil
	}
	return s.driver.Close(ctx)
}

func (s *Neo4jGraphStore) Expand(ctx context.Context, req knowledgebiz.KnowledgeGraphSearchRequest) ([]knowledgebiz.KnowledgeGraphHit, error) {
	if s == nil || s.driver == nil {
		return nil, knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if req.TenantID <= 0 || req.KnowledgeID <= 0 {
		return nil, fmt.Errorf("neo4j knowledge search requires tenant_id and knowledge_id")
	}
	if req.Limit < 1 || req.Limit > 200 {
		return nil, fmt.Errorf("neo4j knowledge search limit must be between 1 and 200")
	}
	if len(req.EntityKeys) == 0 && len(req.RelationKeys) == 0 {
		return []knowledgebiz.KnowledgeGraphHit{}, nil
	}
	query, err := buildKnowledgeGraphExpandQuery(req.Hops)
	if err != nil {
		return nil, err
	}
	if err := s.ensureSchema(ctx); err != nil {
		return nil, err
	}
	result, err := neo4j.ExecuteQuery[*neo4j.EagerResult](ctx, s.driver, query, map[string]any{
		"tenant_id": req.TenantID, "knowledge_id": req.KnowledgeID,
		"entity_keys": UniqueKeys(req.EntityKeys), "relation_keys": UniqueKeys(req.RelationKeys),
		"limit": req.Limit,
	}, neo4j.EagerResultTransformer, neo4j.ExecuteQueryWithDatabase(s.database), neo4j.ExecuteQueryWithReadersRouting())
	if err != nil {
		return nil, fmt.Errorf("query neo4j knowledge graph: %w", err)
	}
	hits := make([]knowledgebiz.KnowledgeGraphHit, 0, len(result.Records))
	for _, record := range result.Records {
		if record == nil {
			continue
		}
		hit, decodeErr := decodeKnowledgeGraphHit(record.AsMap())
		if decodeErr != nil {
			return nil, decodeErr
		}
		if hit.Key != "" && len(hit.EvidenceChunkIDs) > 0 {
			hits = append(hits, hit)
		}
	}
	return hits, nil
}

// UpsertChunk replaces only the graph evidence contributed by one chunk, then
// recomputes the canonical relation aggregate. Other chunks supporting the same
// relation remain intact.
func (s *Neo4jGraphStore) UpsertChunk(
	ctx context.Context,
	tenantID, knowledgeID, itemID, chunkID int64,
	entities []GraphEntity,
	relations []GraphRelation,
) error {
	if s == nil || s.driver == nil {
		return knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if tenantID <= 0 || knowledgeID <= 0 || itemID <= 0 || chunkID <= 0 {
		return fmt.Errorf("neo4j knowledge graph upsert requires tenant_id, knowledge_id, item_id and chunk_id")
	}
	entityRows, relationRows, err := prepareKnowledgeGraphRows(entities, relations)
	if err != nil {
		return err
	}
	if err := s.ensureSchema(ctx); err != nil {
		return err
	}
	writeCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	session := s.driver.NewSession(writeCtx, neo4j.SessionConfig{
		AccessMode: neo4j.AccessModeWrite, DatabaseName: s.database,
		BookmarkManager: s.driver.ExecuteQueryBookmarkManager(),
	})
	defer session.Close(writeCtx)
	_, err = session.ExecuteWrite(writeCtx, func(tx neo4j.ManagedTransaction) (any, error) {
		params := map[string]any{
			"tenant_id": tenantID, "knowledge_id": knowledgeID,
			"item_id": itemID, "chunk_id": chunkID,
		}
		oldKeys, err := replaceKnowledgeGraphEvidence(writeCtx, tx, params)
		if err != nil {
			return nil, err
		}
		if len(entityRows) > 0 {
			params["entities"] = entityRows
			if err := consumeKnowledgeGraphQuery(writeCtx, tx, knowledgeGraphUpsertEntitiesQuery, params); err != nil {
				return nil, err
			}
		}
		if len(relationRows) > 0 {
			params["relations"] = relationRows
			if err := consumeKnowledgeGraphQuery(writeCtx, tx, knowledgeGraphUpsertRelationsQuery, params); err != nil {
				return nil, err
			}
		}
		keys := append(oldKeys, knowledgeGraphRelationKeys(relationRows)...)
		params["relation_keys"] = UniqueKeys(keys)
		if err := refreshKnowledgeGraphAggregates(writeCtx, tx, params); err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return fmt.Errorf("upsert neo4j knowledge graph chunk: %w", err)
	}
	return nil
}

// DeleteScope removes graph contributions by knowledge, item, or chunk. A full
// knowledge deletion is direct; narrower deletion recomputes relations still
// supported by remaining evidence.
func (s *Neo4jGraphStore) DeleteScope(ctx context.Context, scope IndexScope) error {
	if s == nil || s.driver == nil {
		return knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if scope.TenantID <= 0 || scope.KnowledgeID <= 0 {
		return fmt.Errorf("neo4j knowledge graph delete requires tenant_id and knowledge_id")
	}
	if err := s.ensureSchema(ctx); err != nil {
		return err
	}
	writeCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	session := s.driver.NewSession(writeCtx, neo4j.SessionConfig{
		AccessMode: neo4j.AccessModeWrite, DatabaseName: s.database,
		BookmarkManager: s.driver.ExecuteQueryBookmarkManager(),
	})
	defer session.Close(writeCtx)
	_, err := session.ExecuteWrite(writeCtx, func(tx neo4j.ManagedTransaction) (any, error) {
		params := map[string]any{
			"tenant_id": scope.TenantID, "knowledge_id": scope.KnowledgeID,
			"item_id": scope.ItemID, "chunk_id": scope.ChunkID,
		}
		if scope.ItemID == 0 && scope.ChunkID == 0 {
			return nil, consumeKnowledgeGraphQuery(writeCtx, tx, knowledgeGraphDeleteKnowledgeQuery, params)
		}
		keys, err := replaceKnowledgeGraphEvidence(writeCtx, tx, params)
		if err != nil {
			return nil, err
		}
		params["relation_keys"] = UniqueKeys(keys)
		if err := refreshKnowledgeGraphAggregates(writeCtx, tx, params); err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return fmt.Errorf("delete neo4j knowledge graph scope: %w", err)
	}
	return nil
}

func prepareKnowledgeGraphRows(
	entities []GraphEntity,
	relations []GraphRelation,
) ([]map[string]any, []map[string]any, error) {
	entityKeys := make(map[string]struct{}, len(entities))
	entityRows := make([]map[string]any, 0, len(entities))
	for index, entity := range entities {
		key, name, entityType := strings.TrimSpace(entity.Key), strings.TrimSpace(entity.Name), strings.TrimSpace(entity.EntityType)
		if key == "" || name == "" || entityType == "" {
			return nil, nil, fmt.Errorf("knowledge graph entity %d requires key, name and entity type", index)
		}
		if _, exists := entityKeys[key]; exists {
			return nil, nil, fmt.Errorf("knowledge graph entity key %q is duplicated", key)
		}
		entityKeys[key] = struct{}{}
		propertiesJSON, err := knowledgeGraphPropertiesJSON(entity.Properties)
		if err != nil {
			return nil, nil, fmt.Errorf("knowledge graph entity %q properties: %w", key, err)
		}
		entityRows = append(entityRows, map[string]any{
			"key": key, "name": name, "entity_type": entityType,
			"description": strings.TrimSpace(entity.Description), "token_count": max(entity.TokenCount, 0),
			"properties_json": propertiesJSON,
		})
	}
	sort.Slice(entityRows, func(i, j int) bool { return entityRows[i]["key"].(string) < entityRows[j]["key"].(string) })

	contributionIDs := make(map[string]struct{}, len(relations))
	relationRows := make([]map[string]any, 0, len(relations))
	for index, relation := range relations {
		key := strings.TrimSpace(relation.Key)
		sourceKey, targetKey := strings.TrimSpace(relation.SourceKey), strings.TrimSpace(relation.TargetKey)
		relationType, contributionID := strings.TrimSpace(relation.RelationType), strings.TrimSpace(relation.ContributionID)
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
		propertiesJSON, err := knowledgeGraphPropertiesJSON(relation.Properties)
		if err != nil {
			return nil, nil, fmt.Errorf("knowledge graph relation %q properties: %w", key, err)
		}
		relationRows = append(relationRows, map[string]any{
			"key": key, "source_key": sourceKey, "target_key": targetKey, "relation_type": relationType,
			"description": strings.TrimSpace(relation.Description), "contribution_id": contributionID,
			"token_count": max(relation.TokenCount, 0), "confidence": ClampFloat(relation.Confidence),
			"relation_strength": ClampFloat(relation.Strength), "prior_weight": math.Max(0, relation.PriorWeight),
			"properties_json": propertiesJSON,
		})
	}
	sort.Slice(relationRows, func(i, j int) bool {
		if relationRows[i]["key"] == relationRows[j]["key"] {
			return relationRows[i]["contribution_id"].(string) < relationRows[j]["contribution_id"].(string)
		}
		return relationRows[i]["key"].(string) < relationRows[j]["key"].(string)
	})
	return entityRows, relationRows, nil
}

func knowledgeGraphPropertiesJSON(properties map[string]any) (string, error) {
	if properties == nil {
		properties = map[string]any{}
	}
	payload, err := json.Marshal(properties)
	if err != nil {
		return "", err
	}
	return string(payload), nil
}

func replaceKnowledgeGraphEvidence(ctx context.Context, tx neo4j.ManagedTransaction, params map[string]any) ([]string, error) {
	result, err := tx.Run(ctx, knowledgeGraphReplaceChunkEvidenceQuery, params)
	if err != nil {
		return nil, err
	}
	record, err := result.Single(ctx)
	if err != nil {
		return nil, err
	}
	value, _ := record.Get("relation_keys")
	return knowledgeStringValues(value), nil
}

func refreshKnowledgeGraphAggregates(ctx context.Context, tx neo4j.ManagedTransaction, params map[string]any) error {
	keys, _ := params["relation_keys"].([]string)
	if len(keys) > 0 {
		if err := consumeKnowledgeGraphQuery(ctx, tx, knowledgeGraphAggregateRelationsQuery, params); err != nil {
			return err
		}
		if err := consumeKnowledgeGraphQuery(ctx, tx, knowledgeGraphDeleteOrphanRelationsQuery, params); err != nil {
			return err
		}
	}
	return consumeKnowledgeGraphQuery(ctx, tx, knowledgeGraphDeleteOrphanEntitiesQuery, params)
}

func consumeKnowledgeGraphQuery(ctx context.Context, tx neo4j.ManagedTransaction, query string, params map[string]any) error {
	result, err := tx.Run(ctx, query, params)
	if err != nil {
		return err
	}
	_, err = result.Consume(ctx)
	return err
}

func knowledgeGraphRelationKeys(rows []map[string]any) []string {
	keys := make([]string, 0, len(rows))
	for _, row := range rows {
		if key, _ := row["key"].(string); key != "" {
			keys = append(keys, key)
		}
	}
	return keys
}

func knowledgeStringValues(value any) []string {
	values := knowledgeSlice(value)
	result := make([]string, 0, len(values))
	for _, item := range values {
		if text := strings.TrimSpace(knowledgeString(item)); text != "" {
			result = append(result, text)
		}
	}
	return result
}

func ClampFloat(value float64) float64 {
	if math.IsNaN(value) || value < 0 {
		return 0
	}
	if math.IsInf(value, 1) || value > 1 {
		return 1
	}
	return value
}

func (s *Neo4jGraphStore) ensureSchema(ctx context.Context) error {
	s.schemaMu.Lock()
	defer s.schemaMu.Unlock()
	if s.schemaReady {
		return nil
	}
	statements := []string{
		"CREATE CONSTRAINT knowledge_entity_scope_key IF NOT EXISTS FOR (entity:KnowledgeEntity) REQUIRE (entity.tenant_id, entity.knowledge_id, entity.key) IS UNIQUE",
		"CREATE CONSTRAINT knowledge_relation_scope_key IF NOT EXISTS FOR (relation:KnowledgeRelation) REQUIRE (relation.tenant_id, relation.knowledge_id, relation.key) IS UNIQUE",
		"CREATE CONSTRAINT knowledge_evidence_scope_key IF NOT EXISTS FOR (evidence:KnowledgeEvidence) REQUIRE (evidence.tenant_id, evidence.knowledge_id, evidence.contribution_id) IS UNIQUE",
		"CREATE INDEX knowledge_edge_scope_key IF NOT EXISTS FOR ()-[rel:KNOWLEDGE_RELATION]-() ON (rel.tenant_id, rel.knowledge_id, rel.key)",
	}
	for _, statement := range statements {
		if err := s.execSchemaStatement(ctx, statement); err != nil {
			// 建索引失败不缓存错误状态，避免短暂网络抖动导致实例永久不可用。
			return fmt.Errorf("ensure neo4j knowledge schema: %w", err)
		}
	}
	s.schemaReady = true
	return nil
}

func (s *Neo4jGraphStore) execSchemaStatement(ctx context.Context, statement string) error {
	if s.schemaExec != nil {
		return s.schemaExec(ctx, statement)
	}
	_, err := neo4j.ExecuteQuery[*neo4j.EagerResult](ctx, s.driver, statement, nil, neo4j.EagerResultTransformer,
		neo4j.ExecuteQueryWithDatabase(s.database), neo4j.ExecuteQueryWithWritersRouting())
	return err
}

func buildKnowledgeGraphExpandQuery(hops int) (string, error) {
	if hops < 1 || hops > 5 {
		return "", fmt.Errorf("knowledge graph hops must be between 1 and 5")
	}
	return fmt.Sprintf(`
CALL {
  WITH $entity_keys AS entity_keys
  MATCH (seed:KnowledgeEntity)
  WHERE seed.tenant_id = $tenant_id
    AND seed.knowledge_id = $knowledge_id
    AND seed.key IN entity_keys
  MATCH path = (seed)-[:%s*1..%d]-(neighbor:KnowledgeEntity)
  WHERE neighbor.tenant_id = $tenant_id
    AND neighbor.knowledge_id = $knowledge_id
    AND all(rel IN relationships(path) WHERE
      rel.tenant_id = $tenant_id AND rel.knowledge_id = $knowledge_id)
  UNWIND relationships(path) AS rel
  RETURN rel
  UNION
  WITH $relation_keys AS relation_keys
  MATCH ()-[rel:%s]->()
  WHERE rel.tenant_id = $tenant_id
    AND rel.knowledge_id = $knowledge_id
    AND rel.key IN $relation_keys
  RETURN rel
}
WITH DISTINCT rel
RETURN rel.key AS key,
       coalesce(rel.evidence_chunk_ids, []) AS evidence_chunk_ids,
       coalesce(rel.weight, rel.confidence, 0.0) AS score,
       coalesce(rel.token_count, 0) AS token_count,
       coalesce(rel.relation_type, '') AS relation_type
ORDER BY score DESC, key ASC
LIMIT $limit`, knowledgeRelationshipType, hops, knowledgeRelationshipType), nil
}

func decodeKnowledgeGraphHit(record map[string]any) (knowledgebiz.KnowledgeGraphHit, error) {
	hit := knowledgebiz.KnowledgeGraphHit{
		Key: knowledgeString(record["key"]), Score: knowledgeGraphFloat(record["score"]),
		TokenCount: int(knowledgeInt64(record["token_count"])), Metadata: map[string]string{},
	}
	if relationType := knowledgeString(record["relation_type"]); relationType != "" {
		hit.Metadata["relation_type"] = relationType
	}
	seen := map[int64]struct{}{}
	for _, value := range knowledgeSlice(record["evidence_chunk_ids"]) {
		id := knowledgeInt64(value)
		if id <= 0 {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		hit.EvidenceChunkIDs = append(hit.EvidenceChunkIDs, id)
	}
	if hit.Key == "" {
		return hit, fmt.Errorf("neo4j knowledge graph hit is missing key")
	}
	return hit, nil
}

func knowledgeSlice(value any) []any {
	switch values := value.(type) {
	case []any:
		return values
	case []int64:
		result := make([]any, len(values))
		for index := range values {
			result[index] = values[index]
		}
		return result
	default:
		return nil
	}
}

func knowledgeGraphFloat(value any) float64 {
	result, _ := knowledgeFloat64(value)
	return result
}

func UniqueKeys(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
