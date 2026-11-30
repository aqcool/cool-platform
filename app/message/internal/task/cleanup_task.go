
package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/go-kratos/kratos/v2/log"
)

// CleanupPayload is the payload for cleanup tasks.
type CleanupPayload struct {
	Type string `json:"type"` // "logs", "codes", etc.
}

// CleanupTaskHandler handles cleanup tasks.
type CleanupTaskHandler struct {
	sendLogRepo        SendLogCleanupRepo
	verificationRepo   VerificationCleanupRepo
	log                *log.Helper
	sendLogRetention   time.Duration // How long to keep send logs
	codeRetention      time.Duration // How long to keep expired codes
}

// SendLogCleanupRepo is the interface for send log cleanup.
type SendLogCleanupRepo interface {
	DeleteOlderThan(ctx context.Context, before time.Time) (int64, error)
}

// VerificationCleanupRepo is the interface for verification code cleanup.
type VerificationCleanupRepo interface {
	DeleteExpired(ctx context.Context) (int64, error)
}

// NewCleanupTaskHandler creates a new cleanup task handler.
func NewCleanupTaskHandler(
	sendLogRepo SendLogCleanupRepo,
	verificationRepo VerificationCleanupRepo,
	logger log.Logger,
) *CleanupTaskHandler {
	return &CleanupTaskHandler{
		sendLogRepo:      sendLogRepo,
		verificationRepo: verificationRepo,
		log:              log.NewHelper(logger),
		sendLogRetention: 30 * 24 * time.Hour, // 30 days
		codeRetention:    24 * time.Hour,       // 1 day for expired codes
	}
}

// HandleLogs handles the send log cleanup task.
func (h *CleanupTaskHandler) HandleLogs(ctx context.Context, t *asynq.Task) error {
	h.log.Info("Starting send log cleanup...")

	before := time.Now().Add(-h.sendLogRetention)
	deleted, err := h.sendLogRepo.DeleteOlderThan(ctx, before)
	if err != nil {
		h.log.Errorf("Failed to cleanup send logs: %v", err)
		return fmt.Errorf("failed to cleanup send logs: %w", err)
	}

	h.log.Infof("Cleaned up %d send logs older than %s", deleted, before.Format(time.RFC3339))
	return nil
}

// HandleCodes handles the verification code cleanup task.
func (h *CleanupTaskHandler) HandleCodes(ctx context.Context, t *asynq.Task) error {
	h.log.Info("Starting verification code cleanup...")

	deleted, err := h.verificationRepo.DeleteExpired(ctx)
	if err != nil {
		h.log.Errorf("Failed to cleanup verification codes: %v", err)
		return fmt.Errorf("failed to cleanup verification codes: %w", err)
	}

	h.log.Infof("Cleaned up %d expired verification codes", deleted)
	return nil
}

// Handle handles cleanup tasks based on type.
func (h *CleanupTaskHandler) Handle(ctx context.Context, t *asynq.Task) error {
	var payload CleanupPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		// Default to all cleanup if payload is invalid
		h.log.Warn("Invalid cleanup payload, running all cleanup tasks")
		_ = h.HandleLogs(ctx, t)
		_ = h.HandleCodes(ctx, t)
		return nil
	}

	switch payload.Type {
	case "logs":
		return h.HandleLogs(ctx, t)
	case "codes":
		return h.HandleCodes(ctx, t)
	default:
		// Run all cleanup tasks
		_ = h.HandleLogs(ctx, t)
		_ = h.HandleCodes(ctx, t)
		return nil
	}
}

// NewCleanupLogsTask creates a new cleanup logs task.
func NewCleanupLogsTask() (*asynq.Task, error) {
	payload := CleanupPayload{Type: "logs"}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}
	return asynq.NewTask(TypeCleanupLogs, data), nil
}

// NewCleanupCodesTask creates a new cleanup codes task.
func NewCleanupCodesTask() (*asynq.Task, error) {
	payload := CleanupPayload{Type: "codes"}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}
	return asynq.NewTask(TypeCleanupCodes, data), nil
}

// SchedulePeriodicCleanup registers periodic cleanup tasks.
func SchedulePeriodicCleanup(server *Server) error {
	// Cleanup verification codes every hour
	codesTask, err := NewCleanupCodesTask()
	if err != nil {
		return err
	}
	if err := server.EnqueuePeriodic(codesTask, "0 * * * *"); err != nil {
		return fmt.Errorf("failed to schedule code cleanup: %w", err)
	}

	// Cleanup send logs every day at 2 AM
	logsTask, err := NewCleanupLogsTask()
	if err != nil {
		return err
	}
	if err := server.EnqueuePeriodic(logsTask, "0 2 * * *"); err != nil {
		return fmt.Errorf("failed to schedule log cleanup: %w", err)
	}

	return nil
}