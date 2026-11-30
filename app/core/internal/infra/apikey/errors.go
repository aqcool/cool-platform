package apikey

import (
	"github.com/go-kratos/kratos/v2/errors"
)

var (
	// ErrInvalidKeyFormat API Key 格式无效
	ErrInvalidKeyFormat = errors.BadRequest("APIKEY_INVALID_FORMAT", "invalid API key format")
	
	// ErrKeyNotFound API Key 不存在
	ErrKeyNotFound = errors.NotFound("APIKEY_NOT_FOUND", "API key not found")
	
	// ErrKeyExpired API Key 已过期
	ErrKeyExpired = errors.Unauthorized("APIKEY_EXPIRED", "API key has expired")
	
	// ErrKeyDisabled API Key 已禁用
	ErrKeyDisabled = errors.Unauthorized("APIKEY_DISABLED", "API key is disabled")
	
	// ErrInvalidSecret Secret 无效
	ErrInvalidSecret = errors.Unauthorized("APIKEY_INVALID_SECRET", "invalid secret")
	
	// ErrInvalidSignature 签名无效
	ErrInvalidSignature = errors.Unauthorized("APIKEY_INVALID_SIGNATURE", "invalid signature")
	
	// ErrSignatureExpired 签名时间戳过期
	ErrSignatureExpired = errors.Unauthorized("APIKEY_SIGNATURE_EXPIRED", "signature timestamp expired")
	
	// ErrIPNotAllowed IP 不在白名单中
	ErrIPNotAllowed = errors.Forbidden("APIKEY_IP_NOT_ALLOWED", "IP address not allowed")
	
	// ErrOriginNotAllowed 来源不在白名单中
	ErrOriginNotAllowed = errors.Forbidden("APIKEY_ORIGIN_NOT_ALLOWED", "origin not allowed")
	
	// ErrScopeNotAllowed Scope 权限不足
	ErrScopeNotAllowed = errors.Forbidden("APIKEY_SCOPE_NOT_ALLOWED", "scope not allowed")
	
	// ErrRateLimitExceeded 速率限制超限
	ErrRateLimitExceeded = errors.New(429, "APIKEY_RATE_LIMIT", "rate limit exceeded")
	
	// ErrTenantMismatch 租户不匹配
	ErrTenantMismatch = errors.Forbidden("APIKEY_TENANT_MISMATCH", "tenant mismatch")
)