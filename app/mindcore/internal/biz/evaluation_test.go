package biz

import (
	"context"
	stderrors "errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	kratoserrors "github.com/go-kratos/kratos/v3/errors"
)

type stubEvalAgentRunner struct{}

func (stubEvalAgentRunner) RunAgent(context.Context, *v1.RunAgentRequest) (*v1.RunAgentResponse, error) {
	return &v1.RunAgentResponse{}, nil
}

func (stubEvalAgentRunner) GetAgentRun(context.Context, *v1.GetAgentRunRequest) (*v1.AgentRun, error) {
	return &v1.AgentRun{}, nil
}

type stubEvaluationRepo struct {
	sets                  []*ent.EvaluationSet
	getSetResult          *ent.EvaluationSet
	listCasesResult       []*ent.EvaluationCase
	listCasesTotal        int
	countCasesCalls       int
	countCasesBySetCalls  int
	countCasesBySetResult map[int64]int
	createRunCalls        int
	onCreateRun           func(ctx context.Context, run *ent.EvaluationRun) (*ent.EvaluationRun, error)
}

func (r *stubEvaluationRepo) CreateSet(context.Context, *ent.EvaluationSet) (*ent.EvaluationSet, error) {
	return nil, nil
}

func (r *stubEvaluationRepo) GetSet(context.Context, int64) (*ent.EvaluationSet, error) {
	return r.getSetResult, nil
}

func (r *stubEvaluationRepo) ListSets(context.Context, EvaluationSetFilter, ...querybiz.ListOption) ([]*ent.EvaluationSet, int, error) {
	return r.sets, len(r.sets), nil
}

func (r *stubEvaluationRepo) CreateCase(context.Context, *ent.EvaluationCase) (*ent.EvaluationCase, error) {
	return nil, nil
}

func (r *stubEvaluationRepo) ListCases(context.Context, EvaluationCaseFilter, ...querybiz.ListOption) ([]*ent.EvaluationCase, int, error) {
	return r.listCasesResult, r.listCasesTotal, nil
}

func (r *stubEvaluationRepo) CreateRun(ctx context.Context, run *ent.EvaluationRun) (*ent.EvaluationRun, error) {
	r.createRunCalls++
	if r.onCreateRun != nil {
		return r.onCreateRun(ctx, run)
	}
	return run, nil
}

func (r *stubEvaluationRepo) UpdateRun(_ context.Context, run *ent.EvaluationRun) (*ent.EvaluationRun, error) {
	return run, nil
}

func (r *stubEvaluationRepo) ListRuns(context.Context, EvaluationRunFilter, ...querybiz.ListOption) ([]*ent.EvaluationRun, int, error) {
	return nil, 0, nil
}

func (r *stubEvaluationRepo) CountCases(context.Context, int64) (int, error) {
	r.countCasesCalls++
	return 0, nil
}

func (r *stubEvaluationRepo) CountCasesBySetIDs(_ context.Context, _ int64, _ []int64) (map[int64]int, error) {
	r.countCasesBySetCalls++
	return r.countCasesBySetResult, nil
}

func testEvalContext(parent context.Context, tenantID int64) context.Context {
	return authn.NewContext(parent, authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "1",
		UserID:      1,
		TenantID:    tenantID,
	})
}

func TestEvaluateCaseOutput_UnsupportedRubric(t *testing.T) {
	metrics, err := evaluateCaseOutput("", `{"llm_judge":"check helpfulness","regex":"^ok$"}`, "ok", `{"answer":"ok"}`, nil)
	if err == nil {
		t.Fatalf("expected error for unsupported rubric keys, got nil (metrics=%v)", metrics)
	}
	if !kratoserrors.IsBadRequest(err) {
		t.Fatalf("expected BadRequest error, got %v", err)
	}
	if !strings.Contains(err.Error(), "llm_judge") || !strings.Contains(err.Error(), "regex") {
		t.Fatalf("expected error to list unsupported rubric keys, got %v", err)
	}
	if passed, _ := metrics["passed"].(bool); passed {
		t.Fatalf("expected passed=false for unsupported rubric, got true")
	}
	if score, _ := metrics["score"].(float64); score != 0 {
		t.Fatalf("expected score=0 for unsupported rubric, got %v", score)
	}
}

func TestEvaluateCaseOutput_SupportedRubrics(t *testing.T) {
	metrics, err := evaluateCaseOutput(
		`"hello world"`,
		`{"exact_match":true,"contains":["hello","world"]}`,
		"hello world",
		`"hello world"`,
		nil,
	)
	if err != nil {
		t.Fatalf("unexpected error for supported rubrics: %v", err)
	}
	if passed, _ := metrics["passed"].(bool); !passed {
		t.Fatalf("expected passed=true, got metrics=%v", metrics)
	}
	if score, _ := metrics["score"].(float64); score != 1 {
		t.Fatalf("expected score=1, got %v", score)
	}

	failedMetrics, err := evaluateCaseOutput(
		"",
		`{"exact_match":"expected","contains":"expected"}`,
		"actual",
		`{"answer":"actual"}`,
		nil,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if passed, _ := failedMetrics["passed"].(bool); passed {
		t.Fatalf("expected passed=false on mismatch, got metrics=%v", failedMetrics)
	}
}

func TestRunEvaluationSet_MaxCasesExceeded(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := &stubEvaluationRepo{
		getSetResult: &ent.EvaluationSet{
			ID:         10,
			TenantID:   1,
			TargetType: "agent",
			TargetID:   100,
		},
		listCasesResult: []*ent.EvaluationCase{{ID: 1, TenantID: 1, EvalSetID: 10}},
		listCasesTotal:  51,
	}
	uc := NewEvaluationUsecaseWithRuntime(repo, &EvaluationRuntime{agent: stubEvalAgentRunner{}}, logger)
	ctx := testEvalContext(context.Background(), 1)

	t.Run("explicit max_cases over limit", func(t *testing.T) {
		_, err := uc.RunEvaluationSet(ctx, &v1.RunEvaluationSetRequest{
			EvalSetId: 10,
			MaxCases:  51,
		})
		if err == nil {
			t.Fatalf("expected BadRequest when max_cases > 50, got nil")
		}
		if !kratoserrors.IsBadRequest(err) {
			t.Fatalf("expected BadRequest, got %v", err)
		}
	})

	t.Run("default max_cases when active cases exceed limit", func(t *testing.T) {
		_, err := uc.RunEvaluationSet(ctx, &v1.RunEvaluationSetRequest{
			EvalSetId: 10,
		})
		if err == nil {
			t.Fatalf("expected BadRequest when active case total > 50, got nil")
		}
		if !kratoserrors.IsBadRequest(err) {
			t.Fatalf("expected BadRequest, got %v", err)
		}
	})
}

func TestRunEvaluationSet_ContextCanceled(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	t.Run("already canceled before loop", func(t *testing.T) {
		repo := &stubEvaluationRepo{
			getSetResult: &ent.EvaluationSet{
				ID:         10,
				TenantID:   1,
				TargetType: "agent",
				TargetID:   100,
			},
			listCasesResult: []*ent.EvaluationCase{
				{ID: 1, TenantID: 1, EvalSetID: 10},
				{ID: 2, TenantID: 1, EvalSetID: 10},
			},
			listCasesTotal: 2,
		}
		uc := NewEvaluationUsecaseWithRuntime(repo, &EvaluationRuntime{agent: stubEvalAgentRunner{}}, logger)
		ctx, cancel := context.WithCancel(testEvalContext(context.Background(), 1))
		cancel()

		_, err := uc.RunEvaluationSet(ctx, &v1.RunEvaluationSetRequest{EvalSetId: 10})
		if !stderrors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
		if repo.createRunCalls != 0 {
			t.Fatalf("expected 0 CreateRun calls after cancel, got %d", repo.createRunCalls)
		}
	})

	t.Run("canceled mid-loop stops remaining cases", func(t *testing.T) {
		ctx, cancel := context.WithCancel(testEvalContext(context.Background(), 1))
		repo := &stubEvaluationRepo{
			getSetResult: &ent.EvaluationSet{
				ID:         10,
				TenantID:   1,
				TargetType: "agent",
				TargetID:   100,
			},
			listCasesResult: []*ent.EvaluationCase{
				{ID: 1, TenantID: 1, EvalSetID: 10},
				{ID: 2, TenantID: 1, EvalSetID: 10},
				{ID: 3, TenantID: 1, EvalSetID: 10},
			},
			listCasesTotal: 3,
			onCreateRun: func(_ context.Context, _ *ent.EvaluationRun) (*ent.EvaluationRun, error) {
				cancel()
				return nil, context.Canceled
			},
		}
		uc := NewEvaluationUsecaseWithRuntime(repo, &EvaluationRuntime{agent: stubEvalAgentRunner{}}, logger)

		_, err := uc.RunEvaluationSet(ctx, &v1.RunEvaluationSetRequest{EvalSetId: 10})
		if !stderrors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
		if repo.createRunCalls != 1 {
			t.Fatalf("expected loop to stop after 1st case, got %d CreateRun calls", repo.createRunCalls)
		}
	})
}

func TestListEvaluationSets_BatchCountCases(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := &stubEvaluationRepo{
		sets: []*ent.EvaluationSet{
			{ID: 101, TenantID: 1, Name: "Set A"},
			{ID: 102, TenantID: 1, Name: "Set B"},
		},
		countCasesBySetResult: map[int64]int{
			101: 4,
			102: 7,
		},
	}
	uc := NewEvaluationUsecase(repo, logger)
	ctx := testEvalContext(context.Background(), 1)

	resp, err := uc.ListEvaluationSets(ctx, &v1.ListEvaluationSetsRequest{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.countCasesCalls != 0 {
		t.Fatalf("expected 0 per-set CountCases calls, got %d", repo.countCasesCalls)
	}
	if repo.countCasesBySetCalls != 1 {
		t.Fatalf("expected 1 batch CountCasesBySetIDs call, got %d", repo.countCasesBySetCalls)
	}
	if len(resp.GetItems()) != 2 || resp.GetItems()[0].GetCaseCount() != 4 || resp.GetItems()[1].GetCaseCount() != 7 {
		t.Fatalf("unexpected case counts in response: %+v", resp.GetItems())
	}
}
