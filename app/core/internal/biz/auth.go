package biz

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/big"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/conf"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/infra/event"
	"github.com/aqcool/cool-platform/app/core/internal/infra/risk"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utility/captcha"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utility/utils"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/aqcool/cool-platform/pkg/security"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	oteltrace "go.opentelemetry.io/otel/trace"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// === 锁定策略 ===

// LockoutPolicy 锁定策略配置
type LockoutPolicy struct {
	ID                     int64
	TenantID               int64
	MaxPasswordAttempts    int // 密码最大尝试次数（0=不限制）
	MaxOTPAttempts         int // OTP 最大尝试次数（0=不限制）
	LockoutDuration        int // 锁定时长（分钟）
	ShowLockoutFailures    bool
	TarpitMinAttempts      int  // Tarpit 开始延迟的最小失败次数
	TarpitStepDuration     int  // Tarpit 每步延迟（毫秒）
	TarpitMaxDuration      int  // Tarpit 最大延迟（毫秒）
	IgnoreUnknownUsernames bool // 防用户名枚举
	CodeCooldownSeconds    int  // 验证码发送冷却时间（秒）
	MaxCodesPerHour        int  // 每小时最大验证码发送次数
	Status                 int
}

// DefaultLockoutPolicy 返回默认锁定策略
func DefaultLockoutPolicy() *LockoutPolicy {
	return &LockoutPolicy{
		ID:                     0,
		TenantID:               0,
		MaxPasswordAttempts:    5,
		MaxOTPAttempts:         3,
		LockoutDuration:        15,
		ShowLockoutFailures:    true,
		TarpitMinAttempts:      3,
		TarpitStepDuration:     500,
		TarpitMaxDuration:      5000,
		IgnoreUnknownUsernames: false,
		CodeCooldownSeconds:    60,
		MaxCodesPerHour:        5,
		Status:                 1,
	}
}

// LockoutPolicyRepo 锁定策略仓库接口
type LockoutPolicyRepo interface {
	GetByTenantID(ctx context.Context, tenantID int64) (*LockoutPolicy, error)
}

// === 会话管理 ===

// 会话状态常量
const (
	SessionStatusActive    = 1 // 活跃
	SessionStatusLoggedOut = 2 // 已登出
	SessionStatusExpired   = 3 // 已过期
)

// LoginSessionRepo 会话仓库接口
type LoginSessionRepo interface {
	Create(ctx context.Context, session *ent.LoginSession) (*ent.LoginSession, error)
	Get(ctx context.Context, sessionToken string) (*ent.LoginSession, error)
	GetByID(ctx context.Context, id int64) (*ent.LoginSession, error)
	ListByUser(ctx context.Context, userID int64) ([]*ent.LoginSession, error)
	UpdateLastActive(ctx context.Context, sessionToken string) error
	Revoke(ctx context.Context, sessionToken string) error
	RevokeByID(ctx context.Context, id int64) error
	RevokeAllByUser(ctx context.Context, userID int64) error
	DeleteExpired(ctx context.Context) error
}

// IsSessionExpired 检查会话是否过期
func IsSessionExpired(s *ent.LoginSession) bool {
	return time.Now().After(s.ExpiresAt)
}

// IsSessionActive 检查会话是否活跃
func IsSessionActive(s *ent.LoginSession) bool {
	return s.Status == SessionStatusActive && !IsSessionExpired(s)
}

// WebAuthNVerifier WebAuthN 验证器接口（用于登录 MFA）
type WebAuthNVerifier interface {
	ListCredentials(ctx context.Context, userID int64) ([]*ent.WebauthnCredential, error)
	StartAuthentication(ctx context.Context, userID int64, userVerification string) (challenge string, credentialIDs []string, err error)
	FinishAuthentication(ctx context.Context, userID int64, credentialID string, clientDataJSON string, authenticatorData string, signature string, userHandle string) error
}

// verifyPassword 使用 bcrypt 验证密码
func verifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// LoginFlowStore 登录流程状态与验证码发送频控存储接口
type LoginFlowStore interface {
	GetFlowState(ctx context.Context, sessionToken string) ([]byte, bool, error)
	SaveFlowState(ctx context.Context, sessionToken string, data []byte, ttl time.Duration) error
	DeleteFlowState(ctx context.Context, sessionToken string) error
	GetCodeHourlyCount(ctx context.Context, accountID int64, codeType string) (int64, error)
	IncrCodeHourlyCount(ctx context.Context, accountID int64, codeType string, ttl time.Duration) error
}

// AuthUsecase 认证业务逻辑
type AuthUsecase struct {
	oauth             *OAuthAuthUsecase
	accountRepo       AccountRepo
	sessionRepo       LoginSessionRepo
	lockoutPolicyRepo LockoutPolicyRepo // 锁定策略仓库
	configurationRepo ConfigurationRepo
	tenantResolver    middleware.TenantResolver // 租户校验器（用于超管切换租户）
	loginFlowStore    LoginFlowStore
	captchaEngine     *captcha.Engine
	tokens            *Tokens
	revocations       TokenRevocationRepo
	loginLimiter      *security.LoginLimiter
	riskAssessor      *RiskAssessor
	deviceTrustRepo   DeviceTrustQuery
	twoFactorRepo     TwoFactorRepo
	mfaPolicyUc       *MfaPolicyUsecase // MFA 策略评估
	eventPublisher    event.Publisher   // 事件发布器
	webauthnVerifier  WebAuthNVerifier  // WebAuthN 验证器
	tarpit            *security.Tarpit  // Tarpit 延迟机制
	aesKey            string            // AES 加密密钥
	logger            *slog.Logger
}

// NewAuthUsecase 创建认证业务逻辑实例
func NewAuthUsecase(
	oauth *OAuthAuthUsecase,
	accountRepo AccountRepo,
	sessionRepo LoginSessionRepo,
	lockoutPolicyRepo LockoutPolicyRepo,
	configurationRepo ConfigurationRepo,
	tenantResolver middleware.TenantResolver,
	loginFlowStore LoginFlowStore,
	captchaEngine *captcha.Engine,
	tokens *Tokens,
	revocations TokenRevocationRepo,
	loginLimiter *security.LoginLimiter,
	riskAssessor *RiskAssessor,
	deviceTrustRepo DeviceTrustQuery,
	twoFactorRepo TwoFactorRepo,
	mfaPolicyUc *MfaPolicyUsecase,
	eventPublisher event.Publisher,
	webauthnVerifier WebAuthNVerifier,
	tarpit *security.Tarpit,
	authConf *conf.Auth,
	logger *slog.Logger,
) *AuthUsecase {
	return &AuthUsecase{
		oauth:             oauth,
		accountRepo:       accountRepo,
		sessionRepo:       sessionRepo,
		lockoutPolicyRepo: lockoutPolicyRepo,
		configurationRepo: configurationRepo,
		tenantResolver:    tenantResolver,
		loginFlowStore:    loginFlowStore,
		captchaEngine:     captchaEngine,
		tokens:            tokens,
		revocations:       revocations,
		loginLimiter:      loginLimiter,
		riskAssessor:      riskAssessor,
		deviceTrustRepo:   deviceTrustRepo,
		twoFactorRepo:     twoFactorRepo,
		mfaPolicyUc:       mfaPolicyUc,
		eventPublisher:    eventPublisher,
		webauthnVerifier:  webauthnVerifier,
		tarpit:            tarpit,
		aesKey:            authConf.AesKey,
		logger:            logger,
	}
}

const loginFlowTTL = 5 * time.Minute

type loginFlowState struct {
	AccountID            int64             `json:"account_id"`
	Identity             string            `json:"identity"`
	IdentityType         string            `json:"identity_type"`
	RequiredCodes        []risk.CodeType   `json:"required_codes"`
	VerifiedCodeTypes    map[string]bool   `json:"verified_code_types"`
	Has2FA               bool              `json:"has_2fa"`
	RiskLevel            risk.RiskLevel    `json:"risk_level"`
	NextStep             string            `json:"next_step"`
	MaskedEmail          string            `json:"masked_email"`
	MaskedMobile         string            `json:"masked_mobile"`
	VerificationCodes    map[string]string `json:"verification_codes"`
	VerificationSentAt   map[string]int64  `json:"verification_sent_at"`
	VerificationVerified bool              `json:"verification_verified"`
	CaptchaVerified      bool              `json:"captcha_verified"`
	PasswordVerified     bool              `json:"password_verified"`
	// MFA Policy 评估结果
	MfaRequired bool     `json:"mfa_required"`
	MfaMethods  []string `json:"mfa_methods"`
	HasWebAuthN bool     `json:"has_webauthn"`
	// OTP 尝试限制
	OtpAttemptCount int   `json:"otp_attempt_count"`
	OtpLockedUntil  int64 `json:"otp_locked_until"` // Unix timestamp, 0=未锁定
	// 密码尝试限制
	PasswordAttemptCount int   `json:"password_attempt_count"`
	PasswordLockedUntil  int64 `json:"password_locked_until"` // Unix timestamp, 0=未锁定
	// 假用户标记（用于防用户枚举）
	IsFakeUser bool `json:"is_fake_user"`
	// 各认证因子检查时间戳（Unix timestamp, 0=未检查）
	IdentityCheckedAt   int64 `json:"identity_checked_at"`
	PasswordCheckedAt   int64 `json:"password_checked_at"`
	OtpSmsCheckedAt     int64 `json:"otp_sms_checked_at"`
	OtpEmailCheckedAt   int64 `json:"otp_email_checked_at"`
	TotpCheckedAt       int64 `json:"totp_checked_at"`
	WebAuthNCheckedAt   int64 `json:"webauthn_checked_at"`
	BackupCodeCheckedAt int64 `json:"backup_code_checked_at"`
}

// AuthenticationTime 返回最新认证时间（用于计算认证有效期）
func (s *loginFlowState) AuthenticationTime() time.Time {
	var latest time.Time
	for _, t := range []int64{
		s.PasswordCheckedAt,
		s.TotpCheckedAt,
		s.WebAuthNCheckedAt,
		s.OtpSmsCheckedAt,
		s.OtpEmailCheckedAt,
		s.BackupCodeCheckedAt,
	} {
		ts := time.Unix(t, 0)
		if t > 0 && ts.After(latest) {
			latest = ts
		}
	}
	return latest
}

// AuthMethods 返回成功的认证方法列表（用于 ACR 声明）
func (s *loginFlowState) AuthMethods() []string {
	methods := make([]string, 0)
	if s.PasswordCheckedAt > 0 {
		methods = append(methods, "pwd")
	}
	if s.TotpCheckedAt > 0 {
		methods = append(methods, "totp")
	}
	if s.WebAuthNCheckedAt > 0 {
		methods = append(methods, "webauthn")
	}
	if s.OtpSmsCheckedAt > 0 {
		methods = append(methods, "sms")
	}
	if s.OtpEmailCheckedAt > 0 {
		methods = append(methods, "email")
	}
	if s.BackupCodeCheckedAt > 0 {
		methods = append(methods, "backup")
	}
	return methods
}

// ACR 返回认证上下文引用（Authentication Context Class Reference）
func (s *loginFlowState) ACR() string {
	methods := s.AuthMethods()
	if len(methods) == 0 {
		return "0"
	}
	// 检查是否使用了强认证因子
	for _, m := range methods {
		if m == "webauthn" || m == "totp" {
			return "2" // 强认证
		}
	}
	return "1" // 单因素认证
}

// LoginRequest 登录请求
type LoginRequest struct {
	TenantID             int64
	Identity             string
	SessionToken         string
	Password             string
	DeviceInfo           string
	IPAddress            string
	UserAgent            string
	CaptchaType          string
	CaptchaKey           string
	CaptchaValue         string
	VerificationCodeType risk.CodeType
	VerificationCode     string
	RememberDevice       bool
	DeviceFingerprint    string // 浏览器指纹
}

// LoginResponse 登录响应
type LoginResponse struct {
	Status       string
	NextStep     string
	Message      string
	Account      *ent.Account
	AccessToken  string
	TokenType    string
	ExpiresIn    int64
	RefreshToken string
	AccessJTI    string
	RefreshJTI   string
	ExpiresAt    time.Time
	SessionID    int64
	// 密码失败次数信息（用于前端显示）
	FailedAttempts      int   `json:"failed_attempts,omitempty"`
	MaxPasswordAttempts int   `json:"max_password_attempts,omitempty"`
	LockedUntil         int64 `json:"locked_until,omitempty"` // Unix timestamp
}

// Login 用户登录
func (uc *AuthUsecase) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	if req.Identity == "" {
		return nil, errors.BadRequest("AUTH", "身份标识不能为空")
	}
	if req.SessionToken == "" {
		return nil, errors.BadRequest("MISSING_SESSION_TOKEN", "缺少会话令牌，请先检查账号")
	}

	identityType := identifyType(req.Identity)
	if identityType == "" {
		return nil, errors.BadRequest("INVALID_IDENTITY", "无效的标识格式")
	}

	account, err := uc.findAccountByIdentity(ctx, identityType, req.Identity)
	if err != nil || account == nil {
		// 发布登录失败事件和审计日志
		uc.recordLoginFailure(ctx, 0, 0, req.Identity, req.IPAddress, req.UserAgent, "account_not_found")
		return nil, ErrInvalidCredentials
	}

	state, err := uc.getLoginFlowState(ctx, req.SessionToken)
	if err != nil {
		return nil, err
	}
	if state.AccountID != 0 && state.AccountID != account.ID {
		return nil, errors.BadRequest("SESSION_IDENTITY_MISMATCH", "登录流程与账号不匹配")
	}
	if state.Identity != "" && state.Identity != req.Identity {
		return nil, errors.BadRequest("SESSION_IDENTITY_MISMATCH", "登录流程与账号不匹配")
	}

	if state.NextStep == "captcha" && !state.CaptchaVerified {
		if req.CaptchaKey == "" || req.CaptchaValue == "" {
			return continueLoginResponse("captcha", "请先完成图形验证码"), nil
		}
		if err := uc.verifyCaptchaStep(ctx, req, state); err != nil {
			return nil, err
		}
	}

	if len(state.RequiredCodes) > 0 && !state.VerificationVerified {
		if req.VerificationCode == "" {
			return continueLoginResponse(codeTypeToStep(state.RequiredCodes[0]), "请先完成验证码验证"), nil
		}
		expectedType, err := uc.resolveVerificationCodeType(req.VerificationCodeType, state)
		if err != nil {
			return nil, err
		}
		if err := uc.verifyLoginVerificationCode(ctx, req.SessionToken, state, expectedType, req.VerificationCode); err != nil {
			return nil, err
		}
		state.VerificationVerified = true
		if state.VerifiedCodeTypes == nil {
			state.VerifiedCodeTypes = map[string]bool{}
		}
		state.VerifiedCodeTypes[string(expectedType)] = true
		if err := uc.saveLoginFlowState(ctx, req.SessionToken, state); err != nil {
			return nil, err
		}
	}

	if !state.PasswordVerified {
		switch {
		case req.Password != "":
			if err := uc.verifyPasswordFactor(ctx, account, req, state); err != nil {
				uc.saveLoginFlowState(ctx, req.SessionToken, state)
				return nil, err
			}
			state.PasswordVerified = true
			if err := uc.saveLoginFlowState(ctx, req.SessionToken, state); err != nil {
				return nil, err
			}
		case req.VerificationCode != "" && len(state.RequiredCodes) == 0 && (state.IdentityType == "mobile" || state.IdentityType == "email"):
			expectedType, err := uc.resolvePrimaryCodeType(req.VerificationCodeType, state)
			if err != nil {
				return nil, err
			}
			if err := uc.verifyLoginVerificationCode(ctx, req.SessionToken, state, expectedType, req.VerificationCode); err != nil {
				return nil, err
			}
			state.VerificationVerified = true
			state.PasswordVerified = true
			if state.VerifiedCodeTypes == nil {
				state.VerifiedCodeTypes = map[string]bool{}
			}
			state.VerifiedCodeTypes[string(expectedType)] = true
			if err := uc.saveLoginFlowState(ctx, req.SessionToken, state); err != nil {
				return nil, err
			}
		default:
			return continueLoginResponse(defaultPrimaryStep(state), "请继续完成登录验证"), nil
		}
	}

	// MFA 验证：检查用户已启用 2FA 或策略要求 MFA
	if state.Has2FA || state.MfaRequired {
		if req.VerificationCode == "" || (req.VerificationCodeType != risk.CodeTypeTOTP && req.VerificationCodeType != risk.CodeTypeBackup) {
			return continueLoginResponse("2fa", "需要2FA验证"), nil
		}
		if err := uc.verifyTwoFactorCode(ctx, account.ID, req.VerificationCodeType, req.VerificationCode, state); err != nil {
			return nil, err
		}
	}

	return uc.issueLoginSuccess(ctx, account, req)
}

// Logout 用户登出
func (uc *AuthUsecase) Logout(ctx context.Context, userID int64, accessJTI, refreshJTI string, expiresAt time.Time) error {
	refreshExpiresAt := time.Now().Add(uc.tokens.RefreshTTL())
	if refreshJTI == "" && accessJTI != "" {
		mappedRefreshJTI, mappedRefreshExpiresAt, err := uc.revocations.RefreshForAccess(ctx, accessJTI)
		if err != nil {
			return err
		}
		refreshJTI = mappedRefreshJTI
		if !mappedRefreshExpiresAt.IsZero() {
			refreshExpiresAt = mappedRefreshExpiresAt
		}
	}
	if refreshJTI != "" {
		familyID, _, err := uc.revocations.FamilyForRefresh(ctx, refreshJTI)
		if err != nil {
			return err
		}
		tokens := make(map[string]time.Time, 2)
		if accessJTI != "" {
			tokens[accessJTI] = expiresAt
		}
		tokens[refreshJTI] = refreshExpiresAt
		// JTI 与 family 必须在同一个 Lua 中提交，避免进程或 Redis 故障留下半吊销状态。
		if err := uc.revocations.RevokeFamilyAndTokens(ctx, familyID, "", refreshExpiresAt, tokens); err != nil {
			return err
		}
	} else if accessJTI != "" {
		if err := uc.revocations.Revoke(ctx, accessJTI, expiresAt); err != nil {
			return err
		}
	}

	// 发布登出事件
	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventLogout, 0, userID, 0).
			WithMetadata("access_jti", accessJTI).
			WithMetadata("refresh_jti", refreshJTI)
		_ = uc.eventPublisher.PublishAsync(ctx, evt)
	}

	uc.logger.Info(fmt.Sprintf("User %d logged out", userID))

	return nil
}

// LogoutAll 登出所有设备
func (uc *AuthUsecase) LogoutAll(ctx context.Context, userID int64) error {
	// 撤销用户所有 Token
	if err := uc.revocations.RevokeUser(ctx, userID); err != nil {
		return err
	}

	// 撤销所有会话
	if err := uc.sessionRepo.RevokeAllByUser(ctx, userID); err != nil {
		return err
	}

	slog.Info(fmt.Sprintf("User %d logged out from all devices", userID))
	return nil
}

// RefreshToken 刷新 Token
func (uc *AuthUsecase) RefreshToken(ctx context.Context, refreshToken string) (*LoginResponse, error) {
	// 解析刷新令牌
	claims, err := uc.tokens.ParseRefresh(refreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if claims.ClientID != "" || claims.Subject != "user" || claims.UserID <= 0 || claims.TenantID <= 0 {
		return nil, ErrInvalidToken
	}

	familyID, _, err := uc.revocations.FamilyForRefresh(ctx, claims.ID)
	if err != nil {
		return nil, err
	}
	checkRefreshState := func() error {
		rotatedTo, err := uc.revocations.RotatedTo(ctx, claims.ID)
		if err != nil {
			return err
		}
		if rotatedTo != "" {
			if err := uc.revocations.RevokeFamily(ctx, familyID, claims.ExpiresAt.Time); err != nil {
				return err
			}
			return ErrTokenRevoked
		}
		blacklisted, err := uc.revocations.IsRevoked(ctx, claims.ID)
		if err != nil {
			return err
		}
		if blacklisted {
			return ErrTokenRevoked
		}
		familyRevoked, err := uc.revocations.IsFamilyRevoked(ctx, familyID)
		if err != nil {
			return err
		}
		if familyRevoked {
			return ErrTokenRevoked
		}
		revoked, err := uc.revocations.IsUserRevoked(ctx, claims.UserID, claims.IssuedAt.Time)
		if err != nil {
			return err
		}
		if revoked {
			return ErrTokenRevoked
		}
		return nil
	}
	if err := checkRefreshState(); err != nil {
		return nil, err
	}
	owner, locked, err := uc.revocations.AcquireRefreshLock(ctx, claims.ID, 30*time.Second)
	if err != nil {
		return nil, err
	}
	if !locked {
		return nil, errors.Conflict("REFRESH_IN_PROGRESS", "刷新令牌正在使用")
	}
	defer func() { _ = uc.revocations.ReleaseRefreshLock(ctx, claims.ID, owner) }()

	// 获取锁后重新读取吊销状态，关闭并发刷新在锁外检查与签发之间的竞态窗口。
	if err := checkRefreshState(); err != nil {
		return nil, err
	}

	// 获取用户信息（使用 refresh token 中的 tenant_id 做租户隔离）
	ctx = middleware.WithTenantID(ctx, claims.TenantID)
	account, err := uc.accountRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	// 生成新的 Token 对
	tokenPair, err := uc.tokens.IssueUser(account.ID, account.TenantID, account.IsSuper)
	if err != nil {
		return nil, err
	}
	// 签发后再用旧 refresh 状态复核：如果并发登出发生在锁内第二次
	// 检查与签发之间，新 token 不能因 iat 更新而穿透用户级吊销。
	if err := checkRefreshState(); err != nil {
		return nil, err
	}
	registered, err := uc.revocations.RegisterTokenPair(ctx, TokenPairRegistration{
		UserID:           account.ID,
		AccessJTI:        tokenPair.AccessJTI,
		RefreshJTI:       tokenPair.RefreshJTI,
		AccessExpiresAt:  tokenPair.ExpiresAt,
		RefreshExpiresAt: tokenPair.RefreshExpiresAt,
		GrantIssuedAt:    claims.IssuedAt.Time,
		TokenIssuedAt:    tokenPair.IssuedAt,
	})
	if err != nil {
		return nil, err
	}
	if !registered {
		return nil, ErrTokenRevoked
	}
	rotated, err := uc.revocations.MarkRotated(
		ctx, familyID, "", claims.ID, tokenPair.RefreshJTI, claims.UserID,
		claims.IssuedAt.Time, tokenPair.ExpiresAt, tokenPair.RefreshExpiresAt,
	)
	if err != nil {
		return nil, err
	}
	if !rotated {
		cleanupErr := uc.revocations.RevokeFamilyAndTokens(ctx, tokenPair.RefreshJTI, "", tokenPair.RefreshExpiresAt, map[string]time.Time{
			tokenPair.AccessJTI:  tokenPair.ExpiresAt,
			tokenPair.RefreshJTI: tokenPair.RefreshExpiresAt,
		})
		if cleanupErr != nil {
			return nil, cleanupErr
		}
		return nil, ErrTokenRevoked
	}

	return &LoginResponse{
		Account:      account,
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		AccessJTI:    tokenPair.AccessJTI,
		RefreshJTI:   tokenPair.RefreshJTI,
		ExpiresAt:    tokenPair.ExpiresAt,
	}, nil
}

// ListSessions 获取用户会话列表
func (uc *AuthUsecase) ListSessions(ctx context.Context, userID int64) ([]*ent.LoginSession, error) {
	return uc.sessionRepo.ListByUser(ctx, userID)
}

// RevokeSession 撤销指定会话
func (uc *AuthUsecase) RevokeSession(ctx context.Context, actorUserID, sessionID int64, isSuper bool) error {
	// 获取会话
	session, err := uc.sessionRepo.GetByID(ctx, sessionID)
	if err != nil {
		return err
	}

	// 非超管仅允许撤销自己的会话；超管可强制下线目标会话
	if !isSuper && session.UserID != actorUserID {
		return ErrSessionNotFound
	}

	targetUserID := session.UserID
	familyID, mapped, err := uc.revocations.FamilyForSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if mapped {
		if err := uc.revocations.RevokeFamilyAndTokens(ctx, familyID, "", session.ExpiresAt, nil); err != nil {
			return err
		}
	} else {
		// 存量会话没有 session-family 索引，无法安全猜测其 token family；
		// 吊销目标用户令牌（而非操作人），避免超管强踢他人时误伤自己。
		if err := uc.revocations.RevokeUser(ctx, targetUserID); err != nil {
			return err
		}
	}

	// 先完成令牌吊销再更新会话状态；数据库失败只会导致重复吊销，不会留下活跃令牌。
	if err = uc.sessionRepo.RevokeByID(ctx, sessionID); err != nil {
		return err
	}

	// 发布会话终止事件
	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventSessionTerminated, sessionID, targetUserID, session.TenantID)
		_ = uc.eventPublisher.PublishAsync(ctx, evt)
	}

	return nil
}

// ListTrustedDevices 获取信任设备
func (uc *AuthUsecase) ListTrustedDevices(ctx context.Context, userID int64) ([]*TrustedDevice, error) {
	if uc.deviceTrustRepo == nil {
		return []*TrustedDevice{}, nil
	}
	devices, err := uc.deviceTrustRepo.ListTrustedDevices(ctx, userID)
	if err != nil {
		return nil, err
	}
	result := make([]*TrustedDevice, 0, len(devices))
	for _, d := range devices {
		result = append(result, &TrustedDevice{
			ID:         d.ID,
			DeviceName: d.DeviceName,
			IPAddress:  d.IPAddress,
			UserAgent:  d.UserAgent,
			TrustLevel: d.TrustLevel,
			LastUsedAt: d.LastUsedAt.Unix(),
			ExpiresAt:  d.ExpiresAt.Unix(),
		})
	}
	return result, nil
}

// RemoveTrustedDevice 移除信任设备
func (uc *AuthUsecase) RemoveTrustedDevice(ctx context.Context, userID, deviceID int64) error {
	if uc.deviceTrustRepo == nil {
		return nil
	}
	return uc.deviceTrustRepo.RemoveTrustedDevice(ctx, userID, deviceID)
}

// Account 获取当前账号信息
func (uc *AuthUsecase) Account(ctx context.Context, userID int64) (*ent.Account, error) {
	return uc.accountRepo.FindByID(ctx, userID)
}

// generateSessionToken 生成会话令牌
func generateSessionToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func (uc *AuthUsecase) SendLoginVerificationCode(ctx context.Context, sessionToken string, identity string, codeType risk.CodeType) (string, string, int64, error) {
	if sessionToken == "" {
		return "", "", 0, errors.BadRequest("MISSING_SESSION_TOKEN", "缺少会话令牌")
	}

	state, err := uc.getLoginFlowState(ctx, sessionToken)
	if err != nil {
		return "", "", 0, err
	}

	// 安全保障：不直接使用请求传入的 identity
	if state.Identity != "" && identity != "" && state.Identity != identity {
		slog.Warn(fmt.Sprintf("[SendLoginVerificationCode] session identity: %s, request sent: %s (ignored)", state.Identity, identity))
	}

	expectedType, err := uc.resolveVerificationCodeType(codeType, state)
	if err != nil {
		return "", "", 0, err
	}

	// === 频率限制 ===
	codeCooldown := 60 * time.Second
	maxCodesPerHour := 5

	// 检查冷却时间
	sentAtKey := string(expectedType)
	if lastSent, ok := state.VerificationSentAt[sentAtKey]; ok {
		lastSentTime := time.Unix(lastSent, 0)
		if time.Since(lastSentTime) < codeCooldown {
			remaining := codeCooldown - time.Since(lastSentTime)
			return "", "", 0, errors.BadRequest("CODE_COOLDOWN", fmt.Sprintf("请等待 %d 秒后重试", int(remaining.Seconds())+1))
		}
	}

	// 检查每小时发送次数
	hourlyCount := int64(0)
	if uc.loginFlowStore != nil {
		hourlyCount, _ = uc.loginFlowStore.GetCodeHourlyCount(ctx, state.AccountID, string(expectedType))
	}
	if hourlyCount >= int64(maxCodesPerHour) {
		return "", "", 0, errors.BadRequest("RATE_LIMITED", "发送次数过多，请稍后再试")
	}

	// === 生成验证码 ===
	code, err := generateNumericCode(6)
	if err != nil {
		return "", "", 0, errors.InternalServer("GENERATE_CODE_FAILED", "生成验证码失败")
	}

	if state.VerificationCodes == nil {
		state.VerificationCodes = map[string]string{}
	}
	if state.VerificationSentAt == nil {
		state.VerificationSentAt = map[string]int64{}
	}
	state.VerificationCodes[string(expectedType)] = code
	state.VerificationSentAt[string(expectedType)] = time.Now().Unix()

	if err := uc.saveLoginFlowState(ctx, sessionToken, state); err != nil {
		return "", "", 0, err
	}

	// 记录每小时发送次数
	if uc.loginFlowStore != nil {
		_ = uc.loginFlowStore.IncrCodeHourlyCount(ctx, state.AccountID, string(expectedType), time.Hour)
	}

	switch expectedType {
	case risk.CodeTypeSMS:
		return code, state.MaskedMobile, int64(loginFlowTTL.Seconds()), nil
	case risk.CodeTypeEmail:
		return code, state.MaskedEmail, int64(loginFlowTTL.Seconds()), nil
	default:
		return "", "", 0, errors.BadRequest("UNSUPPORTED_CODE_TYPE", "不支持的验证码类型")
	}
}

func (uc *AuthUsecase) getLoginFlowState(ctx context.Context, sessionToken string) (*loginFlowState, error) {
	if uc.loginFlowStore == nil {
		return nil, errors.InternalServer("LOGIN_FLOW_CACHE_UNAVAILABLE", "登录流程缓存不可用")
	}

	data, found, err := uc.loginFlowStore.GetFlowState(ctx, sessionToken)
	if err != nil {
		return nil, errors.InternalServer("LOGIN_FLOW_CACHE_ERROR", "登录流程缓存读取失败")
	}
	if !found {
		return nil, errors.BadRequest("LOGIN_FLOW_EXPIRED", "登录流程已过期，请重新开始")
	}

	state := &loginFlowState{}
	if err := json.Unmarshal(data, state); err != nil {
		return nil, errors.InternalServer("LOGIN_FLOW_DECODE_FAILED", "登录流程状态解析失败")
	}
	return state, nil
}

func (uc *AuthUsecase) saveLoginFlowState(ctx context.Context, sessionToken string, state *loginFlowState) error {
	if uc.loginFlowStore == nil {
		return errors.InternalServer("LOGIN_FLOW_CACHE_UNAVAILABLE", "登录流程缓存不可用")
	}
	data, err := json.Marshal(state)
	if err != nil {
		return errors.InternalServer("LOGIN_FLOW_ENCODE_FAILED", "登录流程状态编码失败")
	}
	return uc.loginFlowStore.SaveFlowState(ctx, sessionToken, data, loginFlowTTL)
}

func (uc *AuthUsecase) deleteLoginFlowState(ctx context.Context, sessionToken string) error {
	if uc.loginFlowStore == nil {
		return nil
	}
	return uc.loginFlowStore.DeleteFlowState(ctx, sessionToken)
}

func (uc *AuthUsecase) resolveVerificationCodeType(requested risk.CodeType, state *loginFlowState) (risk.CodeType, error) {
	if requested != "" {
		for _, required := range state.RequiredCodes {
			if required == requested {
				return requested, nil
			}
		}
		if len(state.RequiredCodes) == 0 && (requested == risk.CodeTypeSMS || requested == risk.CodeTypeEmail) {
			return requested, nil
		}
		return "", errors.BadRequest("INVALID_CODE_TYPE", "验证码类型不匹配")
	}

	if len(state.RequiredCodes) == 0 {
		switch state.IdentityType {
		case "mobile":
			return risk.CodeTypeSMS, nil
		case "email":
			return risk.CodeTypeEmail, nil
		default:
			return "", errors.BadRequest("MISSING_CODE_TYPE", "请选择验证码类型")
		}
	}
	return state.RequiredCodes[0], nil
}

func (uc *AuthUsecase) verifyLoginVerificationCode(ctx context.Context, sessionToken string, state *loginFlowState, codeType risk.CodeType, code string) error {
	// 获取锁定策略
	policy := DefaultLockoutPolicy()
	if uc.lockoutPolicyRepo != nil && state.AccountID != 0 {
		account, _ := uc.accountRepo.FindByID(ctx, state.AccountID)
		if account != nil {
			policy, _ = uc.lockoutPolicyRepo.GetByTenantID(ctx, account.TenantID)
		}
	}
	if policy == nil {
		policy = DefaultLockoutPolicy()
	}

	maxOTPAttempts := policy.MaxOTPAttempts
	lockoutDuration := policy.LockoutDuration

	// 检查是否已锁定
	if state.OtpLockedUntil > 0 {
		lockedUntil := time.Unix(state.OtpLockedUntil, 0)
		if time.Now().Before(lockedUntil) {
			remaining := int(lockedUntil.Sub(time.Now()).Minutes()) + 1
			return errors.Forbidden("OTP_LOCKED", fmt.Sprintf("验证码错误次数过多，账户已临时锁定，请 %d 分钟后再试", remaining))
		}
		// 锁定期已过，重置计数
		state.OtpAttemptCount = 0
		state.OtpLockedUntil = 0
	}

	expectedCode := state.VerificationCodes[string(codeType)]
	if expectedCode == "" {
		return errors.BadRequest("CODE_NOT_SENT", "请先发送验证码")
	}

	if code != expectedCode {
		state.OtpAttemptCount++

		// 检查是否达到最大尝试次数
		if maxOTPAttempts > 0 && state.OtpAttemptCount >= maxOTPAttempts {
			// 锁定账户
			state.OtpLockedUntil = time.Now().Add(time.Duration(lockoutDuration) * time.Minute).Unix()

			// 保存状态
			uc.saveLoginFlowState(ctx, sessionToken, state)

			return errors.Forbidden("OTP_LOCKED", fmt.Sprintf("验证码错误次数过多，账户已临时锁定 %d 分钟", lockoutDuration))
		}

		// 保存状态并返回剩余次数
		uc.saveLoginFlowState(ctx, sessionToken, state)
		remaining := maxOTPAttempts - state.OtpAttemptCount
		return errors.BadRequest("INVALID_CODE", fmt.Sprintf("验证码错误，还剩 %d 次机会", remaining))
	}

	// 验证成功，重置计数并记录时间戳
	state.OtpAttemptCount = 0
	state.OtpLockedUntil = 0
	delete(state.VerificationCodes, string(codeType))
	if state.VerificationSentAt != nil {
		delete(state.VerificationSentAt, string(codeType))
	}

	// 根据验证码类型设置检查时间戳
	now := time.Now().Unix()
	switch codeType {
	case risk.CodeTypeSMS:
		state.OtpSmsCheckedAt = now
	case risk.CodeTypeEmail:
		state.OtpEmailCheckedAt = now
	}

	return uc.saveLoginFlowState(ctx, sessionToken, state)
}

func (uc *AuthUsecase) verifyCaptchaStep(ctx context.Context, req *LoginRequest, state *loginFlowState) error {
	if req.CaptchaKey == "" || req.CaptchaValue == "" {
		return errors.BadRequest("MISSING_CAPTCHA", "请先完成图形验证码")
	}
	if uc.captchaEngine == nil {
		return errors.InternalServer("CAPTCHA_NOT_CONFIGURED", "验证码服务未配置")
	}
	if req.CaptchaType == "" {
		req.CaptchaType = "click"
	}

	valid, err := uc.captchaEngine.Verify(ctx, req.CaptchaType, req.CaptchaKey, req.CaptchaValue)
	if err != nil {
		return err
	}
	if !valid {
		return ErrCaptchaInvalid
	}

	state.CaptchaVerified = true
	state.NextStep = "password"
	return uc.saveLoginFlowState(ctx, req.SessionToken, state)
}

func continueLoginResponse(nextStep string, message string) *LoginResponse {
	return &LoginResponse{
		Status:   "continue",
		NextStep: nextStep,
		Message:  message,
	}
}

func codeTypeToStep(codeType risk.CodeType) string {
	switch codeType {
	case risk.CodeTypeSMS:
		return "sms_code"
	case risk.CodeTypeEmail:
		return "email_code"
	default:
		return "verification_code"
	}
}

func defaultPrimaryStep(state *loginFlowState) string {
	if state.IdentityType == "mobile" {
		return "sms_code"
	}
	return "password"
}

func (uc *AuthUsecase) resolvePrimaryCodeType(requested risk.CodeType, state *loginFlowState) (risk.CodeType, error) {
	if requested != "" {
		switch requested {
		case risk.CodeTypeSMS, risk.CodeTypeEmail:
			return requested, nil
		default:
			return "", errors.BadRequest("INVALID_CODE_TYPE", "验证码类型不匹配")
		}
	}

	switch state.IdentityType {
	case "mobile":
		return risk.CodeTypeSMS, nil
	case "email":
		return risk.CodeTypeEmail, nil
	default:
		return "", errors.BadRequest("MISSING_CODE_TYPE", "请选择验证码类型")
	}
}

func (uc *AuthUsecase) findAccountByIdentity(ctx context.Context, identityType string, identity string) (*ent.Account, error) {
	switch identityType {
	case "email":
		return uc.accountRepo.FindByEmail(ctx, identity)
	case "username":
		return uc.accountRepo.FindByName(ctx, identity)
	case "mobile":
		return uc.accountRepo.FindByMobile(ctx, identity)
	default:
		return nil, errors.BadRequest("INVALID_IDENTITY", "无效的标识格式")
	}
}

func (uc *AuthUsecase) verifyPasswordFactor(ctx context.Context, account *ent.Account, req *LoginRequest, state *loginFlowState) error {
	// 假用户：模拟密码验证并永远失败（防用户枚举）
	if state.IsFakeUser {
		// 使用 Tarpit 模拟密码验证延迟
		if uc.tarpit != nil {
			uc.tarpit.Delay(uint64(state.PasswordAttemptCount + 1))
		}
		state.PasswordAttemptCount++
		return ErrInvalidCredentials
	}

	// 检查数据库账户锁定状态（管理员执行解锁会清空 account.LockedUntil）
	if account.LockedUntil != nil && time.Now().Before(*account.LockedUntil) {
		remaining := int(time.Until(*account.LockedUntil).Minutes()) + 1
		return errors.Forbidden("PASSWORD_LOCKED", fmt.Sprintf("密码错误次数过多，账户已锁定，请 %d 分钟后再试", remaining))
	}

	// 检查当前登录流程内的密码锁定状态；若管理员已清空 DB 锁定，则同步解除流程锁定
	if state.PasswordLockedUntil > 0 {
		if account.LockedUntil == nil {
			state.PasswordLockedUntil = 0
			state.PasswordAttemptCount = 0
		} else {
			lockedUntil := time.Unix(state.PasswordLockedUntil, 0)
			if time.Now().Before(lockedUntil) {
				remaining := int(time.Until(lockedUntil).Minutes()) + 1
				return errors.Forbidden("PASSWORD_LOCKED", fmt.Sprintf("密码错误次数过多，账户已锁定，请 %d 分钟后再试", remaining))
			}
			state.PasswordLockedUntil = 0
			state.PasswordAttemptCount = 0
		}
	}

	passwordToVerify := req.Password
	if utils.IsEncryptedPassword(req.Password) && uc.aesKey != "" {
		if decrypted, err := utils.DecryptAESECB(req.Password, uc.aesKey); err == nil {
			passwordToVerify = decrypted
		}
	}

	if !verifyPassword(passwordToVerify, account.PasswordHash) {
		state.PasswordAttemptCount++
		maxAttempts := 5
		lockDuration := 15 // 分钟

		// 检查是否达到最大尝试次数
		if maxAttempts > 0 && state.PasswordAttemptCount >= maxAttempts {
			lockedUntil := time.Now().Add(time.Duration(lockDuration) * time.Minute)
			state.PasswordLockedUntil = lockedUntil.Unix()
			if uc.accountRepo != nil {
				_ = uc.accountRepo.UpdateLockedUntil(ctx, account.ID, &lockedUntil)
			}
		}

		// 执行 Tarpit 延迟
		if uc.tarpit != nil {
			uc.tarpit.Delay(uint64(state.PasswordAttemptCount))
		}

		// 发布密码验证失败事件
		if uc.eventPublisher != nil {
			evt := event.NewSessionEvent(event.EventPasswordFailed, 0, account.ID, account.TenantID).
				WithIPAddress(req.IPAddress).
				WithAuthMethod(event.AuthMethodPassword).
				WithMetadata("reason", "invalid_password").
				WithMetadata("attempt_count", fmt.Sprintf("%d", state.PasswordAttemptCount))
			_ = uc.eventPublisher.PublishAsync(ctx, evt)
		}
		if uc.riskAssessor != nil {
			uc.riskAssessor.RecordFail(ctx, account.ID)
		}

		if maxAttempts > 0 && state.PasswordAttemptCount >= maxAttempts {
			return errors.Forbidden("PASSWORD_LOCKED", fmt.Sprintf("密码错误次数过多，账户已锁定 %d 分钟", lockDuration))
		}
		return errors.BadRequest("INVALID_PASSWORD", fmt.Sprintf("密码错误，还剩 %d 次机会", maxAttempts-state.PasswordAttemptCount))
	}

	// 验证成功，重置计数并清理过期的锁定时间
	state.PasswordAttemptCount = 0
	state.PasswordLockedUntil = 0
	if account.LockedUntil != nil && uc.accountRepo != nil {
		_ = uc.accountRepo.UpdateLockedUntil(ctx, account.ID, nil)
	}

	// 发布密码验证成功事件
	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventPasswordChecked, 0, account.ID, account.TenantID).
			WithIPAddress(req.IPAddress).
			WithAuthMethod(event.AuthMethodPassword)
		_ = uc.eventPublisher.PublishAsync(ctx, evt)
	}

	if uc.riskAssessor != nil {
		uc.riskAssessor.ClearFail(ctx, account.ID)
	}
	return nil
}

func (uc *AuthUsecase) verifyTwoFactorCode(ctx context.Context, accountID int64, codeType risk.CodeType, code string, state *loginFlowState) error {
	if uc.twoFactorRepo == nil {
		return errors.InternalServer("2FA_NOT_CONFIGURED", "2FA未配置")
	}

	var (
		valid      bool
		err        error
		authMethod event.AuthMethod
	)
	switch codeType {
	case risk.CodeTypeBackup:
		valid, err = uc.twoFactorRepo.VerifyBackupCode(ctx, accountID, code)
		authMethod = event.AuthMethodTOTP // 备用码也算 TOTP 类
	default:
		valid, err = uc.twoFactorRepo.VerifyTOTP(ctx, accountID, code)
		authMethod = event.AuthMethodTOTP
	}

	if err != nil || !valid {
		// 发布 TOTP 验证失败事件
		if uc.eventPublisher != nil {
			evt := event.NewSessionEvent(event.EventTOTPFailed, 0, accountID, 0).
				WithAuthMethod(authMethod).
				WithMetadata("code_type", string(codeType))
			_ = uc.eventPublisher.PublishAsync(ctx, evt)
		}
		return errors.BadRequest("INVALID_2FA", "2FA验证码错误")
	}

	// 根据验证码类型设置检查时间戳
	now := time.Now().Unix()
	switch codeType {
	case risk.CodeTypeBackup:
		state.BackupCodeCheckedAt = now
	case risk.CodeTypeTOTP:
		state.TotpCheckedAt = now
	}

	// 发布 TOTP 验证成功事件
	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventTOTPChecked, 0, accountID, 0).
			WithAuthMethod(authMethod).
			WithMetadata("code_type", string(codeType))
		_ = uc.eventPublisher.PublishAsync(ctx, evt)
	}

	return nil
}

func (uc *AuthUsecase) issueLoginSuccess(ctx context.Context, account *ent.Account, req *LoginRequest) (*LoginResponse, error) {
	tokenPair, err := uc.tokens.IssueUser(account.ID, account.TenantID, account.IsSuper)
	if err != nil {
		return nil, err
	}
	if err := uc.deleteLoginFlowState(ctx, req.SessionToken); err != nil {
		if uc.logger != nil {
			uc.logger.Warn("delete_login_flow_state_failed",
				slog.Int64("user_id", account.ID),
				slog.Any("error", err),
			)
		} else {
			slog.Warn("delete_login_flow_state_failed",
				slog.Int64("user_id", account.ID),
				slog.Any("error", err),
			)
		}
	}

	sessionToken, err := generateSessionToken()
	if err != nil {
		return nil, err
	}
	session, err := uc.sessionRepo.Create(ctx, &ent.LoginSession{
		UserID:       account.ID,
		TenantID:     account.TenantID,
		SessionToken: sessionToken,
		DeviceInfo:   req.DeviceInfo,
		IPAddress:    req.IPAddress,
		UserAgent:    req.UserAgent,
		LastActiveAt: time.Now(),
		ExpiresAt:    time.Now().Add(uc.tokens.RefreshTTL()),
		Status:       SessionStatusActive,
	})
	if err != nil {
		return nil, err
	}
	registered, registerErr := uc.revocations.RegisterTokenPair(ctx, TokenPairRegistration{
		UserID:           account.ID,
		SessionID:        session.ID,
		AccessJTI:        tokenPair.AccessJTI,
		RefreshJTI:       tokenPair.RefreshJTI,
		AccessExpiresAt:  tokenPair.ExpiresAt,
		RefreshExpiresAt: tokenPair.RefreshExpiresAt,
		GrantIssuedAt:    tokenPair.IssuedAt,
		TokenIssuedAt:    tokenPair.IssuedAt,
	})
	if registerErr != nil || !registered {
		if revokeErr := uc.sessionRepo.RevokeByID(ctx, session.ID); revokeErr != nil {
			if uc.logger != nil {
				uc.logger.Warn("revoke_session_rollback_failed",
					slog.Int64("session_id", session.ID),
					slog.Int64("user_id", account.ID),
					slog.Any("error", revokeErr),
				)
			} else {
				slog.Warn("revoke_session_rollback_failed",
					slog.Int64("session_id", session.ID),
					slog.Int64("user_id", account.ID),
					slog.Any("error", revokeErr),
				)
			}
		}
		if registerErr != nil {
			return nil, registerErr
		}
		return nil, ErrTokenRevoked
	}

	// 发布会话创建事件
	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventSessionCreated, session.ID, account.ID, account.TenantID).
			WithIPAddress(req.IPAddress).
			WithUserAgent(req.UserAgent).
			WithDeviceFingerprint(req.DeviceFingerprint)
		_ = uc.eventPublisher.PublishAsync(ctx, evt)

		// 发布 Token 签发事件
		tokenEvt := event.NewSessionEvent(event.EventTokenIssued, session.ID, account.ID, account.TenantID).
			WithIPAddress(req.IPAddress).
			WithMetadata("access_jti", tokenPair.AccessJTI).
			WithMetadata("refresh_jti", tokenPair.RefreshJTI)
		_ = uc.eventPublisher.PublishAsync(ctx, tokenEvt)

		// 发布登录成功事件
		loginEvt := event.NewSessionEvent(event.EventLoginSuccess, session.ID, account.ID, account.TenantID).
			WithIPAddress(req.IPAddress).
			WithUserAgent(req.UserAgent).
			WithIdentity(account.Username).
			WithAuthMethod(event.AuthMethodPassword).
			WithTraceID(traceIDFromContext(ctx))
		_ = uc.eventPublisher.Publish(ctx, loginEvt)
	}

	if req.RememberDevice && uc.riskAssessor != nil {
		_ = uc.riskAssessor.RecordSuccess(ctx, account.ID, req.IPAddress, req.UserAgent, req.DeviceFingerprint, true)
	}

	// 登录审计由 session_events 持久化；这里只保留不含身份凭据的运行日志。
	uc.logger.Info("login_success",
		slog.Int64("user_id", account.ID),
		slog.Int64("tenant_id", account.TenantID),
		slog.String("session_id", fmt.Sprintf("%d", session.ID)),
	)

	return &LoginResponse{
		Status:       "success",
		Account:      account,
		AccessToken:  tokenPair.AccessToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(uc.tokens.AccessTTL().Seconds()),
		RefreshToken: tokenPair.RefreshToken,
		AccessJTI:    tokenPair.AccessJTI,
		RefreshJTI:   tokenPair.RefreshJTI,
		ExpiresAt:    tokenPair.ExpiresAt,
		SessionID:    session.ID,
	}, nil
}

func generateNumericCode(length int) (string, error) {
	var builder strings.Builder
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		builder.WriteByte(byte('0' + n.Int64()))
	}
	return builder.String(), nil
}

// ==================== 渐进式登录相关方法 ====================

// CheckIdentityRequest 账号检查请求
type CheckIdentityRequest struct {
	Identity          string // 邮箱/用户名/手机号
	CaptchaKey        string // 图形验证码key
	CaptchaValue      string // 图形验证码值
	IPAddress         string // IP地址
	UserAgent         string // User-Agent
	DeviceFingerprint string // 浏览器指纹
}

// CheckIdentityResponse 账号检查响应
// CheckIdentityResponse 账号检查响应。
// 安全设计：仅包含 session_token 和 next_step，不暴露任何身份关联信息，
// 防止攻击者枚举账号是否存在。
type CheckIdentityResponse struct {
	SessionToken string
	NextStep     string
}

// CheckIdentity 检查账号标识并初始化登录流程。
// 安全设计：响应仅包含 session_token 和 next_step，不返回任何身份关联信息
// （脱敏邮箱/手机号、2FA状态、风控等级等），防止攻击者枚举账号。
// 身份关联信息在密码验证成功后通过 Login 响应返回。
func (uc *AuthUsecase) CheckIdentity(ctx context.Context, req *CheckIdentityRequest) (*CheckIdentityResponse, error) {
	slog.Info(fmt.Sprintf("[CheckIdentity.biz] Start: identity=%s", req.Identity))

	// 1. 识别标识类型
	identityType := identifyType(req.Identity)
	if identityType == "" {
		slog.Warn(fmt.Sprintf("[CheckIdentity.biz] Invalid identity: %s", req.Identity))
		return nil, errors.BadRequest("INVALID_IDENTITY", "无效的标识格式")
	}

	// 2. Tarpit: 获取失败计数并执行延迟（防止时序攻击）
	tarpitKey := fmt.Sprintf("identity:%s", req.Identity)
	var failedCount uint64
	if uc.tarpit != nil {
		failedCount = uc.tarpit.GetFailedCount(ctx, tarpitKey)
		// 延迟应在响应返回前执行
		defer uc.tarpit.DelayWithContext(ctx, failedCount)
	}

	// 3. 生成会话 token（始终执行，无论账号是否存在）
	sessionToken, err := generateSessionToken()
	if err != nil {
		slog.Error(fmt.Sprintf("[CheckIdentity.biz] Failed to generate session token: %v", err))
		return nil, err
	}

	// 4. 查找账号
	var account *ent.Account
	switch identityType {
	case "email":
		account, err = uc.accountRepo.FindByEmail(ctx, req.Identity)
	case "username":
		account, err = uc.accountRepo.FindByName(ctx, req.Identity)
	case "mobile":
		account, err = uc.accountRepo.FindByMobile(ctx, req.Identity)
	}

	nextStep := "password"
	if uc.loginCaptchaEnabled(ctx) {
		nextStep = "captcha"
	}

	// 5. 构建登录流程状态。
	// 账号不存在或已禁用时，AccountID=0，Login 阶段会返回与密码错误一致的 ErrInvalidCredentials。
	// 所有信息仅保存在服务端流程状态中，不暴露给客户端。
	var state *loginFlowState
	accountExists := err == nil && account != nil && account.Status == 1

	if !accountExists {
		slog.Info("[CheckIdentity.biz] Account not found or disabled, creating anonymous flow")
		// 增加 Tarpit 失败计数
		if uc.tarpit != nil {
			uc.tarpit.IncrementFailedCount(ctx, tarpitKey)
		}
		state = &loginFlowState{
			AccountID:          0,
			Identity:           req.Identity,
			IdentityType:       identityType,
			RequiredCodes:      []risk.CodeType{},
			VerifiedCodeTypes:  map[string]bool{},
			Has2FA:             false,
			RiskLevel:          risk.RiskLow,
			NextStep:           nextStep,
			MaskedEmail:        "",
			MaskedMobile:       "",
			VerificationCodes:  map[string]string{},
			VerificationSentAt: map[string]int64{},
			IsFakeUser:         true, // 标记为假用户，密码验证永远失败
		}
	} else {
		// 真实账号：评估风险并保存完整信息到流程状态（不暴露给客户端）
		riskResult := &risk.RiskResult{
			Level:           risk.RiskLow,
			NextStep:        "password",
			IsTrustedDevice: false,
			RequiredCodes:   []risk.CodeType{},
		}
		if uc.riskAssessor != nil {
			assessedRisk, assessErr := uc.riskAssessor.AssessRisk(ctx, account.ID, req.IPAddress, req.UserAgent, req.DeviceFingerprint)
			if assessErr != nil {
				slog.Error(fmt.Sprintf("[CheckIdentity.biz] Risk assessment failed: %v", assessErr))
				return nil, errors.InternalServer("RISK_ASSESSMENT_FAILED", "风险评估失败")
			} else if assessedRisk != nil {
				riskResult = assessedRisk
			}
		}

		has2FA := false
		if uc.twoFactorRepo != nil {
			has2FA, _ = uc.twoFactorRepo.Is2FAEnabled(ctx, account.ID)
		}

		// 检查用户是否有 WebAuthN 凭证
		hasWebAuthN := false
		if uc.webauthnVerifier != nil {
			creds, _ := uc.webauthnVerifier.ListCredentials(ctx, account.ID)
			hasWebAuthN = len(creds) > 0
		}

		maskedEmail := utils.Email(account.Email)
		maskedMobile := utils.Mobile(account.Mobile)

		// MFA Policy 评估
		mfaRequired := false
		var mfaMethods []string
		if uc.mfaPolicyUc != nil {
			evalCtx := &PolicyEvaluationContext{
				UserID:            account.ID,
				TenantID:          account.TenantID,
				IPAddress:         req.IPAddress,
				UserAgent:         req.UserAgent,
				DeviceFingerprint: req.DeviceFingerprint,
				IsNewDevice:       !riskResult.IsTrustedDevice,
				RiskScore:         riskScoreFromLevel(riskResult.Level),
			}
			if result, err := uc.mfaPolicyUc.EvaluatePolicy(ctx, evalCtx); err == nil {
				mfaRequired = result.RequireMFA
				mfaMethods = result.MfaMethods
			}

			// 将 WebAuthN 添加到 MFA 方法列表
			if hasWebAuthN {
				mfaMethods = append(mfaMethods, "webauthn")
			}
		}

		state = &loginFlowState{
			AccountID:          account.ID,
			Identity:           req.Identity,
			IdentityType:       identityType,
			RequiredCodes:      append([]risk.CodeType(nil), riskResult.RequiredCodes...),
			VerifiedCodeTypes:  map[string]bool{},
			Has2FA:             has2FA,
			RiskLevel:          riskResult.Level,
			NextStep:           riskResult.NextStep,
			MaskedEmail:        maskedEmail,
			MaskedMobile:       maskedMobile,
			VerificationCodes:  map[string]string{},
			VerificationSentAt: map[string]int64{},
			MfaRequired:        mfaRequired,
			MfaMethods:         mfaMethods,
			HasWebAuthN:        hasWebAuthN,
		}
		if nextStep == "captcha" {
			state.NextStep = nextStep
		}
	}

	if err := uc.saveLoginFlowState(ctx, sessionToken, state); err != nil {
		slog.Error(fmt.Sprintf("[CheckIdentity.biz] Failed to save login flow state: %v", err))
		return nil, errors.InternalServer("LOGIN_FLOW_STORE_FAILED", "登录流程初始化失败")
	}

	// 5. 始终返回相同的响应结构（只有 session_token 和 next_step），
	// 无论账号存在与否，攻击者无法从响应中推断任何信息。
	return &CheckIdentityResponse{
		SessionToken: sessionToken,
		NextStep:     nextStep,
	}, nil
}

func (uc *AuthUsecase) loginCaptchaEnabled(ctx context.Context) bool {
	if uc.configurationRepo == nil {
		return true
	}

	config, err := uc.configurationRepo.FindByKey(ctx, 0, "login.captcha_enable")
	if err != nil || config == nil {
		return true
	}
	value := config.ConfigValue
	if value == "" {
		value = config.DefaultValue
	}
	enabled, err := strconv.ParseInt(value, 10, 32)
	return err != nil || enabled == 1
}

// identifyType 识别标识类型
func identifyType(identity string) string {
	if identity == "" {
		return ""
	}

	// 邮箱格式
	if strings.Contains(identity, "@") {
		return "email"
	}

	// 手机号格式（11位数字）
	if len(identity) == 11 && identity[0] == '1' {
		return "mobile"
	}

	// 默认用户名
	return "username"
}

// riskScoreFromLevel 将风险等级转换为风险分数
func riskScoreFromLevel(level risk.RiskLevel) int {
	switch level {
	case risk.RiskLow:
		return 20
	case risk.RiskMedium:
		return 50
	case risk.RiskHigh:
		return 80
	default:
		return 20
	}
}

// recordLoginFailure 记录登录失败事件
func (uc *AuthUsecase) recordLoginFailure(ctx context.Context, userID, tenantID int64, identity, ipAddress, userAgent, reason string) {
	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventLoginFailed, 0, userID, tenantID).
			WithIPAddress(ipAddress).
			WithUserAgent(userAgent).
			WithIdentity(identity).
			WithTraceID(traceIDFromContext(ctx)).
			WithMetadata("reason", reason)
		_ = uc.eventPublisher.Publish(ctx, evt)
	}

	// 登录审计由 session_events 持久化；运行日志不重复记录登录身份、IP 和 User-Agent。
	uc.logger.Warn("login_failed",
		slog.String("reason", reason),
		slog.Int64("user_id", userID),
		slog.Int64("tenant_id", tenantID),
	)
}

// ==================== Proto 请求入口方法 ====================

// extractTransportInfo 从上下文提取 IP 和 User-Agent
func extractTransportInfo(ctx context.Context) (ipAddress, userAgent string) {
	if tr, ok := transport.FromServerContext(ctx); ok {
		ipAddress = tr.RequestHeader().Get("X-Client-IP")
		if ipAddress == "" {
			ipAddress = tr.RequestHeader().Get("X-Real-IP")
		}
		if ipAddress == "" {
			ipAddress = tr.RequestHeader().Get("X-Forwarded-For")
		}
		userAgent = tr.RequestHeader().Get("User-Agent")
	}
	return
}

func traceIDFromContext(ctx context.Context) string {
	spanContext := oteltrace.SpanFromContext(ctx).SpanContext()
	if !spanContext.IsValid() {
		return ""
	}
	return spanContext.TraceID().String()
}

// LoginFromProto 登录（Proto 入口）
func (uc *AuthUsecase) LoginFromProto(ctx context.Context, req *v1.AuthLoginRequest) (*v1.AuthLoginResponse, error) {
	ipAddress, userAgent := extractTransportInfo(ctx)

	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID == 0 {
		return nil, errors.Forbidden("TENANT_REQUIRED", "租户 ID 不能为空")
	}

	loginReq := &LoginRequest{
		TenantID:             tenantID,
		Identity:             req.Identity,
		SessionToken:         req.SessionToken,
		Password:             req.Password,
		DeviceInfo:           req.DeviceInfo,
		IPAddress:            ipAddress,
		UserAgent:            userAgent,
		CaptchaType:          req.CaptchaType,
		CaptchaKey:           req.CaptchaKey,
		CaptchaValue:         req.CaptchaValue,
		VerificationCodeType: convertProtoCodeType(req.VerificationCodeType),
		VerificationCode:     req.VerificationCode,
		RememberDevice:       req.RememberDevice,
		DeviceFingerprint:    req.DeviceFingerprint,
	}

	resp, err := uc.Login(ctx, loginReq)
	if err != nil {
		return nil, err
	}

	return &v1.AuthLoginResponse{
		Status:       resp.Status,
		NextStep:     v1.VerificationStep(convertNextStep(resp.NextStep)),
		Message:      resp.Message,
		AccessToken:  resp.AccessToken,
		TokenType:    resp.TokenType,
		ExpiresIn:    resp.ExpiresIn,
		RefreshToken: resp.RefreshToken,
		SessionId:    resp.SessionID,
	}, nil
}

// LogoutFromProto 登出（Proto 入口）
func (uc *AuthUsecase) LogoutFromProto(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	if err := uc.Logout(ctx, claims.UserID, claims.TokenID, "", claims.ExpiresAt); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// LogoutAllFromProto 登出所有设备（Proto 入口）
func (uc *AuthUsecase) LogoutAllFromProto(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	if err := uc.LogoutAll(ctx, claims.UserID); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// RefreshTokenFromProto 刷新令牌（Proto 入口）
func (uc *AuthUsecase) RefreshTokenFromProto(ctx context.Context, req *v1.RefreshTokenRequest) (*v1.RefreshTokenResponse, error) {
	resp, err := uc.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}

	expiresIn := int64(time.Until(resp.ExpiresAt).Seconds())

	return &v1.RefreshTokenResponse{
		AccessToken:  resp.AccessToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		RefreshToken: resp.RefreshToken,
	}, nil
}

// SwitchTenant 平台超管切换目标租户并签发携带目标 tenant_id 的新令牌对。
func (uc *AuthUsecase) SwitchTenant(ctx context.Context, targetTenantID int64) (*LoginResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	if !claims.IsSuper {
		return nil, errors.Forbidden("SWITCH_TENANT_FORBIDDEN", "仅平台超级用户可切换租户")
	}
	if targetTenantID <= 0 {
		return nil, errors.BadRequest("INVALID_TENANT_ID", "目标租户 ID 无效")
	}
	if uc.tenantResolver == nil {
		return nil, errors.InternalServer("TENANT_RESOLVER_UNAVAILABLE", "租户解析服务未配置")
	}
	tenant, err := uc.tenantResolver.GetTenant(ctx, targetTenantID)
	if err != nil {
		return nil, err
	}
	if tenant == nil {
		return nil, errors.NotFound("TENANT_NOT_FOUND", "目标租户不存在")
	}
	if tenant.Status != 1 {
		return nil, errors.Forbidden("TENANT_DISABLED", "目标租户未启用")
	}
	if uc.tokens == nil {
		return nil, errors.InternalServer("TOKEN_ISSUER_UNAVAILABLE", "令牌签发组件未配置")
	}

	if claims.ClientID == WebConsoleClientID {
		client, err := uc.oauth.validateOAuthClient(ctx, claims.ClientID, "")
		if err != nil {
			return nil, err
		}
		claims.TenantID = targetTenantID
		pair, err := uc.oauth.issueAuthorizationGrant(ctx, client, claims, claims.Scopes, time.Now())
		if err != nil {
			return nil, err
		}
		return &LoginResponse{AccessToken: pair.AccessToken, RefreshToken: pair.RefreshToken, TokenType: pair.TokenType, ExpiresIn: pair.ExpiresIn, ExpiresAt: pair.AccessExpiresAt, AccessJTI: pair.AccessJTI, RefreshJTI: pair.RefreshJTI}, nil
	}

	tokenPair, err := uc.tokens.IssueUser(claims.UserID, targetTenantID, claims.IsSuper)
	if err != nil {
		return nil, err
	}
	if uc.revocations != nil {
		registered, err := uc.revocations.RegisterTokenPair(ctx, TokenPairRegistration{
			UserID:           claims.UserID,
			AccessJTI:        tokenPair.AccessJTI,
			RefreshJTI:       tokenPair.RefreshJTI,
			AccessExpiresAt:  tokenPair.ExpiresAt,
			RefreshExpiresAt: tokenPair.RefreshExpiresAt,
			GrantIssuedAt:    tokenPair.IssuedAt,
			TokenIssuedAt:    tokenPair.IssuedAt,
		})
		if err != nil {
			return nil, err
		}
		if !registered {
			return nil, ErrTokenRevoked
		}
	}

	return &LoginResponse{
		AccessToken:  tokenPair.AccessToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Until(tokenPair.ExpiresAt).Seconds()),
		RefreshToken: tokenPair.RefreshToken,
		AccessJTI:    tokenPair.AccessJTI,
		RefreshJTI:   tokenPair.RefreshJTI,
		ExpiresAt:    tokenPair.ExpiresAt,
	}, nil
}

// SwitchTenantFromProto 超管切换租户（Proto 入口）
func (uc *AuthUsecase) SwitchTenantFromProto(ctx context.Context, req *v1.SwitchTenantRequest) (*v1.RefreshTokenResponse, error) {
	resp, err := uc.SwitchTenant(ctx, req.TenantId)
	if err != nil {
		return nil, err
	}
	expiresIn := int64(time.Until(resp.ExpiresAt).Seconds())
	return &v1.RefreshTokenResponse{
		AccessToken:  resp.AccessToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		RefreshToken: resp.RefreshToken,
	}, nil
}

// ListSessionsFromProto 获取会话列表（Proto 入口）
func (uc *AuthUsecase) ListSessionsFromProto(ctx context.Context, req *v1.ListSessionsRequest) (*v1.ListSessionsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	queryUserID := claims.UserID
	if req.UserId > 0 && claims.IsSuper {
		queryUserID = req.UserId
	}

	sessions, err := uc.ListSessions(ctx, queryUserID)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.LoginSession, 0, len(sessions))
	for _, session := range sessions {
		items = append(items, convertLoginSessionToProto(session))
	}

	return &v1.ListSessionsResponse{Items: items}, nil
}

// RevokeSessionFromProto 撤销会话（Proto 入口）
func (uc *AuthUsecase) RevokeSessionFromProto(ctx context.Context, req *v1.RevokeSessionRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	if err := uc.RevokeSession(ctx, claims.UserID, req.SessionId, claims.IsSuper); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// CheckIdentityFromProto 检查身份（Proto 入口）
func (uc *AuthUsecase) CheckIdentityFromProto(ctx context.Context, req *v1.CheckIdentityRequest) (*v1.CheckIdentityResponse, error) {
	ipAddress, userAgent := extractTransportInfo(ctx)

	checkReq := &CheckIdentityRequest{
		Identity:          req.Identity,
		CaptchaKey:        req.CaptchaKey,
		CaptchaValue:      req.CaptchaValue,
		IPAddress:         ipAddress,
		UserAgent:         userAgent,
		DeviceFingerprint: req.DeviceFingerprint,
	}

	resp, err := uc.CheckIdentity(ctx, checkReq)
	if err != nil {
		return nil, err
	}

	return &v1.CheckIdentityResponse{
		SessionToken: resp.SessionToken,
		NextStep:     v1.VerificationStep(convertNextStep(resp.NextStep)),
	}, nil
}

// SendLoginSmsCodeFromProto 发送登录短信验证码（Proto 入口）
func (uc *AuthUsecase) SendLoginSmsCodeFromProto(ctx context.Context, req *v1.SendSmsCodeRequest) (*v1.SendSmsCodeResponse, error) {
	if req.Event != "login" {
		return nil, errors.New(400, "UNSUPPORTED_EVENT", "事件类型暂不支持，当前仅支持 login 事件")
	}

	_, maskedMobile, expiresIn, err := uc.SendLoginVerificationCode(ctx, req.SessionToken, req.Mobile, risk.CodeTypeSMS)
	if err != nil {
		return nil, err
	}

	return &v1.SendSmsCodeResponse{
		CodeType:     v1.VerificationCodeType_VERIFICATION_CODE_TYPE_SMS,
		ExpiresIn:    expiresIn,
		MaskedMobile: maskedMobile,
	}, nil
}

// SendLoginEmailCodeFromProto 发送登录邮箱验证码（Proto 入口）
func (uc *AuthUsecase) SendLoginEmailCodeFromProto(ctx context.Context, req *v1.SendEmailCodeRequest) (*v1.SendEmailCodeResponse, error) {
	if req.Event != "login" {
		return nil, errors.New(400, "UNSUPPORTED_EVENT", "事件类型暂不支持，当前仅支持 login 事件")
	}

	_, maskedEmail, expiresIn, err := uc.SendLoginVerificationCode(ctx, req.SessionToken, req.Email, risk.CodeTypeEmail)
	if err != nil {
		return nil, err
	}

	return &v1.SendEmailCodeResponse{
		CodeType:    v1.VerificationCodeType_VERIFICATION_CODE_TYPE_EMAIL,
		ExpiresIn:   expiresIn,
		MaskedEmail: maskedEmail,
	}, nil
}

// ListTrustedDevicesFromProto 获取信任设备列表（Proto 入口）
func (uc *AuthUsecase) ListTrustedDevicesFromProto(ctx context.Context, _ *emptypb.Empty) (*v1.ListTrustedDevicesResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	devices, err := uc.ListTrustedDevices(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	resp := &v1.ListTrustedDevicesResponse{
		Devices: make([]*v1.TrustedDevice, 0, len(devices)),
	}
	for _, device := range devices {
		resp.Devices = append(resp.Devices, &v1.TrustedDevice{
			Id:         device.ID,
			DeviceName: device.DeviceName,
			IpAddress:  device.IPAddress,
			UserAgent:  device.UserAgent,
			TrustLevel: int32(device.TrustLevel),
			LastUsedAt: timestamppb.New(time.Unix(device.LastUsedAt, 0)),
			ExpiresAt:  timestamppb.New(time.Unix(device.ExpiresAt, 0)),
		})
	}

	return resp, nil
}

// RemoveTrustedDeviceFromProto 移除信任设备（Proto 入口）
func (uc *AuthUsecase) RemoveTrustedDeviceFromProto(ctx context.Context, req *v1.RemoveTrustedDeviceRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	if err := uc.RemoveTrustedDevice(ctx, claims.UserID, req.DeviceId); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// ==================== 转换辅助函数 ====================

// convertLoginSessionToProto 转换会话为 Proto 消息
func convertLoginSessionToProto(session *ent.LoginSession) *v1.LoginSession {
	return &v1.LoginSession{
		Id:           session.ID,
		UserId:       session.UserID,
		TenantId:     session.TenantID,
		DeviceInfo:   session.DeviceInfo,
		IpAddress:    session.IPAddress,
		UserAgent:    session.UserAgent,
		LastActiveAt: timestamppb.New(session.LastActiveAt),
		ExpiresAt:    timestamppb.New(session.ExpiresAt),
		Status:       int32(session.Status),
		CreatedAt:    timestamppb.New(session.CreatedAt),
		UpdatedAt:    timestamppb.New(session.UpdatedAt),
	}
}

// convertNextStep 转换下一步步骤
func convertNextStep(step string) int {
	switch step {
	case "password":
		return 0 // STEP_PASSWORD
	case "captcha":
		return 1 // STEP_CAPTCHA
	case "email_code":
		return 2 // STEP_EMAIL_CODE
	case "sms_code":
		return 3 // STEP_SMS_CODE
	case "2fa":
		return 4 // STEP_2FA
	default:
		return 0
	}
}

// convertProtoCodeType 转换 Proto 验证码类型
func convertProtoCodeType(codeType v1.VerificationCodeType) risk.CodeType {
	switch codeType {
	case v1.VerificationCodeType_VERIFICATION_CODE_TYPE_SMS:
		return risk.CodeTypeSMS
	case v1.VerificationCodeType_VERIFICATION_CODE_TYPE_EMAIL:
		return risk.CodeTypeEmail
	case v1.VerificationCodeType_VERIFICATION_CODE_TYPE_TOTP:
		return risk.CodeTypeTOTP
	case v1.VerificationCodeType_VERIFICATION_CODE_TYPE_BACKUP_CODE:
		return risk.CodeTypeBackup
	default:
		return ""
	}
}
