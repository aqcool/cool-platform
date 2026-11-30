package service

import (
	"context"
	"log/slog"

	v1 "github.com/aqcool/cool-platform/api/gen/message/v1"
	deliverybiz "github.com/aqcool/cool-platform/app/message/internal/biz/delivery"
)

type SMSService struct {
	v1.UnimplementedSMSServiceServer

	uc  *deliverybiz.SMSUsecase
	vuc *deliverybiz.VerificationUsecase
	log *slog.Logger
}

// NewSMSService creates a new SMSService.
func NewSMSService(uc *deliverybiz.SMSUsecase, vuc *deliverybiz.VerificationUsecase, logger *slog.Logger) *SMSService {
	return &SMSService{
		uc:  uc,
		vuc: vuc,
		log: logger,
	}
}

// SendSMS sends an sms.
func (s *SMSService) SendSMS(ctx context.Context, req *v1.SendSMSRequest) (*v1.SendLog, error) {
	return s.uc.SendSMSWithAuth(ctx, req)
}

// SendTemplateSMS sends a template sms.
func (s *SMSService) SendTemplateSMS(ctx context.Context, req *v1.SendTemplateSMSRequest) (*v1.SendLog, error) {
	return s.uc.SendTemplateSMSWithAuth(ctx, req)
}

// SendVerificationCode sends a verification code.
func (s *SMSService) SendVerificationCode(ctx context.Context, req *v1.SendVerificationCodeRequest) (*v1.SendVerificationCodeResponse, error) {
	return s.vuc.SendVerificationCodeWithAuth(ctx, req)
}

// VerifyCode verifies a verification code.
func (s *SMSService) VerifyCode(ctx context.Context, req *v1.VerifyCodeRequest) (*v1.VerifyCodeResponse, error) {
	return s.vuc.VerifyCodeWithAuth(ctx, req)
}

// GetSMSStatus gets sms status.
func (s *SMSService) GetSMSStatus(ctx context.Context, req *v1.GetSMSStatusRequest) (*v1.SendLog, error) {
	return s.uc.GetSMSStatusWithAuth(ctx, req)
}
