package biz

import "github.com/go-kratos/kratos/v2/errors"

var (
	// === 实体不存在错误 ===
	// ErrAccountNotFound error account not found.
	ErrAccountNotFound = errors.NotFound("Account", "account not found")
	// ErrRoleNotFound error role not found.
	ErrRoleNotFound = errors.NotFound("Role", "role not found")
	// ErrMenuNotFound error menu not found.
	ErrMenuNotFound = errors.NotFound("Menu", "menu not found")
	// ErrDeptNotFound error department not found.
	ErrDeptNotFound = errors.NotFound("Dept", "department not found")
	// ErrPostNotFound error post not found.
	ErrPostNotFound = errors.NotFound("Post", "post not found")
	// ErrConfigurationNotFound error configuration not found.
	ErrConfigurationNotFound = errors.NotFound("Configuration", "configuration not found")
	// ErrDictTypeNotFound error dictionary type not found.
	ErrDictTypeNotFound = errors.NotFound("DictType", "dictionary type not found")
	// ErrDictDataNotFound error dictionary data not found.
	ErrDictDataNotFound = errors.NotFound("DictData", "dictionary data not found")
	// ErrBlacklistNotFound error blacklist not found.
	ErrBlacklistNotFound = errors.NotFound("Blacklist", "blacklist entry not found")
	// ErrDatabaseConnection error database connection failed.
	ErrDatabaseConnection = errors.ServiceUnavailable("DATABASE", "database connection failed")

	// === 认证相关错误 ===
	// ErrInvalidCredentials 无效的凭证
	ErrInvalidCredentials = errors.Unauthorized("AUTH_INVALID_CREDENTIALS", "invalid username or password")
	// ErrAccountLocked 账户已锁定
	ErrAccountLocked = errors.Forbidden("AUTH_ACCOUNT_LOCKED", "account is locked due to too many failed login attempts")
	// ErrCaptchaRequired 需要验证码
	ErrCaptchaRequired = errors.BadRequest("AUTH_CAPTCHA_REQUIRED", "captcha verification required")
	// ErrCaptchaInvalid 验证码无效
	ErrCaptchaInvalid = errors.BadRequest("AUTH_CAPTCHA_INVALID", "invalid captcha")
	// ErrCaptchaExpired 验证码已过期
	ErrCaptchaExpired = errors.BadRequest("AUTH_CAPTCHA_EXPIRED", "captcha has expired")
	// ErrInvalidToken 无效的 Token
	ErrInvalidToken = errors.Unauthorized("AUTH_INVALID_TOKEN", "invalid token")
	// ErrTokenRevoked Token 已被撤销
	ErrTokenRevoked = errors.Unauthorized("AUTH_TOKEN_REVOKED", "token has been revoked")

	// === 会话相关错误 ===
	// ErrSessionNotFound 会话不存在
	ErrSessionNotFound = errors.NotFound("SESSION_NOT_FOUND", "session not found")
	// ErrSessionExpired 会话已过期
	ErrSessionExpired = errors.Unauthorized("SESSION_EXPIRED", "session has expired")
	// ErrSessionRevoked 会话已撤销
	ErrSessionRevoked = errors.Unauthorized("SESSION_REVOKED", "session has been revoked")

	// === API Key 相关错误 ===
	// ErrAPIKeyNotFound API Key 不存在
	ErrAPIKeyNotFound = errors.NotFound("APIKEY_NOT_FOUND", "api key not found")
	// ErrAPIKeyExpired API Key 已过期
	ErrAPIKeyExpired = errors.Unauthorized("APIKEY_EXPIRED", "api key has expired")
	// ErrAPIKeyDisabled API Key 已禁用
	ErrAPIKeyDisabled = errors.Unauthorized("APIKEY_DISABLED", "api key is disabled")

	// === MFA 策略相关错误 ===
	// ErrPolicyNotFound 策略不存在
	ErrPolicyNotFound = errors.NotFound("MFA_POLICY_NOT_FOUND", "policy not found")

	// === WebAuthN 相关错误 ===
	// ErrCredentialNotFound 凭证不存在
	ErrCredentialNotFound = errors.NotFound("WEBAUTHN_CREDENTIAL_NOT_FOUND", "credential not found")
	// ErrChallengeExpired 挑战已过期
	ErrChallengeExpired = errors.BadRequest("WEBAUTHN_CHALLENGE_EXPIRED", "challenge has expired")
	// ErrChallengeInvalid 挑战无效
	ErrChallengeInvalid = errors.BadRequest("WEBAUTHN_CHALLENGE_INVALID", "invalid challenge")
	// ErrCredentialAlreadyExists 凭证已存在
	ErrCredentialAlreadyExists = errors.Conflict("WEBAUTHN_CREDENTIAL_EXISTS", "credential already exists")

	// === Permission 相关错误 ===
	// ErrPermissionNotFound permission not found.
	ErrPermissionNotFound = errors.NotFound("PERMISSION", "permission not found")
	// ErrPermissionGroupNotFound permission group not found.
	ErrPermissionGroupNotFound = errors.NotFound("PERMISSION_GROUP", "permission group not found")

	// === Configuration 相关错误 ===
	// ErrInvalidConfigurationGroup error invalid configuration group.
	ErrInvalidConfigurationGroup = errors.BadRequest("ConfigurationGroup", "invalid configuration group")
)