package knowledge

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"golang.org/x/sync/errgroup"
)

type KnowledgeVectorNamespace string

const (
	KnowledgeVectorNamespaceChunk    KnowledgeVectorNamespace = "chunk"
	KnowledgeVectorNamespaceEntity   KnowledgeVectorNamespace = "entity"
	KnowledgeVectorNamespaceRelation KnowledgeVectorNamespace = "relation"
	KnowledgeVectorNamespaceMedia    KnowledgeVectorNamespace = "media"
	maxKnowledgeVectorCandidateLimit                          = 800
)

type KnowledgeVectorSearchRequest struct {
	TenantID       int64
	KnowledgeID    int64
	Namespace      KnowledgeVectorNamespace
	Query          string
	Limit          int
	ScoreThreshold float64
	MetadataFilter map[string]any
}

type KnowledgeVectorHit struct {
	Key        string
	ChunkID    int64
	Score      float64
	TokenCount int
	Metadata   map[string]string
}

type KnowledgeVectorStore interface {
	Search(context.Context, KnowledgeVectorSearchRequest) ([]KnowledgeVectorHit, error)
}

type KnowledgeGraphSearchRequest struct {
	TenantID       int64
	KnowledgeID    int64
	EntityKeys     []string
	RelationKeys   []string
	Hops           int
	Limit          int
	MetadataFilter map[string]any
}

type KnowledgeGraphHit struct {
	Key              string
	EvidenceChunkIDs []int64
	Score            float64
	TokenCount       int
	Metadata         map[string]string
}

type KnowledgeGraphStore interface {
	Expand(context.Context, KnowledgeGraphSearchRequest) ([]KnowledgeGraphHit, error)
}

type KnowledgeTemporalSearchRequest struct {
	TenantID       int64
	KnowledgeID    int64
	SeedChunkIDs   []int64
	Limit          int
	MetadataFilter map[string]any
}

type KnowledgeTemporalHit struct {
	SeedChunkID int64
	ChunkID     int64
	Score       float64
}

// KnowledgeTemporalStore expands retrieved media evidence along the source
// timeline. It is deliberately separate from semantic graph traversal: time
// adjacency is deterministic and must not depend on an LLM-extracted edge.
type KnowledgeTemporalStore interface {
	ExpandTemporal(context.Context, KnowledgeTemporalSearchRequest) ([]KnowledgeTemporalHit, error)
}

type KnowledgeLexicalSearchRequest struct {
	TenantID       int64
	KnowledgeID    int64
	Query          string
	Limit          int
	MetadataFilter map[string]any
}

type KnowledgeLexicalStore interface {
	SearchLexical(context.Context, KnowledgeLexicalSearchRequest) ([]KnowledgeVectorHit, error)
}

type KnowledgeChunkStore interface {
	GetChunks(context.Context, int64, int64, []int64, map[string]any) ([]*external.RetrievedChunk, error)
}

type KnowledgeReranker interface {
	Rerank(context.Context, int64, string, []*external.RetrievedChunk, string) ([]*external.RetrievedChunk, error)
}

type KnowledgeVisualVerifier interface {
	Verify(context.Context, int64, int64, string, []*external.RetrievedChunk, int) ([]*external.RetrievedChunk, error)
}

type HybridKnowledgeRetriever struct {
	vectors  KnowledgeVectorStore
	graph    KnowledgeGraphStore
	lexical  KnowledgeLexicalStore
	chunks   KnowledgeChunkStore
	reranker KnowledgeReranker
	temporal KnowledgeTemporalStore
	visual   KnowledgeVisualVerifier
}

type KnowledgeRetrievalOption func(*HybridKnowledgeRetriever)

func WithKnowledgeLexicalStore(store KnowledgeLexicalStore) KnowledgeRetrievalOption {
	return func(retriever *HybridKnowledgeRetriever) { retriever.lexical = store }
}

func WithKnowledgeTemporalStore(store KnowledgeTemporalStore) KnowledgeRetrievalOption {
	return func(retriever *HybridKnowledgeRetriever) { retriever.temporal = store }
}

func WithKnowledgeVisualVerifier(verifier KnowledgeVisualVerifier) KnowledgeRetrievalOption {
	return func(retriever *HybridKnowledgeRetriever) { retriever.visual = verifier }
}

func NewHybridKnowledgeRetriever(vectors KnowledgeVectorStore, graph KnowledgeGraphStore, chunks KnowledgeChunkStore, reranker KnowledgeReranker, options ...KnowledgeRetrievalOption) *HybridKnowledgeRetriever {
	result := &HybridKnowledgeRetriever{vectors: vectors, graph: graph, chunks: chunks, reranker: reranker}
	for _, option := range options {
		if option != nil {
			option(result)
		}
	}
	return result
}

func (r *HybridKnowledgeRetriever) Retrieve(ctx context.Context, req external.KnowledgeSearchRequest) ([]*external.RetrievedChunk, error) {
	if r == nil || r.vectors == nil || r.chunks == nil {
		return nil, ErrKnowledgeRetrievalUnavailable
	}
	query := strings.TrimSpace(req.Query)
	if req.KnowledgeID <= 0 || query == "" {
		return nil, knowledgeInvalid("知识库搜索需要 knowledge_id 和 query")
	}
	config, err := normalizedKnowledgeSearchConfig(req.Config)
	if err != nil {
		return nil, err
	}
	if config.QueryMode == "graph" && r.graph == nil {
		return nil, ErrKnowledgeRetrievalUnavailable
	}

	runVector := config.QueryMode == "vector" || config.QueryMode == "hybrid"
	// hybrid 模式下未配置图谱存储时平滑跳过图谱召回，避免阻断向量与词法检索。
	runGraph := (config.QueryMode == "graph" || config.QueryMode == "hybrid") && r.graph != nil
	runLexical := runVector && r.lexical != nil

	var (
		textHits     []KnowledgeVectorHit
		mediaHits    []KnowledgeVectorHit
		lexicalHits  []KnowledgeVectorHit
		entityHits   []KnowledgeVectorHit
		relationHits []KnowledgeVectorHit
	)
	candidateLimit := min(max(config.VectorTopK, config.ChunkTopK)*4, maxKnowledgeVectorCandidateLimit)
	group, groupCtx := errgroup.WithContext(ctx)
	if runVector {
		group.Go(func() error {
			hits, searchErr := r.vectors.Search(groupCtx, KnowledgeVectorSearchRequest{
				TenantID: req.TenantID, KnowledgeID: req.KnowledgeID, Namespace: KnowledgeVectorNamespaceChunk,
				Query: query, Limit: candidateLimit, ScoreThreshold: config.ScoreThreshold, MetadataFilter: config.MetadataFilter,
			})
			if searchErr != nil {
				return fmt.Errorf("search chunk vectors: %w", searchErr)
			}
			textHits = hits
			return nil
		})
		group.Go(func() error {
			hits, searchErr := r.vectors.Search(groupCtx, KnowledgeVectorSearchRequest{
				TenantID: req.TenantID, KnowledgeID: req.KnowledgeID, Namespace: KnowledgeVectorNamespaceMedia,
				Query: query, Limit: candidateLimit, ScoreThreshold: config.ScoreThreshold, MetadataFilter: config.MetadataFilter,
			})
			if searchErr != nil {
				return fmt.Errorf("search media vectors: %w", searchErr)
			}
			mediaHits = hits
			return nil
		})
	}
	if runLexical {
		group.Go(func() error {
			hits, searchErr := r.lexical.SearchLexical(groupCtx, KnowledgeLexicalSearchRequest{
				TenantID: req.TenantID, KnowledgeID: req.KnowledgeID,
				Query: query, Limit: candidateLimit, MetadataFilter: config.MetadataFilter,
			})
			if searchErr != nil {
				return fmt.Errorf("search lexical chunks: %w", searchErr)
			}
			lexicalHits = hits
			return nil
		})
	}
	if runGraph {
		group.Go(func() error {
			hits, searchErr := r.vectors.Search(groupCtx, KnowledgeVectorSearchRequest{
				TenantID: req.TenantID, KnowledgeID: req.KnowledgeID, Namespace: KnowledgeVectorNamespaceEntity,
				Query: query, Limit: config.EntityTopK, ScoreThreshold: config.ScoreThreshold, MetadataFilter: config.MetadataFilter,
			})
			if searchErr != nil {
				return fmt.Errorf("search entity vectors: %w", searchErr)
			}
			entityHits = hits
			return nil
		})
		group.Go(func() error {
			hits, searchErr := r.vectors.Search(groupCtx, KnowledgeVectorSearchRequest{
				TenantID: req.TenantID, KnowledgeID: req.KnowledgeID, Namespace: KnowledgeVectorNamespaceRelation,
				Query: query, Limit: config.RelationTopK, ScoreThreshold: config.ScoreThreshold, MetadataFilter: config.MetadataFilter,
			})
			if searchErr != nil {
				return fmt.Errorf("search relation vectors: %w", searchErr)
			}
			relationHits = hits
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}

	entityTokens, relationTokens := 0, 0
	var graphRankedIDs []int64
	if runGraph {
		entityKeys := budgetKnowledgeVectorKeys(entityHits, config.MaxEntityTokens, &entityTokens)
		relationKeys := budgetKnowledgeVectorKeys(relationHits, config.MaxRelationTokens, &relationTokens)
		graphHits, expandErr := r.graph.Expand(ctx, KnowledgeGraphSearchRequest{
			TenantID: req.TenantID, KnowledgeID: req.KnowledgeID, EntityKeys: entityKeys, RelationKeys: relationKeys,
			Hops: config.GraphHops, Limit: config.ChunkTopK, MetadataFilter: config.MetadataFilter,
		})
		if expandErr != nil {
			return nil, fmt.Errorf("expand knowledge graph: %w", expandErr)
		}
		graphRankedIDs = rankKnowledgeGraphHits(graphHits, config.ScoreThreshold)
	}

	textRankedIDs := rankKnowledgeVectorHits(textHits, config.ScoreThreshold)
	mediaRankedIDs := rankKnowledgeVectorHits(mediaHits, config.ScoreThreshold)
	lexicalRankedIDs := rankKnowledgeVectorHits(lexicalHits, 0)

	var temporalRankedIDs []int64
	if r.temporal != nil {
		seedIDs := collectUniqueChunkIDs(textRankedIDs, mediaRankedIDs, lexicalRankedIDs, graphRankedIDs)
		if len(seedIDs) > 0 {
			temporalHits, expandErr := r.temporal.ExpandTemporal(ctx, KnowledgeTemporalSearchRequest{
				TenantID: req.TenantID, KnowledgeID: req.KnowledgeID, SeedChunkIDs: seedIDs,
				Limit: max(config.ChunkTopK*3, config.ChunkTopK), MetadataFilter: config.MetadataFilter,
			})
			if expandErr != nil {
				return nil, fmt.Errorf("expand media timeline: %w", expandErr)
			}
			temporalRankedIDs = rankKnowledgeTemporalHits(temporalHits)
		}
	}

	// 统一使用 RRF 按各路排名融合并归一化到 [0, 1]，避免图谱无界高分碾压向量分。
	chunkScores := fuseKnowledgeRRF(
		knowledgeRRFChannel{chunkIDs: textRankedIDs, weight: 1.0},
		knowledgeRRFChannel{chunkIDs: mediaRankedIDs, weight: 0.8},
		knowledgeRRFChannel{chunkIDs: lexicalRankedIDs, weight: 1.0},
		knowledgeRRFChannel{chunkIDs: graphRankedIDs, weight: 0.9},
		knowledgeRRFChannel{chunkIDs: temporalRankedIDs, weight: 0.7},
	)

	ids := make([]int64, 0, len(chunkScores))
	for id := range chunkScores {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if chunkScores[ids[i]] == chunkScores[ids[j]] {
			return ids[i] < ids[j]
		}
		return chunkScores[ids[i]] > chunkScores[ids[j]]
	})
	// 水合多于最终 top-k 的候选池，既能回填被 PostgreSQL 过滤掉的行，也能为 Rerank 提供充足候选。
	hydrationLimit := min(max(config.ChunkTopK*3, 50), maxKnowledgeVectorCandidateLimit)
	if len(ids) > hydrationLimit {
		ids = ids[:hydrationLimit]
	}
	chunks, err := r.chunks.GetChunks(ctx, req.TenantID, req.KnowledgeID, ids, config.MetadataFilter)
	if err != nil {
		return nil, fmt.Errorf("load retrieved chunks: %w", err)
	}
	byID := make(map[int64]*external.RetrievedChunk, len(chunks))
	for _, item := range chunks {
		if item != nil {
			byID[item.ID] = item
		}
	}
	candidates := make([]*external.RetrievedChunk, 0, len(ids))
	for _, id := range ids {
		item := byID[id]
		if item == nil {
			continue
		}
		clone := cloneRetrievedChunk(item)
		clone.Score = chunkScores[id]
		if clone.TokenCount <= 0 {
			clone.TokenCount = estimateKnowledgeTokens(clone.Content)
		}
		candidates = append(candidates, clone)
	}
	if config.RerankEnabled {
		if r.reranker == nil {
			return nil, fmt.Errorf("knowledge reranker is enabled but not configured")
		}
		if len(candidates) > 0 {
			// 先用精炼子块内容送入 Cross-Encoder Rerank，避免超长父块触发截断，再恢复父块全文。
			fullByID := make(map[int64]*external.RetrievedChunk, len(candidates))
			rerankInputs := make([]*external.RetrievedChunk, 0, len(candidates))
			for _, candidate := range candidates {
				fullByID[candidate.ID] = candidate
				rerankCandidate := cloneRetrievedChunk(candidate)
				if childContent := strings.TrimSpace(rerankCandidate.Metadata["child_content"]); childContent != "" {
					rerankCandidate.Content = childContent
				}
				rerankInputs = append(rerankInputs, rerankCandidate)
			}
			reranked, rerankErr := r.reranker.Rerank(ctx, req.TenantID, query, rerankInputs, config.RerankModelRef)
			if rerankErr != nil {
				return nil, fmt.Errorf("rerank knowledge chunks: %w", rerankErr)
			}
			restored := make([]*external.RetrievedChunk, 0, len(reranked))
			for _, item := range reranked {
				if item == nil {
					continue
				}
				if full, ok := fullByID[item.ID]; ok {
					restoredItem := cloneRetrievedChunk(full)
					restoredItem.Score = item.Score
					restored = append(restored, restoredItem)
				} else {
					restored = append(restored, item)
				}
			}
			candidates = restored
		}
	}

	ordered := make([]*external.RetrievedChunk, 0, min(len(candidates), config.ChunkTopK))
	seenContexts := make(map[string]struct{}, len(candidates))
	chunkTokens := 0
	totalTokens := entityTokens + relationTokens
	for _, item := range candidates {
		if len(ordered) >= config.ChunkTopK {
			break
		}
		if item == nil {
			continue
		}
		contextID := strconv.FormatInt(item.ID, 10)
		if item.Metadata != nil && strings.TrimSpace(item.Metadata["context_chunk_id"]) != "" {
			contextID = item.Metadata["context_chunk_id"]
		}
		if _, exists := seenContexts[contextID]; exists {
			continue
		}
		tokens := item.TokenCount
		if tokens <= 0 {
			tokens = estimateKnowledgeTokens(item.Content)
		}
		if chunkTokens+tokens > config.MaxChunkTokens || totalTokens+tokens > config.MaxTotalTokens {
			continue
		}
		clone := cloneRetrievedChunk(item)
		clone.TokenCount = tokens
		ordered = append(ordered, clone)
		seenContexts[contextID] = struct{}{}
		chunkTokens += tokens
		totalTokens += tokens
	}
	if config.VisualVerificationEnabled {
		if r.visual == nil {
			return nil, fmt.Errorf("knowledge visual verification is enabled but not configured")
		}
		ordered, err = r.visual.Verify(ctx, req.TenantID, req.KnowledgeID, query, ordered, config.VisualVerificationTopK)
		if err != nil {
			return nil, fmt.Errorf("verify visual knowledge candidates: %w", err)
		}
	}
	return ordered, nil
}

type knowledgeRRFChannel struct {
	chunkIDs []int64
	weight   float64
}

func fuseKnowledgeRRF(channels ...knowledgeRRFChannel) map[int64]float64 {
	const rrfK = 60.0
	maximum := 0.0
	for _, ch := range channels {
		if len(ch.chunkIDs) > 0 && ch.weight > 0 {
			maximum += ch.weight / (rrfK + 1.0)
		}
	}
	result := make(map[int64]float64)
	if maximum == 0 {
		return result
	}
	for _, ch := range channels {
		if len(ch.chunkIDs) == 0 || ch.weight <= 0 {
			continue
		}
		seen := make(map[int64]struct{}, len(ch.chunkIDs))
		rank := 0
		for _, chunkID := range ch.chunkIDs {
			if chunkID <= 0 {
				continue
			}
			if _, exists := seen[chunkID]; exists {
				continue
			}
			seen[chunkID] = struct{}{}
			rank++
			result[chunkID] += ch.weight / (rrfK + float64(rank))
		}
	}
	for chunkID, score := range result {
		normalized := score / maximum
		if normalized > 1.0 {
			normalized = 1.0
		}
		result[chunkID] = normalized
	}
	return result
}

func rankKnowledgeVectorHits(hits []KnowledgeVectorHit, threshold float64) []int64 {
	if len(hits) == 0 {
		return nil
	}
	ranked := make([]int64, 0, len(hits))
	seen := make(map[int64]struct{}, len(hits))
	for _, hit := range hits {
		if hit.ChunkID <= 0 || hit.Score < threshold {
			continue
		}
		if _, exists := seen[hit.ChunkID]; exists {
			continue
		}
		seen[hit.ChunkID] = struct{}{}
		ranked = append(ranked, hit.ChunkID)
	}
	return ranked
}

func rankKnowledgeGraphHits(hits []KnowledgeGraphHit, threshold float64) []int64 {
	if len(hits) == 0 {
		return nil
	}
	bestScores := make(map[int64]float64)
	for _, hit := range hits {
		for index, chunkID := range hit.EvidenceChunkIDs {
			if chunkID <= 0 {
				continue
			}
			score := hit.Score / float64(index+1)
			if score >= threshold && score > bestScores[chunkID] {
				bestScores[chunkID] = score
			}
		}
	}
	return sortChunkIDsByScore(bestScores)
}

func rankKnowledgeTemporalHits(hits []KnowledgeTemporalHit) []int64 {
	if len(hits) == 0 {
		return nil
	}
	bestScores := make(map[int64]float64)
	for _, hit := range hits {
		if hit.ChunkID <= 0 || hit.Score <= 0 {
			continue
		}
		if hit.Score > bestScores[hit.ChunkID] {
			bestScores[hit.ChunkID] = hit.Score
		}
	}
	return sortChunkIDsByScore(bestScores)
}

func sortChunkIDsByScore(scores map[int64]float64) []int64 {
	if len(scores) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(scores))
	for id := range scores {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if scores[ids[i]] == scores[ids[j]] {
			return ids[i] < ids[j]
		}
		return scores[ids[i]] > scores[ids[j]]
	})
	return ids
}

func collectUniqueChunkIDs(lists ...[]int64) []int64 {
	seen := make(map[int64]struct{})
	out := make([]int64, 0)
	for _, list := range lists {
		for _, id := range list {
			if id <= 0 {
				continue
			}
			if _, exists := seen[id]; exists {
				continue
			}
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	return out
}

func cloneRetrievedChunk(src *external.RetrievedChunk) *external.RetrievedChunk {
	if src == nil {
		return nil
	}
	clone := *src
	if src.Metadata != nil {
		clone.Metadata = make(map[string]string, len(src.Metadata))
		for k, v := range src.Metadata {
			clone.Metadata[k] = v
		}
	}
	return &clone
}

func normalizedKnowledgeSearchConfig(config external.KnowledgeSearchConfig) (external.KnowledgeSearchConfig, error) {
	if config.QueryMode == "" {
		config.QueryMode = "hybrid"
	}
	if config.QueryMode != "vector" && config.QueryMode != "graph" && config.QueryMode != "hybrid" {
		return config, knowledgeInvalid("knowledge.query_mode 必须是 vector、graph 或 hybrid")
	}
	applyKnowledgeDefault := func(value *int, fallback int) {
		if *value == 0 {
			*value = fallback
		}
	}
	applyKnowledgeDefault(&config.VectorTopK, 20)
	applyKnowledgeDefault(&config.EntityTopK, 60)
	applyKnowledgeDefault(&config.RelationTopK, 60)
	applyKnowledgeDefault(&config.ChunkTopK, 20)
	applyKnowledgeDefault(&config.GraphHops, 2)
	applyKnowledgeDefault(&config.MaxEntityTokens, 6000)
	applyKnowledgeDefault(&config.MaxRelationTokens, 8000)
	applyKnowledgeDefault(&config.MaxChunkTokens, 16000)
	applyKnowledgeDefault(&config.MaxTotalTokens, 30000)
	if config.VisualVerificationTopK == 0 {
		config.VisualVerificationTopK = 5
	}
	for name, value := range map[string]int{
		"vector_top_k": config.VectorTopK, "entity_top_k": config.EntityTopK, "relation_top_k": config.RelationTopK, "chunk_top_k": config.ChunkTopK,
	} {
		if value < 1 || value > 200 {
			return config, knowledgeInvalid("knowledge.%s 必须在 1 到 200 之间", name)
		}
	}
	if config.GraphHops < 1 || config.GraphHops > 5 {
		return config, knowledgeInvalid("knowledge.graph_hops 必须在 1 到 5 之间")
	}
	if config.ScoreThreshold < 0 || config.ScoreThreshold > 1 {
		return config, knowledgeInvalid("knowledge.score_threshold 必须在 0 到 1 之间")
	}
	if config.RerankEnabled && strings.TrimSpace(config.RerankModelRef) == "" {
		return config, knowledgeInvalid("启用重排序时，knowledge.rerank_model_ref 不能为空")
	}
	if config.VisualVerificationTopK < 1 || config.VisualVerificationTopK > 20 {
		return config, knowledgeInvalid("knowledge.visual_verification_top_k 必须在 1 到 20 之间")
	}
	if config.MaxEntityTokens < 1 || config.MaxRelationTokens < 1 || config.MaxChunkTokens < 1 || config.MaxTotalTokens < 1 {
		return config, knowledgeInvalid("knowledge 的令牌预算必须为正数")
	}
	if config.MaxTotalTokens < config.MaxEntityTokens || config.MaxTotalTokens < config.MaxRelationTokens || config.MaxTotalTokens < config.MaxChunkTokens {
		return config, knowledgeInvalid("knowledge.max_total_tokens 必须覆盖每条路径的预算")
	}
	return config, nil
}

func budgetKnowledgeVectorKeys(hits []KnowledgeVectorHit, budget int, consumed *int) []string {
	out := make([]string, 0, len(hits))
	seen := make(map[string]struct{}, len(hits))
	for _, hit := range hits {
		if hit.Key == "" {
			continue
		}
		if _, exists := seen[hit.Key]; exists {
			continue
		}
		tokens := hit.TokenCount
		if tokens <= 0 {
			tokens = estimateKnowledgeTokens(hit.Key)
		}
		if *consumed+tokens > budget {
			continue
		}
		out = append(out, hit.Key)
		seen[hit.Key] = struct{}{}
		*consumed += tokens
	}
	return out
}

func estimateKnowledgeTokens(value string) int {
	length := len([]rune(value))
	if length == 0 {
		return 1
	}
	return (length + 2) / 3
}
