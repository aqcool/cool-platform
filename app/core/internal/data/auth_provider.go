package data

import (
	"context"
	"crypto/rsa"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/conf"
	pkgkey "github.com/aqcool/cool-platform/app/core/internal/infra/key"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

// AuthProviderSet 认证相关提供者
var AuthProviderSet = wire.NewSet(
	NewBlacklist,
	NewLoginLimiter,
	NewJWTManager,
	NewAuthConfig,
	NewDBKeyVerifier,
	NewTarpit,
)

// NewBlacklist 创建 Token 黑名单
func NewBlacklist(redis *redis.Client, c *conf.Auth) *auth.Blacklist {
	if redis == nil {
		return nil
	}

	refreshExpire := 7 * 24 * time.Hour
	if c.RefreshTokenExpire > 0 {
		refreshExpire = time.Duration(c.RefreshTokenExpire) * 24 * time.Hour
	}

	return auth.NewBlacklist(redis, refreshExpire)
}

// NewLoginLimiter 创建登录失败限制器
func NewLoginLimiter(redis *redis.Client, c *conf.Auth) *auth.LoginLimiter {
	maxFails := 5
	lockDuration := 15 * time.Minute
	captchaDuration := 60 * time.Minute

	if c.MaxLoginFails > 0 {
		maxFails = int(c.MaxLoginFails)
	}
	if c.LockDuration > 0 {
		lockDuration = time.Duration(c.LockDuration) * time.Minute
	}
	if c.CaptchaDuration > 0 {
		captchaDuration = time.Duration(c.CaptchaDuration) * time.Minute
	}

	return auth.NewLoginLimiter(redis, maxFails, lockDuration, captchaDuration)
}

// NewTarpit 创建 Tarpit 延迟机制
func NewTarpit(redis *redis.Client, logger log.Logger) *auth.Tarpit {
	cfg := auth.DefaultTarpitConfig()
	return auth.NewTarpit(redis, cfg, logger)
}

// AuthConfig 认证配置
type AuthConfig struct {
	OidcIssuer string
}

// NewAuthConfig 创建认证配置
func NewAuthConfig(c *conf.Auth) *AuthConfig {
	return &AuthConfig{
		OidcIssuer: c.OidcIssuer,
	}
}

// NewJWTManager 创建 JWT 管理器（使用数据库密钥）
func NewJWTManager(keyManager *pkgkey.KeyManager, c *conf.Auth, logger log.Logger) (*auth.JWTManager, error) {
	// 从数据库获取或创建 JWT 签名密钥
	ctx := context.Background()
	key, err := keyManager.GetOrCreateActiveKey(ctx, 0, pkgkey.KeyTypeJWT)
	if err != nil {
		return nil, fmt.Errorf("failed to get JWT signing key from database: %w", err)
	}

	rsaKey, ok := key.PrivateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("JWT signing key is not RSA")
	}

	// 使用数据库密钥创建 RSAKeyManager
	km := auth.NewRSAKeyManager()
	km.SetPrivateKeyWithID(rsaKey, key.KeyID)

	// 获取配置
	accessExpire := 30 * time.Minute
	refreshExpire := 7 * 24 * time.Hour
	if c.AccessTokenExpire > 0 {
		accessExpire = time.Duration(c.AccessTokenExpire) * time.Minute
	}
	if c.RefreshTokenExpire > 0 {
		refreshExpire = time.Duration(c.RefreshTokenExpire) * 24 * time.Hour
	}

	audience := c.Audience
	if len(audience) == 0 {
		audience = []string{"kratos-api"}
	}

	manager := auth.NewJWTManager(km, accessExpire, refreshExpire, audience)

	// 设置全局 JWT 管理器
	auth.SetJWTManager(manager)

	log.NewHelper(logger).Infof("JWT manager initialized with database key (kid=%s)", key.KeyID)

	return manager, nil
}

// DBKeyVerifierImpl 数据库密钥验证器实现
type DBKeyVerifierImpl struct {
	keyManager *pkgkey.KeyManager
}

// NewDBKeyVerifier 创建数据库密钥验证器
func NewDBKeyVerifier(keyManager *pkgkey.KeyManager) *DBKeyVerifierImpl {
	return &DBKeyVerifierImpl{keyManager: keyManager}
}

// GetPublicKeyByKid 根据 kid 获取公钥
func (v *DBKeyVerifierImpl) GetPublicKeyByKid(ctx context.Context, kid string) (interface{}, error) {
	key, err := v.keyManager.GetKeyByKeyID(ctx, kid)
	if err != nil {
		return nil, err
	}
	return key.PublicKey, nil
}