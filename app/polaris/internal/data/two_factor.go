package data

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"slices"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/twofactorconfig"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/utility/utils"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/pquerna/otp/totp"
	"github.com/yitter/idgenerator-go/idgen"
)

// 确保 twoFactorRepo 实现接口
var _ biz.TwoFactorRepo = (*twoFactorRepo)(nil)

// twoFactorRepo 2FA仓库实现
type twoFactorRepo struct {
	data   *Data
	aesKey string
}

// NewTwoFactorRepo 创建2FA仓库
func NewTwoFactorRepo(data *Data, auth *conf.Auth) biz.TwoFactorRepo {
	return &twoFactorRepo{data: data, aesKey: auth.AesKey}
}

// encryptSecret 加密 TOTP secret
func (r *twoFactorRepo) encryptSecret(secret string) string {
	if r.aesKey == "" {
		return secret
	}
	encrypted, err := utils.EncryptAESGCM(secret, r.aesKey)
	if err != nil {
		return secret
	}
	return encrypted
}

// decryptSecret 解密 TOTP secret
func (r *twoFactorRepo) decryptSecret(encryptedSecret string) string {
	if r.aesKey == "" {
		return encryptedSecret
	}
	decrypted, err := utils.DecryptAESGCM(encryptedSecret, r.aesKey)
	if err != nil {
		return encryptedSecret // 解密失败返回原值（兼容未加密数据）
	}
	return decrypted
}

// encryptBackupCodesJSON 加密备用码 JSON 数据
func (r *twoFactorRepo) encryptBackupCodesJSON(codes []string) ([]string, error) {
	if r.aesKey == "" || len(codes) == 0 {
		return codes, nil
	}
	// 将每个备用码单独加密
	encryptedCodes := make([]string, len(codes))
	for i, code := range codes {
		encrypted, err := utils.EncryptAESGCM(code, r.aesKey)
		if err != nil {
			return nil, err
		}
		encryptedCodes[i] = encrypted
	}
	return encryptedCodes, nil
}

// decryptBackupCodesJSON 解密备用码 JSON 数据
func (r *twoFactorRepo) decryptBackupCodesJSON(encryptedCodes []string) ([]string, error) {
	if r.aesKey == "" || len(encryptedCodes) == 0 {
		return encryptedCodes, nil
	}
	codes := make([]string, len(encryptedCodes))
	for i, encrypted := range encryptedCodes {
		decrypted, err := utils.DecryptAESGCM(encrypted, r.aesKey)
		if err != nil {
			// 尝试作为未加密数据兼容
			codes[i] = encrypted
			continue
		}
		codes[i] = decrypted
	}
	return codes, nil
}

// Is2FAEnabled 检查用户是否启用了2FA
func (r *twoFactorRepo) Is2FAEnabled(ctx context.Context, userID int64) (bool, error) {
	count, err := r.data.db.TwoFactorConfig.Query().
		Where(
			twofactorconfig.UserID(userID),
			twofactorconfig.Enabled(true),
		).
		Count(ctx)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// VerifyTOTP 验证TOTP验证码
func (r *twoFactorRepo) VerifyTOTP(ctx context.Context, userID int64, code string) (bool, error) {
	config, err := r.data.db.TwoFactorConfig.Query().
		Where(
			twofactorconfig.UserID(userID),
			twofactorconfig.Enabled(true),
			twofactorconfig.MethodEQ("totp"),
		).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return false, errors.BadRequest("2FA_NOT_ENABLED", "用户未启用TOTP 2FA")
		}
		return false, err
	}

	// 解密 secret 后验证
	secret := r.decryptSecret(config.Secret)
	valid := totp.Validate(code, secret)
	return valid, nil
}

// VerifyBackupCode 验证备用码
func (r *twoFactorRepo) VerifyBackupCode(ctx context.Context, userID int64, code string) (bool, error) {
	config, err := r.data.db.TwoFactorConfig.Query().
		Where(
			twofactorconfig.UserID(userID),
			twofactorconfig.Enabled(true),
		).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return false, errors.BadRequest("2FA_NOT_ENABLED", "用户未启用2FA")
		}
		return false, err
	}

	// 解密备用码后验证
	backupCodes, err := r.decryptBackupCodesJSON(config.BackupCodes)
	if err != nil {
		return false, err
	}

	if !slices.Contains(backupCodes, code) {
		return false, nil
	}

	// 移除已使用的备用码并重新加密存储
	remainingCodes := make([]string, 0, len(backupCodes)-1)
	for _, backupCode := range backupCodes {
		if backupCode != code {
			remainingCodes = append(remainingCodes, backupCode)
		}
	}

	encryptedRemaining, err := r.encryptBackupCodesJSON(remainingCodes)
	if err != nil {
		return false, err
	}

	if _, err := r.data.db.TwoFactorConfig.UpdateOne(config).
		SetBackupCodes(encryptedRemaining).
		Save(ctx); err != nil {
		return false, err
	}

	return true, nil
}

// EnableTOTP 启用TOTP 2FA
func (r *twoFactorRepo) EnableTOTP(ctx context.Context, userID int64, secret string, backupCodes []string) error {
	// 加密 secret 和备用码
	encryptedSecret := r.encryptSecret(secret)
	encryptedBackupCodes, err := r.encryptBackupCodesJSON(backupCodes)
	if err != nil {
		return err
	}

	// 检查是否已存在配置
	existing, err := r.data.db.TwoFactorConfig.Query().
		Where(twofactorconfig.UserID(userID)).
		First(ctx)

	if err == nil {
		// 更新现有配置
		_, err = r.data.db.TwoFactorConfig.UpdateOne(existing).
			SetMethod("totp").
			SetSecret(encryptedSecret).
			SetBackupCodes(encryptedBackupCodes).
			SetEnabled(true).
			SetVerifiedAt(time.Now()).
			Save(ctx)
		return err
	}

	// 创建新配置
	_, err = r.data.db.TwoFactorConfig.Create().
		SetID(idgen.NextId()).
		SetUserID(userID).
		SetMethod("totp").
		SetSecret(encryptedSecret).
		SetBackupCodes(encryptedBackupCodes).
		SetEnabled(true).
		SetVerifiedAt(time.Now()).
		Save(ctx)

	return err
}

// Disable2FA 禁用2FA
func (r *twoFactorRepo) Disable2FA(ctx context.Context, userID int64) error {
	_, err := r.data.db.TwoFactorConfig.Delete().
		Where(twofactorconfig.UserID(userID)).
		Exec(ctx)
	return err
}

// GetTOTPSecret 获取TOTP密钥（返回解密后的密钥）
func (r *twoFactorRepo) GetTOTPSecret(ctx context.Context, userID int64) (string, error) {
	config, err := r.data.db.TwoFactorConfig.Query().
		Where(
			twofactorconfig.UserID(userID),
			twofactorconfig.Enabled(true),
			twofactorconfig.MethodEQ("totp"),
		).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", errors.BadRequest("2FA_NOT_ENABLED", "用户未启用TOTP 2FA")
		}
		return "", err
	}
	// 返回解密后的密钥
	return r.decryptSecret(config.Secret), nil
}

// GenerateTOTPSecret 生成TOTP密钥
func (r *twoFactorRepo) GenerateTOTPSecret() (string, error) {
	// 生成32字节的随机密钥
	secret := make([]byte, 32)
	_, err := rand.Read(secret)
	if err != nil {
		return "", err
	}
	// Base32编码
	return base32.StdEncoding.EncodeToString(secret), nil
}

// GenerateBackupCodes 生成备用码
func (r *twoFactorRepo) GenerateBackupCodes(count int) ([]string, error) {
	codes := make([]string, count)
	for i := range count {
		// 生成8位随机数字
		code := make([]byte, 4)
		_, err := rand.Read(code)
		if err != nil {
			return nil, err
		}
		// 转换为8位数字字符串
		n := uint32(code[0])<<24 | uint32(code[1])<<16 | uint32(code[2])<<8 | uint32(code[3])
		codes[i] = fmt.Sprintf("%08d", n%100000000)
	}
	return codes, nil
}

// StoreTempTOTPSecret 临时存储 TOTP secret 到 Redis（5分钟过期）
func (r *twoFactorRepo) StoreTempTOTPSecret(ctx context.Context, userID int64, secret string) error {
	key := fmt.Sprintf("totp:temp:%d", userID)
	return r.data.redis.Set(ctx, key, secret, 5*time.Minute).Err()
}

// GetTempTOTPSecret 从 Redis 获取临时 TOTP secret
func (r *twoFactorRepo) GetTempTOTPSecret(ctx context.Context, userID int64) (string, error) {
	key := fmt.Sprintf("totp:temp:%d", userID)
	secret, err := r.data.redis.Get(ctx, key).Result()
	if err != nil {
		return "", errors.BadRequest("TEMP_SECRET_EXPIRED", "临时密钥已过期")
	}
	return secret, nil
}

// DeleteTempTOTPSecret 删除临时 TOTP secret
func (r *twoFactorRepo) DeleteTempTOTPSecret(ctx context.Context, userID int64) error {
	key := fmt.Sprintf("totp:temp:%d", userID)
	return r.data.redis.Del(ctx, key).Err()
}
