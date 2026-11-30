package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	// TokenTypeAccess 表示访问令牌
	TokenTypeAccess = "access"
	// TokenTypeRefresh 表示刷新令牌
	TokenTypeRefresh = "refresh"
	// TokenTypeClient 表示客户端凭证令牌
	TokenTypeClient = "client"
)

// TokenPair 包含访问令牌和刷新令牌
type TokenPair struct {
	AccessToken  string
	RefreshToken string
	AccessJTI    string
	RefreshJTI   string
	ExpiresAt    time.Time
}

// TokenClaims 扩展的 JWT Claims
type TokenClaims struct {
	UserID   int64  `json:"uid"`
	TenantID int64  `json:"tid"`
	Access   Access `json:"acc"`
	JTI      string `json:"jti"`           // Token 唯一标识
	Type     string `json:"typ"`           // "access", "refresh" 或 "client"
	Scope    string `json:"scp,omitempty"` // OAuth scope（可选）
	ClientID string `json:"cid,omitempty"` // OAuth client_id（可选，客户端凭证模式）
	jwt.RegisteredClaims
}

// Auth converts token claims into the auth context payload used by services.
func (c *TokenClaims) Auth() *Auth {
	if c == nil {
		return nil
	}
	return &Auth{
		UserID:           c.UserID,
		TenantID:         c.TenantID,
		Access:           c.Access,
		JTI:              c.JTI,
		Type:             c.Type,
		Scope:            c.Scope,
		ClientID:         c.ClientID,
		RegisteredClaims: c.RegisteredClaims,
	}
}

// RSAKeyManager RSA 密钥对管理器
type RSAKeyManager struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey // 公钥可单独设置
	keyID      string
	mu         sync.RWMutex
}

// NewRSAKeyManager 创建 RSA 密钥管理器
func NewRSAKeyManager() *RSAKeyManager {
	return &RSAKeyManager{}
}

// NewRSAKeyManagerWithPublicKey 创建仅包含公钥的 RSA 密钥管理器（用于验证）
func NewRSAKeyManagerWithPublicKey(publicKey *rsa.PublicKey) *RSAKeyManager {
	return &RSAKeyManager{
		publicKey: publicKey,
		keyID:     uuid.NewString(),
	}
}

// SetPrivateKeyWithID 设置私钥和 KeyID（用于数据库密钥）
func (km *RSAKeyManager) SetPrivateKeyWithID(privateKey *rsa.PrivateKey, keyID string) {
	km.mu.Lock()
	km.privateKey = privateKey
	km.keyID = keyID
	km.mu.Unlock()
}

// GenerateKeyPair 生成 RSA 密钥对（2048 位）
func (km *RSAKeyManager) GenerateKeyPair() error {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("failed to generate RSA key pair: %w", err)
	}

	km.mu.Lock()
	km.privateKey = privateKey
	km.keyID = uuid.NewString()
	km.mu.Unlock()

	return nil
}

// LoadKeyPairFromFile 从文件加载 RSA 密钥对
func (km *RSAKeyManager) LoadKeyPairFromFile(privateKeyPath string) error {
	data, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return fmt.Errorf("failed to read private key file: %w", err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return fmt.Errorf("invalid PEM data")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		// 尝试 PKCS8 格式
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return fmt.Errorf("failed to parse private key: %w", err)
		}
		var ok bool
		privateKey, ok = key.(*rsa.PrivateKey)
		if !ok {
			return fmt.Errorf("not an RSA private key")
		}
	}

	km.mu.Lock()
	km.privateKey = privateKey
	km.keyID = uuid.NewString()
	km.mu.Unlock()

	return nil
}

// LoadPublicKeyFromFile 从文件加载公钥（用于验证）
func (km *RSAKeyManager) LoadPublicKeyFromFile(publicKeyPath string) error {
	data, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return fmt.Errorf("failed to read public key file: %w", err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return fmt.Errorf("invalid PEM data")
	}

	// 尝试解析为 PKIX 公钥
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("failed to parse public key: %w", err)
	}

	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("not an RSA public key")
	}

	km.mu.Lock()
	km.publicKey = rsaPub
	km.keyID = uuid.NewString()
	km.mu.Unlock()

	return nil
}

// SaveKeyPairToFile 保存 RSA 密钥对到文件
func (km *RSAKeyManager) SaveKeyPairToFile(privateKeyPath string) error {
	km.mu.RLock()
	defer km.mu.RUnlock()

	if km.privateKey == nil {
		return fmt.Errorf("no private key to save")
	}

	// 确保目录存在
	dir := filepath.Dir(privateKeyPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// 编码为 PEM 格式
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(km.privateKey),
	})

	// 写入文件（权限 0600，仅 owner 可读写）
	if err := os.WriteFile(privateKeyPath, privateKeyPEM, 0600); err != nil {
		return fmt.Errorf("failed to write private key file: %w", err)
	}

	return nil
}

// SavePublicKeyToFile writes the public key as PKIX PEM.
func (km *RSAKeyManager) SavePublicKeyToFile(publicKeyPath string) error {
	km.mu.RLock()
	defer km.mu.RUnlock()

	var publicKey *rsa.PublicKey
	if km.publicKey != nil {
		publicKey = km.publicKey
	} else if km.privateKey != nil {
		publicKey = &km.privateKey.PublicKey
	}
	if publicKey == nil {
		return fmt.Errorf("no public key to save")
	}

	dir := filepath.Dir(publicKeyPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	publicBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return fmt.Errorf("failed to marshal public key: %w", err)
	}
	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicBytes,
	})
	if err := os.WriteFile(publicKeyPath, publicKeyPEM, 0644); err != nil {
		return fmt.Errorf("failed to write public key file: %w", err)
	}
	return nil
}

// GetPrivateKey 获取私钥
func (km *RSAKeyManager) GetPrivateKey() *rsa.PrivateKey {
	km.mu.RLock()
	defer km.mu.RUnlock()
	return km.privateKey
}

// GetPublicKey 获取公钥
func (km *RSAKeyManager) GetPublicKey() *rsa.PublicKey {
	km.mu.RLock()
	defer km.mu.RUnlock()
	// 优先返回设置的公钥
	if km.publicKey != nil {
		return km.publicKey
	}
	if km.privateKey == nil {
		return nil
	}
	return &km.privateKey.PublicKey
}

// GetKeyID 获取密钥 ID
func (km *RSAKeyManager) GetKeyID() string {
	km.mu.RLock()
	defer km.mu.RUnlock()
	return km.keyID
}

// JWTManager JWT 管理器（使用 RS256 非对称签名）
type JWTManager struct {
	keyManager         *RSAKeyManager
	accessTokenExpire  time.Duration
	refreshTokenExpire time.Duration
	issuer             string
	audience           []string
}

// NewJWTManager 创建 JWT 管理器（使用 RSA 密钥）
func NewJWTManager(keyManager *RSAKeyManager, accessExpire, refreshExpire time.Duration, audience []string) *JWTManager {
	// 默认 audience
	if len(audience) == 0 {
		audience = []string{"kratos-api"}
	}
	return &JWTManager{
		keyManager:         keyManager,
		accessTokenExpire:  accessExpire,
		refreshTokenExpire: refreshExpire,
		issuer:             "kratos",
		audience:           audience,
	}
}

// NewJWTManagerWithKeyPath 从密钥文件路径创建 JWT 管理器
func NewJWTManagerWithKeyPath(keyPath string, accessExpire, refreshExpire time.Duration, audience []string) (*JWTManager, error) {
	keyManager := NewRSAKeyManager()

	// 尝试加载现有密钥
	if _, err := os.Stat(keyPath); err == nil {
		if err := keyManager.LoadKeyPairFromFile(keyPath); err != nil {
			// 加载失败，生成新密钥
			if err := keyManager.GenerateKeyPair(); err != nil {
				return nil, fmt.Errorf("failed to generate key pair: %w", err)
			}
			// 保存新密钥
			if err := keyManager.SaveKeyPairToFile(keyPath); err != nil {
				return nil, fmt.Errorf("failed to save key pair: %w", err)
			}
		}
	} else {
		// 密钥文件不存在，生成新密钥
		if err := keyManager.GenerateKeyPair(); err != nil {
			return nil, fmt.Errorf("failed to generate key pair: %w", err)
		}
		// 保存密钥
		if err := keyManager.SaveKeyPairToFile(keyPath); err != nil {
			return nil, fmt.Errorf("failed to save key pair: %w", err)
		}
	}

	return NewJWTManager(keyManager, accessExpire, refreshExpire, audience), nil
}

// NewJWTManagerWithKeyPaths creates a signing manager from a private key path
// and keeps the configured public key path synchronized for verifiers.
func NewJWTManagerWithKeyPaths(privateKeyPath, publicKeyPath string, accessExpire, refreshExpire time.Duration, audience []string) (*JWTManager, error) {
	if strings.TrimSpace(privateKeyPath) == "" {
		return nil, fmt.Errorf("jwt private key path is empty")
	}
	manager, err := NewJWTManagerWithKeyPath(privateKeyPath, accessExpire, refreshExpire, audience)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(publicKeyPath) != "" {
		if err := manager.keyManager.SavePublicKeyToFile(publicKeyPath); err != nil {
			return nil, fmt.Errorf("failed to save jwt public key: %w", err)
		}
	}
	return manager, nil
}

// GenerateTokenPair 生成访问令牌和刷新令牌对
func (m *JWTManager) GenerateTokenPair(userID, tenantID int64, access Access) (*TokenPair, error) {
	privateKey := m.keyManager.GetPrivateKey()
	if privateKey == nil {
		return nil, fmt.Errorf("no private key available")
	}

	now := time.Now()
	keyID := m.keyManager.GetKeyID()

	// 生成访问令牌
	accessJTI := uuid.NewString()
	accessExpiresAt := now.Add(m.accessTokenExpire)
	accessClaims := TokenClaims{
		UserID:   userID,
		TenantID: tenantID,
		Access:   access,
		JTI:      accessJTI,
		Type:     TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        accessJTI,
			Issuer:    m.issuer,
			Subject:   "user",
			Audience:  m.audience,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(accessExpiresAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, accessClaims)
	token.Header["kid"] = keyID // 添加 key ID 到 header
	accessToken, err := token.SignedString(privateKey)
	if err != nil {
		return nil, err
	}

	// 生成刷新令牌
	refreshJTI := uuid.NewString()
	refreshExpiresAt := now.Add(m.refreshTokenExpire)
	refreshClaims := TokenClaims{
		UserID:   userID,
		TenantID: tenantID,
		Access:   access,
		JTI:      refreshJTI,
		Type:     TokenTypeRefresh,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        refreshJTI,
			Issuer:    m.issuer,
			Subject:   "user",
			Audience:  m.audience,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(refreshExpiresAt),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodRS256, refreshClaims)
	refreshToken.Header["kid"] = keyID
	refreshTokenStr, err := refreshToken.SignedString(privateKey)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenStr,
		AccessJTI:    accessJTI,
		RefreshJTI:   refreshJTI,
		ExpiresAt:    accessExpiresAt,
	}, nil
}

// GenerateTokenPairWithOAuth 生成带 OAuth 信息的访问令牌和刷新令牌对
// accessExpire 和 refreshExpire 参数允许使用客户端配置的有效期
func (m *JWTManager) GenerateTokenPairWithOAuth(userID, tenantID int64, access Access, scope, clientID string, accessExpire, refreshExpire time.Duration) (*TokenPair, error) {
	privateKey := m.keyManager.GetPrivateKey()
	if privateKey == nil {
		return nil, fmt.Errorf("no private key available")
	}

	// 使用传入的有效期，如果为零则使用默认配置
	if accessExpire <= 0 {
		accessExpire = m.accessTokenExpire
	}
	if refreshExpire <= 0 {
		refreshExpire = m.refreshTokenExpire
	}

	now := time.Now()
	keyID := m.keyManager.GetKeyID()

	// 生成访问令牌
	accessJTI := uuid.NewString()
	accessExpiresAt := now.Add(accessExpire)
	accessClaims := TokenClaims{
		UserID:   userID,
		TenantID: tenantID,
		Access:   access,
		JTI:      accessJTI,
		Type:     TokenTypeAccess,
		Scope:    scope,
		ClientID: clientID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        accessJTI,
			Issuer:    m.issuer,
			Subject:   "user",
			Audience:  m.audience,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(accessExpiresAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, accessClaims)
	token.Header["kid"] = keyID
	accessToken, err := token.SignedString(privateKey)
	if err != nil {
		return nil, err
	}

	// 生成刷新令牌
	refreshJTI := uuid.NewString()
	refreshExpiresAt := now.Add(refreshExpire)
	refreshClaims := TokenClaims{
		UserID:   userID,
		TenantID: tenantID,
		Access:   access,
		JTI:      refreshJTI,
		Type:     TokenTypeRefresh,
		Scope:    scope,
		ClientID: clientID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        refreshJTI,
			Issuer:    m.issuer,
			Subject:   "user",
			Audience:  m.audience,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(refreshExpiresAt),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodRS256, refreshClaims)
	refreshToken.Header["kid"] = keyID
	refreshTokenStr, err := refreshToken.SignedString(privateKey)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenStr,
		AccessJTI:    accessJTI,
		RefreshJTI:   refreshJTI,
		ExpiresAt:    accessExpiresAt,
	}, nil
}

// GenerateClientToken 生成客户端凭证令牌（无刷新令牌）
func (m *JWTManager) GenerateClientToken(clientID string, tenantID int64, scope string) (*TokenPair, error) {
	privateKey := m.keyManager.GetPrivateKey()
	if privateKey == nil {
		return nil, fmt.Errorf("no private key available")
	}

	now := time.Now()
	keyID := m.keyManager.GetKeyID()

	// 生成访问令牌
	accessJTI := uuid.NewString()
	accessExpiresAt := now.Add(m.accessTokenExpire)
	accessClaims := TokenClaims{
		UserID:   0, // 客户端凭证无用户
		TenantID: tenantID,
		Access:   "client",
		JTI:      accessJTI,
		Type:     TokenTypeClient,
		Scope:    scope,
		ClientID: clientID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        accessJTI,
			Issuer:    m.issuer,
			Subject:   clientID,
			Audience:  m.audience,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(accessExpiresAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, accessClaims)
	token.Header["kid"] = keyID
	accessToken, err := token.SignedString(privateKey)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken: accessToken,
		AccessJTI:   accessJTI,
		ExpiresAt:   accessExpiresAt,
	}, nil
}

// ParseToken 解析并验证令牌
func (m *JWTManager) ParseToken(tokenString string) (*TokenClaims, error) {
	publicKey := m.keyManager.GetPublicKey()
	if publicKey == nil {
		return nil, fmt.Errorf("no public key available")
	}

	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名算法
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return publicKey, nil
	})
	if err != nil {
		return nil, parseJWTError(err)
	}

	if !token.Valid {
		return nil, ErrUnauthorized
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok {
		return nil, ErrUnauthorized
	}

	return claims, nil
}

// ParseAccessToken 解析访问令牌
func (m *JWTManager) ParseAccessToken(tokenString string) (*TokenClaims, error) {
	claims, err := m.ParseToken(tokenString)
	if err != nil {
		return nil, err
	}

	if claims.Type != TokenTypeAccess {
		return nil, ErrUnauthorized
	}

	return claims, nil
}

// ParseRefreshToken 解析刷新令牌
func (m *JWTManager) ParseRefreshToken(tokenString string) (*TokenClaims, error) {
	claims, err := m.ParseToken(tokenString)
	if err != nil {
		return nil, err
	}

	if claims.Type != TokenTypeRefresh {
		return nil, ErrUnauthorized
	}

	return claims, nil
}

// GetAccessExpireDuration 获取访问令牌过期时长
func (m *JWTManager) GetAccessExpireDuration() time.Duration {
	return m.accessTokenExpire
}

// GetRefreshExpireDuration 获取刷新令牌过期时长
func (m *JWTManager) GetRefreshExpireDuration() time.Duration {
	return m.refreshTokenExpire
}

// GetPublicKey 获取公钥（用于 JWKS 端点）
func (m *JWTManager) GetPublicKey() *rsa.PublicKey {
	return m.keyManager.GetPublicKey()
}

// GetKeyID 获取密钥 ID（用于 JWKS 端点）
func (m *JWTManager) GetKeyID() string {
	return m.keyManager.GetKeyID()
}
