package delivery

import (
	"context"
)

// EmailTaskPayload is the serializable input for an asynchronous email task.
type EmailTaskPayload struct {
	SendLogID    int64                    `json:"send_log_id"`
	TenantID     int64                    `json:"tenant_id"`
	To           []string                 `json:"to"`
	Subject      string                   `json:"subject"`
	Content      string                   `json:"content"`
	IsHTML       bool                     `json:"is_html"`
	Attachments  []EmailAttachmentPayload `json:"attachments,omitempty"`
	TemplateCode string                   `json:"template_code,omitempty"`
	Variables    map[string]string        `json:"variables,omitempty"`
}

// EmailAttachmentPayload is an email attachment transported through Hatchet.
type EmailAttachmentPayload struct {
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Data        []byte `json:"data,omitempty"`
	FileID      int64  `json:"file_id,omitempty"`
}

// SMSTaskPayload is the serializable input for an asynchronous SMS task.
type SMSTaskPayload struct {
	SendLogID      int64             `json:"send_log_id"`
	TenantID       int64             `json:"tenant_id"`
	Phones         []string          `json:"phones"`
	Content        string            `json:"content"`
	SignName       string            `json:"sign_name,omitempty"`
	TemplateCode   string            `json:"template_code,omitempty"`
	TemplateParams map[string]string `json:"template_params,omitempty"`
}

// NotificationTaskPayload is the serializable input for a real-time notification push.
type NotificationTaskPayload struct {
	NotificationID int64  `json:"notification_id"`
	TenantID       int64  `json:"tenant_id"`
	UserID         int64  `json:"user_id"`
	Type           int    `json:"type"`
	Title          string `json:"title"`
	Content        string `json:"content"`
	Data           string `json:"data,omitempty"`
}

// TaskDispatcher decouples business use cases from the Hatchet SDK.
type TaskDispatcher interface {
	EnqueueEmail(ctx context.Context, payload EmailTaskPayload) error
	EnqueueSMS(ctx context.Context, payload SMSTaskPayload) error
	EnqueueNotification(ctx context.Context, payload NotificationTaskPayload) error
}
