package apikey

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	// KeyPrefix API Key 前缀
	KeyPrefix = "ak_"
	
	// SecretPrefix Secret 前缀
	SecretPrefix = "sk_"
	
	// KeyLength Key 随机部分长度
	KeyLength = 32
	
	// SecretLength Secret 随机部分长度
	SecretLength = 64
	
	// BcryptCost bcrypt 哈希成本
	BcryptCost = 12
)

// Manager API Key 管理器
type Manager struct{}

// NewManager 创建 API Key 管理器
func NewManager() *Manager {
	return &Manager{}
}

// GenerateKey 生成 API Key
// 格式：ak_{32位随机字符串}
func (m *Manager) GenerateKey() (string, error) {
	randomBytes := make([]byte, KeyLength)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}
	
	key := KeyPrefix + base64.URLEncoding.EncodeToString(randomBytes)
	// 移除可能的 padding
	key = strings.TrimRight(key, "=")
	
	return key, nil
}

// GenerateSecret 生成 Secret
// 格式：sk_{64位随机字符串}
// 返回明文 Secret，存储时应使用 HashSecret() 哈希
func (m *Manager) GenerateSecret() (string, error) {
	randomBytes := make([]byte, SecretLength)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}
	
	secret := SecretPrefix + base64.URLEncoding.EncodeToString(randomBytes)
	secret = strings.TrimRight(secret, "=")
	
	return secret, nil
}

// HashSecret 使用 bcrypt 哈希 Secret
func (m *Manager) HashSecret(secret string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(secret), BcryptCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash secret: %w", err)
	}
	return string(hash), nil
}

// ValidateKey 验证 API Key 格式
func (m *Manager) ValidateKey(key string) bool {
	if !strings.HasPrefix(key, KeyPrefix) {
		return false
	}
	
	randomPart := strings.TrimPrefix(key, KeyPrefix)
	// 检查长度（base64 编码后的 32 字节约为 43-44 字符）
	if len(randomPart) < 40 || len(randomPart) > 50 {
		return false
	}
	
	return true
}

// ValidateSecret 验证 Secret 格式
func (m *Manager) ValidateSecret(secret string) bool {
	if !strings.HasPrefix(secret, SecretPrefix) {
		return false
	}
	
	randomPart := strings.TrimPrefix(secret, SecretPrefix)
	// 检查长度（base64 编码后的 64 字节约为 86-88 字符）
	if len(randomPart) < 80 || len(randomPart) > 100 {
		return false
	}
	
	return true
}

// VerifySecret 验证 Secret 是否匹配哈希
func (m *Manager) VerifySecret(secret, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(secret))
	return err == nil
}

// GenerateKeyPair 生成 Key 和 Secret 对
// 返回：key（明文）、secret（明文）、secretHash（哈希）
func (m *Manager) GenerateKeyPair() (key, secret, secretHash string, err error) {
	key, err = m.GenerateKey()
	if err != nil {
		return "", "", "", err
	}
	
	secret, err = m.GenerateSecret()
	if err != nil {
		return "", "", "", err
	}
	
	secretHash, err = m.HashSecret(secret)
	if err != nil {
		return "", "", "", err
	}
	
	return key, secret, secretHash, nil
}

// IsExpired 检查 API Key 是否过期
func (m *Manager) IsExpired(expiresAt *time.Time) bool {
	if expiresAt == nil {
		return false
	}
	return time.Now().After(*expiresAt)
}

// IsEnabled 检查 API Key 是否启用
func (m *Manager) IsEnabled(status int) bool {
	return status == 1
}