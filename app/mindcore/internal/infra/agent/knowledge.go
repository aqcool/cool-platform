package agent

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"golang.org/x/sync/errgroup"

	"trpc.group/trpc-go/trpc-agent-go/knowledge"
	"trpc.group/trpc-go/trpc-agent-go/knowledge/document"
	"trpc.group/trpc-go/trpc-agent-go/knowledge/retriever"
	"trpc.group/trpc-go/trpc-agent-go/knowledge/searchfilter"
)

// idToString renders an int64 chunk id as a stable document id string.
func idToString(id int64) string {
	if id == 0 {
		return ""
	}
	return strconv.FormatInt(id, 10)
}

type KnowledgeSearcher interface {
	Search(context.Context, external.KnowledgeSearchRequest) ([]*external.RetrievedChunk, error)
}

type KnowledgeBinding struct {
	KnowledgeID int64
	Config      external.KnowledgeSearchConfig
}

// chunkRetriever adapts the project's knowledge search (chunk_searcher) into
// trpc-agent-go's retriever.Retriever, so the agent loop can RAG over tenant
// knowledge bases. Scoring/filtering behavior is delegated unchanged.
type chunkRetriever struct {
	searcher KnowledgeSearcher
	binding  KnowledgeBinding
}

var _ retriever.Retriever = (*chunkRetriever)(nil)

func NewChunkRetriever(searcher KnowledgeSearcher, binding KnowledgeBinding) retriever.Retriever {
	return &chunkRetriever{searcher: searcher, binding: binding}
}

// Retrieve satisfies retriever.Retriever. It delegates to the project's chunk
// search and maps results into trpc-agent-go documents.
func (r *chunkRetriever) Retrieve(ctx context.Context, q *retriever.Query) (*retriever.Result, error) {
	queryText := ""
	if q != nil {
		queryText = q.Text
	}
	config := r.binding.Config
	if q != nil && q.Limit > 0 {
		config.ChunkTopK = q.Limit
	}
	chunks, err := r.searcher.Search(ctx, external.KnowledgeSearchRequest{KnowledgeID: r.binding.KnowledgeID, Query: queryText, Config: config})
	if err != nil {
		return nil, err
	}
	docs := make([]*retriever.RelevantDocument, 0, len(chunks))
	for _, c := range chunks {
		if c == nil {
			continue
		}
		d := &document.Document{
			ID:      idToString(c.ID),
			Content: c.Content,
		}
		// Preserve metadata if the searcher provides it.
		if len(c.Metadata) > 0 {
			meta := make(map[string]any, len(c.Metadata))
			for k, v := range c.Metadata {
				meta[k] = v
			}
			d.Metadata = meta
		}
		docs = append(docs, &retriever.RelevantDocument{Document: d, Score: c.Score})
	}
	return &retriever.Result{Documents: docs}, nil
}

// Close is a no-op: the searcher lifecycle is owned by the workflow engine.
func (r *chunkRetriever) Close() error { return nil }

// projectKnowledge adapts the project's tenant-scoped knowledge search into
// trpc-agent-go's knowledge.Knowledge interface used by LLMAgent.
type projectKnowledge struct {
	searcher KnowledgeSearcher
	bindings []KnowledgeBinding
}

var _ knowledge.Knowledge = (*projectKnowledge)(nil)

// NewKnowledge exposes every Agent knowledge binding through one trpc-agent-go
// Knowledge implementation. Retrieval policy remains attached to each binding.
func NewKnowledge(searcher KnowledgeSearcher, bindings []KnowledgeBinding) knowledge.Knowledge {
	return &projectKnowledge{searcher: searcher, bindings: append([]KnowledgeBinding(nil), bindings...)}
}

func (k *projectKnowledge) Search(ctx context.Context, req *knowledge.SearchRequest) (*knowledge.SearchResult, error) {
	queryText := ""
	limit := 0
	minScore := 0.0
	var extraMetadata map[string]any
	var targetKnowledgeIDs map[int64]struct{}
	if req != nil {
		queryText = req.Query
		if req.MaxResults > 0 {
			limit = req.MaxResults
		}
		if req.MinScore > 0 {
			minScore = req.MinScore
		}
		extraMetadata, targetKnowledgeIDs = extractAgentKnowledgeSearchFilters(req.SearchFilter)
	}

	activeBindings := make([]KnowledgeBinding, 0, len(k.bindings))
	for _, binding := range k.bindings {
		if binding.KnowledgeID <= 0 {
			continue
		}
		if len(targetKnowledgeIDs) > 0 {
			if _, ok := targetKnowledgeIDs[binding.KnowledgeID]; !ok {
				continue
			}
		}
		activeBindings = append(activeBindings, binding)
	}
	if len(activeBindings) == 0 {
		return &knowledge.SearchResult{Documents: []*knowledge.Result{}}, nil
	}

	// 多知识库并行检索，避免绑定多个档案库时串行扫描导致延迟线性放大。
	type boundChunk struct {
		chunk       *external.RetrievedChunk
		knowledgeID int64
	}
	var (
		mu   sync.Mutex
		seen = make(map[int64]boundChunk)
	)
	g, gCtx := errgroup.WithContext(ctx)
	for _, binding := range activeBindings {
		binding := binding
		g.Go(func() error {
			config := binding.Config
			if limit > 0 && (config.ChunkTopK == 0 || limit < config.ChunkTopK) {
				config.ChunkTopK = limit
			}
			if minScore > config.ScoreThreshold {
				config.ScoreThreshold = minScore
			}
			if len(extraMetadata) > 0 {
				merged := make(map[string]any, len(config.MetadataFilter)+len(extraMetadata))
				for mk, mv := range config.MetadataFilter {
					merged[mk] = mv
				}
				for mk, mv := range extraMetadata {
					merged[mk] = mv
				}
				config.MetadataFilter = merged
			}
			items, err := k.searcher.Search(gCtx, external.KnowledgeSearchRequest{
				KnowledgeID: binding.KnowledgeID,
				Query:       queryText,
				Config:      config,
			})
			if err != nil {
				return err
			}
			mu.Lock()
			defer mu.Unlock()
			for _, item := range items {
				if item == nil {
					continue
				}
				if existing, ok := seen[item.ID]; !ok || item.Score > existing.chunk.Score {
					seen[item.ID] = boundChunk{chunk: item, knowledgeID: binding.KnowledgeID}
				}
			}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	chunks := make([]boundChunk, 0, len(seen))
	for _, item := range seen {
		chunks = append(chunks, item)
	}
	sort.Slice(chunks, func(i, j int) bool {
		if chunks[i].chunk.Score == chunks[j].chunk.Score {
			return chunks[i].chunk.ID < chunks[j].chunk.ID
		}
		return chunks[i].chunk.Score > chunks[j].chunk.Score
	})
	if limit > 0 && len(chunks) > limit {
		chunks = chunks[:limit]
	}
	results := make([]*knowledge.Result, 0, len(chunks))
	var best *knowledge.Result
	var text string
	for _, entry := range chunks {
		c := entry.chunk
		if c == nil {
			continue
		}
		d := &document.Document{
			ID:      idToString(c.ID),
			Content: c.Content,
		}
		if len(c.Metadata) > 0 || entry.knowledgeID > 0 {
			meta := make(map[string]any, len(c.Metadata)+1)
			for mk, mv := range c.Metadata {
				meta[mk] = mv
			}
			if entry.knowledgeID > 0 {
				meta["knowledge_id"] = entry.knowledgeID
			}
			d.Metadata = meta
		}
		item := &knowledge.Result{Document: d, Score: c.Score}
		results = append(results, item)
		if best == nil || c.Score > best.Score {
			best = item
			text = c.Content
		}
	}
	out := &knowledge.SearchResult{Documents: results, Text: text}
	if best != nil {
		out.Document = best.Document
		out.Score = best.Score
	}
	return out, nil
}

// extractAgentKnowledgeSearchFilters 解析 trpc-agent-go 传入的 SearchFilter（Metadata 与 FilterCondition），
// 将 knowledge_id 拆出用于定向知识库路由，其余等值条件透传给底层 MetadataFilter。
func extractAgentKnowledgeSearchFilters(filter *knowledge.SearchFilter) (map[string]any, map[int64]struct{}) {
	if filter == nil {
		return nil, nil
	}
	meta := make(map[string]any)
	targetKBs := make(map[int64]struct{})

	addKV := func(rawKey string, value any) {
		key := strings.TrimSpace(rawKey)
		key = strings.TrimPrefix(key, knowledge.MetadataFieldPrefix)
		if key == "" || value == nil {
			return
		}
		if key == "knowledge_id" {
			collectKnowledgeIDTargets(value, targetKBs)
			return
		}
		meta[key] = value
	}

	for mk, mv := range filter.Metadata {
		addKV(mk, mv)
	}
	var walkCond func(*searchfilter.UniversalFilterCondition)
	walkCond = func(cond *searchfilter.UniversalFilterCondition) {
		if cond == nil {
			return
		}
		op := strings.ToLower(strings.TrimSpace(cond.Operator))
		switch op {
		case searchfilter.OperatorAnd:
			if list, ok := cond.Value.([]*searchfilter.UniversalFilterCondition); ok {
				for _, child := range list {
					walkCond(child)
				}
			}
		case searchfilter.OperatorEqual, searchfilter.OperatorIn:
			addKV(cond.Field, cond.Value)
		}
	}
	walkCond(filter.FilterCondition)

	if len(meta) == 0 {
		meta = nil
	}
	if len(targetKBs) == 0 {
		targetKBs = nil
	}
	return meta, targetKBs
}

func collectKnowledgeIDTargets(value any, dst map[int64]struct{}) {
	switch v := value.(type) {
	case int:
		if v > 0 {
			dst[int64(v)] = struct{}{}
		}
	case int64:
		if v > 0 {
			dst[v] = struct{}{}
		}
	case float64:
		if v > 0 {
			dst[int64(v)] = struct{}{}
		}
	case json.Number:
		if n, err := v.Int64(); err == nil && n > 0 {
			dst[n] = struct{}{}
		}
	case string:
		if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil && n > 0 {
			dst[n] = struct{}{}
		}
	case []int64:
		for _, n := range v {
			if n > 0 {
				dst[n] = struct{}{}
			}
		}
	case []any:
		for _, item := range v {
			collectKnowledgeIDTargets(item, dst)
		}
	}
}
