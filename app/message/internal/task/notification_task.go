package task

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/hibiken/asynq"

	"github.com/aqcool/cool-platform/app/message/internal/infra/centrifugo"
)

// NotificationPushPayload is the payload for notification push task.
type NotificationPushPayload struct {
	NotificationID int64  `json:"notification_id"`
	UserID         int64  `json:"user_id"`
	Channel        string `json:"channel"` // Centrifugo channel
	Type           int    `json:"type"`
	Title          string `json:"title"`
	Content        string `json:"content"`
	Data           string `json:"data,omitempty"`
}

// NewNotificationPushTask creates a new notification push task.
func NewNotificationPushTask(payload *NotificationPushPayload) (*asynq.Task, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}
	return asynq.NewTask(TypeNotificationPush, data), nil
}

// NotificationTaskHandler handles notification push tasks.
type NotificationTaskHandler struct {
	centrifugoClient *centrifugo.Client
	notificationRepo NotificationRepo
	log              *log.Helper
}

// NotificationRepo is the interface for notification repository.
type NotificationRepo interface {
	FindByID(ctx context.Context, id int64) (*Notification, error)
}

// Notification represents a notification.
type Notification struct {
	ID         int64
	TenantID   int64
	ReceiverID int64
	SenderID   *int64
	Type       int
	Title      string
	Content    string
	Data       *string
	Priority   int
	Status     int
}

// NewNotificationTaskHandler creates a new notification task handler.
func NewNotificationTaskHandler(
	centrifugoClient *centrifugo.Client,
	notificationRepo NotificationRepo,
	logger log.Logger,
) *NotificationTaskHandler {
	return &NotificationTaskHandler{
		centrifugoClient: centrifugoClient,
		notificationRepo: notificationRepo,
		log:              log.NewHelper(logger),
	}
}

// Handle handles the notification push task.
func (h *NotificationTaskHandler) Handle(ctx context.Context, t *asynq.Task) error {
	var payload NotificationPushPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		h.log.Errorf("Failed to unmarshal payload: %v", err)
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	h.log.Infof("Processing notification push task: notification_id=%d, user_id=%d",
		payload.NotificationID, payload.UserID)

	// Build notification message for real-time push
	message := map[string]interface{}{
		"id":         payload.NotificationID,
		"type":       payload.Type,
		"title":      payload.Title,
		"content":    payload.Content,
		"created_at": fmt.Sprintf("%d", 0), // timestamp
	}

	if payload.Data != "" {
		message["data"] = payload.Data
	}

	// Determine channel - user-specific channel
	channel := payload.Channel
	if channel == "" {
		channel = fmt.Sprintf("user:%d:notifications", payload.UserID)
	}

	// Push to Centrifugo
	if err := h.centrifugoClient.Publish(ctx, channel, message); err != nil {
		h.log.Errorf("Failed to push notification: %v", err)
		return fmt.Errorf("failed to push notification: %w", err)
	}

	h.log.Infof("Notification pushed successfully: notification_id=%d, channel=%s",
		payload.NotificationID, channel)
	return nil
}

// BroadcastNotificationPayload is the payload for broadcast notification task.
type BroadcastNotificationPayload struct {
	NotificationIDs []int64 `json:"notification_ids"`
	UserIDs         []int64 `json:"user_ids"`
	Type            int     `json:"type"`
	Title           string  `json:"title"`
	Content         string  `json:"content"`
	Data            string  `json:"data,omitempty"`
}

// NewBroadcastNotificationTask creates a new broadcast notification task.
func NewBroadcastNotificationTask(payload *BroadcastNotificationPayload) (*asynq.Task, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}
	return asynq.NewTask(TypeNotificationPush, data), nil
}

// HandleBroadcast handles broadcast notification push.
func (h *NotificationTaskHandler) HandleBroadcast(ctx context.Context, t *asynq.Task) error {
	var payload BroadcastNotificationPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		h.log.Errorf("Failed to unmarshal payload: %v", err)
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	h.log.Infof("Processing broadcast notification: users=%d, notifications=%d",
		len(payload.UserIDs), len(payload.NotificationIDs))

	// Build notification message
	message := map[string]interface{}{
		"type":    payload.Type,
		"title":   payload.Title,
		"content": payload.Content,
	}

	if payload.Data != "" {
		message["data"] = payload.Data
	}

	// Push to each user's channel
	for _, userID := range payload.UserIDs {
		channel := fmt.Sprintf("user:%d:notifications", userID)
		message["user_id"] = userID

		if err := h.centrifugoClient.Publish(ctx, channel, message); err != nil {
			h.log.Errorf("Failed to push notification to user %d: %v", userID, err)
			// Continue with other users
			continue
		}
	}

	h.log.Infof("Broadcast notification completed: users=%d", len(payload.UserIDs))
	return nil
}
