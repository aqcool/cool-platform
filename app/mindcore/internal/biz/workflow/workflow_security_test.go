package workflow

import (
	"context"
	"errors"
	"testing"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
)

type stubSecurityWorkflowRepo struct {
	WorkflowRepo
	workflows map[int64]*ent.Workflow
}

func (r *stubSecurityWorkflowRepo) FindByID(_ context.Context, id int64) (*ent.Workflow, error) {
	return r.workflows[id], nil
}

type stubSecurityWorkflowRunRepo struct {
	WorkflowRunRepo
	execs map[int64]*ent.WorkflowExecution
}

func (r *stubSecurityWorkflowRunRepo) FindExecutionByID(_ context.Context, runID int64) (*ent.WorkflowExecution, error) {
	return r.execs[runID], nil
}

func (r *stubSecurityWorkflowRunRepo) CancelExecution(_ context.Context, _ int64) error {
	return nil
}

func (r *stubSecurityWorkflowRunRepo) ListNodeExecutions(_ context.Context, _ int64) ([]*ent.NodeExecution, error) {
	return nil, nil
}

func (r *stubSecurityWorkflowRunRepo) ListToolExecutions(_ context.Context, _ int64) ([]*ent.ToolExecution, error) {
	return nil, nil
}

func (r *stubSecurityWorkflowRunRepo) ListDatabaseQueryLogs(_ context.Context, _ int64) ([]*ent.DatabaseQueryLog, error) {
	return nil, nil
}

type stubSecurityEngine struct {
	Engine
}

func (e *stubSecurityEngine) CancelRun(_ int64) bool { return true }

func TestWorkflowRunOwnership_CrossUserBlocked(t *testing.T) {
	runRepo := &stubSecurityWorkflowRunRepo{
		execs: map[int64]*ent.WorkflowExecution{
			50: {ID: 50, TenantID: 10, OperatorID: 200, Status: int32(v1.WorkflowExeStatus_WORKFLOW_EXE_STATUS_RUNNING)},
		},
	}
	uc := NewWorkflowUsecase(nil, runRepo, &stubSecurityEngine{}, nil, nil)

	otherUserCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser, SubjectID: "100", UserID: 100, TenantID: 10,
	})
	ownerCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser, SubjectID: "200", UserID: 200, TenantID: 10,
	})
	superCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser, SubjectID: "1", UserID: 1, TenantID: 10, IsSuper: true,
	})

	if _, err := uc.CancelWorkflowRun(otherUserCtx, &v1.CancelWorkflowRunRequest{RunId: 50}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for cross-user CancelWorkflowRun, got: %v", err)
	}
	if _, err := uc.PauseWorkflowRun(otherUserCtx, &v1.PauseWorkflowRunRequest{RunId: 50}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for cross-user PauseWorkflowRun, got: %v", err)
	}
	if _, err := uc.ResumeWorkflowRun(otherUserCtx, &v1.ResumeWorkflowRunRequest{RunId: 50}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for cross-user ResumeWorkflowRun, got: %v", err)
	}
	if _, err := uc.GetRunTrace(otherUserCtx, &v1.GetRunTraceRequest{RunId: 50}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for cross-user GetRunTrace, got: %v", err)
	}

	// 本人与平台超管可访问
	if _, err := uc.GetRunTrace(ownerCtx, &v1.GetRunTraceRequest{RunId: 50}); err != nil {
		t.Fatalf("expected owner GetRunTrace to succeed, got: %v", err)
	}
	if _, err := uc.GetRunTrace(superCtx, &v1.GetRunTraceRequest{RunId: 50}); err != nil {
		t.Fatalf("expected super admin GetRunTrace to succeed, got: %v", err)
	}
}

func TestRunWorkflow_DisabledBlocked(t *testing.T) {
	repo := &stubSecurityWorkflowRepo{
		workflows: map[int64]*ent.Workflow{
			77: {ID: 77, TenantID: 10, Status: 2},
		},
	}
	uc := NewWorkflowUsecase(repo, nil, &stubSecurityEngine{}, nil, nil)
	ctx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser, SubjectID: "100", UserID: 100, TenantID: 10,
	})
	if _, err := uc.RunWorkflow(ctx, &v1.RunWorkflowRequest{Id: 77}); !errors.Is(err, ErrWorkflowNotRunnable) {
		t.Fatalf("expected ErrWorkflowNotRunnable for disabled workflow, got: %v", err)
	}
}
