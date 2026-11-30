package task

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/hibiken/asynq"

	"github.com/aqcool/cool-platform/app/message/internal/infra/sms"
)

// SMSSendPayload is the payload for SMS send task.
type SMSSendPayload struct {
	SendLogID int64 `json:"send_log_id"`
}

// NewSMSSendTask creates a new SMS send task.
func NewSMSSendTask(sendLogID int64) (*asynq.Task, error) {
	payload, err := json.Marshal(SMSSendPayload{SendLogID: sendLogID})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}
	return asynq.NewTask(TypeSMSSend, payload), nil
}

// SMSTaskHandler handles SMS send tasks.
type SMSTaskHandler struct {
	smsManager   *sms.Manager
	sendLogRepo  SendLogRepo
	templateRepo TemplateRepo
	log          *log.Helper
}

// NewSMSTaskHandler creates a new SMS task handler.
func NewSMSTaskHandler(
	smsManager *sms.Manager,
	sendLogRepo SendLogRepo,
	templateRepo TemplateRepo,
	logger log.Logger,
) *SMSTaskHandler {
	return &SMSTaskHandler{
		smsManager:   smsManager,
		sendLogRepo:  sendLogRepo,
		templateRepo: templateRepo,
		log:          log.NewHelper(logger),
	}
}

// Handle handles the SMS send task.
func (h *SMSTaskHandler) Handle(ctx context.Context, t *asynq.Task) error {
	var payload SMSSendPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		h.log.Errorf("Failed to unmarshal payload: %v", err)
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	h.log.Infof("Processing SMS send task: send_log_id=%d", payload.SendLogID)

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

	// Build SMS message
	smsMsg := &sms.SMS{
		Phones:  []string{sendLog.Receiver},
		Content: sendLog.Content,
	}

	// Handle template SMS
	if sendLog.TemplateCode != nil && *sendLog.TemplateCode != "" {
		smsMsg.TemplateCode = *sendLog.TemplateCode

		// Parse template params from variables
		if sendLog.Variables != nil {
			var params map[string]string
			if err := json.Unmarshal([]byte(*sendLog.Variables), &params); err == nil {
				smsMsg.TemplateParams = params
			}
		}

		// Send template SMS
		if err := h.smsManager.SendTemplate(ctx, smsMsg.Phones, smsMsg.TemplateCode, smsMsg.TemplateParams); err != nil {
			h.log.Errorf("Failed to send template SMS: %v", err)
			return h.handleFailure(ctx, sendLog.ID, err.Error())
		}
	} else {
		// Send direct SMS
		if err := h.smsManager.Send(ctx, smsMsg); err != nil {
			h.log.Errorf("Failed to send SMS: %v", err)
			return h.handleFailure(ctx, sendLog.ID, err.Error())
		}
	}

	// Mark as success
	if err := h.sendLogRepo.MarkAsSuccess(ctx, sendLog.ID, ""); err != nil {
		h.log.Errorf("Failed to mark as success: %v", err)
		return err
	}

	h.log.Infof("SMS sent successfully: send_log_id=%d", payload.SendLogID)
	return nil
}

// handleFailure handles task failure.
func (h *SMSTaskHandler) handleFailure(ctx context.Context, sendLogID int64, errMsg string) error {
	if err := h.sendLogRepo.MarkAsFailed(ctx, sendLogID, errMsg); err != nil {
		h.log.Errorf("Failed to mark as failed: %v", err)
		return err
	}
	return fmt.Errorf("sms send failed: %s", errMsg)
}

// VerificationCodePayload is the payload for verification code task.
type VerificationCodePayload struct {
	Target  string            `json:"target"`
	Code    string            `json:"code"`
	Purpose string            `json:"purpose"`
	Channel int               `json:"channel"` // 1=email, 2=sms
	Params  map[string]string `json:"params,omitempty"`
}

// NewVerificationCodeTask creates a new verification code task.
func NewVerificationCodeTask(target, code, purpose string, channel int, params map[string]string) (*asynq.Task, error) {
	payload := VerificationCodePayload{
		Target:  target,
		Code:    code,
		Purpose: purpose,
		Channel: channel,
		Params:  params,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}
	return asynq.NewTask(TypeSMSSend, data), nil
}
