package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
)

type CaptchaService struct {
	v1.UnimplementedCaptchaServiceServer
	uc *biz.CaptchaUsecase
}

func NewCaptchaService(uc *biz.CaptchaUsecase) *CaptchaService {
	return &CaptchaService{uc: uc}
}

func (s *CaptchaService) GenerateCaptcha(ctx context.Context, req *v1.GenerateCaptchaRequest) (*v1.CaptchaResponse, error) {
	return s.uc.GenerateCaptchaFromProto(ctx, req)
}

func (s *CaptchaService) VerifyCaptcha(ctx context.Context, req *v1.VerifyCaptchaRequest) (*v1.VerifyCaptchaResponse, error) {
	return s.uc.VerifyCaptchaFromProto(ctx, req)
}
