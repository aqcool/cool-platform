package data

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"unicode"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/chunk"
	entknowledge "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledge"
	entknowledgeitem "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledgeitem"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
)

const (
	maxKnowledgeLexicalCandidates = 200
	maxKnowledgeLexicalTerms      = 12
)

var _ knowledgebiz.KnowledgeLexicalStore = (*knowledgeRepo)(nil)

func (r *knowledgeRepo) GetChunks(
	ctx context.Context,
	tenantID, knowledgeID int64,
	ids []int64,
	metadataFilter map[string]any,
) ([]*external.RetrievedChunk, error) {
	if r == nil || r.data == nil || r.data.db == nil || tenantID <= 0 || knowledgeID <= 0 || len(ids) == 0 {
		return []*external.RetrievedChunk{}, nil
	}
	// 仅允许检索处于启用且未软删状态的知识库与条目，避免禁用或删除后延迟清理期间仍命中旧索引。
	activeKnowledge, err := r.data.db.Knowledge.Query().Where(
		entknowledge.IDEQ(knowledgeID),
		entknowledge.TenantIDEQ(tenantID),
		entknowledge.DeletedAtIsNil(),
		entknowledge.StatusEQ(entknowledge.StatusActive),
	).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if !activeKnowledge {
		return []*external.RetrievedChunk{}, nil
	}
	activeItemPredicate := chunk.HasItemWith(
		entknowledgeitem.TenantIDEQ(tenantID),
		entknowledgeitem.KnowledgeIDEQ(knowledgeID),
		entknowledgeitem.DeletedAtIsNil(),
		entknowledgeitem.StatusNEQ(entknowledgeitem.StatusDisabled),
	)
	items, err := r.data.db.Chunk.Query().Where(
		chunk.IDIn(ids...),
		chunk.TenantIDEQ(tenantID),
		chunk.KnowledgeIDEQ(knowledgeID),
		chunk.EnabledEQ(true),
		chunk.StatusEQ(chunk.StatusReady),
		activeItemPredicate,
	).WithItem().All(ctx)
	if err != nil {
		return nil, err
	}
	parentIDs := make([]int64, 0)
	seenParentIDs := make(map[int64]struct{})
	for _, item := range items {
		if item == nil || item.ParentID == nil || *item.ParentID <= 0 {
			continue
		}
		if _, exists := seenParentIDs[*item.ParentID]; exists {
			continue
		}
		seenParentIDs[*item.ParentID] = struct{}{}
		parentIDs = append(parentIDs, *item.ParentID)
	}
	parentsByID := make(map[int64]*ent.Chunk, len(parentIDs))
	if len(parentIDs) > 0 {
		parents, queryErr := r.data.db.Chunk.Query().Where(
			chunk.IDIn(parentIDs...),
			chunk.TenantIDEQ(tenantID),
			chunk.KnowledgeIDEQ(knowledgeID),
			chunk.EnabledEQ(true),
			chunk.StatusEQ(chunk.StatusReady),
			activeItemPredicate,
		).All(ctx)
		if queryErr != nil {
			return nil, queryErr
		}
		for _, parent := range parents {
			parentsByID[parent.ID] = parent
		}
	}
	results := make([]*external.RetrievedChunk, 0, len(items))
	for _, item := range items {
		if item == nil || !matchesKnowledgeMetadata(item.Metadata, metadataFilter) {
			continue
		}
		metadata := knowledgeMetadataStrings(item.Metadata)
		metadata["knowledge_id"] = strconv.FormatInt(item.KnowledgeID, 10)
		metadata["item_id"] = strconv.FormatInt(item.ItemID, 10)
		metadata["chunk_kind"] = string(item.Kind)
		metadata["sequence"] = strconv.Itoa(item.Sequence)
		if item.Edges.Item != nil && strings.TrimSpace(item.Edges.Item.Title) != "" {
			metadata["item_title"] = strings.TrimSpace(item.Edges.Item.Title)
		}
		content, tokenCount := item.Content, item.TokenCount
		artifacts := item.Artifacts
		if item.ParentID != nil {
			parentIDText := strconv.FormatInt(*item.ParentID, 10)
			metadata["parent_id"] = parentIDText
			metadata["parent_chunk_id"] = parentIDText
			metadata["matched_chunk_id"] = strconv.FormatInt(item.ID, 10)
			if parent := parentsByID[*item.ParentID]; parent != nil {
				metadata["context_chunk_id"] = strconv.FormatInt(parent.ID, 10)
				// 保留子块原文供 Rerank 精排，正文切换为完整父块上下文。
				metadata["child_content"] = item.Content
				content, tokenCount = parent.Content, parent.TokenCount
				if len(artifacts) == 0 && len(parent.Artifacts) > 0 {
					artifacts = parent.Artifacts
				}
			}
		}
		if len(artifacts) > 0 {
			if payload, marshalErr := json.Marshal(artifacts); marshalErr == nil {
				metadata["artifacts"] = string(payload)
			}
		}
		if len(item.Locator) > 0 {
			if payload, marshalErr := json.Marshal(item.Locator); marshalErr == nil {
				metadata["locator"] = string(payload)
			}
		}
		results = append(results, &external.RetrievedChunk{
			ID: item.ID, Content: content, Metadata: metadata, TokenCount: tokenCount,
		})
	}
	return results, nil
}

// SearchLexical 在 PostgreSQL 中执行词法/关键词召回，用于补足精确文号、编号与专有名词在纯向量检索下的漏召回。
func (r *knowledgeRepo) SearchLexical(
	ctx context.Context,
	req knowledgebiz.KnowledgeLexicalSearchRequest,
) ([]knowledgebiz.KnowledgeVectorHit, error) {
	if r == nil || r.data == nil || r.data.db == nil || req.TenantID <= 0 || req.KnowledgeID <= 0 {
		return []knowledgebiz.KnowledgeVectorHit{}, nil
	}
	exact, terms := extractKnowledgeLexicalTerms(req.Query)
	if exact == "" || len(terms) == 0 {
		return []knowledgebiz.KnowledgeVectorHit{}, nil
	}
	activeKnowledge, err := r.data.db.Knowledge.Query().Where(
		entknowledge.IDEQ(req.KnowledgeID),
		entknowledge.TenantIDEQ(req.TenantID),
		entknowledge.DeletedAtIsNil(),
		entknowledge.StatusEQ(entknowledge.StatusActive),
	).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if !activeKnowledge {
		return []knowledgebiz.KnowledgeVectorHit{}, nil
	}
	predicates := make([]predicate.Chunk, 0, (len(terms)+1)*2)
	predicates = append(predicates, chunk.ContentContainsFold(exact), chunk.EmbeddingContentContainsFold(exact))
	exactLower := strings.ToLower(exact)
	for _, term := range terms {
		if strings.ToLower(term) == exactLower {
			continue
		}
		predicates = append(predicates, chunk.ContentContainsFold(term), chunk.EmbeddingContentContainsFold(term))
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	items, err := r.data.db.Chunk.Query().Where(
		chunk.TenantIDEQ(req.TenantID),
		chunk.KnowledgeIDEQ(req.KnowledgeID),
		chunk.EnabledEQ(true),
		chunk.StatusEQ(chunk.StatusReady),
		chunk.HasItemWith(
			entknowledgeitem.TenantIDEQ(req.TenantID),
			entknowledgeitem.KnowledgeIDEQ(req.KnowledgeID),
			entknowledgeitem.DeletedAtIsNil(),
			entknowledgeitem.StatusNEQ(entknowledgeitem.StatusDisabled),
		),
		chunk.Or(predicates...),
	).Limit(maxKnowledgeLexicalCandidates).All(ctx)
	if err != nil {
		return nil, err
	}
	filtered := make([]*ent.Chunk, 0, len(items))
	contents := make([]string, 0, len(items))
	for _, item := range items {
		if item == nil || !matchesKnowledgeMetadata(item.Metadata, req.MetadataFilter) {
			continue
		}
		filtered = append(filtered, item)
		searchable := strings.TrimSpace(item.EmbeddingContent)
		if searchable == "" {
			searchable = item.Content
		}
		contents = append(contents, searchable)
	}
	scores := scoreKnowledgeLexicalBM25Batch(contents, exact, terms)
	hits := make([]knowledgebiz.KnowledgeVectorHit, 0, len(filtered))
	for i, item := range filtered {
		score := scores[i]
		if score <= 0 {
			continue
		}
		hits = append(hits, knowledgebiz.KnowledgeVectorHit{
			Key:        "chunk:" + strconv.FormatInt(item.ID, 10),
			ChunkID:    item.ID,
			Score:      score,
			TokenCount: item.TokenCount,
			Metadata:   knowledgeMetadataStrings(item.Metadata),
		})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score == hits[j].Score {
			return hits[i].ChunkID < hits[j].ChunkID
		}
		return hits[i].Score > hits[j].Score
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}

// extractKnowledgeLexicalTerms 保留完整原查询（覆盖如 国发〔2024〕12号、HT-2026-089 等精确编号），
// 同时按空白与常见标点提取词元用于 OR 候选召回与词法打分。
func extractKnowledgeLexicalTerms(query string) (string, []string) {
	exact := strings.TrimSpace(query)
	if exact == "" {
		return "", nil
	}
	seen := make(map[string]struct{})
	terms := make([]string, 0, maxKnowledgeLexicalTerms)
	addTerm := func(candidate string) {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" || len(terms) >= maxKnowledgeLexicalTerms {
			return
		}
		key := strings.ToLower(candidate)
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}
		terms = append(terms, candidate)
	}
	addTerm(exact)
	// 先按空白切分，保留含连字符/括号的完整编号词元。
	for _, field := range strings.Fields(exact) {
		trimmed := strings.TrimFunc(field, func(r rune) bool {
			return unicode.IsPunct(r) || unicode.IsSymbol(r)
		})
		if len([]rune(trimmed)) >= 2 {
			addTerm(trimmed)
		}
	}
	// 再按空白和标点细分（保留连字符与下划线以兼容 HT-2026-089 等编码）。
	subTokens := strings.FieldsFunc(exact, func(r rune) bool {
		if unicode.IsSpace(r) {
			return true
		}
		if r == '-' || r == '_' {
			return false
		}
		return unicode.IsPunct(r) || unicode.IsSymbol(r)
	})
	for _, token := range subTokens {
		token = strings.Trim(token, "-_")
		if len([]rune(token)) >= 2 {
			addTerm(token)
		}
		// 针对无空格中英数混排档案查询（如 "2023年财务报销规定"、"关于HT-2026-089合同的违约金"），
		// 按中英文/数字边界与常见中文虚词进一步拆分，避免 pg_trgm/ILIKE 因整句不连续而漏召回。
		for _, seg := range splitArchivalMixedSegments(token) {
			if len([]rune(seg)) >= 2 {
				addTerm(seg)
			}
		}
	}
	return exact, terms
}

func splitArchivalMixedSegments(token string) []string {
	runes := []rune(token)
	if len(runes) < 3 {
		return nil
	}
	isASCIIWord := func(r rune) bool {
		return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_'
	}
	isCJKStop := func(r rune) bool {
		switch r {
		case '的', '了', '和', '与', '及', '中', '在', '年', '月', '日', '于', '对', '按':
			return true
		default:
			return false
		}
	}
	var out []string
	var cur []rune
	prevASCII := false
	flush := func() {
		if len(cur) >= 2 {
			s := strings.Trim(string(cur), "-_")
			if len([]rune(s)) >= 2 {
				out = append(out, s)
			}
		}
		cur = cur[:0]
	}
	for i, r := range runes {
		if isCJKStop(r) {
			flush()
			continue
		}
		curASCII := isASCIIWord(r)
		if i > 0 && len(cur) > 0 && curASCII != prevASCII {
			flush()
		}
		cur = append(cur, r)
		prevASCII = curASCII
	}
	flush()
	return out
}

const (
	knowledgeBM25K1         = 1.5
	knowledgeBM25B          = 0.75
	knowledgeBM25ExactBoost = 1.6
)

// scoreKnowledgeLexicalBM25Batch 对候选切片集合执行 Okapi BM25 打分并叠加精确短语加权，
// 让档案中的稀有编号/人名/专有名词获得远高于高频通用词的 IDF 权重，同时抑制超长切片偏置。
func scoreKnowledgeLexicalBM25Batch(contents []string, exact string, terms []string) []float64 {
	n := len(contents)
	scores := make([]float64, n)
	if n == 0 || exact == "" {
		return scores
	}
	lowerExact := strings.ToLower(exact)
	lowerTerms := make([]string, 0, len(terms))
	seenTerms := make(map[string]struct{}, len(terms))
	for _, t := range terms {
		lt := strings.ToLower(strings.TrimSpace(t))
		if lt == "" {
			continue
		}
		if _, dup := seenTerms[lt]; dup {
			continue
		}
		seenTerms[lt] = struct{}{}
		lowerTerms = append(lowerTerms, lt)
	}
	if len(lowerTerms) == 0 {
		lowerTerms = []string{lowerExact}
	}

	lowerDocs := make([]string, n)
	docLens := make([]float64, n)
	totalLen := 0.0
	df := make([]int, len(lowerTerms))

	for i, content := range contents {
		ld := strings.ToLower(content)
		lowerDocs[i] = ld
		dl := float64(len([]rune(ld)))
		if dl < 1 {
			dl = 1
		}
		docLens[i] = dl
		totalLen += dl
		for ti, term := range lowerTerms {
			if strings.Contains(ld, term) {
				df[ti]++
			}
		}
	}
	avgdl := totalLen / float64(n)
	if avgdl < 1 {
		avgdl = 1
	}

	idf := make([]float64, len(lowerTerms))
	fn := float64(n)
	for ti, docFreq := range df {
		// Robertson-Sparck Jones 平滑 IDF（保证即使 N=1 时也严格为正）。
		idf[ti] = math.Log(1.0 + (fn-float64(docFreq)+0.5)/(float64(docFreq)+0.5))
	}

	for i, ld := range lowerDocs {
		if ld == "" {
			continue
		}
		dlNorm := 1.0 - knowledgeBM25B + knowledgeBM25B*(docLens[i]/avgdl)
		raw := 0.0
		for ti, term := range lowerTerms {
			tf := float64(strings.Count(ld, term))
			if tf <= 0 {
				continue
			}
			// 较长精确词元（如文号/编号）给予轻微额外权重，避免被短词稀释。
			lenFactor := 1.0 + 0.15*float64(min(len([]rune(term)), 12))/12.0
			raw += idf[ti] * lenFactor * (tf * (knowledgeBM25K1 + 1.0)) / (tf + knowledgeBM25K1*dlNorm)
		}
		if strings.Contains(ld, lowerExact) {
			raw += knowledgeBM25ExactBoost
		}
		if raw > 0 {
			// 平滑归一化到 (0, 1)，保留严格单调排序供上层 RRF 融合。
			scores[i] = raw / (raw + 1.0)
		}
	}
	return scores
}

func scoreKnowledgeLexicalMatch(content, exact string, terms []string) float64 {
	return scoreKnowledgeLexicalBM25Batch([]string{content}, exact, terms)[0]
}

func matchesKnowledgeMetadata(metadata, filter map[string]any) bool {
	if len(filter) == 0 {
		return true
	}
	for key, expected := range filter {
		actual, ok := knowledgeMetadataValue(metadata, key)
		if !ok || !knowledgeValuesEqual(actual, expected) {
			return false
		}
	}
	return true
}

func knowledgeMetadataValue(metadata map[string]any, path string) (any, bool) {
	if metadata == nil {
		return nil, false
	}
	if value, ok := metadata[path]; ok {
		return value, true
	}
	parts := strings.Split(path, ".")
	var current any = metadata
	for _, part := range parts {
		object, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = object[part]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func knowledgeValuesEqual(left, right any) bool {
	leftNumber, leftOK := knowledgeFloat64(left)
	rightNumber, rightOK := knowledgeFloat64(right)
	if leftOK && rightOK {
		return leftNumber == rightNumber
	}
	return reflect.DeepEqual(left, right)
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
			payload, err := json.Marshal(current)
			if err == nil {
				result[key] = string(payload)
			}
		}
	}
	return result
}

func knowledgeString(value any) string {
	text, _ := value.(string)
	return strings.TrimSpace(text)
}

func knowledgeInt64(value any) int64 {
	switch current := value.(type) {
	case int:
		return int64(current)
	case int32:
		return int64(current)
	case int64:
		return current
	case float32:
		return int64(current)
	case float64:
		return int64(current)
	case json.Number:
		result, _ := current.Int64()
		return result
	case string:
		result, _ := strconv.ParseInt(strings.TrimSpace(current), 10, 64)
		return result
	default:
		return 0
	}
}

func knowledgeFloat64(value any) (float64, bool) {
	switch current := value.(type) {
	case int:
		return float64(current), true
	case int32:
		return float64(current), true
	case int64:
		return float64(current), true
	case float32:
		return float64(current), true
	case float64:
		return current, true
	case json.Number:
		result, err := current.Float64()
		return result, err == nil
	default:
		return 0, false
	}
}

func knowledgeAnyString(value any) string {
	if text := knowledgeString(value); text != "" {
		return text
	}
	return fmt.Sprint(value)
}

func boolFromKnowledgeValue(value any) bool {
	result, _ := value.(bool)
	return result
}
