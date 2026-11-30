package biz

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/skip2/go-qrcode"
)

// TwoFactorUsecase 2FA 业务逻辑
type TwoFactorUsecase struct {
	repo TwoFactorRepo
}

// NewTwoFactorUsecase 创建 2FA 业务逻辑
func NewTwoFactorUsecase(repo TwoFactorRepo) *TwoFactorUsecase {
	return &TwoFactorUsecase{repo: repo}
}

// EnableTOTP 启动 TOTP 启用流程（第一阶段：生成临时 secret 和 QR Code）
func (uc *TwoFactorUsecase) EnableTOTP(ctx context.Context, userID int64, accountName string) (secret string, qrCodePNG string, err error) {
	// 生成 TOTP secret
	secret, err = uc.repo.GenerateTOTPSecret()
	if err != nil {
		return "", "", err
	}

	// 将 secret 临时存储到 Redis（5分钟过期）
	if err = uc.repo.StoreTempTOTPSecret(ctx, userID, secret); err != nil {
		return "", "", err
	}

	// 生成 otpauth URL
	otpauthURL := fmt.Sprintf(
		"otpauth://totp/%s?secret=%s&issuer=%s",
		accountName,
		secret,
		"Cool Platform",
	)

	// 本地生成 QR Code PNG
	png, err := qrcode.Encode(otpauthURL, qrcode.Medium, 256)
	if err != nil {
		return "", "", err
	}

	// 转换为 base64
	qrCodePNG = base64.StdEncoding.EncodeToString(png)

	return secret, qrCodePNG, nil
}

// VerifyAndEnableTOTP 验证 TOTP 验证码并启用 2FA（第二阶段）
func (uc *TwoFactorUsecase) VerifyAndEnableTOTP(ctx context.Context, userID int64, totpCode, tempSecret string) (backupCodes []string, err error) {
	// 验证临时 secret 是否存在（防止恶意调用）
	storedSecret, err := uc.repo.GetTempTOTPSecret(ctx, userID)
	if err != nil {
		return nil, errors.BadRequest("TEMP_SECRET_EXPIRED", "temporary secret expired, please restart the enable process")
	}

	// 验证提供的 secret 是否匹配
	if storedSecret != tempSecret {
		return nil, errors.BadRequest("INVALID_TEMP_SECRET", "invalid temporary secret")
	}

	// 验证 TOTP 验证码是否正确
	valid, err := totp.ValidateCustom(totpCode, tempSecret, time.Now(), totp.ValidateOpts{
		Skew:      1,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
		Period:    30,
	})
	if err != nil {
		return nil, err
	}
	if !valid {
		return nil, errors.BadRequest("INVALID_TOTP_CODE", "invalid verification code")
	}

	// 验证成功，生成 backup codes
	backupCodes, err = uc.repo.GenerateBackupCodes(8)
	if err != nil {
		return nil, err
	}

	// 保存 secret 和 backup codes 到数据库
	if err = uc.repo.EnableTOTP(ctx, userID, tempSecret, backupCodes); err != nil {
		return nil, err
	}

	// 删除临时 secret
	uc.repo.DeleteTempTOTPSecret(ctx, userID)

	return backupCodes, nil
}

// VerifyCode 验证 2FA 验证码
func (uc *TwoFactorUsecase) VerifyCode(ctx context.Context, userID int64, totpCode, backupCode string) (bool, error) {
	switch {
	case totpCode != "":
		return uc.repo.VerifyTOTP(ctx, userID, totpCode)
	case backupCode != "":
		return uc.repo.VerifyBackupCode(ctx, userID, backupCode)
	default:
		return false, errors.BadRequest("MISSING_2FA_CODE", "missing 2fa verification code")
	}
}

// Disable 禁用 2FA
func (uc *TwoFactorUsecase) Disable(ctx context.Context, userID int64, code string) error {
	valid, err := uc.repo.VerifyTOTP(ctx, userID, code)
	if err != nil {
		return err
	}
	if !valid {
		return errors.BadRequest("INVALID_2FA_CODE", "invalid 2fa code")
	}

	return uc.repo.Disable2FA(ctx, userID)
}

// GenerateBackupCodes 重新生成备用码
func (uc *TwoFactorUsecase) GenerateBackupCodes(ctx context.Context, userID int64) ([]string, error) {
	secret, err := uc.repo.GetTOTPSecret(ctx, userID)
	if err != nil {
		return nil, err
	}

	backupCodes, err := uc.repo.GenerateBackupCodes(8)
	if err != nil {
		return nil, err
	}

	if err := uc.repo.EnableTOTP(ctx, userID, secret, backupCodes); err != nil {
		return nil, err
	}

	return backupCodes, nil
}
