package agent

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"trpc.group/trpc-go/trpc-agent-go/knowledge"
	"trpc.group/trpc-go/trpc-agent-go/knowledge/searchfilter"
)

type stubAgentKnowledgeSearcher struct {
	delay   time.Duration
	inFly   atomic.Int32
	maxFly  atomic.Int32
	mu      sync.Mutex
	seenReq []external.KnowledgeSearchRequest
}

func (s *stubAgentKnowledgeSearcher) Search(_ context.Context, req external.KnowledgeSearchRequest) ([]*external.RetrievedChunk, error) {
	cur := s.inFly.Add(1)
	for {
		prev := s.maxFly.Load()
		if cur <= prev || s.maxFly.CompareAndSwap(prev, cur) {
			break
		}
	}
	if s.delay > 0 {
		time.Sleep(s.delay)
	}
	s.inFly.Add(-1)

	s.mu.Lock()
	s.seenReq = append(s.seenReq, req)
	s.mu.Unlock()

	return []*external.RetrievedChunk{{
		ID:      req.KnowledgeID*100 + 1,
		Content: "content",
		Score:   0.8 + float64(req.KnowledgeID)*0.01,
	}}, nil
}

func TestProjectKnowledgeSearch_ParallelAndFilterPassthrough(t *testing.T) {
	searcher := &stubAgentKnowledgeSearcher{delay: 40 * time.Millisecond}
	kb := NewKnowledge(searcher, []KnowledgeBinding{
		{KnowledgeID: 1, Config: external.KnowledgeSearchConfig{MetadataFilter: map[string]any{"dept": "finance"}}},
		{KnowledgeID: 2},
		{KnowledgeID: 3},
	})

	// 1. 验证多知识库并行检索与 MetadataFilter 透传。
	res, err := kb.Search(context.Background(), &knowledge.SearchRequest{
		Query:      "报销标准",
		MaxResults: 5,
		MinScore:   0.5,
		SearchFilter: &knowledge.SearchFilter{
			Metadata: map[string]any{"metadata.year": "2023"},
			FilterCondition: &searchfilter.UniversalFilterCondition{
				Operator: searchfilter.OperatorEqual,
				Field:    "category",
				Value:    "policy",
			},
		},
	})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(res.Documents) != 3 {
		t.Fatalf("expected 3 documents across 3 KBs, got %d", len(res.Documents))
	}
	if searcher.maxFly.Load() < 2 {
		t.Fatalf("expected parallel multi-KB search (maxFly >= 2), got %d", searcher.maxFly.Load())
	}
	for _, r := range searcher.seenReq {
		if r.Config.MetadataFilter["year"] != "2023" || r.Config.MetadataFilter["category"] != "policy" {
			t.Fatalf("expected SearchFilter passthrough on KB %d, got %+v", r.KnowledgeID, r.Config.MetadataFilter)
		}
		if r.Config.ScoreThreshold < 0.5 {
			t.Fatalf("expected MinScore 0.5 applied on KB %d, got %f", r.KnowledgeID, r.Config.ScoreThreshold)
		}
		if r.KnowledgeID == 1 && r.Config.MetadataFilter["dept"] != "finance" {
			t.Fatalf("expected static binding MetadataFilter preserved, got %+v", r.Config.MetadataFilter)
		}
	}

	// 2. 验证 knowledge_id 过滤只路由到指定知识库，不扫描其他库。
	searcher2 := &stubAgentKnowledgeSearcher{}
	kb2 := NewKnowledge(searcher2, []KnowledgeBinding{{KnowledgeID: 10}, {KnowledgeID: 20}, {KnowledgeID: 30}})
	res2, err := kb2.Search(context.Background(), &knowledge.SearchRequest{
		Query: "合同违约金",
		SearchFilter: &knowledge.SearchFilter{
			Metadata: map[string]any{"knowledge_id": int64(20), "type": "contract"},
		},
	})
	if err != nil {
		t.Fatalf("routed Search failed: %v", err)
	}
	if len(searcher2.seenReq) != 1 || searcher2.seenReq[0].KnowledgeID != 20 {
		t.Fatalf("expected only KB 20 to be searched, got %+v", searcher2.seenReq)
	}
	if len(res2.Documents) != 1 || res2.Documents[0].Document.Metadata["knowledge_id"] != int64(20) {
		t.Fatalf("expected knowledge_id metadata on result, got %+v", res2.Documents)
	}
}
