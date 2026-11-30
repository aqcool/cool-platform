package apikey

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
)

const (
	// DefaultRateLimit 默认速率限制（次/分钟）
	DefaultRateLimit = 100
	
	// RateLimitWindow 速率限制窗口（1分钟）
	RateLimitWindow = 60 * time.Second
	
	// RateLimitKeyPrefix Redis key 前缀
	RateLimitKeyPrefix = "apikey:ratelimit:"
)

// Validator API Key 验证器
type Validator struct {
	manager *Manager
	signer  *Signer
	redis   *redis.Client
	logger  *log.Helper
}

// NewValidator 创建验证器
func NewValidator(manager *Manager, signer *Signer, redis *redis.Client, logger log.Logger) *Validator {
	return &Validator{
		manager: manager,
		signer:  signer,
		redis:   redis,
		logger:  log.NewHelper(logger),
	}
}

// APIKeyInfo API Key 信息（从数据库加载）
type APIKeyInfo struct {
	KeyID          int64   // API Key ID（用于记录使用）
	Key            string
	SecretHash     string
	TenantID       int64
	Scopes         []string
	RateLimit      int
	AllowedIPs     []string
	AllowedOrigins []string
	ExpiresAt      *time.Time
	Status         int
}

// ValidateRequest 验证请求
// 返回验证通过的 API Key 信息
// 注意: 此方法需要调用者先从数据库加载 API Key 信息
// 推荐使用中间件中的 LoadByKey + ValidateKeyInfo 流程
func (v *Validator) ValidateRequest(ctx context.Context, key, secretOrSignature, method, path string, clientIP, origin string, body []byte, requiredScope string) (*APIKeyInfo, error) {
	// 1. 验证 Key 格式
	if !v.manager.ValidateKey(key) {
		return nil, ErrInvalidKeyFormat
	}

	// 2. 此方法需要外部调用 repo.LoadByKey() 获取 info
	// 返回错误提示调用者使用正确的流程
	return nil, errors.New(500, "IMPLEMENTATION_ERROR", "ValidateRequest requires pre-loaded APIKeyInfo. Use middleware.LoadByKey + validator.ValidateKeyInfo instead")
}

// ValidateKeyInfo 验证 API Key 信息
func (v *Validator) ValidateKeyInfo(ctx context.Context, info *APIKeyInfo, secretOrSignature, method, path string, clientIP, origin string, body []byte, requiredScope string) error {
	// 1. 验证状态
	if !v.manager.IsEnabled(info.Status) {
		return ErrKeyDisabled
	}
	
	// 2. 验证过期时间
	if v.manager.IsExpired(info.ExpiresAt) {
		return ErrKeyExpired
	}
	
	// 3. 验证 Secret 或签名
	if strings.HasPrefix(secretOrSignature, SignatureVersion+":") {
		// 签名验证模式 - 需要明文 Secret 来验证签名
		// 此处返回错误提示需要 Secret，实际签名验证在 VerifySignatureWithSecret 方法中
		return fmt.Errorf("signature verification requires plaintext secret")
	} else {
		// Secret 直接验证模式
		if !v.manager.VerifySecret(secretOrSignature, info.SecretHash) {
			return ErrInvalidSecret
		}
	}
	
	// 4. 验证 IP 白名单
	if len(info.AllowedIPs) > 0 {
		if !v.isIPAllowed(clientIP, info.AllowedIPs) {
			return ErrIPNotAllowed
		}
	}
	
	// 5. 验证来源白名单
	if len(info.AllowedOrigins) > 0 {
		if !v.isOriginAllowed(origin, info.AllowedOrigins) {
			return ErrOriginNotAllowed
		}
	}
	
	// 6. 验证 Scope 权限
	if requiredScope != "" && len(info.Scopes) > 0 {
		if !v.hasScope(info.Scopes, requiredScope) {
			return ErrScopeNotAllowed
		}
	}
	
	// 7. 检查速率限制
	if err := v.checkRateLimit(ctx, info.Key, info.RateLimit); err != nil {
		return err
	}
	
	return nil
}

// VerifySignatureWithSecret 使用明文 Secret 验证签名
func (v *Validator) VerifySignatureWithSecret(secret, signature, method, path string, body []byte) error {
	bodyHash := v.signer.GenerateBodyHash(body)
	return v.signer.VerifySignature(secret, method, path, bodyHash, signature)
}

// isIPAllowed 检查 IP 是否在白名单中
func (v *Validator) isIPAllowed(clientIP string, allowedIPs []string) bool {
	clientIPAddr := net.ParseIP(clientIP)
	if clientIPAddr == nil {
		return false
	}
	
	for _, allowed := range allowedIPs {
		// 支持 CIDR 格式（如 192.168.1.0/24）
		if strings.Contains(allowed, "/") {
			_, ipNet, err := net.ParseCIDR(allowed)
			if err != nil {
				continue
			}
			if ipNet.Contains(clientIPAddr) {
				return true
			}
		} else {
			// 单个 IP
			if allowed == clientIP {
				return true
			}
		}
	}
	
	return false
}

// isOriginAllowed 检查来源是否在白名单中
func (v *Validator) isOriginAllowed(origin string, allowedOrigins []string) bool {
	if origin == "" {
		return true // 无来源信息时允许
	}
	
	for _, allowed := range allowedOrigins {
		// 支持通配符（如 *.example.com）
		if strings.HasPrefix(allowed, "*.") {
			domain := strings.TrimPrefix(allowed, "*.")
			if strings.HasSuffix(origin, domain) || origin == domain {
				return true
			}
		} else {
			if allowed == origin {
				return true
			}
		}
	}
	
	return false
}

// hasScope 检查是否拥有指定 Scope
func (v *Validator) hasScope(scopes []string, requiredScope string) bool {
	for _, scope := range scopes {
		if scope == requiredScope {
			return true
		}
		// 支持通配 Scope（如 user:* 包含 user:read）
		if strings.HasSuffix(scope, ":*") {
			prefix := strings.TrimSuffix(scope, "*")
			if strings.HasPrefix(requiredScope, prefix) {
				return true
			}
		}
	}
	return false
}

// checkRateLimit 检查速率限制
func (v *Validator) checkRateLimit(ctx context.Context, key string, limit int) error {
	if limit <= 0 {
		limit = DefaultRateLimit
	}
	
	redisKey := RateLimitKeyPrefix + key
	
	// 使用 Redis INCR 计数
	count, err := v.redis.Incr(ctx, redisKey).Result()
	if err != nil {
		v.logger.Warnf("failed to increment rate limit counter: %v", err)
		return nil // Redis 错误时不阻止请求
	}
	
	// 第一次请求时设置过期时间
	if count == 1 {
		v.redis.Expire(ctx, redisKey, RateLimitWindow)
	}
	
	// 超过限制
	if count > int64(limit) {
		v.logger.Warnf("rate limit exceeded for key %s: count=%d, limit=%d", key, count, limit)
		return ErrRateLimitExceeded
	}
	
	return nil
}

// ResetRateLimit 重置速率限制计数
func (v *Validator) ResetRateLimit(ctx context.Context, key string) error {
	redisKey := RateLimitKeyPrefix + key
	return v.redis.Del(ctx, redisKey).Err()
}

// GetRateLimitCount 获取当前速率限制计数
func (v *Validator) GetRateLimitCount(ctx context.Context, key string) (int64, error) {
	redisKey := RateLimitKeyPrefix + key
	return v.redis.Get(ctx, redisKey).Int64()
}