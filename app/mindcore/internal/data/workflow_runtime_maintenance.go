package data

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflowcheckpoint"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflowexecution"
	pkgmiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	trpcgraph "trpc.group/trpc-go/trpc-agent-go/graph"
)

const workflowMaintenanceBatchSize = 500

type workflowRuntimeMaintainer struct {
	db                        *ent.Client
	log                       *slog.Logger
	interval                  time.Duration
	terminalCheckpointKeepFor time.Duration
	orphanCheckpointKeepFor   time.Duration
	cancel                    context.CancelFunc
	done                      chan struct{}
}

func newWorkflowRuntimeMaintainer(db *ent.Client, logger *slog.Logger) *workflowRuntimeMaintainer {
	return &workflowRuntimeMaintainer{
		db:                        db,
		log:                       logger.With("module", "data/mindcore/workflow_runtime_maintenance"),
		interval:                  durationFromEnv("MINDCORE_WORKFLOW_RUNTIME_MAINTENANCE_INTERVAL", time.Minute),
		terminalCheckpointKeepFor: durationFromEnv("MINDCORE_WORKFLOW_CHECKPOINT_RETENTION", 7*24*time.Hour),
		orphanCheckpointKeepFor:   durationFromEnv("MINDCORE_WORKFLOW_ORPHAN_CHECKPOINT_RETENTION", 24*time.Hour),
		done:                      make(chan struct{}),
	}
}

func durationFromEnv(name string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := time.ParseDuration(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func (m *workflowRuntimeMaintainer) Start() {
	if m == nil || m.db == nil || m.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	go m.run(ctx)
}

func (m *workflowRuntimeMaintainer) Close() {
	if m == nil || m.cancel == nil {
		return
	}
	m.cancel()
	select {
	case <-m.done:
	case <-time.After(2 * time.Second):
		m.log.Warn("workflow runtime maintainer did not stop before timeout")
	}
}

func (m *workflowRuntimeMaintainer) run(ctx context.Context) {
	defer close(m.done)
	m.reconcileAndCleanup(ctx, time.Now())
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			m.reconcileAndCleanup(ctx, now)
		}
	}
}

func (m *workflowRuntimeMaintainer) reconcileAndCleanup(ctx context.Context, now time.Time) {
	// 后台维护任务需要跨租户巡检过期运行与孤儿检查点，显式跳过默认租户拦截。
	ctx = pkgmiddleware.SkipTenantScope(ctx)
	if err := m.reconcileExpiredInitialRuns(ctx, now); err != nil && ctx.Err() == nil {
		m.log.Error("reconcile expired workflow runs", "error", err)
	}
	if err := m.cleanupCheckpoints(ctx, now); err != nil && ctx.Err() == nil {
		m.log.Error("cleanup workflow checkpoints", "error", err)
	}
}

func (m *workflowRuntimeMaintainer) reconcileExpiredInitialRuns(ctx context.Context, now time.Time) error {
	runs, err := m.db.WorkflowExecution.Query().Where(
		workflowexecution.StatusEQ(1),
		workflowexecution.RuntimeEngineEQ("trpc_graph"),
		workflowexecution.RuntimeLeaseKindEQ("initial"),
		workflowexecution.RuntimeLeaseExpiresAtNotNil(),
		workflowexecution.RuntimeLeaseExpiresAtLT(now),
	).Limit(workflowMaintenanceBatchSize).All(ctx)
	if err != nil {
		return fmt.Errorf("list expired initial workflow runs: %w", err)
	}
	if len(runs) == 0 {
		return nil
	}

	executionIDs := make([]int64, 0, len(runs))
	for _, run := range runs {
		executionIDs = append(executionIDs, run.ID)
	}
	// 批量拉取过期运行对应的检查点并按时间/ID 倒序排列，避免循环内 N+1 查询。
	checkpoints, err := m.db.WorkflowCheckpoint.Query().Where(
		workflowcheckpoint.ExecutionIDIn(executionIDs...),
	).Order(
		workflowcheckpoint.ByCheckpointTs(entsql.OrderDesc()),
		workflowcheckpoint.ByID(entsql.OrderDesc()),
	).All(ctx)
	if err != nil {
		return fmt.Errorf("list latest checkpoints for expired workflow runs: %w", err)
	}
	latestByRun := make(map[string]*ent.WorkflowCheckpoint, len(runs))
	for _, cp := range checkpoints {
		key := fmt.Sprintf("%d:%d", cp.TenantID, cp.ExecutionID)
		if _, exists := latestByRun[key]; !exists {
			latestByRun[key] = cp
		}
	}

	for _, run := range runs {
		status := int32(3)
		failReason := "workflow runtime owner lease expired; external side effects require reconciliation"
		checkpointID := ""
		latest := latestByRun[fmt.Sprintf("%d:%d", run.TenantID, run.ID)]
		if latest != nil {
			checkpointID = latest.CheckpointID
			var metadata trpcgraph.CheckpointMetadata
			if err := json.Unmarshal(latest.Metadata, &metadata); err != nil {
				return fmt.Errorf("decode latest checkpoint metadata for run %d: %w", run.ID, err)
			}
			if metadata.Source == trpcgraph.CheckpointSourceInterrupt {
				status = 5
				failReason = ""
			}
		}
		update := m.db.WorkflowExecution.Update().Where(
			workflowexecution.IDEQ(run.ID),
			workflowexecution.StatusEQ(1),
			workflowexecution.RuntimeOwnerEQ(run.RuntimeOwner),
			workflowexecution.RuntimeLeaseKindEQ("initial"),
			workflowexecution.RuntimeLeaseExpiresAtNotNil(),
			workflowexecution.RuntimeLeaseExpiresAtLT(now),
		).
			SetStatus(status).
			SetControlAction("").
			ClearControlRequestedAt().
			SetRuntimeOwner("").
			SetRuntimeLeaseKind("").
			ClearRuntimeLeaseExpiresAt().
			SetUpdatedAt(now)
		if checkpointID != "" {
			update.SetCurrentCheckpointID(checkpointID)
		}
		if failReason != "" {
			update.SetFailReason(failReason)
		} else {
			update.ClearFailReason()
		}
		if _, err := update.Save(ctx); err != nil {
			return fmt.Errorf("reconcile expired workflow run %d: %w", run.ID, err)
		}
	}
	return nil
}

func (m *workflowRuntimeMaintainer) cleanupCheckpoints(ctx context.Context, now time.Time) error {
	terminalRuns, err := m.db.WorkflowExecution.Query().Where(
		workflowexecution.StatusIn(2, 3, 4),
		workflowexecution.UpdatedAtLT(now.Add(-m.terminalCheckpointKeepFor)),
	).Limit(workflowMaintenanceBatchSize).IDs(ctx)
	if err != nil {
		return fmt.Errorf("list terminal workflow runs for checkpoint cleanup: %w", err)
	}
	if len(terminalRuns) > 0 {
		if _, err := m.db.WorkflowCheckpoint.Delete().Where(
			workflowcheckpoint.ExecutionIDIn(terminalRuns...),
		).Exec(ctx); err != nil {
			return fmt.Errorf("delete terminal workflow checkpoints: %w", err)
		}
	}

	orphanCandidates, err := m.db.WorkflowCheckpoint.Query().Where(
		workflowcheckpoint.CheckpointTsLT(now.Add(-m.orphanCheckpointKeepFor)),
	).Limit(workflowMaintenanceBatchSize).All(ctx)
	if err != nil {
		return fmt.Errorf("list orphan workflow checkpoint candidates: %w", err)
	}
	executionIDs := make([]int64, 0, len(orphanCandidates))
	for _, checkpoint := range orphanCandidates {
		if checkpoint.ExecutionID > 0 {
			executionIDs = append(executionIDs, checkpoint.ExecutionID)
		}
	}
	existing := make(map[int64]struct{}, len(executionIDs))
	if len(executionIDs) > 0 {
		ids, err := m.db.WorkflowExecution.Query().Where(
			workflowexecution.IDIn(executionIDs...),
		).IDs(ctx)
		if err != nil {
			return fmt.Errorf("load checkpoint execution owners: %w", err)
		}
		for _, id := range ids {
			existing[id] = struct{}{}
		}
	}
	orphanIDs := make([]int64, 0)
	for _, checkpoint := range orphanCandidates {
		if checkpoint.ExecutionID == 0 {
			orphanIDs = append(orphanIDs, checkpoint.ID)
			continue
		}
		if _, ok := existing[checkpoint.ExecutionID]; !ok {
			orphanIDs = append(orphanIDs, checkpoint.ID)
		}
	}
	if len(orphanIDs) > 0 {
		if _, err := m.db.WorkflowCheckpoint.Delete().Where(
			workflowcheckpoint.IDIn(orphanIDs...),
		).Exec(ctx); err != nil {
			return fmt.Errorf("delete orphan workflow checkpoints: %w", err)
		}
	}
	return nil
}
