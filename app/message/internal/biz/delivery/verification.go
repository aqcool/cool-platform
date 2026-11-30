package delivery

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/message/v1"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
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
	repo       VerificationCodeRepo
	dispatcher TaskDispatcher
	log        *slog.Logger
	config     *VerificationConfig
}

// VerificationConfig is the verification config.
type VerificationConfig struct {
	CodeLength      int
	ExpireMinutes   int
	MaxSendPerHour  int
	MaxVerifyPerDay int
}

// NewVerificationUsecase creates a new VerificationUsecase.
func NewVerificationUsecase(repo VerificationCodeRepo, dispatcher TaskDispatcher, logger *slog.Logger) *VerificationUsecase {
	return &VerificationUsecase{
		repo:       repo,
		dispatcher: dispatcher,
		log:        logger,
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
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	channel := req.Channel
	if channel <= 0 {
		channel = 2 // Default to SMS
	}

	verificationCode, err := uc.CreateCode(ctx, tenantID, req.Target, req.Purpose, int(channel))
	if err != nil {
		return nil, err
	}

	var dispatchErr error
	if channel == 1 {
		dispatchErr = uc.dispatcher.EnqueueEmail(ctx, EmailTaskPayload{
			TenantID:     tenantID,
			To:           []string{req.Target},
			TemplateCode: "verify_code_email",
			Variables: map[string]string{
				"code":           verificationCode.Code,
				"expire_minutes": fmt.Sprintf("%d", uc.config.ExpireMinutes),
			},
			IsHTML: true,
		})
	} else {
		dispatchErr = uc.dispatcher.EnqueueSMS(ctx, SMSTaskPayload{
			TenantID:     tenantID,
			Phones:       []string{req.Target},
			TemplateCode: "verify_code_sms",
			TemplateParams: map[string]string{
				"code":           verificationCode.Code,
				"expire_minutes": fmt.Sprintf("%d", uc.config.ExpireMinutes),
			},
		})
	}
	if dispatchErr != nil {
		return nil, dispatchErr
	}

	return &v1.SendVerificationCodeResponse{
		Success:   true,
		Message:   "Verification code sent successfully",
		ExpiresIn: int32(uc.config.ExpireMinutes * 60),
	}, nil
}

// VerifyCodeWithAuth 验证验证码（带权限检查）
func (uc *VerificationUsecase) VerifyCodeWithAuth(ctx context.Context, req *v1.VerifyCodeRequest) (*v1.VerifyCodeResponse, error) {
	// 权限检查
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	valid, err := uc.VerifyCode(ctx, tenantID, req.Target, req.Code, req.Purpose)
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
