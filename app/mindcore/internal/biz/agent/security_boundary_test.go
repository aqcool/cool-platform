package agent

import (
	"context"
	"errors"
	"strings"
	"testing"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"trpc.group/trpc-go/trpc-agent-go/event"
	trpcsession "trpc.group/trpc-go/trpc-agent-go/session"
)

type stubAgentRepo struct {
	AgentRepo
	agents     map[int64]*ent.Agent
	bindings   map[int64]AgentBindings
	listResult []*ent.Agent
	lastLimit  int
}

func (r *stubAgentRepo) FindByID(_ context.Context, id int64) (*ent.Agent, error) {
	if ag, ok := r.agents[id]; ok {
		return ag, nil
	}
	return nil, ErrAgentNotFound
}

func (r *stubAgentRepo) GetAgentBindings(_ context.Context, id int64) (AgentBindings, error) {
	return r.bindings[id], nil
}

func (r *stubAgentRepo) ListAgents(_ context.Context, opts ...querybiz.ListOption) ([]*ent.Agent, int, error) {
	var o querybiz.ListOptions
	for _, opt := range opts {
		opt(&o)
	}
	r.lastLimit = o.Limit
	return r.listResult, len(r.listResult), nil
}

type stubAgentRunRepo struct {
	AgentRunRepo
	runs       map[int64]*ent.AgentRun
	lastFilter AgentRunFilter
	nextID     int64
}

func (r *stubAgentRunRepo) CreateRun(_ context.Context, run *ent.AgentRun) (*ent.AgentRun, error) {
	r.nextID++
	cp := *run
	cp.ID = r.nextID
	if r.runs == nil {
		r.runs = map[int64]*ent.AgentRun{}
	}
	r.runs[cp.ID] = &cp
	return &cp, nil
}

func (r *stubAgentRunRepo) CompleteRun(_ context.Context, id int64, _ AgentRunCompletion) (*ent.AgentRun, error) {
	return r.runs[id], nil
}

func (r *stubAgentRunRepo) GetRun(_ context.Context, id int64) (*ent.AgentRun, error) {
	return r.runs[id], nil
}

func (r *stubAgentRunRepo) ListRuns(_ context.Context, filter AgentRunFilter, _ ...querybiz.ListOption) ([]*ent.AgentRun, int, error) {
	r.lastFilter = filter
	return nil, 0, nil
}

func (r *stubAgentRunRepo) ListToolExecutions(_ context.Context, _ []int64) ([]*ent.ToolExecution, error) {
	return nil, nil
}

func (r *stubAgentRunRepo) ListDatabaseQueryLogs(_ context.Context, _ []int64) ([]*ent.DatabaseQueryLog, error) {
	return nil, nil
}

type stubWorkflowRepo struct {
	workflowbiz.WorkflowRepo
	workflows map[int64]*ent.Workflow
}

func (r *stubWorkflowRepo) FindByID(_ context.Context, id int64) (*ent.Workflow, error) {
	return r.workflows[id], nil
}

type stubSessionRepo struct {
	biz.SessionRepo
}

func (r *stubSessionRepo) CreateSession(_ context.Context, key trpcsession.Key, _ trpcsession.StateMap, _ ...trpcsession.Option) (*trpcsession.Session, error) {
	return &trpcsession.Session{ID: key.SessionID, AppName: key.AppName, UserID: key.UserID}, nil
}

func (r *stubSessionRepo) GetSession(_ context.Context, key trpcsession.Key, _ ...trpcsession.Option) (*trpcsession.Session, error) {
	return &trpcsession.Session{ID: key.SessionID, AppName: key.AppName, UserID: key.UserID}, nil
}

func (r *stubSessionRepo) AppendEvent(_ context.Context, _ *trpcsession.Session, _ *event.Event, _ ...trpcsession.Option) error {
	return nil
}

type stubWorkflowEngine struct {
	workflowbiz.Engine
}

func TestRunAgentAndChat_DisabledAndExternalDraftBlocked(t *testing.T) {
	agentRepo := &stubAgentRepo{
		agents: map[int64]*ent.Agent{
			1: {ID: 1, TenantID: 10, Status: 2, Published: true},  // 禁用态
			2: {ID: 2, TenantID: 10, Status: 1, Published: false}, // 草稿态
			3: {ID: 3, TenantID: 10, Status: 1, Published: true},  // 已发布但入口工作流禁用
		},
		bindings: map[int64]AgentBindings{
			3: {Workflows: []AgentWorkflowBinding{{WorkflowID: 99, Role: "entry"}}},
		},
	}
	wfRepo := &stubWorkflowRepo{
		workflows: map[int64]*ent.Workflow{
			99: {ID: 99, TenantID: 10, Status: 2},
		},
	}
	runRepo := &stubAgentRunRepo{}
	sessionUC := biz.NewSessionUsecase(&stubSessionRepo{})
	uc := NewAgentRunUsecase(agentRepo, runRepo, wfRepo, &stubWorkflowEngine{}, sessionUC, nil, nil, nil)

	userCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser, SubjectID: "100", UserID: 100, TenantID: 10,
	})
	apiKeyCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectAPIKey, SubjectID: "5", TenantID: 10,
	})
	oauthCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectOAuthClient, SubjectID: "cli-1", TenantID: 10,
	})

	// 1. 禁用智能体不可运行
	if _, err := uc.RunAgent(userCtx, &v1.RunAgentRequest{AgentId: 1, Content: "hi"}); !errors.Is(err, ErrAgentNotRunnable) {
		t.Fatalf("expected ErrAgentNotRunnable for RunAgent on disabled agent, got: %v", err)
	}
	if err := uc.RunAgentChat(userCtx, &v1.RunAgentRequest{AgentId: 1, Content: "hi"}, nil); !errors.Is(err, ErrAgentNotRunnable) {
		t.Fatalf("expected ErrAgentNotRunnable for RunAgentChat on disabled agent, got: %v", err)
	}

	// 2. 外部凭据禁止调用未发布草稿
	if _, err := uc.RunAgent(apiKeyCtx, &v1.RunAgentRequest{AgentId: 2, Content: "hi"}); !errors.Is(err, ErrAgentNotPublished) {
		t.Fatalf("expected ErrAgentNotPublished for APIKey RunAgent on draft, got: %v", err)
	}
	if err := uc.RunAgentChat(oauthCtx, &v1.RunAgentRequest{AgentId: 2, Content: "hi"}, nil); !errors.Is(err, ErrAgentNotPublished) {
		t.Fatalf("expected ErrAgentNotPublished for OAuthClient RunAgentChat on draft, got: %v", err)
	}

	// 3. 入口工作流禁用时拒绝执行
	if _, err := uc.RunAgent(userCtx, &v1.RunAgentRequest{AgentId: 3, Content: "hi"}); !errors.Is(err, workflowbiz.ErrWorkflowNotRunnable) {
		t.Fatalf("expected ErrWorkflowNotRunnable for disabled entry workflow, got: %v", err)
	}
}

func TestGetUserRecentlyEditAgents_UserIsolatedAndLimitCapped(t *testing.T) {
	repo := &stubAgentRepo{
		listResult: []*ent.Agent{
			{ID: 1, TenantID: 10, CreatorID: 100, Name: "mine", SystemPrompt: "my secret"},
			{ID: 2, TenantID: 10, CreatorID: 200, Name: "other draft", SystemPrompt: "other secret", Published: false},
		},
	}
	uc := NewAgentUsecase(repo, nil)
	userCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser, SubjectID: "100", UserID: 100, TenantID: 10,
	})

	resp, err := uc.GetUserRecentlyEditAgents(userCtx, &v1.GetUserRecentlyEditAgentsRequest{Limit: 500})
	if err != nil {
		t.Fatalf("GetUserRecentlyEditAgents failed: %v", err)
	}
	if repo.lastLimit != maxRecentlyEditAgentsLimit {
		t.Fatalf("expected limit capped at %d, got %d", maxRecentlyEditAgentsLimit, repo.lastLimit)
	}
	if len(resp.Items) != 1 || resp.Items[0].GetId() != 1 {
		t.Fatalf("expected only creator's agent to be returned, got: %+v", resp.Items)
	}
}

func TestAgentRun_CrossUserIsolation(t *testing.T) {
	runRepo := &stubAgentRunRepo{
		runs: map[int64]*ent.AgentRun{
			11: {ID: 11, TenantID: 10, UserID: "100"},
			12: {ID: 12, TenantID: 10, UserID: "200"},
		},
	}
	uc := NewAgentRunUsecase(nil, runRepo, nil, nil, nil, nil, nil, nil)

	userCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser, SubjectID: "100", UserID: 100, TenantID: 10,
	})
	superCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser, SubjectID: "1", UserID: 1, TenantID: 10, IsSuper: true,
	})

	if _, err := uc.GetAgentRun(userCtx, &v1.GetAgentRunRequest{Id: 12}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for cross-user GetAgentRun, got: %v", err)
	}
	if _, err := uc.GetAgentRun(userCtx, &v1.GetAgentRunRequest{Id: 11}); err != nil {
		t.Fatalf("expected owner GetAgentRun to succeed, got: %v", err)
	}
	if _, err := uc.GetAgentRun(superCtx, &v1.GetAgentRunRequest{Id: 12}); err != nil {
		t.Fatalf("expected super admin GetAgentRun to succeed, got: %v", err)
	}

	if _, err := uc.ListAgentRuns(userCtx, &v1.ListAgentRunsRequest{}); err != nil {
		t.Fatalf("ListAgentRuns user failed: %v", err)
	}
	if runRepo.lastFilter.UserID != "100" {
		t.Fatalf("expected ListAgentRuns to filter by UserID=100, got %q", runRepo.lastFilter.UserID)
	}

	if _, err := uc.ListAgentRuns(superCtx, &v1.ListAgentRunsRequest{}); err != nil {
		t.Fatalf("ListAgentRuns super failed: %v", err)
	}
	if runRepo.lastFilter.UserID != "" {
		t.Fatalf("expected super admin ListAgentRuns not to restrict UserID, got %q", runRepo.lastFilter.UserID)
	}
}

func TestAgentRuntimeOverrides_KnowledgeSkillsAndPlanMode(t *testing.T) {
	req := &v1.RunAgentRequest{
		InputJson: `{"query":"test","knowledge_ids":["10","20"],"skill_names":["archival-search"],"plan_mode":true}`,
	}
	overrides := parseAgentRuntimeOverrides(req)
	if !overrides.HasKnowledgeIDs || len(overrides.KnowledgeIDs) != 2 || overrides.KnowledgeIDs[0] != 10 || overrides.KnowledgeIDs[1] != 20 {
		t.Fatalf("unexpected knowledge_ids override: %+v", overrides)
	}
	if !overrides.HasSkillNames || len(overrides.SkillNames) != 1 || overrides.SkillNames[0] != "archival-search" {
		t.Fatalf("unexpected skill_names override: %+v", overrides)
	}
	if !overrides.HasPlanMode || !overrides.PlanMode {
		t.Fatalf("unexpected plan_mode override: %+v", overrides)
	}

	baseKB := `[{"knowledge_id":10,"query_mode":"hybrid","rerank_enabled":true},{"knowledge_id":99,"query_mode":"vector"}]`
	mergedKB := applyAgentKnowledgeOverride(baseKB, overrides)
	if !strings.Contains(mergedKB, `"rerank_enabled":true`) || !strings.Contains(mergedKB, `"knowledge_id":20`) || strings.Contains(mergedKB, `"knowledge_id":99`) {
		t.Fatalf("unexpected merged knowledge JSON: %s", mergedKB)
	}

	mergedExt := applyAgentBotExtInfoOverrides(`{"planner":{"type":"builtin","enabled":false}}`, overrides)
	if !strings.Contains(mergedExt, `"enabled":true`) || !strings.Contains(mergedExt, `"archival-search"`) {
		t.Fatalf("unexpected merged bot_ext_info JSON: %s", mergedExt)
	}
}
