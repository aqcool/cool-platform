package biz

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/event"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/risk"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/utility/captcha"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/utility/utils"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/aqcool/cool-platform/pkg/security"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	oteltrace "go.opentelemetry.io/otel/trace"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// === 会话管理 ===

// 会话状态常量
const (
	SessionStatusActive    = 1 // 活跃
	SessionStatusLoggedOut = 2 // 已登出
	SessionStatusExpired   = 3 // 已过期

	// IdPSessionCookieName 平台 IdP 浏览器单点登录会话 Cookie 名。
	IdPSessionCookieName = "cool_idp_session"
)

func isSecureTransport(ctx context.Context) bool {
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(tr.RequestHeader().Get("X-Forwarded-Proto")), "https")
}

// SetIdPSessionCookie 在响应头写入 HttpOnly IdP 会话 Cookie，支撑标准 OIDC 浏览器 302 静默登录。
func SetIdPSessionCookie(ctx context.Context, sessionToken string, ttl time.Duration) {
	tr, ok := transport.FromServerContext(ctx)
	if !ok || strings.TrimSpace(sessionToken) == "" {
		return
	}
	maxAge := int(ttl.Seconds())
	if maxAge <= 0 {
		maxAge = int((7 * 24 * time.Hour).Seconds())
	}
	cookie := &http.Cookie{
		Name:     IdPSessionCookieName,
		Value:    sessionToken,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   isSecureTransport(ctx),
		SameSite: http.SameSiteLaxMode,
	}
	tr.ReplyHeader().Add("Set-Cookie", cookie.String())
}

// ClearIdPSessionCookie 在登出响应中立即失效 IdP 会话 Cookie。
func ClearIdPSessionCookie(ctx context.Context) {
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return
	}
	cookie := &http.Cookie{
		Name:     IdPSessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   isSecureTransport(ctx),
		SameSite: http.SameSiteLaxMode,
	}
	tr.ReplyHeader().Add("Set-Cookie", cookie.String())
}

// OnlineSessionRecord 在线会话及关联用户主属组织/组信息
type OnlineSessionRecord struct {
	Session          *ent.LoginSession
	Username         string
	RealName         string
	Avatar           string
	PrimaryGroupID   int64
	PrimaryGroupName string
}

// LoginSessionRepo 会话仓库接口
type LoginSessionRepo interface {
	Create(ctx context.Context, session *ent.LoginSession) (*ent.LoginSession, error)
	Get(ctx context.Context, sessionToken string) (*ent.LoginSession, error)
	GetByID(ctx context.Context, id int64) (*ent.LoginSession, error)
	ListByUser(ctx context.Context, userID int64) ([]*ent.LoginSession, error)
	ListActive(ctx context.Context, tenantID, groupID int64, keyword string, idleCutoff time.Time) ([]*OnlineSessionRecord, error)
	UpdateLastActive(ctx context.Context, sessionToken string) error
	UpdateLastActiveByID(ctx context.Context, id int64, lastActiveAt time.Time) error
	UpdateStatusByIDs(ctx context.Context, ids []int64, status int) error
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

// verifyPassword 使用 bcrypt 验证密码
func verifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// MessageSender 抽象消息投递能力（短信/邮件，由 data 层直接实例化 pkg/message 发送）。
type MessageSender interface {
	SendSMS(ctx context.Context, tenantID int64, phone, content string) error
	SendSMSTemplate(ctx context.Context, tenantID int64, phone, templateCode string, params map[string]string) error
	SendEmail(ctx context.Context, tenantID int64, to, subject, content string) error
	SendEmailHTML(ctx context.Context, tenantID int64, to, subject, htmlContent string) error
}

// LoginFlowStore 登录流程状态与验证码发送频控存储接口
type LoginFlowStore interface {
	GetFlowState(ctx context.Context, sessionToken string) ([]byte, bool, error)
	SaveFlowState(ctx context.Context, sessionToken string, data []byte, ttl time.Duration) error
	DeleteFlowState(ctx context.Context, sessionToken string) error
	GetCodeHourlyCount(ctx context.Context, accountID int64, codeType string) (int64, error)
	IncrCodeHourlyCount(ctx context.Context, accountID int64, codeType string, ttl time.Duration) error
	GetResetCode(ctx context.Context, key string) ([]byte, bool, error)
	SaveResetCode(ctx context.Context, key string, data []byte, ttl time.Duration) error
	DeleteResetCode(ctx context.Context, key string) error
	GetContactVerifyCode(ctx context.Context, key string) ([]byte, bool, error)
	SaveContactVerifyCode(ctx context.Context, key string, data []byte, ttl time.Duration) error
	DeleteContactVerifyCode(ctx context.Context, key string) error
	GetRegisterCode(ctx context.Context, key string) ([]byte, bool, error)
	SaveRegisterCode(ctx context.Context, key string, data []byte, ttl time.Duration) error
	DeleteRegisterCode(ctx context.Context, key string) error
	GetRegisterHourlyCount(ctx context.Context, key string) (int64, error)
	IncrRegisterHourlyCount(ctx context.Context, key string, ttl time.Duration) error
	GetInviteToken(ctx context.Context, token string) ([]byte, bool, error)
	SaveInviteToken(ctx context.Context, token string, data []byte, ttl time.Duration) error
	DeleteInviteToken(ctx context.Context, token string) error
}

// AuthUsecase 认证业务逻辑
type AuthUsecase struct {
	oauth             *OAuthAuthUsecase
	accountRepo       AccountRepo
	sessionRepo       LoginSessionRepo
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
	webauthnRepo      WebAuthNRepo      // WebAuthN 凭证仓库
	tarpit            *security.Tarpit  // Tarpit 延迟机制
	authorizer        pkgAuthz.Authorizer
	messageSender     MessageSender
	webhookUC         *WebhookUsecase
	authHookUC        *AuthHookUsecase
	aesKey            string // AES 加密密钥
	consoleURL        string // 控制台对外访问地址
	logger            *slog.Logger
}

// NewAuthUsecase 创建认证业务逻辑实例
func NewAuthUsecase(
	oauth *OAuthAuthUsecase,
	accountRepo AccountRepo,
	sessionRepo LoginSessionRepo,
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
	webauthnRepo WebAuthNRepo,
	tarpit *security.Tarpit,
	authzSvc pkgAuthz.Service,
	messageSender MessageSender,
	webhookUC *WebhookUsecase,
	authHookUC *AuthHookUsecase,
	authConf *conf.Auth,
	logger *slog.Logger,
) *AuthUsecase {
	return &AuthUsecase{
		oauth:             oauth,
		accountRepo:       accountRepo,
		sessionRepo:       sessionRepo,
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
		webauthnRepo:      webauthnRepo,
		tarpit:            tarpit,
		authorizer:        authzSvc,
		messageSender:     messageSender,
		webhookUC:         webhookUC,
		authHookUC:        authHookUC,
		aesKey:            authConf.AesKey,
		consoleURL:        authConf.ConsoleURL,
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
	MfaVerified bool     `json:"mfa_verified"`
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
	IdentityCheckedAt   int64  `json:"identity_checked_at"`
	PasswordCheckedAt   int64  `json:"password_checked_at"`
	OtpSmsCheckedAt     int64  `json:"otp_sms_checked_at"`
	OtpEmailCheckedAt   int64  `json:"otp_email_checked_at"`
	TotpCheckedAt       int64  `json:"totp_checked_at"`
	WebAuthNCheckedAt   int64  `json:"webauthn_checked_at"`
	BackupCodeCheckedAt int64  `json:"backup_code_checked_at"`
	TotpSetupSecret     string `json:"totp_setup_secret,omitempty"`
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
	NewPassword          string
	RememberDevice       bool
	DeviceFingerprint    string // 浏览器指纹
}

// LoginResponse 登录响应
type LoginResponse struct {
	Status          string
	NextStep        string
	Message         string
	Account         *ent.Account
	AccessToken     string
	TokenType       string
	ExpiresIn       int64
	RefreshToken    string
	AccessJTI       string
	RefreshJTI      string
	ExpiresAt       time.Time
	SessionID       int64
	MfaMethods      []string
	TotpSetupSecret string
	TotpSetupQRCode string
	BackupCodes     []string
	// 密码失败次数信息（用于前端显示）
	FailedAttempts      int   `json:"failed_attempts,omitempty"`
	MaxPasswordAttempts int   `json:"max_password_attempts,omitempty"`
	LockedUntil         int64 `json:"locked_until,omitempty"` // Unix timestamp
}

// Login 用户登录
func (uc *AuthUsecase) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	return uc.loginWithAccountUC(ctx, req, nil)
}

func (uc *AuthUsecase) loginWithAccountUC(ctx context.Context, req *LoginRequest, accountUC *AccountUsecase) (*LoginResponse, error) {
	if req.Identity == "" {
		return nil, errors.BadRequest("AUTH", "身份标识不能为空")
	}
	if req.SessionToken == "" {
		return nil, errors.BadRequest("MISSING_SESSION_TOKEN", "缺少会话令牌，请先检查账号")
	}

	if err := uc.enforceLoginIPPolicy(ctx, req.TenantID, req.IPAddress, req.Identity, req.UserAgent); err != nil {
		return nil, err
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
	if account.Status == AccountStatusPending {
		return nil, errors.Forbidden("ACCOUNT_PENDING_ACTIVATION", "账号尚未激活，请先查收激活邮件完成密码设置")
	}

	// 执行租户级 pre_login 同步 Hook（外部风控/准入校验）
	if uc.authHookUC != nil {
		if err := uc.authHookUC.ExecuteTrigger(ctx, account.TenantID, "pre_login", map[string]any{
			"account_id": account.ID,
			"username":   account.Username,
			"identity":   req.Identity,
			"ip_address": req.IPAddress,
		}); err != nil {
			return nil, err
		}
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
		allowPassword, allowCode := uc.loadSignInMethodPolicy(ctx, req.TenantID, state.IdentityType)
		switch {
		case req.Password != "":
			if !allowPassword {
				return nil, errors.Forbidden("PASSWORD_LOGIN_DISABLED", "当前登录方式未启用密码登录")
			}
			if err := uc.verifyPasswordFactor(ctx, account, req, state); err != nil {
				uc.saveLoginFlowState(ctx, req.SessionToken, state)
				return nil, err
			}
			state.PasswordVerified = true
			if err := uc.saveLoginFlowState(ctx, req.SessionToken, state); err != nil {
				return nil, err
			}
		case req.VerificationCode != "" && len(state.RequiredCodes) == 0 && (state.IdentityType == "mobile" || state.IdentityType == "email"):
			if !allowCode {
				return nil, errors.Forbidden("CODE_LOGIN_DISABLED", "当前登录方式未启用验证码登录")
			}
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

	// 已绑定 2FA 的账号需先完成 2FA，再允许执行首次改密，避免临时密码泄露导致直接改密。
	if state.Has2FA && !state.MfaVerified {
		availableMethods := buildAvailable2FAMethods(state)
		if req.VerificationCode == "" || (req.VerificationCodeType != risk.CodeTypeTOTP && req.VerificationCodeType != risk.CodeTypeBackup) {
			resp := continueLoginResponse("2fa", "需要2FA验证")
			resp.MfaMethods = availableMethods
			return resp, nil
		}
		if err := uc.verifyTwoFactorCode(ctx, account.ID, req.VerificationCodeType, req.VerificationCode, state); err != nil {
			return nil, err
		}
		state.MfaVerified = true
		if err := uc.saveLoginFlowState(ctx, req.SessionToken, state); err != nil {
			return nil, err
		}
	}

	// 首次登录、管理员重置密码或密码已过期（且开启强制改密）时进入内联改密流程。
	mustChange := account.MustChangePassword
	expiredEnforced := !mustChange && state.PasswordCheckedAt > 0 && accountUC != nil && accountUC.ShouldForcePasswordChangeOnExpiry(ctx, account)
	if mustChange || expiredEnforced {
		if req.NewPassword == "" {
			msg := "首次登录或密码已重置，请设置新密码"
			if expiredEnforced {
				msg = "当前密码已过期，请设置新密码后继续登录"
			}
			return continueLoginResponse("change_password", msg), nil
		}
		if accountUC == nil {
			return nil, errors.InternalServer("ACCOUNT_SERVICE_UNAVAILABLE", "密码修改服务不可用")
		}
		if err := accountUC.CompleteForcedPasswordChange(ctx, account.ID, req.NewPassword); err != nil {
			return nil, err
		}
		account.MustChangePassword = false
		now := time.Now()
		account.PasswordChangedAt = &now
		state.PasswordCheckedAt = now.Unix()
		if err := uc.saveLoginFlowState(ctx, req.SessionToken, state); err != nil {
			return nil, err
		}
	}

	// MFA 验证：策略要求 MFA 且未完成验证时（包含首次 TOTP 绑定或 Passkey 验证）。
	if (state.Has2FA || state.MfaRequired) && !state.MfaVerified {
		availableMethods := buildAvailable2FAMethods(state)
		if len(availableMethods) == 0 {
			return uc.handleInlineTOTPSetup(ctx, account, req, state)
		}
		if req.VerificationCode == "" || (req.VerificationCodeType != risk.CodeTypeTOTP && req.VerificationCodeType != risk.CodeTypeBackup) {
			resp := continueLoginResponse("2fa", "需要2FA验证")
			resp.MfaMethods = availableMethods
			return resp, nil
		}
		if err := uc.verifyTwoFactorCode(ctx, account.ID, req.VerificationCodeType, req.VerificationCode, state); err != nil {
			return nil, err
		}
		state.MfaVerified = true
	}

	return uc.issueLoginSuccess(ctx, account, req, state)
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
		sessionID, mapped, _ := uc.revocations.SessionForFamily(ctx, familyID)
		tokens := make(map[string]time.Time, 2)
		if accessJTI != "" {
			tokens[accessJTI] = expiresAt
		}
		tokens[refreshJTI] = refreshExpiresAt
		// JTI 与 family 必须在同一个 Lua 中提交，避免进程或 Redis 故障留下半吊销状态。
		if err := uc.revocations.RevokeFamilyAndTokens(ctx, familyID, refreshExpiresAt, tokens); err != nil {
			return err
		}
		if mapped && sessionID > 0 && uc.sessionRepo != nil {
			_ = uc.sessionRepo.RevokeByID(ctx, sessionID)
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
	if account.Status != AccountStatusActive {
		return nil, errors.Forbidden("ACCOUNT_DISABLED", "账号已禁用或未激活，无法刷新令牌")
	}
	if account.LockedUntil != nil && time.Now().Before(*account.LockedUntil) {
		return nil, ErrAccountLocked
	}
	if uc.tenantResolver != nil {
		tenantInfo, err := uc.tenantResolver.GetTenant(ctx, account.TenantID)
		if err != nil || tenantInfo == nil || tenantInfo.Status != 1 {
			return nil, errors.Forbidden("TENANT_UNAVAILABLE", "所属租户不可用，无法刷新令牌")
		}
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
		ctx, familyID, claims.ID, tokenPair.RefreshJTI, claims.UserID,
		claims.IssuedAt.Time, tokenPair.ExpiresAt, tokenPair.RefreshExpiresAt,
	)
	if err != nil {
		return nil, err
	}
	if !rotated {
		cleanupErr := uc.revocations.RevokeFamilyAndTokens(ctx, tokenPair.RefreshJTI, tokenPair.RefreshExpiresAt, map[string]time.Time{
			tokenPair.AccessJTI:  tokenPair.ExpiresAt,
			tokenPair.RefreshJTI: tokenPair.RefreshExpiresAt,
		})
		if cleanupErr != nil {
			return nil, cleanupErr
		}
		return nil, ErrTokenRevoked
	}
	if uc.sessionRepo != nil {
		if sessionID, mapped, _ := uc.revocations.SessionForFamily(ctx, familyID); mapped && sessionID > 0 {
			_ = uc.sessionRepo.UpdateLastActiveByID(ctx, sessionID, time.Now())
		}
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
	return uc.revokeSessionWithScope(ctx, actorUserID, 0, sessionID, isSuper, isSuper)
}

func (uc *AuthUsecase) revokeSessionWithScope(ctx context.Context, actorUserID, actorTenantID, sessionID int64, isSuper, canManageOthers bool) error {
	// 获取会话
	session, err := uc.sessionRepo.GetByID(ctx, sessionID)
	if err != nil {
		return err
	}

	if session.UserID != actorUserID {
		if !canManageOthers {
			return ErrSessionNotFound
		}
		// 租户管理员仅允许强制下线本租户会话，防止跨租户越权踢人。
		if !isSuper && (actorTenantID <= 0 || session.TenantID != actorTenantID) {
			return ErrSessionNotFound
		}
	}

	targetUserID := session.UserID
	familyID, mapped, err := uc.revocations.FamilyForSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if mapped {
		if err := uc.revocations.RevokeFamilyAndTokens(ctx, familyID, session.ExpiresAt, nil); err != nil {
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
	if session.UserID != actorUserID {
		RecordAdminEvent(ctx, AdminEventRecord{
			TenantID:      session.TenantID,
			EventType:     "user.session.revoked",
			OperationType: AdminOperationAction,
			ResourceType:  AdminResourceUserSession,
			TargetType:    "user",
			TargetID:      auditID(session.UserID),
			Summary:       fmt.Sprintf("管理员强制下线用户会话 #%d", sessionID),
			Representation: map[string]any{
				"session_id": sessionID,
				"user_id":    session.UserID,
			},
		})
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
	if uc.messageSender == nil {
		return "", "", 0, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "消息服务未配置，无法发送验证码")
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

	// === 生成并投递验证码 ===
	code, err := generateNumericCode(6)
	if err != nil {
		return "", "", 0, errors.InternalServer("GENERATE_CODE_FAILED", "生成验证码失败")
	}

	if !state.IsFakeUser {
		if uc.accountRepo == nil {
			return "", "", 0, ErrAccountNotFound
		}
		account, accErr := uc.accountRepo.FindByID(ctx, state.AccountID)
		if accErr != nil || account == nil {
			return "", "", 0, ErrAccountNotFound
		}
		// 投递目标严格从账号资料读取，防止客户端篡改接收人。
		content := fmt.Sprintf("您的登录验证码为 %s，5分钟内有效，请勿泄露。", code)
		switch expectedType {
		case risk.CodeTypeSMS:
			if strings.TrimSpace(account.Mobile) == "" {
				return "", "", 0, errors.BadRequest("MISSING_MOBILE", "账号未绑定手机号，无法发送短信验证码")
			}
			if sendErr := uc.messageSender.SendSMS(ctx, account.TenantID, account.Mobile, content); sendErr != nil {
				if uc.logger != nil {
					uc.logger.Error("send_login_sms_code_failed", slog.Int64("user_id", account.ID), slog.Any("error", sendErr))
				}
				return "", "", 0, errors.InternalServer("SEND_CODE_FAILED", "短信验证码发送失败，请稍后重试")
			}
		case risk.CodeTypeEmail:
			if strings.TrimSpace(account.Email) == "" {
				return "", "", 0, errors.BadRequest("MISSING_EMAIL", "账号未绑定邮箱，无法发送邮箱验证码")
			}
			if sendErr := uc.messageSender.SendEmail(ctx, account.TenantID, account.Email, "登录验证码", content); sendErr != nil {
				if uc.logger != nil {
					uc.logger.Error("send_login_email_code_failed", slog.Int64("user_id", account.ID), slog.Any("error", sendErr))
				}
				return "", "", 0, errors.InternalServer("SEND_CODE_FAILED", "邮箱验证码发送失败，请稍后重试")
			}
		default:
			return "", "", 0, errors.BadRequest("UNSUPPORTED_CODE_TYPE", "不支持的验证码类型")
		}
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
	var tenantID int64
	if state.AccountID != 0 && uc.accountRepo != nil {
		if account, _ := uc.accountRepo.FindByID(ctx, state.AccountID); account != nil {
			tenantID = account.TenantID
		}
	}

	const maxOTPAttempts = 3
	lockoutDuration := 15
	if secPolicy := uc.loadLoginSecurityPolicy(ctx, tenantID); secPolicy.LockoutDuration > 0 {
		lockoutDuration = secPolicy.LockoutDuration
	}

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

	// 根据验证码类型设置检查时间戳，并持久化联系方式真实校验状态
	now := time.Now().Unix()
	switch codeType {
	case risk.CodeTypeSMS:
		state.OtpSmsCheckedAt = now
		if state.AccountID > 0 && uc.accountRepo != nil {
			_ = uc.accountRepo.MarkPhoneVerified(ctx, state.AccountID, true)
		}
	case risk.CodeTypeEmail:
		state.OtpEmailCheckedAt = now
		if state.AccountID > 0 && uc.accountRepo != nil {
			_ = uc.accountRepo.MarkEmailVerified(ctx, state.AccountID, true)
		}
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
		// 失败次数按账号累计（风控 Redis 计数，24 小时过期），重新发起登录流程不会清零；风控不可用时退回本次流程计数。
		attempts := state.PasswordAttemptCount
		if uc.riskAssessor != nil {
			_ = uc.riskAssessor.RecordFail(ctx, account.ID)
			if n, err := uc.riskAssessor.getFailCount(ctx, account.ID); err == nil && n > attempts {
				attempts = n
			}
		}
		secPolicy := uc.loadLoginSecurityPolicy(ctx, account.TenantID)
		maxAttempts := secPolicy.MaxLoginAttempts
		lockDuration := secPolicy.LockoutDuration
		if lockDuration <= 0 {
			lockDuration = 30
		}

		// 检查是否达到最大尝试次数；锁定后清零账号计数，解锁后重新获得完整尝试次数。
		if maxAttempts > 0 && attempts >= maxAttempts {
			lockedUntil := time.Now().Add(time.Duration(lockDuration) * time.Minute)
			state.PasswordLockedUntil = lockedUntil.Unix()
			if uc.accountRepo != nil {
				_ = uc.accountRepo.UpdateLockedUntil(ctx, account.ID, &lockedUntil)
			}
			if uc.riskAssessor != nil {
				_ = uc.riskAssessor.ClearFail(ctx, account.ID)
			}
		}

		// 执行 Tarpit 延迟
		if uc.tarpit != nil {
			uc.tarpit.Delay(uint64(attempts))
		}

		// 发布密码验证失败事件
		if uc.eventPublisher != nil {
			evt := event.NewSessionEvent(event.EventPasswordFailed, 0, account.ID, account.TenantID).
				WithIPAddress(req.IPAddress).
				WithAuthMethod(event.AuthMethodPassword).
				WithMetadata("reason", "invalid_password").
				WithMetadata("attempt_count", fmt.Sprintf("%d", attempts))
			_ = uc.eventPublisher.PublishAsync(ctx, evt)
		}

		if maxAttempts > 0 && attempts >= maxAttempts {
			return errors.Forbidden("PASSWORD_LOCKED", fmt.Sprintf("密码错误次数过多，账户已锁定 %d 分钟", lockDuration))
		}
		if maxAttempts == 0 {
			return ErrInvalidCredentials
		}
		return errors.BadRequest("INVALID_PASSWORD", fmt.Sprintf("密码错误，还剩 %d 次机会", maxAttempts-attempts))
	}

	// 验证成功，重置计数并清理过期的锁定时间
	state.PasswordCheckedAt = time.Now().Unix()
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

// handleInlineTOTPSetup 在策略强制 MFA 且用户未绑定任何因素时，引导完成 TOTP 首次绑定并放行登录。
func (uc *AuthUsecase) handleInlineTOTPSetup(ctx context.Context, account *ent.Account, req *LoginRequest, state *loginFlowState) (*LoginResponse, error) {
	if uc.twoFactorRepo == nil {
		return nil, errors.InternalServer("2FA_NOT_CONFIGURED", "2FA未配置")
	}

	accountName := strings.TrimSpace(account.Username)
	if accountName == "" {
		accountName = strings.TrimSpace(account.Email)
	}
	if accountName == "" {
		accountName = strings.TrimSpace(account.Mobile)
	}
	if accountName == "" {
		accountName = strconv.FormatInt(account.ID, 10)
	}

	if state.TotpSetupSecret == "" {
		secret, err := uc.twoFactorRepo.GenerateTOTPSecret()
		if err != nil {
			return nil, err
		}
		state.TotpSetupSecret = secret
		if err := uc.saveLoginFlowState(ctx, req.SessionToken, state); err != nil {
			return nil, err
		}
	}

	if req.VerificationCode == "" || req.VerificationCodeType != risk.CodeTypeTOTP {
		qrCodePNG, err := encodeTOTPQRCode(accountName, state.TotpSetupSecret)
		if err != nil {
			return nil, err
		}
		resp := continueLoginResponse("2fa_setup", "请先绑定认证器应用后完成登录")
		resp.TotpSetupSecret = state.TotpSetupSecret
		resp.TotpSetupQRCode = qrCodePNG
		return resp, nil
	}

	valid, err := validateTOTPCode(strings.TrimSpace(req.VerificationCode), state.TotpSetupSecret)
	if err != nil || !valid {
		return nil, errors.BadRequest("INVALID_TOTP", "动态验证码错误，请检查认证器后重试")
	}

	backupCodes, err := uc.twoFactorRepo.GenerateBackupCodes(8)
	if err != nil {
		return nil, err
	}
	if err := uc.twoFactorRepo.EnableTOTP(ctx, account.ID, state.TotpSetupSecret, backupCodes); err != nil {
		return nil, err
	}

	RecordUserSecurityEvent(ctx, event.EventMFAEnabled, account.ID, account.TenantID, req.IPAddress, map[string]any{
		"method": "totp",
		"source": "login_enrollment",
	})

	state.Has2FA = true
	state.TotpCheckedAt = time.Now().Unix()

	resp, err := uc.issueLoginSuccess(ctx, account, req, state)
	if err != nil {
		return nil, err
	}
	resp.BackupCodes = backupCodes
	return resp, nil
}

func backupCodeAllowed(state *loginFlowState) bool {
	if state == nil || !state.MfaRequired || len(state.MfaMethods) == 0 {
		return true
	}
	for _, m := range state.MfaMethods {
		if m == "backup_code" {
			return true
		}
	}
	return false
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
		if !backupCodeAllowed(state) {
			return errors.Forbidden("BACKUP_CODE_DISABLED", "管理员未启用备用恢复码验证")
		}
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

// SessionIssueOptions 登录会话与令牌签发参数（供密码登录、OAuth 与 Passkey 统一复用）。
type SessionIssueOptions struct {
	ClearFlowToken    string
	DeviceInfo        string
	IPAddress         string
	UserAgent         string
	DeviceFingerprint string
	RememberDevice    bool
	AuthMethod        event.AuthMethod
	AuthMethods       []string
}

// buildAvailable2FAMethods 汇总当前登录流程可用的二次验证方式（TOTP / WebAuthN）。
func buildAvailable2FAMethods(state *loginFlowState) []string {
	if state == nil {
		return nil
	}
	seen := make(map[string]struct{}, 2)
	methods := make([]string, 0, 2)
	add := func(m string) {
		if _, ok := seen[m]; ok {
			return
		}
		seen[m] = struct{}{}
		methods = append(methods, m)
	}
	for _, m := range state.MfaMethods {
		switch m {
		case "totp":
			if state.Has2FA {
				add("totp")
			}
		case "webauthn":
			if state.HasWebAuthN {
				add("webauthn")
			}
		}
	}
	if state.Has2FA {
		add("totp")
	}
	if state.HasWebAuthN {
		add("webauthn")
	}
	return methods
}

// LoadVerified2FAAccount 校验登录会话令牌已完成主身份验证且处于等待 2FA 阶段，并返回目标账号。
func (uc *AuthUsecase) LoadVerified2FAAccount(ctx context.Context, sessionToken string) (*ent.Account, error) {
	if strings.TrimSpace(sessionToken) == "" {
		return nil, errors.BadRequest("MISSING_SESSION_TOKEN", "缺少登录流程会话令牌")
	}
	state, err := uc.getLoginFlowState(ctx, sessionToken)
	if err != nil {
		return nil, err
	}
	if state.IsFakeUser || state.AccountID == 0 {
		return nil, errors.Unauthorized("INVALID_LOGIN_FLOW", "登录流程无效或已过期")
	}
	if state.NextStep == "captcha" && !state.CaptchaVerified {
		return nil, errors.Forbidden("MFA_STEP_NOT_READY", "请先完成图形验证码")
	}
	if len(state.RequiredCodes) > 0 && !state.VerificationVerified {
		return nil, errors.Forbidden("MFA_STEP_NOT_READY", "请先完成验证码验证")
	}
	if !state.PasswordVerified {
		return nil, errors.Forbidden("MFA_STEP_NOT_READY", "请先完成主身份验证")
	}
	account, err := uc.accountRepo.FindByID(ctx, state.AccountID)
	if err != nil || account == nil {
		return nil, ErrAccountNotFound
	}
	return account, nil
}

func resolvedAuthMethods(state *loginFlowState) []string {
	if state == nil {
		return nil
	}
	seen := make(map[string]struct{}, 6)
	methods := make([]string, 0, 6)
	add := func(m string) {
		if m == "" {
			return
		}
		if _, ok := seen[m]; !ok {
			seen[m] = struct{}{}
			methods = append(methods, m)
		}
	}
	for _, m := range state.AuthMethods() {
		add(m)
	}
	if state.PasswordVerified && state.PasswordCheckedAt == 0 {
		if state.VerificationVerified {
			for codeType := range state.VerifiedCodeTypes {
				add(codeType)
			}
		} else {
			add("pwd")
		}
	}
	if state.TotpCheckedAt > 0 || state.BackupCodeCheckedAt > 0 || state.WebAuthNCheckedAt > 0 {
		add("mfa")
	}
	return methods
}

func (uc *AuthUsecase) issueLoginSuccess(ctx context.Context, account *ent.Account, req *LoginRequest, state *loginFlowState) (*LoginResponse, error) {
	return uc.IssueAuthenticatedSession(ctx, account, SessionIssueOptions{
		ClearFlowToken:    req.SessionToken,
		DeviceInfo:        req.DeviceInfo,
		IPAddress:         req.IPAddress,
		UserAgent:         req.UserAgent,
		DeviceFingerprint: req.DeviceFingerprint,
		RememberDevice:    req.RememberDevice,
		AuthMethod:        event.AuthMethodPassword,
		AuthMethods:       resolvedAuthMethods(state),
	})
}

// IssueAuthenticatedSession 为已通过认证的用户创建登录会话、签发令牌对并触发登录成功审计与风控事件。
func (uc *AuthUsecase) IssueAuthenticatedSession(ctx context.Context, account *ent.Account, opts SessionIssueOptions) (*LoginResponse, error) {
	tokenPair, err := uc.tokens.IssueUser(account.ID, account.TenantID, account.IsSuper)
	if err != nil {
		return nil, err
	}
	if opts.ClearFlowToken != "" {
		if err := uc.deleteLoginFlowState(ctx, opts.ClearFlowToken); err != nil {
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
	}

	sessionToken, err := generateSessionToken()
	if err != nil {
		return nil, err
	}
	sessionTTL := uc.tokens.RefreshTTL()
	deviceInfo := strings.TrimSpace(opts.DeviceInfo)
	if deviceInfo == "" {
		deviceInfo = FormatDeviceFromUserAgent(opts.UserAgent)
	}
	now := time.Now()
	authMethods := opts.AuthMethods
	if len(authMethods) == 0 {
		authMethods = []string{string(opts.AuthMethod)}
		if authMethods[0] == "" {
			authMethods = []string{"pwd"}
		}
	}
	session, err := uc.sessionRepo.Create(ctx, &ent.LoginSession{
		UserID:       account.ID,
		TenantID:     account.TenantID,
		SessionToken: sessionToken,
		DeviceInfo:   deviceInfo,
		IPAddress:    opts.IPAddress,
		UserAgent:    opts.UserAgent,
		AuthMethods:  authMethods,
		AuthTime:     &now,
		LastActiveAt: now,
		ExpiresAt:    now.Add(sessionTTL),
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

	authMethod := opts.AuthMethod
	if authMethod == "" {
		authMethod = event.AuthMethodPassword
	}

	// 发布会话创建事件
	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventSessionCreated, session.ID, account.ID, account.TenantID).
			WithIPAddress(opts.IPAddress).
			WithUserAgent(opts.UserAgent).
			WithDeviceFingerprint(opts.DeviceFingerprint)
		_ = uc.eventPublisher.PublishAsync(ctx, evt)

		// 发布 Token 签发事件
		tokenEvt := event.NewSessionEvent(event.EventTokenIssued, session.ID, account.ID, account.TenantID).
			WithIPAddress(opts.IPAddress).
			WithMetadata("access_jti", tokenPair.AccessJTI).
			WithMetadata("refresh_jti", tokenPair.RefreshJTI)
		_ = uc.eventPublisher.PublishAsync(ctx, tokenEvt)

		// 发布登录成功事件
		loginEvt := event.NewSessionEvent(event.EventLoginSuccess, session.ID, account.ID, account.TenantID).
			WithIPAddress(opts.IPAddress).
			WithUserAgent(opts.UserAgent).
			WithIdentity(account.Username).
			WithAuthMethod(authMethod).
			WithTraceID(traceIDFromContext(ctx))
		_ = uc.eventPublisher.Publish(ctx, loginEvt)
	}

	if uc.riskAssessor != nil {
		trustDays := uc.loadMfaTrustDays(ctx, account.TenantID)
		_ = uc.riskAssessor.RecordSuccessWithTrustDays(ctx, account.ID, opts.IPAddress, opts.UserAgent, opts.DeviceFingerprint, opts.RememberDevice, trustDays)
	}

	// 登录审计由 session_events 持久化；这里只保留不含身份凭据的运行日志。
	SetIdPSessionCookie(ctx, sessionToken, sessionTTL)
	if uc.logger != nil {
		uc.logger.Info("login_success",
			slog.Int64("user_id", account.ID),
			slog.Int64("tenant_id", account.TenantID),
			slog.String("session_id", fmt.Sprintf("%d", session.ID)),
		)
	}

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

	if err := uc.enforceLoginIPPolicy(ctx, middleware.GetTenantIDFromContext(ctx), req.IPAddress, req.Identity, req.UserAgent); err != nil {
		return nil, err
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

	captchaRequired := uc.loginCaptchaEnabled(ctx)
	nextStep := "password"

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
		flowStep := nextStep
		if captchaRequired {
			flowStep = "captcha"
		}
		state = &loginFlowState{
			AccountID:          0,
			Identity:           req.Identity,
			IdentityType:       identityType,
			RequiredCodes:      []risk.CodeType{},
			VerifiedCodeTypes:  map[string]bool{},
			Has2FA:             false,
			RiskLevel:          risk.RiskLow,
			NextStep:           flowStep,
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

		// 检查用户是否有可用的 WebAuthN 凭证
		hasWebAuthN := false
		if uc.webauthnRepo != nil {
			if creds, credErr := uc.webauthnRepo.ListCredentialsByUserID(ctx, account.ID); credErr == nil {
				for _, c := range creds {
					if c.Status == webAuthnCredentialStatusEnabled {
						hasWebAuthN = true
						break
					}
				}
			}
		}

		maskedEmail := utils.Email(account.Email)
		maskedMobile := utils.Mobile(account.Mobile)

		// MFA Policy 评估
		mfaRequired := false
		var mfaMethods []string
		if uc.mfaPolicyUc != nil {
			riskScore := riskResult.Score
			if riskScore == 0 && riskResult.Level > risk.RiskLow {
				riskScore = riskScoreFromLevel(riskResult.Level)
			}
			evalCtx := &PolicyEvaluationContext{
				UserID:            account.ID,
				TenantID:          account.TenantID,
				IPAddress:         req.IPAddress,
				UserAgent:         req.UserAgent,
				DeviceFingerprint: req.DeviceFingerprint,
				IsNewDevice:       !riskResult.IsTrustedDevice,
				IsNewIP:           riskResult.IPUnknown,
				RiskScore:         riskScore,
			}
			if riskResult.GeoCountryCode != "" {
				evalCtx.GeoLocation = &utils.Location{CountryCode: riskResult.GeoCountryCode}
			}
			if result, err := uc.mfaPolicyUc.EvaluatePolicy(ctx, evalCtx); err == nil {
				mfaRequired = result.RequireMFA
				mfaMethods = result.MfaMethods
			}
		}
		if hasWebAuthN {
			mfaMethods = append(mfaMethods, "webauthn")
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
		if captchaRequired {
			state.NextStep = "captcha"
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

func (uc *AuthUsecase) findLoginConfigValue(ctx context.Context, tenantID int64, key string) string {
	if uc.configurationRepo == nil || tenantID <= 0 {
		return ""
	}
	if cfg, err := uc.configurationRepo.FindByKey(ctx, tenantID, key); err == nil && cfg != nil {
		return strings.TrimSpace(effectiveConfigurationValue(cfg))
	}
	return ""
}

func (uc *AuthUsecase) loginCaptchaEnabled(ctx context.Context) bool {
	if uc.configurationRepo == nil {
		return true
	}
	value := uc.findLoginConfigValue(ctx, middleware.GetTenantIDFromContext(ctx), "login.captcha_enable")
	if value == "" {
		return true
	}
	enabled, err := strconv.ParseInt(value, 10, 32)
	return err != nil || enabled == 1
}

func (uc *AuthUsecase) loadSignInMethodPolicy(ctx context.Context, tenantID int64, identityType string) (allowPassword, allowCode bool) {
	allowPassword = true
	allowCode = identityType == "email" || identityType == "mobile"

	raw := uc.findLoginConfigValue(ctx, tenantID, "login.signin_methods")
	if raw == "" {
		return allowPassword, allowCode
	}
	var items []struct {
		Identifier       string `json:"identifier"`
		Password         bool   `json:"password"`
		VerificationCode bool   `json:"verification_code"`
	}
	if err := json.Unmarshal([]byte(raw), &items); err != nil || len(items) == 0 {
		return allowPassword, allowCode
	}
	for _, item := range items {
		if item.Identifier == identityType {
			if identityType == "username" {
				return item.Password, false
			}
			return item.Password, item.VerificationCode
		}
	}
	return allowPassword, allowCode
}

func (uc *AuthUsecase) isForgotPasswordChannelEnabled(ctx context.Context, tenantID int64, channel string) bool {
	raw := uc.findLoginConfigValue(ctx, tenantID, "login.forgot_password_methods")
	methods := []string{"email"}
	if raw != "" {
		parsed := parseConfigArray(raw)
		methods = parsed
	}
	for _, m := range methods {
		if m == channel {
			return true
		}
	}
	return false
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
	return uc.LoginWithAccountFromProto(ctx, req, nil)
}

// LoginWithAccountFromProto 登录并支持强制改密闭环（Proto 入口）
func (uc *AuthUsecase) LoginWithAccountFromProto(ctx context.Context, req *v1.AuthLoginRequest, accountUC *AccountUsecase) (*v1.AuthLoginResponse, error) {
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
		NewPassword:          req.NewPassword,
		RememberDevice:       req.RememberDevice,
		DeviceFingerprint:    req.DeviceFingerprint,
	}

	resp, err := uc.loginWithAccountUC(ctx, loginReq, accountUC)
	if err != nil {
		return nil, err
	}

	return &v1.AuthLoginResponse{
		Status:          resp.Status,
		NextStep:        v1.VerificationStep(convertNextStep(resp.NextStep)),
		Message:         resp.Message,
		AccessToken:     resp.AccessToken,
		TokenType:       resp.TokenType,
		ExpiresIn:       resp.ExpiresIn,
		RefreshToken:    resp.RefreshToken,
		SessionId:       resp.SessionID,
		MfaMethods:      resp.MfaMethods,
		TotpSetupSecret: resp.TotpSetupSecret,
		TotpSetupQrCode: resp.TotpSetupQRCode,
		BackupCodes:     resp.BackupCodes,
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
	ClearIdPSessionCookie(ctx)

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
	ClearIdPSessionCookie(ctx)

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

	if IsFirstPartyClientID(claims.ClientID) {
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

func (uc *AuthUsecase) resolveSessionIDForAccess(ctx context.Context, accessJTI string) int64 {
	if accessJTI == "" || uc.revocations == nil {
		return 0
	}
	refreshJTI, _, err := uc.revocations.RefreshForAccess(ctx, accessJTI)
	if err != nil || refreshJTI == "" {
		return 0
	}
	familyID, found, err := uc.revocations.FamilyForRefresh(ctx, refreshJTI)
	if err != nil || !found || familyID == "" {
		return 0
	}
	sessionID, mapped, err := uc.revocations.SessionForFamily(ctx, familyID)
	if err != nil || !mapped || sessionID <= 0 {
		return 0
	}
	return sessionID
}

// TouchSessionByAccessJTI 按节流间隔推进当前会话的最后活跃时间，支撑滑动空闲超时。
func (uc *AuthUsecase) TouchSessionByAccessJTI(ctx context.Context, accessJTI string) {
	if accessJTI == "" || uc.revocations == nil || uc.sessionRepo == nil {
		return
	}
	sessionID := uc.resolveSessionIDForAccess(ctx, accessJTI)
	if sessionID <= 0 {
		return
	}
	shouldUpdate, err := uc.revocations.MarkSessionActivityThrottled(ctx, sessionID, 2*time.Minute)
	if err != nil || !shouldUpdate {
		return
	}
	_ = uc.sessionRepo.UpdateLastActiveByID(ctx, sessionID, time.Now())
}

func (uc *AuthUsecase) resolveIdleTimeout(ctx context.Context, tenantID int64) time.Duration {
	secPolicy := uc.loadLoginSecurityPolicy(ctx, tenantID)
	if secPolicy.SessionTimeout > 0 {
		return time.Duration(secPolicy.SessionTimeout) * time.Minute
	}
	return 120 * time.Minute
}

func (uc *AuthUsecase) checkSessionLiveness(ctx context.Context, s *ent.LoginSession, now time.Time, idleTimeout time.Duration) (bool, int) {
	if s == nil || s.Status != SessionStatusActive {
		return false, 0
	}
	if now.After(s.ExpiresAt) || (idleTimeout > 0 && now.Sub(s.LastActiveAt) > idleTimeout) {
		return false, SessionStatusExpired
	}
	if uc.revocations != nil {
		if revoked, err := uc.revocations.IsUserRevoked(ctx, s.UserID, s.CreatedAt); err == nil && revoked {
			return false, SessionStatusLoggedOut
		}
		if familyID, mapped, err := uc.revocations.FamilyForSession(ctx, s.ID); err == nil {
			if !mapped || familyID == "" {
				return false, SessionStatusLoggedOut
			}
			if familyRevoked, rErr := uc.revocations.IsFamilyRevoked(ctx, familyID); rErr == nil && familyRevoked {
				return false, SessionStatusLoggedOut
			}
		}
	}
	return true, 0
}

func (uc *AuthUsecase) reconcileStaleSessions(ctx context.Context, expiredIDs, loggedOutIDs []int64) {
	if uc.sessionRepo == nil {
		return
	}
	if len(expiredIDs) > 0 {
		_ = uc.sessionRepo.UpdateStatusByIDs(ctx, expiredIDs, SessionStatusExpired)
	}
	if len(loggedOutIDs) > 0 {
		_ = uc.sessionRepo.UpdateStatusByIDs(ctx, loggedOutIDs, SessionStatusLoggedOut)
	}
}

// ListSessionsFromProto 获取会话列表（Proto 入口）
func (uc *AuthUsecase) ListSessionsFromProto(ctx context.Context, req *v1.ListSessionsRequest) (*v1.ListSessionsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	currentSessionID := uc.resolveSessionIDForAccess(ctx, claims.TokenID)
	if currentSessionID > 0 {
		uc.TouchSessionByAccessJTI(ctx, claims.TokenID)
	}

	if req.AllUsers {
		// 全租户在线用户涉及他人会话与强退权限，仅超管或拥有 core.auth.list_sessions 权限的租户管理员可查看，并按当前租户隔离
		if !uc.canManageTenantSessions(ctx, claims, "core.auth.list_sessions") {
			return nil, errors.Forbidden("LIST_SESSIONS_FORBIDDEN", "无权查看租户在线用户")
		}
		tenantID := claims.TenantID
		if tenantID == 0 {
			tenantID = middleware.GetTenantIDFromContext(ctx)
		}
		idleTimeout := uc.resolveIdleTimeout(ctx, tenantID)
		now := time.Now()
		records, err := uc.sessionRepo.ListActive(ctx, tenantID, req.GroupId, req.Keyword, now.Add(-idleTimeout))
		if err != nil {
			return nil, err
		}

		liveRecords := make([]*OnlineSessionRecord, 0, len(records))
		var expiredIDs, loggedOutIDs []int64
		for _, rec := range records {
			live, staleStatus := uc.checkSessionLiveness(ctx, rec.Session, now, idleTimeout)
			if !live {
				switch staleStatus {
				case SessionStatusExpired:
					expiredIDs = append(expiredIDs, rec.Session.ID)
				case SessionStatusLoggedOut:
					loggedOutIDs = append(loggedOutIDs, rec.Session.ID)
				}
				continue
			}
			liveRecords = append(liveRecords, rec)
		}
		uc.reconcileStaleSessions(ctx, expiredIDs, loggedOutIDs)

		page := req.Page
		if page <= 0 {
			page = 1
		}
		pageSize := req.PageSize
		if pageSize <= 0 {
			pageSize = 20
		}
		if pageSize > 100 {
			pageSize = 100
		}
		total := int32(len(liveRecords))
		start := int((page - 1) * pageSize)
		var paged []*OnlineSessionRecord
		if start < len(liveRecords) {
			end := min(start+int(pageSize), len(liveRecords))
			paged = liveRecords[start:end]
		}

		items := make([]*v1.LoginSession, 0, len(paged))
		for _, rec := range paged {
			item := convertLoginSessionToProto(rec.Session)
			item.Username = rec.Username
			item.RealName = rec.RealName
			item.Avatar = rec.Avatar
			item.PrimaryGroupId = rec.PrimaryGroupID
			item.PrimaryGroupName = rec.PrimaryGroupName
			item.IsCurrent = rec.Session.ID == currentSessionID && currentSessionID > 0
			items = append(items, item)
		}
		return &v1.ListSessionsResponse{Items: items, Total: total}, nil
	}

	queryUserID := claims.UserID
	if req.UserId > 0 && req.UserId != claims.UserID {
		if !uc.canManageTenantSessions(ctx, claims, "core.auth.list_sessions") {
			return nil, errors.Forbidden("LIST_SESSIONS_FORBIDDEN", "无权查看他人会话")
		}
		if !claims.IsSuper {
			if uc.accountRepo == nil {
				return nil, ErrAccountNotFound
			}
			targetAcc, err := uc.accountRepo.FindByID(ctx, req.UserId)
			if err != nil || targetAcc == nil || targetAcc.TenantID != claims.TenantID {
				return nil, ErrAccountNotFound
			}
		}
		queryUserID = req.UserId
	}

	sessions, err := uc.ListSessions(ctx, queryUserID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	idleTimeoutByTenant := make(map[int64]time.Duration)
	var expiredIDs, loggedOutIDs []int64
	items := make([]*v1.LoginSession, 0, len(sessions))
	for _, session := range sessions {
		if session.Status == SessionStatusActive {
			idleTimeout, cached := idleTimeoutByTenant[session.TenantID]
			if !cached {
				idleTimeout = uc.resolveIdleTimeout(ctx, session.TenantID)
				idleTimeoutByTenant[session.TenantID] = idleTimeout
			}
			live, staleStatus := uc.checkSessionLiveness(ctx, session, now, idleTimeout)
			if !live {
				session.Status = staleStatus
				switch staleStatus {
				case SessionStatusExpired:
					expiredIDs = append(expiredIDs, session.ID)
				case SessionStatusLoggedOut:
					loggedOutIDs = append(loggedOutIDs, session.ID)
				}
			}
		}
		item := convertLoginSessionToProto(session)
		item.IsCurrent = session.ID == currentSessionID && currentSessionID > 0
		items = append(items, item)
	}
	uc.reconcileStaleSessions(ctx, expiredIDs, loggedOutIDs)

	return &v1.ListSessionsResponse{Items: items, Total: int32(len(items))}, nil
}

// RevokeSessionFromProto 撤销会话（Proto 入口）
func (uc *AuthUsecase) RevokeSessionFromProto(ctx context.Context, req *v1.RevokeSessionRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	canManageOthers := uc.canManageTenantSessions(ctx, claims, "core.auth.revoke_session")
	if err := uc.revokeSessionWithScope(ctx, claims.UserID, claims.TenantID, req.SessionId, claims.IsSuper, canManageOthers); err != nil {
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

const (
	resetPasswordCodeTTL      = 10 * time.Minute
	resetPasswordCodeCooldown = 60 * time.Second
	resetPasswordMaxAttempts  = 5
	resetPasswordMaxHourly    = 5
)

type resetCodeState struct {
	AccountID int64  `json:"account_id"`
	TenantID  int64  `json:"tenant_id"`
	Code      string `json:"code"`
	SentAt    int64  `json:"sent_at"`
	Attempts  int    `json:"attempts"`
}

func resetCodeKey(tenantID int64, identity string) string {
	return fmt.Sprintf("%d:%s", tenantID, strings.ToLower(strings.TrimSpace(identity)))
}

// SendResetCodeFromProto 发送重置密码验证码（支持邮箱或手机号）。
func (uc *AuthUsecase) SendResetCodeFromProto(ctx context.Context, req *v1.SendResetCodeRequest) (*emptypb.Empty, error) {
	if uc.messageSender == nil {
		return nil, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "消息服务未配置，暂时无法发送重置验证码")
	}
	if uc.loginFlowStore == nil || uc.accountRepo == nil {
		return nil, errors.InternalServer("LOGIN_FLOW_CACHE_UNAVAILABLE", "验证码存储服务不可用")
	}

	identity := strings.TrimSpace(req.GetIdentity())
	idType := identifyType(identity)
	if idType != "email" && idType != "mobile" {
		return nil, errors.BadRequest("INVALID_IDENTITY", "请输入有效的手机号或邮箱")
	}
	if !uc.isForgotPasswordChannelEnabled(ctx, middleware.GetTenantIDFromContext(ctx), idType) {
		return nil, errors.Forbidden("FORGOT_PASSWORD_DISABLED", "当前未启用该密码找回方式")
	}

	account, err := uc.findAccountByIdentity(ctx, idType, identity)
	if err != nil || account == nil || account.Status != 1 {
		// 账号不存在或已停用时静默返回成功，防止枚举平台账号。
		return &emptypb.Empty{}, nil
	}

	key := resetCodeKey(account.TenantID, identity)
	if raw, found, getErr := uc.loginFlowStore.GetResetCode(ctx, key); getErr == nil && found {
		var existing resetCodeState
		if json.Unmarshal(raw, &existing) == nil && existing.SentAt > 0 {
			since := time.Since(time.Unix(existing.SentAt, 0))
			if since < resetPasswordCodeCooldown {
				remaining := int((resetPasswordCodeCooldown - since).Seconds()) + 1
				return nil, errors.BadRequest("CODE_COOLDOWN", fmt.Sprintf("请等待 %d 秒后重试", remaining))
			}
		}
	}

	quotaType := "reset_" + idType
	hourlyCount, _ := uc.loginFlowStore.GetCodeHourlyCount(ctx, account.ID, quotaType)
	if hourlyCount >= resetPasswordMaxHourly {
		return nil, errors.BadRequest("RATE_LIMITED", "发送次数过多，请稍后再试")
	}

	code, err := generateNumericCode(6)
	if err != nil {
		return nil, errors.InternalServer("GENERATE_CODE_FAILED", "生成验证码失败")
	}

	content := fmt.Sprintf("您正在重置登录密码，验证码为 %s，10分钟内有效，请勿泄露。", code)
	switch idType {
	case "mobile":
		if strings.TrimSpace(account.Mobile) == "" {
			return &emptypb.Empty{}, nil
		}
		if sendErr := uc.messageSender.SendSMS(ctx, account.TenantID, account.Mobile, content); sendErr != nil {
			if uc.logger != nil {
				uc.logger.Error("send_reset_sms_code_failed", slog.Int64("user_id", account.ID), slog.Any("error", sendErr))
			}
			return nil, errors.InternalServer("SEND_CODE_FAILED", "重置验证码发送失败，请稍后重试")
		}
	case "email":
		if strings.TrimSpace(account.Email) == "" {
			return &emptypb.Empty{}, nil
		}
		if sendErr := uc.messageSender.SendEmail(ctx, account.TenantID, account.Email, "重置密码验证码", content); sendErr != nil {
			if uc.logger != nil {
				uc.logger.Error("send_reset_email_code_failed", slog.Int64("user_id", account.ID), slog.Any("error", sendErr))
			}
			return nil, errors.InternalServer("SEND_CODE_FAILED", "重置验证码发送失败，请稍后重试")
		}
	}

	payload, err := json.Marshal(resetCodeState{
		AccountID: account.ID,
		TenantID:  account.TenantID,
		Code:      code,
		SentAt:    time.Now().Unix(),
		Attempts:  0,
	})
	if err != nil {
		return nil, errors.InternalServer("RESET_CODE_ENCODE_FAILED", "验证码状态编码失败")
	}
	if err := uc.loginFlowStore.SaveResetCode(ctx, key, payload, resetPasswordCodeTTL); err != nil {
		return nil, errors.InternalServer("LOGIN_FLOW_CACHE_ERROR", "验证码保存失败")
	}
	_ = uc.loginFlowStore.IncrCodeHourlyCount(ctx, account.ID, quotaType, time.Hour)
	RecordUserSecurityEvent(ctx, event.EventPasswordResetCodeSent, account.ID, account.TenantID, maskAuditContact(identity), map[string]any{
		"channel": idType,
	})
	return &emptypb.Empty{}, nil
}

// ResetPasswordFromProto 校验验证码并重置密码，完成后吊销所有现有令牌与会话。
func (uc *AuthUsecase) ResetPasswordFromProto(ctx context.Context, req *v1.ResetPasswordRequest, accountUC *AccountUsecase) (*emptypb.Empty, error) {
	identity := strings.TrimSpace(req.GetIdentity())
	code := strings.TrimSpace(req.GetCode())
	newPassword := req.GetNewPassword()
	if identity == "" || code == "" || newPassword == "" {
		return nil, errors.BadRequest("INVALID_RESET_PARAMS", "身份标识、验证码和新密码不能为空")
	}

	idType := identifyType(identity)
	if idType != "email" && idType != "mobile" {
		return nil, errors.BadRequest("INVALID_IDENTITY", "请输入有效的手机号或邮箱")
	}
	if !uc.isForgotPasswordChannelEnabled(ctx, middleware.GetTenantIDFromContext(ctx), idType) {
		return nil, errors.Forbidden("FORGOT_PASSWORD_DISABLED", "当前未启用该密码找回方式")
	}
	if uc.loginFlowStore == nil || uc.accountRepo == nil || accountUC == nil {
		return nil, errors.InternalServer("LOGIN_FLOW_CACHE_UNAVAILABLE", "密码重置服务不可用")
	}

	account, err := uc.findAccountByIdentity(ctx, idType, identity)
	if err != nil || account == nil || account.Status != 1 {
		return nil, errors.BadRequest("INVALID_RESET_CODE", "验证码无效或已过期")
	}

	key := resetCodeKey(account.TenantID, identity)
	raw, found, getErr := uc.loginFlowStore.GetResetCode(ctx, key)
	if getErr != nil {
		return nil, errors.InternalServer("LOGIN_FLOW_CACHE_ERROR", "验证码校验失败")
	}
	if !found {
		return nil, errors.BadRequest("INVALID_RESET_CODE", "验证码无效或已过期")
	}

	var state resetCodeState
	if err := json.Unmarshal(raw, &state); err != nil || state.AccountID != account.ID || state.Code == "" {
		return nil, errors.BadRequest("INVALID_RESET_CODE", "验证码无效或已过期")
	}

	if subtle.ConstantTimeCompare([]byte(code), []byte(state.Code)) != 1 {
		state.Attempts++
		remaining := time.Until(time.Unix(state.SentAt, 0).Add(resetPasswordCodeTTL))
		if state.Attempts >= resetPasswordMaxAttempts || remaining <= 0 {
			_ = uc.loginFlowStore.DeleteResetCode(ctx, key)
		} else if updated, marshalErr := json.Marshal(state); marshalErr == nil {
			_ = uc.loginFlowStore.SaveResetCode(ctx, key, updated, remaining)
		}
		return nil, errors.BadRequest("INVALID_RESET_CODE", "验证码无效或已过期")
	}

	if err := accountUC.ResetPasswordByID(ctx, account.ID, newPassword); err != nil {
		return nil, err
	}

	_ = uc.loginFlowStore.DeleteResetCode(ctx, key)
	if account.LockedUntil != nil {
		_ = uc.accountRepo.UpdateLockedUntil(ctx, account.ID, nil)
	}
	if uc.revocations != nil {
		_ = uc.revocations.RevokeUser(ctx, account.ID)
	}
	if uc.sessionRepo != nil {
		_ = uc.sessionRepo.RevokeAllByUser(ctx, account.ID)
	}
	RecordUserSecurityEvent(ctx, event.EventPasswordReset, account.ID, account.TenantID, maskAuditContact(identity), map[string]any{
		"channel": idType,
	})
	return &emptypb.Empty{}, nil
}

type registerPolicy struct {
	RegisterEnable bool
	CaptchaEnable  bool
	RoleIDs        []int64
	GroupIDs       []int64
}

type registerCodeState struct {
	TenantID     int64  `json:"tenant_id"`
	Identity     string `json:"identity"`
	IdentityType string `json:"identity_type"`
	Code         string `json:"code"`
	SentAt       int64  `json:"sent_at"`
	Attempts     int    `json:"attempts"`
}

func (uc *AuthUsecase) loadRegisterPolicy(ctx context.Context, tenantID int64) registerPolicy {
	policy := registerPolicy{
		RegisterEnable: true,
		CaptchaEnable:  true,
	}
	if val := uc.findLoginConfigValue(ctx, tenantID, "login.register_enable"); val != "" {
		if n, err := strconv.ParseInt(val, 10, 32); err == nil {
			policy.RegisterEnable = n == 1
		}
	}
	if val := uc.findLoginConfigValue(ctx, tenantID, "login.captcha_enable"); val != "" {
		if n, err := strconv.ParseInt(val, 10, 32); err == nil {
			policy.CaptchaEnable = n == 1
		}
	}
	if val := uc.findLoginConfigValue(ctx, tenantID, "login.role_id"); val != "" {
		if roleID, err := strconv.ParseInt(val, 10, 64); err == nil && roleID > 0 {
			policy.RoleIDs = []int64{roleID}
		}
	}
	if val := uc.findLoginConfigValue(ctx, tenantID, "login.group_ids"); val != "" {
		policy.GroupIDs = parsePublicInt64Array(val)
	}
	return policy
}

func registerCodeKey(tenantID int64, identity string) string {
	return fmt.Sprintf("%d:%s", tenantID, strings.ToLower(strings.TrimSpace(identity)))
}

// SendRegisterCodeFromProto 发送自助注册验证码，校验租户开关、图形验证码（可选）与发送频控。
func (uc *AuthUsecase) SendRegisterCodeFromProto(ctx context.Context, req *v1.SendRegisterCodeRequest) (*emptypb.Empty, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.Forbidden("TENANT_REQUIRED", "租户 ID 不能为空")
	}
	policy := uc.loadRegisterPolicy(ctx, tenantID)
	if !policy.RegisterEnable {
		return nil, errors.Forbidden("REGISTER_DISABLED", "当前暂未开放自助注册")
	}
	if policy.CaptchaEnable {
		if strings.TrimSpace(req.GetCaptchaKey()) == "" || strings.TrimSpace(req.GetCaptchaValue()) == "" {
			return nil, errors.BadRequest("MISSING_CAPTCHA", "请先完成图形验证码")
		}
		if uc.captchaEngine == nil {
			return nil, errors.InternalServer("CAPTCHA_NOT_CONFIGURED", "验证码服务未配置")
		}
		captchaType := strings.TrimSpace(req.GetCaptchaType())
		if captchaType == "" {
			captchaType = "click"
		}
		valid, err := uc.captchaEngine.Verify(ctx, captchaType, req.GetCaptchaKey(), req.GetCaptchaValue())
		if err != nil {
			return nil, err
		}
		if !valid {
			return nil, ErrCaptchaInvalid
		}
	}
	if uc.messageSender == nil || uc.loginFlowStore == nil || uc.accountRepo == nil {
		return nil, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "消息服务未配置，暂时无法发送注册验证码")
	}

	rawIdentity := strings.TrimSpace(req.GetIdentity())
	idType := identifyType(rawIdentity)
	var normalizedIdentity string
	switch idType {
	case "email":
		_, normalized, _, err := normalizeContactTarget("email", rawIdentity)
		if err != nil {
			return nil, err
		}
		normalizedIdentity = normalized
		if existing, err := uc.accountRepo.FindByEmail(ctx, normalizedIdentity); err == nil && existing != nil {
			return nil, errors.Conflict("ACCOUNT_ALREADY_EXISTS", "该邮箱已注册，请直接登录")
		}
	case "mobile":
		_, normalized, _, err := normalizeContactTarget("sms", rawIdentity)
		if err != nil {
			return nil, err
		}
		normalizedIdentity = normalized
		if existing, err := uc.accountRepo.FindByMobile(ctx, normalizedIdentity); err == nil && existing != nil {
			return nil, errors.Conflict("ACCOUNT_ALREADY_EXISTS", "该手机号已注册，请直接登录")
		}
	default:
		return nil, errors.BadRequest("INVALID_IDENTITY", "请输入有效的邮箱或手机号")
	}

	key := registerCodeKey(tenantID, normalizedIdentity)
	if raw, found, err := uc.loginFlowStore.GetRegisterCode(ctx, key); err == nil && found {
		var existing registerCodeState
		if json.Unmarshal(raw, &existing) == nil && existing.SentAt > 0 {
			since := time.Since(time.Unix(existing.SentAt, 0))
			if since < resetPasswordCodeCooldown {
				remaining := int((resetPasswordCodeCooldown - since).Seconds()) + 1
				return nil, errors.BadRequest("CODE_COOLDOWN", fmt.Sprintf("请等待 %d 秒后重试", remaining))
			}
		}
	}
	hourlyCount, _ := uc.loginFlowStore.GetRegisterHourlyCount(ctx, key)
	if hourlyCount >= resetPasswordMaxHourly {
		return nil, errors.BadRequest("RATE_LIMITED", "发送次数过多，请稍后再试")
	}

	code, err := generateNumericCode(6)
	if err != nil {
		return nil, errors.InternalServer("GENERATE_CODE_FAILED", "生成验证码失败")
	}

	content := fmt.Sprintf("您正在注册账号，验证码为 %s，10分钟内有效，请勿泄露。", code)
	switch idType {
	case "email":
		if sendErr := uc.messageSender.SendEmail(ctx, tenantID, normalizedIdentity, "注册验证码", content); sendErr != nil {
			return nil, errors.InternalServer("SEND_CODE_FAILED", "注册验证码发送失败，请稍后重试")
		}
	case "mobile":
		if sendErr := uc.messageSender.SendSMS(ctx, tenantID, normalizedIdentity, content); sendErr != nil {
			return nil, errors.InternalServer("SEND_CODE_FAILED", "注册验证码发送失败，请稍后重试")
		}
	}

	payload, err := json.Marshal(registerCodeState{
		TenantID:     tenantID,
		Identity:     normalizedIdentity,
		IdentityType: idType,
		Code:         code,
		SentAt:       time.Now().Unix(),
		Attempts:     0,
	})
	if err != nil {
		return nil, errors.InternalServer("REGISTER_CODE_ENCODE_FAILED", "验证码状态编码失败")
	}
	if err := uc.loginFlowStore.SaveRegisterCode(ctx, key, payload, resetPasswordCodeTTL); err != nil {
		return nil, errors.InternalServer("LOGIN_FLOW_CACHE_ERROR", "验证码保存失败")
	}
	_ = uc.loginFlowStore.IncrRegisterHourlyCount(ctx, key, time.Hour)
	return &emptypb.Empty{}, nil
}

// RegisterFromProto 完成自助注册校验、自动分配租户默认角色与用户组并签发登录会话。
func (uc *AuthUsecase) RegisterFromProto(ctx context.Context, req *v1.RegisterRequest, accountUC *AccountUsecase) (*v1.RegisterResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.Forbidden("TENANT_REQUIRED", "租户 ID 不能为空")
	}
	policy := uc.loadRegisterPolicy(ctx, tenantID)
	if !policy.RegisterEnable {
		return nil, errors.Forbidden("REGISTER_DISABLED", "当前暂未开放自助注册")
	}
	if uc.loginFlowStore == nil || accountUC == nil {
		return nil, errors.InternalServer("REGISTER_SERVICE_UNAVAILABLE", "注册服务不可用")
	}

	rawIdentity := strings.TrimSpace(req.GetIdentity())
	code := strings.TrimSpace(req.GetVerificationCode())
	if rawIdentity == "" || code == "" || req.GetPassword() == "" {
		return nil, errors.BadRequest("INVALID_REGISTER_PARAMS", "邮箱/手机号、验证码和密码不能为空")
	}
	idType := identifyType(rawIdentity)
	var normalizedIdentity string
	switch idType {
	case "email":
		_, normalized, _, err := normalizeContactTarget("email", rawIdentity)
		if err != nil {
			return nil, err
		}
		normalizedIdentity = normalized
	case "mobile":
		_, normalized, _, err := normalizeContactTarget("sms", rawIdentity)
		if err != nil {
			return nil, err
		}
		normalizedIdentity = normalized
	default:
		return nil, errors.BadRequest("INVALID_IDENTITY", "请输入有效的邮箱或手机号")
	}

	key := registerCodeKey(tenantID, normalizedIdentity)
	raw, found, err := uc.loginFlowStore.GetRegisterCode(ctx, key)
	if err != nil {
		return nil, errors.InternalServer("LOGIN_FLOW_CACHE_ERROR", "验证码校验失败")
	}
	if !found {
		return nil, errors.BadRequest("INVALID_REGISTER_CODE", "验证码无效或已过期")
	}

	var codeState registerCodeState
	if err := json.Unmarshal(raw, &codeState); err != nil || codeState.TenantID != tenantID || codeState.Code == "" {
		return nil, errors.BadRequest("INVALID_REGISTER_CODE", "验证码无效或已过期")
	}
	if subtle.ConstantTimeCompare([]byte(code), []byte(codeState.Code)) != 1 {
		codeState.Attempts++
		remaining := time.Until(time.Unix(codeState.SentAt, 0).Add(resetPasswordCodeTTL))
		if codeState.Attempts >= resetPasswordMaxAttempts || remaining <= 0 {
			_ = uc.loginFlowStore.DeleteRegisterCode(ctx, key)
		} else if updated, marshalErr := json.Marshal(codeState); marshalErr == nil {
			_ = uc.loginFlowStore.SaveRegisterCode(ctx, key, updated, remaining)
		}
		return nil, errors.BadRequest("INVALID_REGISTER_CODE", "验证码无效或已过期")
	}

	created, err := accountUC.CreateSelfRegisteredAccount(ctx, tenantID, SelfRegisterInput{
		Identity:      normalizedIdentity,
		IdentityType:  idType,
		Password:      req.GetPassword(),
		Username:      req.GetUsername(),
		RealName:      req.GetRealName(),
		RoleIDs:       policy.RoleIDs,
		GroupIDs:      policy.GroupIDs,
		EmailVerified: idType == "email",
		PhoneVerified: idType == "mobile",
	})
	if err != nil {
		return nil, err
	}
	_ = uc.loginFlowStore.DeleteRegisterCode(ctx, key)

	ipAddress, userAgent := extractTransportInfo(ctx)
	loginResp, err := uc.IssueAuthenticatedSession(ctx, created, SessionIssueOptions{
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
		AuthMethod:  event.AuthMethodPassword,
		AuthMethods: []string{"pwd"},
	})
	if err != nil {
		return nil, err
	}
	RecordUserSecurityEvent(ctx, "user.registered", created.ID, created.TenantID, created.Username, map[string]any{
		"channel": idType,
		"contact": maskAuditContact(normalizedIdentity),
	})

	return &v1.RegisterResponse{
		AccountId:    created.ID,
		Username:     created.Username,
		AccessToken:  loginResp.AccessToken,
		TokenType:    loginResp.TokenType,
		ExpiresIn:    loginResp.ExpiresIn,
		RefreshToken: loginResp.RefreshToken,
	}, nil
}

// GetActivationInfoFromProto 查询邀请激活链接元信息（无效或已使用返回 Valid=false）。
func (uc *AuthUsecase) GetActivationInfoFromProto(ctx context.Context, req *v1.GetActivationInfoRequest) (*v1.GetActivationInfoResponse, error) {
	token := strings.TrimSpace(req.GetToken())
	if token == "" || uc.loginFlowStore == nil || uc.accountRepo == nil {
		return &v1.GetActivationInfoResponse{Valid: false}, nil
	}
	raw, found, err := uc.loginFlowStore.GetInviteToken(ctx, token)
	if err != nil || !found {
		return &v1.GetActivationInfoResponse{Valid: false}, nil
	}
	var payload InviteTokenPayload
	if json.Unmarshal(raw, &payload) != nil || payload.AccountID <= 0 || payload.ExpiresAt <= time.Now().Unix() {
		return &v1.GetActivationInfoResponse{Valid: false}, nil
	}
	scopedCtx := middleware.WithTenantID(ctx, payload.TenantID)
	acct, err := uc.accountRepo.FindByID(scopedCtx, payload.AccountID)
	if err != nil || acct == nil || acct.Status != AccountStatusPending {
		return &v1.GetActivationInfoResponse{Valid: false}, nil
	}
	return &v1.GetActivationInfoResponse{
		Username:    acct.Username,
		RealName:    acct.RealName,
		MaskedEmail: maskAuditContact(acct.Email),
		Valid:       true,
		ExpiresAt:   payload.ExpiresAt,
	}, nil
}

// ActivateAccountFromProto 验证受邀令牌、设置初始密码并激活账号，随后签发登录会话。
func (uc *AuthUsecase) ActivateAccountFromProto(ctx context.Context, req *v1.ActivateAccountRequest, accountUC *AccountUsecase) (*v1.AuthLoginResponse, error) {
	token := strings.TrimSpace(req.GetToken())
	if token == "" || req.GetPassword() == "" {
		return nil, errors.BadRequest("INVALID_ACTIVATION_PARAMS", "激活令牌与密码不能为空")
	}
	if uc.loginFlowStore == nil || accountUC == nil {
		return nil, errors.InternalServer("ACTIVATION_SERVICE_UNAVAILABLE", "账号激活服务不可用")
	}
	raw, found, err := uc.loginFlowStore.GetInviteToken(ctx, token)
	if err != nil || !found {
		return nil, errors.BadRequest("INVALID_INVITE_TOKEN", "激活链接无效或已过期，请联系管理员重发")
	}
	var payload InviteTokenPayload
	if json.Unmarshal(raw, &payload) != nil || payload.AccountID <= 0 || payload.ExpiresAt <= time.Now().Unix() {
		return nil, errors.BadRequest("INVALID_INVITE_TOKEN", "激活链接无效或已过期，请联系管理员重发")
	}

	acct, err := accountUC.ActivatePendingAccount(ctx, payload.AccountID, payload.TenantID, req.GetPassword())
	if err != nil {
		return nil, err
	}
	_ = uc.loginFlowStore.DeleteInviteToken(ctx, token)

	ipAddress, userAgent := extractTransportInfo(ctx)
	loginResp, err := uc.IssueAuthenticatedSession(ctx, acct, SessionIssueOptions{
		DeviceInfo:        req.GetDeviceInfo(),
		IPAddress:         ipAddress,
		UserAgent:         userAgent,
		DeviceFingerprint: req.GetDeviceFingerprint(),
		AuthMethod:        event.AuthMethodPassword,
		AuthMethods:       []string{"pwd"},
	})
	if err != nil {
		return nil, err
	}
	return &v1.AuthLoginResponse{
		Status:       "success",
		AccessToken:  loginResp.AccessToken,
		TokenType:    loginResp.TokenType,
		ExpiresIn:    loginResp.ExpiresIn,
		RefreshToken: loginResp.RefreshToken,
		SessionId:    loginResp.SessionID,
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
		deviceName := strings.TrimSpace(device.DeviceName)
		if deviceName == "" || deviceName == "未知设备" {
			if parsed := FormatDeviceFromUserAgent(device.UserAgent); parsed != "" {
				deviceName = parsed
			}
		}
		resp.Devices = append(resp.Devices, &v1.TrustedDevice{
			Id:         device.ID,
			DeviceName: deviceName,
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

// FormatDeviceFromUserAgent 从 User-Agent 提取可读的浏览器与操作系统名称。
func FormatDeviceFromUserAgent(ua string) string {
	ua = strings.TrimSpace(ua)
	if ua == "" {
		return ""
	}

	var browser string
	switch {
	case strings.Contains(ua, "Edg/"):
		browser = "Edge"
	case strings.Contains(ua, "Chrome/"):
		browser = "Chrome"
	case strings.Contains(ua, "Firefox/"):
		browser = "Firefox"
	case strings.Contains(ua, "Safari/"):
		browser = "Safari"
	}

	var osName string
	switch {
	case strings.Contains(ua, "Mac OS X"), strings.Contains(ua, "Macintosh"):
		osName = "macOS"
	case strings.Contains(ua, "Windows"):
		osName = "Windows"
	case strings.Contains(ua, "iPhone"), strings.Contains(ua, "iPad"):
		osName = "iOS"
	case strings.Contains(ua, "Android"):
		osName = "Android"
	case strings.Contains(ua, "Linux"):
		osName = "Linux"
	}

	switch {
	case browser != "" && osName != "":
		return browser + " / " + osName
	case browser != "":
		return browser
	case osName != "":
		return osName
	default:
		return ""
	}
}

// convertLoginSessionToProto 转换会话为 Proto 消息
func convertLoginSessionToProto(session *ent.LoginSession) *v1.LoginSession {
	deviceInfo := strings.TrimSpace(session.DeviceInfo)
	if deviceInfo == "" {
		deviceInfo = FormatDeviceFromUserAgent(session.UserAgent)
	}
	return &v1.LoginSession{
		Id:           session.ID,
		UserId:       session.UserID,
		TenantId:     session.TenantID,
		DeviceInfo:   deviceInfo,
		IpAddress:    session.IPAddress,
		UserAgent:    session.UserAgent,
		LastActiveAt: timestamppb.New(session.LastActiveAt),
		ExpiresAt:    timestamppb.New(session.ExpiresAt),
		Status:       int32(session.Status),
		CreatedAt:    timestamppb.New(session.CreatedAt),
		UpdatedAt:    timestamppb.New(session.UpdatedAt),
		GeoCity:      session.GeoCity,
		GeoCountry:   session.GeoCountry,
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
	case "2fa_setup":
		return 5 // STEP_2FA_SETUP
	case "change_password":
		return 6 // STEP_CHANGE_PASSWORD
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

type loginSecurityPolicy struct {
	IPBlacklist      []string
	IPWhitelist      []string
	MaxLoginAttempts int
	LockoutDuration  int
	SessionTimeout   int
}

func defaultLoginSecurityPolicy() loginSecurityPolicy {
	return loginSecurityPolicy{
		MaxLoginAttempts: 5,
		LockoutDuration:  30,
	}
}

func (uc *AuthUsecase) loadLoginSecurityPolicy(ctx context.Context, tenantID int64) loginSecurityPolicy {
	policy := defaultLoginSecurityPolicy()
	if uc.configurationRepo == nil || tenantID <= 0 {
		return policy
	}

	configs, err := uc.configurationRepo.FindByGroup(ctx, tenantID, ConfigurationGroupSecurity)
	if err != nil {
		return policy
	}

	values := make(map[string]string, len(configs))
	for _, cfg := range configs {
		values[cfg.Key] = effectiveConfigurationValue(cfg)
	}

	if raw, ok := values[ConfigSecurityIPBlacklist]; ok {
		policy.IPBlacklist = parseConfigArray(raw)
	}
	if raw, ok := values[ConfigSecurityIPWhitelist]; ok {
		policy.IPWhitelist = parseConfigArray(raw)
	}
	if raw, ok := values[ConfigSecurityMaxLoginAttempts]; ok {
		if n, convErr := strconv.Atoi(strings.TrimSpace(raw)); convErr == nil && n >= 0 {
			policy.MaxLoginAttempts = n
		}
	}
	if raw, ok := values[ConfigSecurityLockoutDuration]; ok {
		if n, convErr := strconv.Atoi(strings.TrimSpace(raw)); convErr == nil && n > 0 {
			policy.LockoutDuration = n
		}
	}
	if raw, ok := values[ConfigSecuritySessionTimeout]; ok {
		if n, convErr := strconv.Atoi(strings.TrimSpace(raw)); convErr == nil && n > 0 {
			policy.SessionTimeout = n
		}
	}
	return policy
}

func (uc *AuthUsecase) loadMfaTrustDays(ctx context.Context, tenantID int64) int {
	if uc.configurationRepo == nil || tenantID <= 0 {
		return 30
	}
	if cfg, err := uc.configurationRepo.FindByKey(ctx, tenantID, ConfigMfaTrustDays); err == nil && cfg != nil {
		return parseConfigInt(cfg.ConfigValue, cfg.DefaultValue)
	}
	return 30
}

// EnforceLoginIPPolicy 校验登录来源 IP 是否命中黑名单或超出白名单限制。
func (uc *AuthUsecase) EnforceLoginIPPolicy(ctx context.Context, tenantID int64, ipAddress, identity, userAgent string) error {
	return uc.enforceLoginIPPolicy(ctx, tenantID, ipAddress, identity, userAgent)
}

func (uc *AuthUsecase) enforceLoginIPPolicy(ctx context.Context, tenantID int64, ipAddress, identity, userAgent string) error {
	if strings.TrimSpace(ipAddress) == "" {
		return nil
	}
	policy := uc.loadLoginSecurityPolicy(ctx, tenantID)
	// 安全策略优先级：先校验黑名单（命中即拒），再校验白名单（白名单非空且未命中即拒）。
	if len(policy.IPBlacklist) > 0 && matchIPRules(ipAddress, policy.IPBlacklist) {
		uc.recordLoginFailure(ctx, 0, tenantID, identity, ipAddress, userAgent, "ip_blocked")
		return errors.Forbidden("IP_BLOCKED", "当前 IP 已被禁止登录")
	}
	if len(policy.IPWhitelist) > 0 && !matchIPRules(ipAddress, policy.IPWhitelist) {
		uc.recordLoginFailure(ctx, 0, tenantID, identity, ipAddress, userAgent, "ip_not_allowed")
		return errors.Forbidden("IP_NOT_ALLOWED", "当前 IP 不在允许登录的白名单内")
	}
	return nil
}

func (uc *AuthUsecase) canManageTenantSessions(ctx context.Context, claims authn.Claims, permCode string) bool {
	if claims.IsSuper {
		return true
	}
	if uc.authorizer == nil || permCode == "" {
		return false
	}
	allowed, err := uc.authorizer.Authorize(ctx, pkgAuthz.Request{
		Claims:     claims,
		Permission: permCode,
	})
	return err == nil && allowed
}

func matchIPRules(rawIP string, rules []string) bool {
	candidate := strings.TrimSpace(rawIP)
	if candidate == "" || len(rules) == 0 {
		return false
	}
	if host, _, err := net.SplitHostPort(candidate); err == nil {
		candidate = host
	}
	parsedIP := net.ParseIP(candidate)
	if parsedIP == nil {
		return false
	}
	for _, rule := range rules {
		rule = strings.TrimSpace(rule)
		if rule == "" {
			continue
		}
		if allowedIP := net.ParseIP(rule); allowedIP != nil && allowedIP.Equal(parsedIP) {
			return true
		}
		if _, network, err := net.ParseCIDR(rule); err == nil && network.Contains(parsedIP) {
			return true
		}
	}
	return false
}
