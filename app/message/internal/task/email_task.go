package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/hibiken/asynq"

	"github.com/aqcool/cool-platform/app/message/internal/infra/email"
)

// EmailSendPayload is the payload for email send task.
type EmailSendPayload struct {
	SendLogID int64 `json:"send_log_id"`
}

// NewEmailSendTask creates a new email send task.
func NewEmailSendTask(sendLogID int64) (*asynq.Task, error) {
	payload, err := json.Marshal(EmailSendPayload{SendLogID: sendLogID})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}
	return asynq.NewTask(TypeEmailSend, payload), nil
}

// EmailTaskHandler handles email send tasks.
type EmailTaskHandler struct {
	emailManager *email.Manager
	sendLogRepo  SendLogRepo
	templateRepo TemplateRepo
	log          *log.Helper
}

// SendLogRepo is the interface for send log repository.
type SendLogRepo interface {
	FindByID(ctx context.Context, id int64) (*SendLog, error)
	Update(ctx context.Context, log *SendLog) (*SendLog, error)
	MarkAsSending(ctx context.Context, id int64) error
	MarkAsSuccess(ctx context.Context, id int64, providerMessageID string) error
	MarkAsFailed(ctx context.Context, id int64, errorMessage string) error
	IncrementRetry(ctx context.Context, id int64) error
}

// SendLog represents a send log.
type SendLog struct {
	ID                int64
	TenantID          int64
	Channel           int
	TemplateID        *int64
	TemplateCode      *string
	Receiver          string
	Subject           *string
	Content           string
	Variables         *string
	Provider          *string
	ProviderMessageID *string
	Status            int
	ErrorMessage      *string
	RetryCount        int
	SentAt            *time.Time
	DeliveredAt       *time.Time
}

// TemplateRepo is the interface for template repository.
type TemplateRepo interface {
	FindByCode(ctx context.Context, tenantID int64, code string) (*Template, error)
}

// Template represents a template.
type Template struct {
	ID       int64
	TenantID int64
	Code     string
	Name     string
	Channel  int
	Subject  *string
	Content  string
	Status   int
}

// NewEmailTaskHandler creates a new email task handler.
func NewEmailTaskHandler(
	emailManager *email.Manager,
	sendLogRepo SendLogRepo,
	templateRepo TemplateRepo,
	logger log.Logger,
) *EmailTaskHandler {
	return &EmailTaskHandler{
		emailManager: emailManager,
		sendLogRepo:  sendLogRepo,
		templateRepo: templateRepo,
		log:          log.NewHelper(logger),
	}
}

// Handle handles the email send task.
func (h *EmailTaskHandler) Handle(ctx context.Context, t *asynq.Task) error {
	var payload EmailSendPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		h.log.Errorf("Failed to unmarshal payload: %v", err)
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	h.log.Infof("Processing email send task: send_log_id=%d", payload.SendLogID)

	// Get send log
	sendLog, err := h.sendLogRepo.FindByID(ctx, payload.SendLogID)
	if err != nil {
		h.log.Errorf("Failed to find send log: %v", err)
		return err
	}

	// Mark as sending
	if err := h.sendLogRepo.MarkAsSending(ctx, sendLog.ID); err != nil {
		h.log.Errorf("Failed to mark as sending: %v", err)
		return err
	}

	// Build email
	emailMsg := &email.Email{
		To:      []string{sendLog.Receiver},
		Content: sendLog.Content,
		IsHTML:  true,
	}

	if sendLog.Subject != nil {
		emailMsg.Subject = *sendLog.Subject
	}

	// Handle template email
	if sendLog.TemplateCode != nil && *sendLog.TemplateCode != "" {
		tmpl, err := h.templateRepo.FindByCode(ctx, sendLog.TenantID, *sendLog.TemplateCode)
		if err != nil {
			h.log.Errorf("Failed to find template: %v", err)
			return h.handleFailure(ctx, sendLog.ID, fmt.Sprintf("Template not found: %s", *sendLog.TemplateCode))
		}

		emailMsg.Content = tmpl.Content
		if tmpl.Subject != nil {
			emailMsg.Subject = *tmpl.Subject
		}

		// Render template with variables
		if sendLog.Variables != nil {
			var vars map[string]string
			if err := json.Unmarshal([]byte(*sendLog.Variables), &vars); err == nil {
				emailMsg.Content = h.renderTemplate(emailMsg.Content, vars)
				emailMsg.Subject = h.renderTemplate(emailMsg.Subject, vars)
			}
		}
	}

	// Send email
	if err := h.emailManager.Send(ctx, emailMsg); err != nil {
		h.log.Errorf("Failed to send email: %v", err)
		return h.handleFailure(ctx, sendLog.ID, err.Error())
	}

	// Mark as success
	if err := h.sendLogRepo.MarkAsSuccess(ctx, sendLog.ID, ""); err != nil {
		h.log.Errorf("Failed to mark as success: %v", err)
		return err
	}

	h.log.Infof("Email sent successfully: send_log_id=%d", payload.SendLogID)
	return nil
}

// handleFailure handles task failure.
func (h *EmailTaskHandler) handleFailure(ctx context.Context, sendLogID int64, errMsg string) error {
	if err := h.sendLogRepo.MarkAsFailed(ctx, sendLogID, errMsg); err != nil {
		h.log.Errorf("Failed to mark as failed: %v", err)
		return err
	}
	return fmt.Errorf("email send failed: %s", errMsg)
}

// renderTemplate renders a template with variables.
func (h *EmailTaskHandler) renderTemplate(content string, vars map[string]string) string {
	for k, v := range vars {
		content = replaceAll(content, "{{"+k+"}}", v)
	}
	return content
}

func replaceAll(s, old, new string) string {
	// Simple replacement - can be enhanced with text/template
	result := s
	for i := 0; i < 100; i++ { // Prevent infinite loop
		if !contains(result, old) {
			break
		}
		result = replace(result, old, new)
	}
	return result
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func replace(s, old, new string) string {
	for i := 0; i <= len(s)-len(old); i++ {
		if s[i:i+len(old)] == old {
			return s[:i] + new + s[i+len(old):]
		}
	}
	return s
}
