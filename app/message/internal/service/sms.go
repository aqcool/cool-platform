package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/message/v1"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
)

type SMSService struct {
	v1.UnimplementedSMSServiceServer

	uc  *biz.SMSUsecase
	vuc *biz.VerificationUsecase
	log *log.Helper
}

// NewSMSService creates a new SMSService.
func NewSMSService(uc *biz.SMSUsecase, vuc *biz.VerificationUsecase, logger log.Logger) *SMSService {
	return &SMSService{
		uc:  uc,
		vuc: vuc,
		log: log.NewHelper(logger),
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
