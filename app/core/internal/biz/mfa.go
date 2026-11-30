package biz

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/infra/event"
	"github.com/aqcool/cool-platform/app/core/internal/infra/risk"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/utility/utils"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/skip2/go-qrcode"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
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
		ConfigMfaMethods:             `["totp"]`,
		ConfigMfaTrustDays:           "30",
		ConfigMfaIPWhitelist:         "[]",
		ConfigMfaGeoAllowedCountries: "[]",
	}

	// 批量获取配置值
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
	triggered, reason := uc.evaluateTriggers(configs, evalCtx)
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
func (uc *MfaPolicyUsecase) evaluateTriggers(configs map[string]string, evalCtx *PolicyEvaluationContext) (bool, string) {
	// 1. 新设备触发
	triggerNewDevice := parseConfigInt(configs[ConfigMfaTriggerNewDevice], "1") == 1
	if triggerNewDevice && evalCtx.IsNewDevice {
		trustDays := parseConfigInt(configs[ConfigMfaTrustDays], "30")
		if evalCtx.TrustedDeviceAge > time.Duration(trustDays)*24*time.Hour {
			return true, "new_device"
		}
	}

	// 2. 新 IP 触发
	triggerNewIP := parseConfigInt(configs[ConfigMfaTriggerNewIP], "0") == 1
	if triggerNewIP && evalCtx.IsNewIP {
		// 检查 IP 白名单
		ipWhitelist := parseConfigArray(configs[ConfigMfaIPWhitelist])
		if !uc.isInWhitelist(ipWhitelist, evalCtx.IPAddress) {
			return true, "new_ip"
		}
	}

	// 3. IP 黑名单触发（始终检查）
	triggerBlacklist := parseConfigInt(configs[ConfigMfaTriggerBlacklist], "1") == 1
	if triggerBlacklist {
		// 黑名单检查需要从其他服务获取，这里简化处理
		// 实际实现中应该调用 BlacklistUsecase 检查
		// if uc.isInBlacklist(blacklist, evalCtx.IPAddress) {
		// 	return true, "ip_blacklist"
		// }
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

	// 7. 时段限制（保留原逻辑，从配置读取）
	// TODO: 从配置读取时间窗口

	// 8. 会话超时（保留原逻辑）
	// TODO: 从配置读取会话超时时间

	return false, ""
}

// isInWhitelist 检查 IP 是否在白名单
func (uc *MfaPolicyUsecase) isInWhitelist(whitelist []string, ip string) bool {
	for _, allowedIP := range whitelist {
		if ip == allowedIP || strings.HasPrefix(ip, allowedIP) {
			return true
		}
	}
	return false
}

// isInBlacklist 检查 IP 是否在黑名单
func (uc *MfaPolicyUsecase) isInBlacklist(blacklist []string, ip string) bool {
	for _, blockedIP := range blacklist {
		if ip == blockedIP || strings.HasPrefix(ip, blockedIP) {
			return true
		}
	}
	return false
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
		return nil, errors.BadRequest("TEMP_SECRET_EXPIRED", "临时密钥已过期，请重新开始启用流程")
	}

	// 验证提供的 secret 是否匹配
	if storedSecret != tempSecret {
		return nil, errors.BadRequest("INVALID_TEMP_SECRET", "临时密钥无效")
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

// ==================== WebAuthN 无密码认证 ====================

type webAuthnClientData struct {
	Type      string `json:"type"`
	Challenge string `json:"challenge"`
	Origin    string `json:"origin"`
}

type webAuthnAttestationResponse struct {
	AuthData     []byte                 `json:"authData"`
	Format       string                 `json:"fmt"`
	AttStatement map[string]interface{} `json:"attStmt,omitempty"`
}

const (
	webAuthnChallengeTypeRegistration   = "registration"
	webAuthnChallengeTypeAuthentication = "authentication"
	webAuthnCredentialStatusEnabled     = 1
)

// WebAuthNRepo WebAuthN 仓库接口
type WebAuthNRepo interface {
	// 凭证操作
	CreateCredential(ctx context.Context, cred *ent.WebauthnCredential) (*ent.WebauthnCredential, error)
	FindCredentialByID(ctx context.Context, id int64) (*ent.WebauthnCredential, error)
	FindCredentialByCredentialID(ctx context.Context, credentialID string) (*ent.WebauthnCredential, error)
	ListCredentialsByUserID(ctx context.Context, userID int64) ([]*ent.WebauthnCredential, error)
	UpdateCredentialSignCount(ctx context.Context, id int64, signCount int64) error
	UpdateCredentialStatus(ctx context.Context, id int64, status int32) error
	UpdateCredentialDisplayName(ctx context.Context, id int64, displayName string) error
	DeleteCredential(ctx context.Context, id int64) error

	// 挑战操作
	CreateChallenge(ctx context.Context, challenge *ent.WebauthnChallenge) (*ent.WebauthnChallenge, error)
	FindChallengeByID(ctx context.Context, id int64) (*ent.WebauthnChallenge, error)
	FindChallengeByChallenge(ctx context.Context, challenge string) (*ent.WebauthnChallenge, error)
	MarkChallengeCompleted(ctx context.Context, id int64) error
}

// WebAuthNUsecase WebAuthN 业务逻辑
type WebAuthNUsecase struct {
	credRepo       WebAuthNRepo
	accountRepo    AccountRepo
	sessionRepo    LoginSessionRepo
	tokens         *Tokens
	revocations    TokenRevocationRepo
	eventPublisher event.Publisher
	rpID           string // Relying Party ID (域名)
	rpName         string // Relying Party Name
	rpOrigin       string // Relying Party Origin
	logger         *slog.Logger
}

// NewWebAuthNUsecase 创建 WebAuthN 业务逻辑实例
func NewWebAuthNUsecase(
	credRepo WebAuthNRepo,
	accountRepo AccountRepo,
	sessionRepo LoginSessionRepo,
	tokens *Tokens,
	revocations TokenRevocationRepo,
	eventPublisher event.Publisher,
	rpID, rpName, rpOrigin string,
	logger *slog.Logger,
) *WebAuthNUsecase {
	return &WebAuthNUsecase{
		credRepo:       credRepo,
		accountRepo:    accountRepo,
		sessionRepo:    sessionRepo,
		tokens:         tokens,
		revocations:    revocations,
		eventPublisher: eventPublisher,
		rpID:           rpID,
		rpName:         rpName,
		rpOrigin:       rpOrigin,
		logger:         logger,
	}
}

// StartRegistrationRequest 注册开始请求
type StartRegistrationRequest struct {
	UserID                 int64
	DisplayName            string
	AuthenticatorType      string // platform / cross-platform
	UserVerification       string // required / preferred / discouraged
	ResidentKey            bool
	DiscoverableCredential bool
}

// StartRegistrationResponse 注册开始响应
type StartRegistrationResponse struct {
	ChallengeID     string
	Challenge       string
	CreationOptions string // JSON 格式的 PublicKeyCredentialCreationOptions
	ExpiresAt       time.Time
}

// StartRegistration 开始注册流程
func (uc *WebAuthNUsecase) StartRegistration(ctx context.Context, req *StartRegistrationRequest) (*StartRegistrationResponse, error) {
	// 生成挑战值
	challenge := make([]byte, 32)
	if _, err := rand.Read(challenge); err != nil {
		return nil, errors.InternalServer("GENERATE_CHALLENGE_FAILED", "生成验证挑战失败")
	}
	challengeBase64 := base64.RawURLEncoding.EncodeToString(challenge)

	// 生成用户 ID (WebAuthN 要求 user.id 是不可变的)
	userIDBytes := sha256.Sum256([]byte(fmt.Sprintf("%d", req.UserID)))
	userIDBase64 := base64.RawURLEncoding.EncodeToString(userIDBytes[:])

	// 构建 PublicKeyCredentialCreationOptions
	options := map[string]interface{}{
		"rp": map[string]interface{}{
			"id":   uc.rpID,
			"name": uc.rpName,
		},
		"user": map[string]interface{}{
			"id":          userIDBase64,
			"name":        fmt.Sprintf("user_%d", req.UserID),
			"displayName": req.DisplayName,
		},
		"challenge": challengeBase64,
		"pubKeyCredParams": []map[string]interface{}{
			{"type": "public-key", "alg": -7},   // ES256
			{"type": "public-key", "alg": -257}, // RS256
		},
		"timeout":            60000,
		"attestation":        "none",
		"excludeCredentials": []interface{}{}, // 可选：排除已注册的凭证
	}

	// 认证器选择
	authenticatorSelection := map[string]interface{}{
		"userVerification": req.UserVerification,
	}
	switch req.AuthenticatorType {
	case "platform":
		authenticatorSelection["authenticatorAttachment"] = "platform"
	case "cross-platform":
		authenticatorSelection["authenticatorAttachment"] = "cross-platform"
	}
	if req.ResidentKey {
		authenticatorSelection["residentKey"] = "required"
	} else {
		authenticatorSelection["residentKey"] = "preferred"
	}
	options["authenticatorSelection"] = authenticatorSelection

	optionsJSON, err := json.Marshal(options)
	if err != nil {
		return nil, errors.InternalServer("SERIALIZE_OPTIONS_FAILED", "序列化选项失败")
	}

	// 存储挑战
	expiresAt := time.Now().Add(5 * time.Minute)

	challengeRecord := &ent.WebauthnChallenge{
		UserID:           req.UserID,
		ChallengeType:    webAuthnChallengeTypeRegistration,
		Challenge:        challengeBase64,
		SessionData:      string(optionsJSON),
		UserVerification: req.UserVerification,
		ResidentKey:      req.ResidentKey,
		Origin:           &uc.rpOrigin,
		Status:           "pending",
		ExpiresAt:        expiresAt,
	}

	created, err := uc.credRepo.CreateChallenge(ctx, challengeRecord)
	if err != nil {
		return nil, errors.InternalServer("STORE_CHALLENGE_FAILED", "保存验证挑战失败")
	}

	return &StartRegistrationResponse{
		ChallengeID:     fmt.Sprintf("%d", created.ID),
		Challenge:       challengeBase64,
		CreationOptions: string(optionsJSON),
		ExpiresAt:       expiresAt,
	}, nil
}

// FinishRegistrationRequest 注册完成请求
type FinishRegistrationRequest struct {
	ChallengeID       string
	ClientDataJSON    string // base64url
	AttestationObject string // base64url
	CredentialType    string
	Transports        []string
	DisplayName       string
}

// FinishRegistrationResponse 注册完成响应
type FinishRegistrationResponse struct {
	CredentialID int64
	Success      bool
	Message      string
}

// FinishRegistration 完成注册流程
func (uc *WebAuthNUsecase) FinishRegistration(ctx context.Context, userID int64, req *FinishRegistrationRequest) (*FinishRegistrationResponse, error) {
	// 1. 查找并验证挑战
	challengeID := parseChallengeID(req.ChallengeID)
	challenge, err := uc.credRepo.FindChallengeByID(ctx, challengeID)
	if err != nil || challenge == nil {
		return nil, ErrChallengeInvalid
	}

	// 2. 检查挑战是否过期
	if challenge.ExpiresAt.Before(time.Now()) {
		return nil, ErrChallengeExpired
	}

	// 3. 检查挑战状态
	if challenge.Status != "pending" {
		return nil, ErrChallengeInvalid
	}

	// 4. 验证客户端数据
	clientData, err := parseClientData(req.ClientDataJSON)
	if err != nil {
		return nil, errors.BadRequest("INVALID_CLIENT_DATA", "客户端数据无效")
	}

	// 5. 验证挑战匹配
	if clientData.Challenge != challenge.Challenge {
		return nil, errors.BadRequest("CHALLENGE_MISMATCH", "验证挑战不匹配")
	}

	// 6. 验证 origin
	if clientData.Origin != uc.rpOrigin {
		return nil, errors.BadRequest("ORIGIN_MISMATCH", "来源不匹配")
	}

	// 7. 验证类型
	if clientData.Type != "webauthn.create" {
		return nil, errors.BadRequest("INVALID_TYPE", "客户端数据类型无效")
	}

	// 8. 解析认证器响应
	attestation, err := parseAttestationObject(req.AttestationObject)
	if err != nil {
		return nil, errors.BadRequest("INVALID_ATTESTATION", "认证器证明对象无效")
	}

	// 9. 提取凭证 ID 和公钥
	credentialID := base64.RawURLEncoding.EncodeToString(attestation.AuthData)
	publicKey := extractPublicKey(attestation)

	// 10. 检查凭证是否已存在
	existing, _ := uc.credRepo.FindCredentialByCredentialID(ctx, credentialID)
	if existing != nil {
		return nil, ErrCredentialAlreadyExists
	}

	// 11. 创建凭证记录
	now := time.Now()
	displayName := req.DisplayName
	if displayName == "" {
		displayName = fmt.Sprintf("Passkey %s", now.Format("2006-01-02"))
	}

	cred := &ent.WebauthnCredential{
		UserID:         userID,
		CredentialID:   credentialID,
		PublicKey:      publicKey,
		SignCount:      0,
		Aaguid:         "",
		CredentialType: req.CredentialType,
		Transports:     req.Transports,
		DisplayName:    &displayName,
		Flags:          0,
		Status:         webAuthnCredentialStatusEnabled,
	}

	created, err := uc.credRepo.CreateCredential(ctx, cred)
	if err != nil {
		return nil, errors.InternalServer("CREATE_CREDENTIAL_FAILED", "创建凭据失败")
	}

	// 12. 标记挑战为已完成
	if err := uc.credRepo.MarkChallengeCompleted(ctx, challengeID); err != nil {
		if uc.logger != nil {
			uc.logger.Warn("mark_webauthn_challenge_completed_failed",
				slog.Int64("challenge_id", challengeID),
				slog.Int64("user_id", userID),
				slog.Any("error", err),
			)
		} else {
			slog.Warn("mark_webauthn_challenge_completed_failed",
				slog.Int64("challenge_id", challengeID),
				slog.Int64("user_id", userID),
				slog.Any("error", err),
			)
		}
	}

	// 13. 发布事件
	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventWebAuthNChecked, 0, userID, 0).
			WithAuthMethod(event.AuthMethodWebAuthN).
			WithMetadata("credential_id", created.ID).
			WithMetadata("action", "registration")
		_ = uc.eventPublisher.PublishAsync(ctx, evt)
	}

	return &FinishRegistrationResponse{
		CredentialID: created.ID,
		Success:      true,
		Message:      "Credential registered successfully",
	}, nil
}

// StartAuthentication 开始认证流程
func (uc *WebAuthNUsecase) StartAuthentication(ctx context.Context, userID int64, userVerification string) (*StartRegistrationResponse, error) {
	// 生成挑战
	challenge := make([]byte, 32)
	if _, err := rand.Read(challenge); err != nil {
		return nil, errors.InternalServer("GENERATE_CHALLENGE_FAILED", "生成验证挑战失败")
	}
	challengeBase64 := base64.RawURLEncoding.EncodeToString(challenge)

	// 获取用户凭证列表
	credentials, err := uc.credRepo.ListCredentialsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 构建 allowCredentials
	allowCredentials := make([]map[string]interface{}, len(credentials))
	for i, cred := range credentials {
		if cred.Status != webAuthnCredentialStatusEnabled {
			continue
		}
		allowCredentials[i] = map[string]interface{}{
			"type":       "public-key",
			"id":         cred.CredentialID,
			"transports": cred.Transports,
		}
	}

	// 构建 PublicKeyCredentialRequestOptions
	options := map[string]interface{}{
		"challenge":        challengeBase64,
		"timeout":          60000,
		"rpId":             uc.rpID,
		"allowCredentials": allowCredentials,
		"userVerification": userVerification,
	}

	optionsJSON, err := json.Marshal(options)
	if err != nil {
		return nil, errors.InternalServer("SERIALIZE_OPTIONS_FAILED", "序列化选项失败")
	}

	// 存储挑战
	expiresAt := time.Now().Add(5 * time.Minute)
	challengeRecord := &ent.WebauthnChallenge{
		UserID:           userID,
		ChallengeType:    webAuthnChallengeTypeAuthentication,
		Challenge:        challengeBase64,
		SessionData:      string(optionsJSON),
		UserVerification: userVerification,
		Origin:           &uc.rpOrigin,
		Status:           "pending",
		ExpiresAt:        expiresAt,
	}

	created, err := uc.credRepo.CreateChallenge(ctx, challengeRecord)
	if err != nil {
		return nil, errors.InternalServer("STORE_CHALLENGE_FAILED", "保存验证挑战失败")
	}

	return &StartRegistrationResponse{
		ChallengeID:     fmt.Sprintf("%d", created.ID),
		Challenge:       challengeBase64,
		CreationOptions: string(optionsJSON),
		ExpiresAt:       expiresAt,
	}, nil
}

// FinishAuthenticationRequest 认证完成请求
type FinishAuthenticationRequest struct {
	ChallengeID       string
	CredentialID      string // base64url
	ClientDataJSON    string // base64url
	AuthenticatorData string // base64url
	Signature         string // base64url
	UserHandle        string // optional
}

// FinishAuthenticationResponse 认证完成响应
type FinishAuthenticationResponse struct {
	Success      bool
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
	SessionID    int64
}

// FinishAuthentication 完成认证流程
// 安全收口：当前尚未接入完整的 WebAuthN COSE 公钥签名与 signCount 校验，
// 禁止在未验签的情况下签发令牌，统一返回未实现错误。
func (uc *WebAuthNUsecase) FinishAuthentication(ctx context.Context, req *FinishAuthenticationRequest) (*FinishAuthenticationResponse, error) {
	return nil, errors.New(501, "WEBAUTHN_NOT_IMPLEMENTED", "WebAuthN 签名校验尚未实现，已禁用免验签认证")
}

// 辅助函数

func parseChallengeID(challengeID string) int64 {
	var id int64
	fmt.Sscanf(challengeID, "%d", &id)
	return id
}

func parseClientData(clientDataJSONBase64 string) (*webAuthnClientData, error) {
	data, err := base64.RawURLEncoding.DecodeString(clientDataJSONBase64)
	if err != nil {
		return nil, err
	}

	var clientData webAuthnClientData
	if err := json.Unmarshal(data, &clientData); err != nil {
		return nil, err
	}

	return &clientData, nil
}

func parseAttestationObject(attestationBase64 string) (*webAuthnAttestationResponse, error) {
	data, err := base64.RawURLEncoding.DecodeString(attestationBase64)
	if err != nil {
		return nil, err
	}

	var attestation webAuthnAttestationResponse
	if err := json.Unmarshal(data, &attestation); err != nil {
		return nil, err
	}

	return &attestation, nil
}

func extractPublicKey(attestation *webAuthnAttestationResponse) string {
	// 简化处理：实际需要从 authData 中解析 COSE 格式的公钥
	// 这里返回一个占位符，实际实现需要完整的 COSE 解析
	return base64.RawURLEncoding.EncodeToString(attestation.AuthData)
}

// StartRegistrationFromProto 开始注册流程（Proto 入口）
func (uc *WebAuthNUsecase) StartRegistrationFromProto(ctx context.Context, req *v1.StartRegistrationRequest) (*v1.StartRegistrationResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	bizReq := &StartRegistrationRequest{
		UserID:                 userID,
		DisplayName:            req.DisplayName,
		AuthenticatorType:      req.AuthenticatorType,
		UserVerification:       req.UserVerification,
		ResidentKey:            req.ResidentKey,
		DiscoverableCredential: req.DiscoverableCredential,
	}

	response, err := uc.StartRegistration(ctx, bizReq)
	if err != nil {
		return nil, err
	}

	return &v1.StartRegistrationResponse{
		ChallengeId:     response.ChallengeID,
		CreationOptions: response.CreationOptions,
		Challenge:       response.Challenge,
		ExpiresAt:       timestamppb.New(response.ExpiresAt),
	}, nil
}

// FinishRegistrationFromProto 完成注册流程（Proto 入口）
func (uc *WebAuthNUsecase) FinishRegistrationFromProto(ctx context.Context, req *v1.FinishRegistrationRequest) (*v1.FinishRegistrationResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	bizReq := &FinishRegistrationRequest{
		ChallengeID:       req.ChallengeId,
		ClientDataJSON:    req.ClientDataJson,
		AttestationObject: req.AttestationObject,
		CredentialType:    req.CredentialType,
		Transports:        req.Transports,
		DisplayName:       req.DisplayName,
	}

	response, err := uc.FinishRegistration(ctx, userID, bizReq)
	if err != nil {
		return nil, err
	}

	return &v1.FinishRegistrationResponse{
		CredentialId: response.CredentialID,
		DisplayName:  "",
		Success:      response.Success,
		Message:      response.Message,
	}, nil
}

// StartAuthenticationFromProto 开始认证流程（Proto 入口）
func (uc *WebAuthNUsecase) StartAuthenticationFromProto(ctx context.Context, req *v1.StartAuthenticationRequest) (*v1.StartAuthenticationResponse, error) {
	var userID int64
	if req.Identity != "" {
		// TODO: 查找用户
	}

	userVerification := req.UserVerification
	if userVerification == "" {
		userVerification = "preferred"
	}

	response, err := uc.StartAuthentication(ctx, userID, userVerification)
	if err != nil {
		return nil, err
	}

	return &v1.StartAuthenticationResponse{
		ChallengeId:    response.ChallengeID,
		RequestOptions: response.CreationOptions,
		Challenge:      response.Challenge,
		UserId:         userID,
		ExpiresAt:      timestamppb.New(response.ExpiresAt),
	}, nil
}

// FinishAuthenticationFromProto 完成认证流程（Proto 入口）
func (uc *WebAuthNUsecase) FinishAuthenticationFromProto(ctx context.Context, req *v1.FinishAuthenticationRequest) (*v1.FinishAuthenticationResponse, error) {
	bizReq := &FinishAuthenticationRequest{
		ChallengeID:       req.ChallengeId,
		CredentialID:      req.CredentialId,
		ClientDataJSON:    req.ClientDataJson,
		AuthenticatorData: req.AuthenticatorData,
		Signature:         req.Signature,
		UserHandle:        req.UserHandle,
	}

	response, err := uc.FinishAuthentication(ctx, bizReq)
	if err != nil {
		return nil, err
	}

	return &v1.FinishAuthenticationResponse{
		Success:      response.Success,
		AccessToken:  response.AccessToken,
		RefreshToken: response.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    response.ExpiresIn,
		SessionId:    fmt.Sprintf("%d", response.SessionID),
		Message:      "Authentication successful",
	}, nil
}

// ListCredentialsFromProto 列出用户的所有凭证（Proto 入口）
func (uc *WebAuthNUsecase) ListCredentialsFromProto(ctx context.Context, req *v1.ListCredentialsRequest) (*v1.ListCredentialsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	credentials, err := uc.credRepo.ListCredentialsByUserID(ctx, userID)
	if err != nil {
		return nil, errors.InternalServer("LIST_CREDENTIALS_FAILED", "获取凭据列表失败")
	}

	result := make([]*v1.Credential, len(credentials))
	for i, cred := range credentials {
		result[i] = credentialToProto(cred)
	}

	return &v1.ListCredentialsResponse{
		Credentials: result,
		Total:       int32(len(result)),
	}, nil
}

// GetCredentialFromProto 获取单个凭证详情（Proto 入口）
func (uc *WebAuthNUsecase) GetCredentialFromProto(ctx context.Context, req *v1.GetCredentialRequest) (*v1.GetCredentialResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	cred, err := uc.credRepo.FindCredentialByID(ctx, req.Id)
	if err != nil {
		return nil, ErrCredentialNotFound
	}

	if cred.UserID != userID {
		return nil, errors.NotFound("CREDENTIAL_NOT_FOUND", "凭据不存在")
	}

	return &v1.GetCredentialResponse{
		Credential: credentialToProto(cred),
	}, nil
}

// UpdateCredentialFromProto 更新凭证（Proto 入口）
func (uc *WebAuthNUsecase) UpdateCredentialFromProto(ctx context.Context, req *v1.UpdateCredentialRequest) (*v1.UpdateCredentialResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	cred, err := uc.credRepo.FindCredentialByID(ctx, req.Id)
	if err != nil {
		return nil, ErrCredentialNotFound
	}

	if cred.UserID != userID {
		return nil, errors.NotFound("CREDENTIAL_NOT_FOUND", "凭据不存在")
	}

	if req.DisplayName != "" {
		if err := uc.credRepo.UpdateCredentialDisplayName(ctx, req.Id, req.DisplayName); err != nil {
			return nil, errors.InternalServer("UPDATE_CREDENTIAL_FAILED", "更新凭据显示名称失败")
		}
	}

	if req.Status == 0 || req.Status == 1 {
		if err := uc.credRepo.UpdateCredentialStatus(ctx, req.Id, req.Status); err != nil {
			return nil, errors.InternalServer("UPDATE_CREDENTIAL_FAILED", "更新凭据状态失败")
		}
	}

	updated, err := uc.credRepo.FindCredentialByID(ctx, req.Id)
	if err != nil {
		return nil, ErrCredentialNotFound
	}

	return &v1.UpdateCredentialResponse{
		Credential: credentialToProto(updated),
	}, nil
}

// DeleteCredentialFromProto 删除凭证（Proto 入口）
func (uc *WebAuthNUsecase) DeleteCredentialFromProto(ctx context.Context, req *v1.DeleteCredentialRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	cred, err := uc.credRepo.FindCredentialByID(ctx, req.Id)
	if err != nil {
		return nil, ErrCredentialNotFound
	}

	if cred.UserID != userID {
		return nil, errors.NotFound("CREDENTIAL_NOT_FOUND", "凭据不存在")
	}

	if err := uc.credRepo.DeleteCredential(ctx, req.Id); err != nil {
		return nil, errors.InternalServer("DELETE_CREDENTIAL_FAILED", "删除凭据失败")
	}

	return &emptypb.Empty{}, nil
}

// credentialToProto 转换凭证到 Proto
func credentialToProto(c *ent.WebauthnCredential) *v1.Credential {
	proto := &v1.Credential{
		Id:             c.ID,
		CredentialId:   c.CredentialID,
		Aaguid:         c.Aaguid,
		CredentialType: c.CredentialType,
		Transports:     c.Transports,
		SignCount:      c.SignCount,
		Flags:          c.Flags,
		Status:         c.Status,
		CreatedAt:      timestamppb.New(c.CreatedAt),
		UpdatedAt:      timestamppb.New(c.UpdatedAt),
	}

	if c.DisplayName != nil {
		proto.DisplayName = *c.DisplayName
	}
	if c.LastUsedAt != nil {
		proto.LastUsedAt = timestamppb.New(*c.LastUsedAt)
	}

	return proto
}
