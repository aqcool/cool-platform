package biz

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/utility/captcha"
)

// CaptchaUsecase 验证码业务逻辑
type CaptchaUsecase struct {
	engine *captcha.Engine
}

// NewCaptchaUsecase 创建验证码业务逻辑
func NewCaptchaUsecase(engine *captcha.Engine) *CaptchaUsecase {
	return &CaptchaUsecase{engine: engine}
}

// GenerateCaptchaFromProto 生成验证码
func (uc *CaptchaUsecase) GenerateCaptchaFromProto(ctx context.Context, req *v1.GenerateCaptchaRequest) (*v1.CaptchaResponse, error) {
	captchaType := captchaTypeToString(req.CaptchaType)
	reply, err := uc.engine.Generate(ctx, captchaType)
	if err != nil {
		return nil, err
	}
	return convertCaptchaResponse(reply), nil
}

// VerifyCaptchaFromProto 验证验证码
func (uc *CaptchaUsecase) VerifyCaptchaFromProto(ctx context.Context, req *v1.VerifyCaptchaRequest) (*v1.VerifyCaptchaResponse, error) {
	success, err := uc.engine.Verify(ctx, req.CaptchaType, req.CaptchaKey, req.CaptchaValue)
	if err != nil {
		return nil, err
	}
	return &v1.VerifyCaptchaResponse{
		Success: success,
	}, nil
}

func convertCaptchaResponse(reply *captcha.Reply) *v1.CaptchaResponse {
	return &v1.CaptchaResponse{
		CaptchaKey:     reply.Key,
		CaptchaType:    reply.Type,
		CaptchaImage:   reply.Image,
		Thumb:          reply.Thumb,
		Height:         reply.Height,
		Width:          reply.Width,
		X:              reply.X,
		Y:              reply.Y,
		Angle:          reply.Angle,
		ThumbSize:      reply.ThumbSize,
		CanvasWidth:    reply.CanvasWidth,
		CanvasHeight:   reply.CanvasHeight,
		RequiredPoints: reply.RequiredPoints,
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
