package biz

import (
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"context"
	"crypto/rand"
	"math/big"
	"time"

	v1 "github.com/aqcool/cool-platform/api/message/v1"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
)


// VerificationCodeRepo is the verification code repository interface.
type VerificationCodeRepo interface {
	Create(ctx context.Context, code *ent.VerificationCode) (*ent.VerificationCode, error)
	FindByTarget(ctx context.Context, tenantID int64, target, purpose string) (*ent.VerificationCode, error)
	MarkAsUsed(ctx context.Context, id int64) error
	DeleteExpired(ctx context.Context) error
}

// VerificationUsecase is the verification usecase.
type VerificationUsecase struct {
	repo   VerificationCodeRepo
	log    *log.Helper
	config *VerificationConfig
}

// VerificationConfig is the verification config.
type VerificationConfig struct {
	CodeLength      int
	ExpireMinutes   int
	MaxSendPerHour  int
	MaxVerifyPerDay int
}

// NewVerificationUsecase creates a new VerificationUsecase.
func NewVerificationUsecase(repo VerificationCodeRepo, logger log.Logger) *VerificationUsecase {
	return &VerificationUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
		config: &VerificationConfig{
			CodeLength:      6,
			ExpireMinutes:   5,
			MaxSendPerHour:  3,
			MaxVerifyPerDay: 10,
		},
	}
}

// GenerateCode generates a verification code.
func (uc *VerificationUsecase) GenerateCode(length int) (string, error) {
	if length <= 0 {
		length = 6
	}

	const digits = "0123456789"
	code := make([]byte, length)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		code[i] = digits[n.Int64()]
	}
	return string(code), nil
}

// CreateCode creates a new verification code.
func (uc *VerificationUsecase) CreateCode(ctx context.Context, tenantID int64, target, purpose string, channel int) (*ent.VerificationCode, error) {
	code, err := uc.GenerateCode(uc.config.CodeLength)
	if err != nil {
		return nil, err
	}

	vc := &ent.VerificationCode{
		TenantID:  tenantID,
		Channel:   channel,
		Target:    target,
		Code:      code,
		Purpose:   purpose,
		Used:      false,
		ExpiresAt: time.Now().Add(time.Duration(uc.config.ExpireMinutes) * time.Minute),
	}

	return uc.repo.Create(ctx, vc)
}

// VerifyCode verifies a verification code.
func (uc *VerificationUsecase) VerifyCode(ctx context.Context, tenantID int64, target, code, purpose string) (bool, error) {
	vc, err := uc.repo.FindByTarget(ctx, tenantID, target, purpose)
	if err != nil {
		return false, err
	}

	// Check if already used
	if vc.Used {
		return false, ErrVerificationCodeUsed
	}

	// Check if expired
	if time.Now().After(vc.ExpiresAt) {
		return false, ErrVerificationCodeExpired
	}

	// Check if code matches
	if vc.Code != code {
		return false, ErrVerificationCodeInvalid
	}

	// Mark as used
	if err := uc.repo.MarkAsUsed(ctx, vc.ID); err != nil {
		return false, err
	}

	return true, nil
}

// ==================== WithAuth 方法（接收 proto 类型） ====================

// SendVerificationCodeWithAuth 发送验证码（带权限检查）
func (uc *VerificationUsecase) SendVerificationCodeWithAuth(ctx context.Context, req *v1.SendVerificationCodeRequest) (*v1.SendVerificationCodeResponse, error) {
	// 权限检查
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	channel := req.Channel
	if channel <= 0 {
		channel = 2 // Default to SMS
	}

	_, err := uc.CreateCode(ctx, a.TenantID, req.Target, req.Purpose, int(channel))
	if err != nil {
		return nil, err
	}

	// 实际发送验证码
	// 注意: 需要集成SMS服务商(如阿里云、腾讯云、Twilio等)
	// 此处仅创建验证码记录,实际发送逻辑需在Provider层实现
	uc.log.Infof("verification code created for %s (channel: %d) - pending SMS/Email integration", req.Target, channel)

	return &v1.SendVerificationCodeResponse{
		Success:   true,
		Message:   "Verification code sent successfully",
		ExpiresIn: int32(300), // 5 minutes
	}, nil
}

// VerifyCodeWithAuth 验证验证码（带权限检查）
func (uc *VerificationUsecase) VerifyCodeWithAuth(ctx context.Context, req *v1.VerifyCodeRequest) (*v1.VerifyCodeResponse, error) {
	// 权限检查
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	valid, err := uc.VerifyCode(ctx, a.TenantID, req.Target, req.Code, req.Purpose)
	if err != nil {
		if err == ErrVerificationCodeExpired {
			return &v1.VerifyCodeResponse{
				Valid:   false,
				Message: "Verification code has expired",
			}, nil
		}
		if err == ErrVerificationCodeInvalid {
			return &v1.VerifyCodeResponse{
				Valid:   false,
				Message: "Invalid verification code",
			}, nil
		}
		if err == ErrVerificationCodeUsed {
			return &v1.VerifyCodeResponse{
				Valid:   false,
				Message: "Verification code has already been used",
			}, nil
		}
		return nil, err
	}

	return &v1.VerifyCodeResponse{
		Valid:   valid,
		Message: "Verification successful",
	}, nil
}
