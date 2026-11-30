package service

import (
	"context"
	"log/slog"

	v1 "github.com/aqcool/cool-platform/api/gen/message/v1"
	deliverybiz "github.com/aqcool/cool-platform/app/message/internal/biz/delivery"
)

type EmailService struct {
	v1.UnimplementedEmailServiceServer

	uc  *deliverybiz.EmailUsecase
	log *slog.Logger
}

// NewEmailService creates a new EmailService.
func NewEmailService(uc *deliverybiz.EmailUsecase, logger *slog.Logger) *EmailService {
	return &EmailService{
		uc:  uc,
		log: logger,
	}
}

// SendEmail sends an email.
func (s *EmailService) SendEmail(ctx context.Context, req *v1.SendEmailRequest) (*v1.SendLog, error) {
	return s.uc.SendEmailWithAuth(ctx, req)
}

// SendTemplateEmail sends a template email.
func (s *EmailService) SendTemplateEmail(ctx context.Context, req *v1.SendTemplateEmailRequest) (*v1.SendLog, error) {
	return s.uc.SendTemplateEmailWithAuth(ctx, req)
}

// SendBatchEmail sends batch emails.
func (s *EmailService) SendBatchEmail(ctx context.Context, req *v1.SendBatchEmailRequest) (*v1.SendLogResponse, error) {
	return s.uc.SendBatchEmailWithAuth(ctx, req)
}

// GetEmailStatus gets email status.
func (s *EmailService) GetEmailStatus(ctx context.Context, req *v1.GetEmailStatusRequest) (*v1.SendLog, error) {
	return s.uc.GetEmailStatusWithAuth(ctx, req)
}

// ListSendLogs lists send logs for the current tenant.
func (s *EmailService) ListSendLogs(ctx context.Context, req *v1.ListSendLogsRequest) (*v1.SendLogResponse, error) {
	return s.uc.ListSendLogsWithAuth(ctx, req)
}
