package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/infra/captcha"
)

type CaptchaService struct {
	v1.UnimplementedCaptchaServiceServer
	engine *captcha.Engine
}

func NewCaptchaService(engine *captcha.Engine) *CaptchaService {
	return &CaptchaService{
		engine: engine,
	}
}

func (s *CaptchaService) GenerateCaptcha(ctx context.Context, req *v1.GenerateCaptchaRequest) (*v1.CaptchaResponse, error) {
	captchaType := captchaTypeToString(req.CaptchaType)
	reply, err := s.engine.Generate(ctx, captchaType)
	if err != nil {
		return nil, err
	}
	return convertCaptchaResponse(reply), nil
}

func (s *CaptchaService) VerifyCaptcha(ctx context.Context, req *v1.VerifyCaptchaRequest) (*v1.VerifyCaptchaResponse, error) {
	success, err := s.engine.Verify(ctx, req.CaptchaType, req.CaptchaKey, req.CaptchaValue)
	if err != nil {
		return nil, err
	}
	return &v1.VerifyCaptchaResponse{
		Success: success,
	}, nil
}

func convertCaptchaResponse(reply *captcha.Reply) *v1.CaptchaResponse {
	return &v1.CaptchaResponse{
		CaptchaKey:   reply.Key,
		CaptchaType:  reply.Type,
		CaptchaImage: reply.Image,
		Thumb:        reply.Thumb,
		Height:       reply.Height,
		Width:        reply.Width,
		X:            reply.X,
		Y:            reply.Y,
		Angle:        reply.Angle,
		ThumbSize:    reply.ThumbSize,
	}
}

func captchaTypeToString(t v1.CaptchaType) string {
	switch t {
	case v1.CaptchaType_CAPCHA_TYPE_DIGIT:
		return "digit"
	case v1.CaptchaType_CAPTCHA_TYPE_STRING:
		return "string"
	case v1.CaptchaType_CAPTCHA_TYPE_MATH:
		return "math"
	case v1.CaptchaType_CAPTCHA_TYPE_CHINESE:
		return "chinese"
	case v1.CaptchaType_CAPTCHA_TYPE_CLICK:
		return "click"
	case v1.CaptchaType_CAPTCHA_TYPE_CHAP_CLICK:
		return "chap_click"
	case v1.CaptchaType_CAPTCHA_TYPE_SLIDE:
		return "slide"
	case v1.CaptchaType_CAPTCHA_TYPE_SLIDE_REGION:
		return "slide_region"
	case v1.CaptchaType_CAPTCHA_TYPE_ROTATE:
		return "rotate"
	default:
		return ""
	}
}
