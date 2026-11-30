package data

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflowexecution"
	infraworkflow "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/redis/go-redis/v9"
)

const (
	workflowControlChannel        = "mindcore:workflow:control"
	workflowControlInitialBackoff = 200 * time.Millisecond
	workflowControlMaxBackoff     = 5 * time.Second
)

// workflowRunControl combines durable execution fields with a best-effort
// Redis notification. The database remains authoritative when a subscriber is
// reconnecting or a notification is lost.
type workflowRunControl struct {
	db       *ent.Client
	redis    *redis.Client
	tenantID func(context.Context) int64
	log      *slog.Logger

	mu       sync.RWMutex
	nextID   atomic.Uint64
	watchers map[int64]map[uint64]chan struct{}
	cancel   context.CancelFunc
	done     chan struct{}
}

var _ infraworkflow.RunControl = (*workflowRunControl)(nil)

func newWorkflowRunControl(
	db *ent.Client,
	redisClient *redis.Client,
	tenantID func(context.Context) int64,
	logger *slog.Logger,
) *workflowRunControl {
	c := &workflowRunControl{
		db:       db,
		redis:    redisClient,
		tenantID: tenantID,
		log:      logger.With("module", "data/mindcore/workflow_run_control"),
		watchers: make(map[int64]map[uint64]chan struct{}),
		done:     make(chan struct{}),
	}
	subscribeCtx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	if redisClient != nil {
		go c.consumeNotifications(subscribeCtx)
	} else {
		close(c.done)
	}
	return c
}

func (c *workflowRunControl) executionConditions(ctx context.Context, runID int64) []predicate.WorkflowExecution {
	conditions := []predicate.WorkflowExecution{workflowexecution.IDEQ(runID)}
	if c.tenantID != nil {
		if tenantID := c.tenantID(ctx); tenantID > 0 {
			conditions = append(conditions, workflowexecution.TenantIDEQ(tenantID))
		}
	}
	return conditions
}

func (c *workflowRunControl) Activate(
	ctx context.Context,
	runID int64,
	owner string,
	leaseKind string,
	leaseUntil time.Time,
) (bool, error) {
	conditions := append(
		c.executionConditions(ctx, runID),
		workflowexecution.StatusEQ(1),
	)
	if leaseKind == "resume" {
		conditions = append(conditions, workflowexecution.RuntimeOwnerEQ(owner))
	} else {
		conditions = append(conditions, workflowexecution.Or(
			workflowexecution.RuntimeOwnerEQ(""),
			workflowexecution.RuntimeOwnerEQ(owner),
		))
	}
	affected, err := c.db.WorkflowExecution.Update().Where(conditions...).
		SetRuntimeOwner(owner).
		SetRuntimeLeaseKind(leaseKind).
		SetRuntimeLeaseExpiresAt(leaseUntil).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return false, err
	}
	if affected != 1 {
		return false, infraworkflow.ErrRunLeaseLost
	}
	return c.pauseRequested(ctx, runID, owner)
}

func (c *workflowRunControl) Heartbeat(
	ctx context.Context,
	runID int64,
	owner string,
	leaseUntil time.Time,
) (bool, error) {
	conditions := append(
		c.executionConditions(ctx, runID),
		workflowexecution.StatusEQ(1),
		workflowexecution.RuntimeOwnerEQ(owner),
	)
	affected, err := c.db.WorkflowExecution.Update().Where(conditions...).
		SetRuntimeLeaseExpiresAt(leaseUntil).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return false, err
	}
	if affected != 1 {
		return false, infraworkflow.ErrRunLeaseLost
	}
	return c.pauseRequested(ctx, runID, owner)
}

func (c *workflowRunControl) pauseRequested(ctx context.Context, runID int64, owner string) (bool, error) {
	conditions := append(
		c.executionConditions(ctx, runID),
		workflowexecution.RuntimeOwnerEQ(owner),
	)
	exec, err := c.db.WorkflowExecution.Query().Where(conditions...).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return false, infraworkflow.ErrRunLeaseLost
		}
		return false, err
	}
	return exec.ControlAction == "pause", nil
}

func (c *workflowRunControl) Deactivate(ctx context.Context, runID int64, owner string) error {
	affected, err := c.db.WorkflowExecution.Update().Where(
		workflowexecution.IDEQ(runID),
		workflowexecution.RuntimeOwnerEQ(owner),
	).
		SetRuntimeOwner("").
		SetRuntimeLeaseKind("").
		ClearRuntimeLeaseExpiresAt().
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return err
	}
	if affected > 1 {
		return fmt.Errorf("workflow run %d lease matched multiple rows", runID)
	}
	return nil
}

func (c *workflowRunControl) WatchPause(runID int64) (<-chan struct{}, func()) {
	watchID := c.nextID.Add(1)
	ch := make(chan struct{}, 1)
	c.mu.Lock()
	if c.watchers[runID] == nil {
		c.watchers[runID] = make(map[uint64]chan struct{})
	}
	c.watchers[runID][watchID] = ch
	c.mu.Unlock()
	return ch, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		delete(c.watchers[runID], watchID)
		if len(c.watchers[runID]) == 0 {
			delete(c.watchers, runID)
		}
	}
}

func (c *workflowRunControl) NotifyPause(runID int64) error {
	c.signal(runID)
	if c.redis == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return c.redis.Publish(ctx, workflowControlChannel, strconv.FormatInt(runID, 10)).Err()
}

func (c *workflowRunControl) signal(runID int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, watcher := range c.watchers[runID] {
		select {
		case watcher <- struct{}{}:
		default:
		}
	}
}

func (c *workflowRunControl) consumeNotifications(ctx context.Context) {
	defer close(c.done)
	pubsub := c.redis.Subscribe(ctx, workflowControlChannel)
	defer func() { _ = pubsub.Close() }()
	backoff := workflowControlInitialBackoff
	for {
		message, receiveErr := pubsub.ReceiveMessage(ctx)
		if receiveErr != nil {
			if ctx.Err() != nil {
				return
			}
			c.log.Warn("receive workflow control notification", "error", receiveErr, "retry_in", backoff)
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			backoff *= 2
			if backoff > workflowControlMaxBackoff {
				backoff = workflowControlMaxBackoff
			}
			continue
		}
		backoff = workflowControlInitialBackoff
		runID, err := strconv.ParseInt(message.Payload, 10, 64)
		if err != nil || runID <= 0 {
			c.log.Warn("ignore invalid workflow control notification", "payload", message.Payload)
			continue
		}
		c.signal(runID)
	}
}

func (c *workflowRunControl) Close() {
	if c == nil || c.cancel == nil {
		return
	}
	c.cancel()
	select {
	case <-c.done:
	case <-time.After(2 * time.Second):
		c.log.Warn("workflow control subscriber did not stop before timeout")
	}
}
