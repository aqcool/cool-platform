package biz

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/event"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/risk"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/utility/utils"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/skip2/go-qrcode"
	"google.golang.org/protobuf/types/known/emptypb"
)

// ==================== MFA 策略评估 ====================

// PolicyEvaluationContext 策略评估上下文
type PolicyEvaluationContext struct {
	UserID            int64
	TenantID          int64
	UserRoles         []string
	IPAddress         string
	UserAgent         string
	DeviceFingerprint string
	IsNewDevice       bool
	IsNewIP           bool
	GeoLocation       *utils.Location
	RiskScore         int
	Action            string // 当前操作
	SessionAge        time.Duration
	TrustedDeviceAge  time.Duration
}

// PolicyEvaluationResult 策略评估结果
type PolicyEvaluationResult struct {
	RequireMFA    bool
	MfaMethods    []string
	TriggerReason string
	RiskLevel     risk.RiskLevel
}

// MfaPolicyUsecase MFA 策略业务逻辑
type MfaPolicyUsecase struct {
	configRepo ConfigurationRepo
	logger     *slog.Logger
}

// NewMfaPolicyUsecase 创建 MFA 策略业务逻辑
func NewMfaPolicyUsecase(
	configRepo ConfigurationRepo,
	logger *slog.Logger,
) *MfaPolicyUsecase {
	return &MfaPolicyUsecase{
		configRepo: configRepo,
		logger:     logger,
	}
}

// EvaluatePolicy 评估是否需要触发 MFA
func (uc *MfaPolicyUsecase) EvaluatePolicy(ctx context.Context, evalCtx *PolicyEvaluationContext) (*PolicyEvaluationResult, error) {
	if uc.configRepo == nil || evalCtx == nil || evalCtx.TenantID <= 0 {
		return &PolicyEvaluationResult{
			RequireMFA: false,
			MfaMethods: []string{"totp"},
			RiskLevel:  risk.RiskLow,
		}, nil
	}

	// 1. 检查 MFA 是否启用
	enableVal, err := uc.configRepo.FindByKey(ctx, evalCtx.TenantID, ConfigMfaEnable)
	if err != nil {
		uc.logger.Warn("failed to get mfa_enable config", "error", err, "tenant_id", evalCtx.TenantID)
		return &PolicyEvaluationResult{
			RequireMFA: false,
			MfaMethods: []string{"totp"},
			RiskLevel:  risk.RiskLow,
		}, nil
	}

	// 解析启用状态（2=关闭，1=开启）
	enable := parseConfigInt(enableVal.ConfigValue, enableVal.DefaultValue) == 1
	if !enable {
		return &PolicyEvaluationResult{
			RequireMFA: false,
			MfaMethods: []string{"totp"},
			RiskLevel:  uc.calculateRiskLevel(evalCtx.RiskScore),
		}, nil
	}

	// 2. 读取所有 MFA 配置项
	configs := map[string]string{
		ConfigMfaTriggerNewDevice:    "1",
		ConfigMfaTriggerNewIP:        "0",
		ConfigMfaTriggerBlacklist:    "1",
		ConfigMfaRiskThreshold:       "50",
		ConfigMfaSensitiveActions:    `["transfer","delete_account"]`,
		ConfigMfaMethods:             `["totp","backup_code"]`,
		ConfigMfaTrustDays:           "30",
		ConfigMfaIPWhitelist:         "[]",
		ConfigMfaGeoAllowedCountries: "[]",
	}

	// 批量获取租户配置值（未配置项沿用代码默认值）
	for key := range configs {
		cfg, err := uc.configRepo.FindByKey(ctx, evalCtx.TenantID, key)
		if err == nil && cfg != nil {
			if cfg.ConfigValue != "" {
				configs[key] = cfg.ConfigValue
			} else if cfg.DefaultValue != "" {
				configs[key] = cfg.DefaultValue
			}
		}
	}

	// 3. 评估触发条件
	triggered, reason := uc.evaluateTriggers(ctx, evalCtx.TenantID, configs, evalCtx)
	if triggered {
		methods := parseConfigArray(configs[ConfigMfaMethods])
		if len(methods) == 0 {
			methods = []string{"totp"}
		}
		return &PolicyEvaluationResult{
			RequireMFA:    true,
			MfaMethods:    methods,
			TriggerReason: reason,
			RiskLevel:     uc.calculateRiskLevel(evalCtx.RiskScore),
		}, nil
	}

	// 4. 未触发
	return &PolicyEvaluationResult{
		RequireMFA: false,
		MfaMethods: []string{"totp"},
		RiskLevel:  uc.calculateRiskLevel(evalCtx.RiskScore),
	}, nil
}

// evaluateTriggers 评估触发条件
func (uc *MfaPolicyUsecase) evaluateTriggers(ctx context.Context, tenantID int64, configs map[string]string, evalCtx *PolicyEvaluationContext) (bool, string) {
	// 1. 新设备或信任过期的设备触发
	triggerNewDevice := parseConfigInt(configs[ConfigMfaTriggerNewDevice], "1") == 1
	if triggerNewDevice {
		if evalCtx.IsNewDevice {
			return true, "new_device"
		}
		trustDays := parseConfigInt(configs[ConfigMfaTrustDays], "30")
		if trustDays > 0 && evalCtx.TrustedDeviceAge > time.Duration(trustDays)*24*time.Hour {
			return true, "trusted_device_expired"
		}
	}

	// 2. 新 IP 触发
	triggerNewIP := parseConfigInt(configs[ConfigMfaTriggerNewIP], "0") == 1
	if triggerNewIP && evalCtx.IsNewIP {
		ipWhitelist := parseConfigArray(configs[ConfigMfaIPWhitelist])
		if !uc.isInWhitelist(ipWhitelist, evalCtx.IPAddress) {
			return true, "new_ip"
		}
	}

	// 3. IP 黑名单触发
	triggerBlacklist := parseConfigInt(configs[ConfigMfaTriggerBlacklist], "1") == 1
	if triggerBlacklist && evalCtx.IPAddress != "" {
		if cfg, err := uc.configRepo.FindByKey(ctx, tenantID, ConfigSecurityIPBlacklist); err == nil && cfg != nil {
			raw := cfg.ConfigValue
			if raw == "" {
				raw = cfg.DefaultValue
			}
			if uc.isInBlacklist(parseConfigArray(raw), evalCtx.IPAddress) {
				return true, "ip_blacklist"
			}
		}
	}

	// 4. 地理位置异常触发
	geoAllowedCountries := parseConfigArray(configs[ConfigMfaGeoAllowedCountries])
	if len(geoAllowedCountries) > 0 && evalCtx.GeoLocation != nil {
		if !uc.isAllowedCountry(geoAllowedCountries, evalCtx.GeoLocation.CountryCode) {
			return true, "geo_anomaly"
		}
	}

	// 5. 风险评分触发
	riskThreshold := parseConfigInt(configs[ConfigMfaRiskThreshold], "50")
	if evalCtx.RiskScore >= riskThreshold {
		return true, fmt.Sprintf("risk_score:%d", evalCtx.RiskScore)
	}

	// 6. 敏感操作触发
	sensitiveActions := parseConfigArray(configs[ConfigMfaSensitiveActions])
	if evalCtx.Action != "" && len(sensitiveActions) > 0 {
		for _, sensitiveAction := range sensitiveActions {
			if evalCtx.Action == sensitiveAction {
				return true, "sensitive_action"
			}
		}
	}

	return false, ""
}

// isInWhitelist 检查 IP 是否在白名单
func (uc *MfaPolicyUsecase) isInWhitelist(whitelist []string, ip string) bool {
	return matchIPRules(ip, whitelist)
}

// isInBlacklist 检查 IP 是否在黑名单
func (uc *MfaPolicyUsecase) isInBlacklist(blacklist []string, ip string) bool {
	return matchIPRules(ip, blacklist)
}

// isAllowedCountry 检查国家是否允许
func (uc *MfaPolicyUsecase) isAllowedCountry(allowedCountries []string, countryCode string) bool {
	for _, country := range allowedCountries {
		if country == countryCode {
			return true
		}
	}
	return false
}

// isWithinTimeWindow 检查当前时间是否在允许时段内
func (uc *MfaPolicyUsecase) isWithinTimeWindow(timeWindowJSON string) bool {
	var timeWindow struct {
		Start string `json:"start"`
		End   string `json:"end"`
	}
	if err := json.Unmarshal([]byte(timeWindowJSON), &timeWindow); err != nil {
		return true // 解析失败，默认允许
	}

	now := time.Now()
	startTime, _ := time.Parse("15:04", timeWindow.Start)
	endTime, _ := time.Parse("15:04", timeWindow.End)

	currentTime := time.Date(0, 1, 1, now.Hour(), now.Minute(), 0, 0, time.Local)
	startCompare := time.Date(0, 1, 1, startTime.Hour(), startTime.Minute(), 0, 0, time.Local)
	endCompare := time.Date(0, 1, 1, endTime.Hour(), endTime.Minute(), 0, 0, time.Local)

	return currentTime.After(startCompare) && currentTime.Before(endCompare)
}

// calculateRiskLevel 计算风险等级
func (uc *MfaPolicyUsecase) calculateRiskLevel(score int) risk.RiskLevel {
	if score >= 80 {
		return risk.RiskHigh
	} else if score >= 50 {
		return risk.RiskMedium
	}
	return risk.RiskLow
}

// parseConfigInt 解析配置整型值
func parseConfigInt(value, defaultValue string) int {
	if value == "" {
		value = defaultValue
	}
	val, err := strconv.Atoi(value)
	if err != nil {
		val, _ = strconv.Atoi(defaultValue)
	}
	return val
}

// parseConfigArray 解析配置数组值
func parseConfigArray(value string) []string {
	if value == "" {
		return []string{}
	}
	var result []string
	if err := json.Unmarshal([]byte(value), &result); err != nil {
		return []string{}
	}
	return result
}

// ==================== TOTP 二次验证 ====================

// TwoFactorRepo 2FA仓库接口
type TwoFactorRepo interface {
	Is2FAEnabled(ctx context.Context, userID int64) (bool, error)
	VerifyTOTP(ctx context.Context, userID int64, code string) (bool, error)
	VerifyBackupCode(ctx context.Context, userID int64, code string) (bool, error)
	GenerateTOTPSecret() (string, error)
	GenerateBackupCodes(count int) ([]string, error)
	EnableTOTP(ctx context.Context, userID int64, secret string, backupCodes []string) error
	Disable2FA(ctx context.Context, userID int64) error
	GetTOTPSecret(ctx context.Context, userID int64) (string, error)
	StoreTempTOTPSecret(ctx context.Context, userID int64, secret string) error
	GetTempTOTPSecret(ctx context.Context, userID int64) (string, error)
	DeleteTempTOTPSecret(ctx context.Context, userID int64) error
}

// TwoFactorUsecase 2FA 业务逻辑
type TwoFactorUsecase struct {
	repo TwoFactorRepo
}

// NewTwoFactorUsecase 创建 2FA 业务逻辑
func NewTwoFactorUsecase(repo TwoFactorRepo) *TwoFactorUsecase {
	return &TwoFactorUsecase{repo: repo}
}

// encodeTOTPQRCode 生成标准的 otpauth URI 并编码为 Base64 PNG 二维码。
func encodeTOTPQRCode(accountName, secret string) (string, error) {
	otpauthURL := fmt.Sprintf(
		"otpauth://totp/Cool%%20Platform:%s?secret=%s&issuer=Cool%%20Platform",
		url.PathEscape(accountName),
		secret,
	)
	png, err := qrcode.Encode(otpauthURL, qrcode.Medium, 256)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(png), nil
}

// validateTOTPCode 校验 6 位 TOTP 动态码。
func validateTOTPCode(code, secret string) (bool, error) {
	return totp.ValidateCustom(code, secret, time.Now(), totp.ValidateOpts{
		Skew:      1,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
		Period:    30,
	})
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

	qrCodePNG, err = encodeTOTPQRCode(accountName, secret)
	if err != nil {
		return "", "", err
	}

	return secret, qrCodePNG, nil
}

// VerifyAndEnableTOTP 验证 TOTP 验证码并启用 2FA（第二阶段）
func (uc *TwoFactorUsecase) VerifyAndEnableTOTP(ctx context.Context, userID int64, totpCode, tempSecret string) (backupCodes []string, err error) {
	// 验证临时 secret 是否存在（防止恶意调用）
	storedSecret, err := uc.repo.GetTempTOTPSecret(ctx, userID)
	if err != nil {
		return nil, errors.BadRequest("TEMP_SECRET_EXPIRED", "临时密钥已过期，请重新开始启用流程")
	}

	// 验证提供的 secret 是否匹配
	if storedSecret != tempSecret {
		return nil, errors.BadRequest("INVALID_TEMP_SECRET", "临时密钥无效")
	}

	// 验证 TOTP 验证码是否正确
	valid, err := validateTOTPCode(totpCode, tempSecret)
	if err != nil {
		return nil, err
	}
	if !valid {
		return nil, errors.BadRequest("INVALID_TOTP_CODE", "验证码无效")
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
	RecordUserSecurityEvent(ctx, event.EventMFAEnabled, userID, 0, "", map[string]any{
		"method": "totp",
	})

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
		return false, errors.BadRequest("MISSING_2FA_CODE", "缺少 2FA 验证码")
	}
}

// Disable 禁用 2FA
func (uc *TwoFactorUsecase) Disable(ctx context.Context, userID int64, code string) error {
	valid, err := uc.repo.VerifyTOTP(ctx, userID, code)
	if err != nil {
		return err
	}
	if !valid {
		return errors.BadRequest("INVALID_2FA_CODE", "2FA 验证码无效")
	}

	if err := uc.repo.Disable2FA(ctx, userID); err != nil {
		return err
	}
	RecordUserSecurityEvent(ctx, event.EventMFADisabled, userID, 0, "", map[string]any{
		"method": "totp",
	})
	return nil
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
	RecordUserSecurityEvent(ctx, event.EventBackupCodesGenerated, userID, 0, "", map[string]any{
		"count": len(backupCodes),
	})

	return backupCodes, nil
}

// ==================== Proto 请求入口方法 ====================

// extractUserID 从上下文提取用户 ID
func extractUserID(ctx context.Context) (int64, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return 0, authn.ErrUnauthorized
	}
	userID := claims.UserID
	return userID, nil
}

// Enable2FAFromProto 启用 2FA（Proto 入口）
func (uc *TwoFactorUsecase) Enable2FAFromProto(ctx context.Context, req *v1.Enable2FARequest, accountUC *AccountUsecase) (*v1.Enable2FAResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	account, err := accountUC.GetAccount(ctx, &v1.GetAccountRequest{Id: userID})
	if err != nil {
		return nil, err
	}

	secret, qrCodePNG, err := uc.EnableTOTP(ctx, userID, account.Username)
	if err != nil {
		return nil, err
	}

	return &v1.Enable2FAResponse{
		Secret:    secret,
		QrCodePng: qrCodePNG,
	}, nil
}

// VerifyAndEnable2FAFromProto 验证并启用 2FA（Proto 入口）
func (uc *TwoFactorUsecase) VerifyAndEnable2FAFromProto(ctx context.Context, req *v1.VerifyAndEnable2FARequest) (*v1.VerifyAndEnable2FAResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	backupCodes, err := uc.VerifyAndEnableTOTP(ctx, userID, req.TotpCode, req.TempSecret)
	if err != nil {
		return nil, err
	}

	return &v1.VerifyAndEnable2FAResponse{
		BackupCodes: backupCodes,
	}, nil
}

// Verify2FAFromProto 验证 2FA（Proto 入口）
func (uc *TwoFactorUsecase) Verify2FAFromProto(ctx context.Context, req *v1.Verify2FARequest) (*v1.Verify2FAResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	valid, err := uc.VerifyCode(ctx, userID, req.GetTotpCode(), req.GetBackupCode())
	if err != nil {
		return nil, err
	}

	return &v1.Verify2FAResponse{
		Success: valid,
		Message: map[bool]string{true: "验证成功", false: "验证失败"}[valid],
	}, nil
}

// Disable2FAFromProto 禁用 2FA（Proto 入口）
func (uc *TwoFactorUsecase) Disable2FAFromProto(ctx context.Context, req *v1.Disable2FARequest) (*emptypb.Empty, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if err := uc.Disable(ctx, userID, req.Code); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// GenerateBackupCodesFromProto 生成备用码（Proto 入口）
func (uc *TwoFactorUsecase) GenerateBackupCodesFromProto(ctx context.Context, _ *emptypb.Empty) (*v1.BackupCodesResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	backupCodes, err := uc.GenerateBackupCodes(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &v1.BackupCodesResponse{
		BackupCodes: backupCodes,
	}, nil
}
