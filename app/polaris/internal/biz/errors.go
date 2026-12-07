package biz

import (
	"github.com/go-kratos/kratos/v3/errors"
)

var (
	// === 实体不存在错误 ===
	// ErrAccountNotFound error account not found.
	ErrAccountNotFound = errors.NotFound("Account", "账号不存在")

	// ErrAccountUsernameExists 用户名已存在.
	ErrAccountUsernameExists = errors.Conflict("ACCOUNT_USERNAME_EXISTS", "用户名已存在")

	// ErrOAuthAccountExists 第三方登录返回的邮箱或手机号已属于本地账号，需登录后手动绑定.
	ErrOAuthAccountExists = errors.Conflict("OAUTH_ACCOUNT_EXISTS", "该邮箱或手机号已有账号，请先用原方式登录，再在账号设置中绑定")

	// ErrDatabaseConnection error database connection failed.
	ErrDatabaseConnection = errors.ServiceUnavailable("DATABASE", "数据库连接失败")

	// === API Key 相关错误 ===
	// ErrAPIKeyNotFound API Key 不存在
	ErrAPIKeyNotFound = errors.NotFound("APIKEY_NOT_FOUND", "API 密钥不存在")

	// ErrAPIKeyExpired API Key 已过期
	ErrAPIKeyExpired = errors.Unauthorized("APIKEY_EXPIRED", "API 密钥已过期")

	// ErrAPIKeyDisabled API Key 已禁用
	ErrAPIKeyDisabled = errors.Unauthorized("APIKEY_DISABLED", "API 密钥已禁用")

	// === 认证相关错误 ===
	// ErrInvalidCredentials 无效的凭证
	ErrInvalidCredentials = errors.Unauthorized("AUTH_INVALID_CREDENTIALS", "用户名或密码错误")

	// ErrAccountLocked 账户已锁定
	ErrAccountLocked = errors.Forbidden("AUTH_ACCOUNT_LOCKED", "账号因登录失败次数过多已被锁定")

	// ErrCaptchaRequired 需要验证码
	ErrCaptchaRequired = errors.BadRequest("AUTH_CAPTCHA_REQUIRED", "请先完成验证码验证")

	// ErrCaptchaInvalid 验证码无效
	ErrCaptchaInvalid = errors.BadRequest("AUTH_CAPTCHA_INVALID", "验证码不正确或已失效")

	// ErrCaptchaExpired 验证码已过期
	ErrCaptchaExpired = errors.BadRequest("AUTH_CAPTCHA_EXPIRED", "验证码已过期")

	// ErrInvalidToken 无效的 Token
	ErrInvalidToken = errors.Unauthorized("AUTH_INVALID_TOKEN", "令牌无效")

	// ErrTokenRevoked Token 已被撤销
	ErrTokenRevoked = errors.Unauthorized("AUTH_TOKEN_REVOKED", "令牌已被撤销")

	// === 会话相关错误 ===
	// ErrSessionNotFound 会话不存在
	ErrSessionNotFound = errors.NotFound("SESSION_NOT_FOUND", "会话不存在")

	// ErrSessionExpired 会话已过期
	ErrSessionExpired = errors.Unauthorized("SESSION_EXPIRED", "会话已过期")

	// ErrSessionRevoked 会话已撤销
	ErrSessionRevoked = errors.Unauthorized("SESSION_REVOKED", "会话已被撤销")

	// === MFA 策略相关错误 ===
	// ErrPolicyNotFound 策略不存在
	ErrPolicyNotFound = errors.NotFound("MFA_POLICY_NOT_FOUND", "策略不存在")

	// === WebAuthN 相关错误 ===
	// ErrCredentialNotFound 凭证不存在
	ErrCredentialNotFound = errors.NotFound("WEBAUTHN_CREDENTIAL_NOT_FOUND", "凭据不存在")

	// ErrChallengeExpired 挑战已过期
	ErrChallengeExpired = errors.BadRequest("WEBAUTHN_CHALLENGE_EXPIRED", "验证挑战已过期")

	// ErrChallengeInvalid 挑战无效
	ErrChallengeInvalid = errors.BadRequest("WEBAUTHN_CHALLENGE_INVALID", "验证挑战无效")

	// ErrCredentialAlreadyExists 凭证已存在
	ErrCredentialAlreadyExists = errors.Conflict("WEBAUTHN_CREDENTIAL_EXISTS", "凭据已存在")
)
