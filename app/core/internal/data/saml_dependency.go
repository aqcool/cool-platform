package data

import (
	"fmt"
	"os"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/conf"
	"github.com/aqcool/cool-platform/app/core/internal/infra/saml"
	"github.com/redis/go-redis/v9"
)

// NewSAMLService 创建 SAML 服务
// 如果 SAML 配置为 nil，返回一个空的 SAML 服务（SAML 功能将不可用）。
// Redis 是 SAML 安全功能的必需依赖（防重放攻击），不可用时拒绝启动。
func NewSAMLService(c *conf.SAML, redisClient *redis.Client) (*saml.SAMLService, error) {
	if c == nil {
		// 返回一个空的 SAML 服务，SAML 功能将不可用
		return saml.NewSAMLService(nil, nil, nil), nil
	}

	// SAML 安全功能依赖 Redis（防重放攻击），必须可用
	if redisClient == nil {
		return nil, fmt.Errorf("redis client is required for SAML security features (replay protection)")
	}

	// 加载 SP 证书
	certificate, err := loadFileContent(c.Sp.CertificatePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load SP certificate: %w", err)
	}

	// 加载 SP 私钥
	privateKey, err := loadFileContent(c.Sp.PrivateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load SP private key: %w", err)
	}

	// 获取会话有效期
	sessionLifetime := saml.DefaultSessionLifetime // 默认 8 小时
	if c.Session != nil && c.Session.Lifetime > 0 {
		sessionLifetime = time.Duration(c.Session.Lifetime) * time.Second
	}

	// 创建 SP 配置
	spConfig := saml.SPConfig{
		EntityID:        c.Sp.EntityId,
		ACSURL:          c.Sp.AcsUrl,
		SLSURL:          c.Sp.SlsUrl,
		MetadataURL:     c.Sp.MetadataUrl,
		Certificate:     certificate,
		PrivateKey:      privateKey,
		SessionLifetime: sessionLifetime,
	}

	// 创建空的 ServiceProvider（后续根据 Provider 配置动态创建）
	// 这里使用空的 IdPConfig，实际使用时会根据数据库中的 Provider 动态创建
	provider, err := saml.NewSAMLServiceProvider(spConfig, saml.IdPConfig{})
	if err != nil {
		return nil, fmt.Errorf("failed to create SAML service provider: %w", err)
	}

	// 创建 Session 存储
	sessionStore := saml.NewRedisSessionStore(redisClient, sessionLifetime)

	// 创建 Response ID 存储（防重放攻击）
	responseIDStore := saml.NewRedisResponseIDStore(redisClient)

	return saml.NewSAMLService(provider, sessionStore, responseIDStore), nil
}

// loadFileContent 加载文件内容
func loadFileContent(path string) (string, error) {
	if path == "" {
		return "", nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
