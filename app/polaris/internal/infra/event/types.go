package event

// EventType 会话事件类型定义
type EventType string

// 会话生命周期事件
const (
	// 会话创建和终止
	EventSessionCreated    EventType = "session.created"
	EventSessionTerminated EventType = "session.terminated"
	EventSessionRenewed    EventType = "session.renewed"

	// 认证事件
	EventPasswordChecked EventType = "session.password.checked"
	EventPasswordFailed  EventType = "session.password.failed"
	EventTOTPChecked     EventType = "session.totp.checked"
	EventTOTPFailed      EventType = "session.totp.failed"
	EventWebAuthNChecked EventType = "session.webauthn.checked"
	EventWebAuthNFailed  EventType = "session.webauthn.failed"
	EventSMSOTPChecked   EventType = "session.sms_otp.checked"
	EventEmailOTPChecked EventType = "session.email_otp.checked"

	// OAuth 认证事件
	EventOAuthAuthenticated EventType = "session.oauth.authenticated"

	// Token 事件
	EventTokenIssued    EventType = "session.token.issued"
	EventTokenRefreshed EventType = "session.token.refreshed"
	EventTokenRevoked   EventType = "session.token.revoked"

	// 安全事件与生命周期变更（Keycloak User Events）
	EventSuspiciousActivity    EventType = "session.suspicious"
	EventAccountLocked         EventType = "session.account.locked"
	EventAccountUnlocked       EventType = "session.account.unlocked"
	EventMFAEnabled            EventType = "session.mfa.enabled"
	EventMFADisabled           EventType = "session.mfa.disabled"
	EventBackupCodesGenerated  EventType = "session.mfa.backup_codes_generated"
	EventPasswordResetCodeSent EventType = "session.password.reset_code_sent"
	EventPasswordReset         EventType = "session.password.reset"
	EventPasswordChanged       EventType = "session.password.changed"
	EventContactsUpdated       EventType = "session.contacts.updated"
	EventOAuthBound            EventType = "session.oauth.bound"
	EventOAuthUnbound          EventType = "session.oauth.unbound"
	EventInviteAccepted        EventType = "session.invite.accepted"

	// 审计事件
	EventLoginSuccess EventType = "session.login.success"
	EventLoginFailed  EventType = "session.login.failed"
	EventLogout       EventType = "session.logout"
)

// AuthMethod 认证方式定义
type AuthMethod string

const (
	AuthMethodPassword AuthMethod = "password"
	AuthMethodTOTP     AuthMethod = "totp"
	AuthMethodWebAuthN AuthMethod = "webauthn"
	AuthMethodSMSOTP   AuthMethod = "sms_otp"
	AuthMethodEmailOTP AuthMethod = "email_otp"
	AuthMethodOAuth    AuthMethod = "oauth"
)

// RiskLevel 风险等级定义
type RiskLevel string

const (
	RiskLevelLow    RiskLevel = "low"
	RiskLevelMedium RiskLevel = "medium"
	RiskLevelHigh   RiskLevel = "high"
)

// TokenStatus 令牌状态定义
type TokenStatus string

const (
	TokenStatusActive  TokenStatus = "active"
	TokenStatusRevoked TokenStatus = "revoked"
	TokenStatusExpired TokenStatus = "expired"
)

// IsSuccessEvent 判断是否为成功事件
func IsSuccessEvent(t EventType) bool {
	switch t {
	case EventSessionCreated, EventSessionRenewed,
		EventPasswordChecked, EventTOTPChecked, EventWebAuthNChecked,
		EventSMSOTPChecked, EventEmailOTPChecked,
		EventOAuthAuthenticated,
		EventTokenIssued, EventTokenRefreshed,
		EventLoginSuccess, EventLogout,
		EventMFAEnabled, EventMFADisabled, EventBackupCodesGenerated,
		EventAccountUnlocked, EventPasswordResetCodeSent, EventPasswordReset,
		EventPasswordChanged, EventContactsUpdated, EventOAuthBound, EventOAuthUnbound,
		EventInviteAccepted:
		return true
	default:
		return false
	}
}

// IsFailureEvent 判断是否为失败事件
func IsFailureEvent(t EventType) bool {
	switch t {
	case EventPasswordFailed, EventTOTPFailed, EventWebAuthNFailed,
		EventLoginFailed, EventSuspiciousActivity, EventAccountLocked:
		return true
	default:
		return false
	}
}
