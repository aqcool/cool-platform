package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/message/v1"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
)

type EmailService struct {
	v1.UnimplementedEmailServiceServer

	uc  *biz.EmailUsecase
	log *log.Helper
}

// NewEmailService creates a new EmailService.
func NewEmailService(uc *biz.EmailUsecase, logger log.Logger) *EmailService {
	return &EmailService{
		uc:  uc,
		log: log.NewHelper(logger),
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
