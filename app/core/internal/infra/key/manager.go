package key

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"sync"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// KeyType 密钥类型
type KeyType string

const (
	KeyTypeJWT  KeyType = "jwt"
	KeyTypeOIDC KeyType = "oidc"
	KeyTypeOAuth KeyType = "oauth"
)

// Algorithm 密钥算法
type Algorithm string

const (
	AlgorithmRS256 Algorithm = "RS256" // RSA 2048 + SHA-256
	AlgorithmRS384 Algorithm = "RS384" // RSA 2048 + SHA-384
	AlgorithmRS512 Algorithm = "RS512" // RSA 2048 + SHA-512
	AlgorithmES256 Algorithm = "ES256" // ECDSA P-256 + SHA-256
	AlgorithmES384 Algorithm = "ES384" // ECDSA P-384 + SHA-384
	AlgorithmES512 Algorithm = "ES512" // ECDSA P-521 + SHA-512
)

// Key 密钥模型
type Key struct {
	ID         int64
	TenantID   int64
	Type       KeyType
	Algorithm  Algorithm
	KeyID      string // kid
	PrivateKey interface{}
	PublicKey  interface{}
	Sequence   int32
	CreatedAt  time.Time
	ExpiresAt  *time.Time
	RevokedAt  *time.Time
	Status     int32
	IsActive   bool
}

// JWK JSON Web Key
type JWK struct {
	KeyType   string   `json:"kty"`
	KeyID     string   `json:"kid,omitempty"`
	Algorithm string   `json:"alg,omitempty"`
	Use       string   `json:"use,omitempty"`
	N         string   `json:"n,omitempty"` // RSA modulus
	E         string   `json:"e,omitempty"` // RSA exponent
	X         string   `json:"x,omitempty"` // ECDSA X coordinate
	Y         string   `json:"y,omitempty"` // ECDSA Y coordinate
	Crv       string   `json:"crv,omitempty"` // ECDSA curve
}

// JWKS JSON Web Key Set
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// Repository 密钥仓库接口
type Repository interface {
	// 创建密钥
	Create(ctx context.Context, key *Key) (*Key, error)
	// 获取活跃密钥
	GetActiveKey(ctx context.Context, tenantID int64, keyType KeyType) (*Key, error)
	// 获取所有有效密钥（用于 JWKS）
	GetAllActiveKeys(ctx context.Context, tenantID int64, keyType KeyType) ([]*Key, error)
	// 获取密钥
	GetByKeyID(ctx context.Context, keyID string) (*Key, error)
	// 撤销密钥
	Revoke(ctx context.Context, id int64) error
	// 清理过期密钥
	DeleteExpiredKeys(ctx context.Context) (int, error)
}

// KeyConfig 密钥配置
type KeyConfig struct {
	// 密钥类型
	Type KeyType
	// 算法
	Algorithm Algorithm
	// 密钥有效期
	Lifetime time.Duration
	// 自动轮换提前时间
	RotateBefore time.Duration
}

// KeyManager 密钥管理器 (参考 Zitadel)
type KeyManager struct {
	repo      Repository
	configs   map[KeyType]*KeyConfig
	keys      map[string]*Key // keyID -> Key 缓存
	mu        sync.RWMutex
	logger    *log.Helper
}

// NewKeyManager 创建密钥管理器
func NewKeyManager(repo Repository, logger log.Logger) *KeyManager {
	return &KeyManager{
		repo:    repo,
		configs: make(map[KeyType]*KeyConfig),
		keys:    make(map[string]*Key),
		logger:  log.NewHelper(logger),
	}
}

// RegisterKeyType 注册密钥类型
func (km *KeyManager) RegisterKeyType(keyType KeyType, algorithm Algorithm, lifetime, rotateBefore time.Duration) {
	km.configs[keyType] = &KeyConfig{
		Type:         keyType,
		Algorithm:    algorithm,
		Lifetime:     lifetime,
		RotateBefore: rotateBefore,
	}
}

// GetOrCreateActiveKey 获取或创建活跃密钥
func (km *KeyManager) GetOrCreateActiveKey(ctx context.Context, tenantID int64, keyType KeyType) (*Key, error) {
	config, ok := km.configs[keyType]
	if !ok {
		return nil, fmt.Errorf("key type %s not registered", keyType)
	}

	// 尝试获取活跃密钥
	key, err := km.repo.GetActiveKey(ctx, tenantID, keyType)
	if err == nil {
		// 检查是否需要轮换
		if km.shouldRotate(key, config) {
			km.logger.Infof("Key %s needs rotation, creating new key", key.KeyID)
			return km.rotateKey(ctx, tenantID, keyType, config)
		}
		return key, nil
	}

	// 创建新密钥
	km.logger.Infof("Creating new %s key for tenant %d", keyType, tenantID)
	return km.createKey(ctx, tenantID, keyType, config)
}

// shouldRotate 检查是否需要轮换
func (km *KeyManager) shouldRotate(key *Key, config *KeyConfig) bool {
	if key.ExpiresAt == nil {
		return false
	}

	// 如果距离过期时间少于 rotateBefore，则需要轮换
	rotateTime := key.ExpiresAt.Add(-config.RotateBefore)
	return time.Now().After(rotateTime)
}

// rotateKey 轮换密钥
func (km *KeyManager) rotateKey(ctx context.Context, tenantID int64, keyType KeyType, config *KeyConfig) (*Key, error) {
	// 创建新密钥
	newKey, err := km.createKey(ctx, tenantID, keyType, config)
	if err != nil {
		return nil, err
	}

	// 旧密钥仍然有效（用于验证），直到过期
	// JWKS 会包含所有有效密钥

	km.logger.Infof("Key rotated: old=%s, new=%s", keyType, newKey.KeyID)
	return newKey, nil
}

// createKey 创建新密钥
func (km *KeyManager) createKey(ctx context.Context, tenantID int64, keyType KeyType, config *KeyConfig) (*Key, error) {
	keyID := generateKeyID()
	now := time.Now()
	expiresAt := now.Add(config.Lifetime)

	var privateKey, publicKey interface{}
	var err error

	switch config.Algorithm {
	case AlgorithmRS256, AlgorithmRS384, AlgorithmRS512:
		privateKey, publicKey, err = generateRSAKey(2048)
	case AlgorithmES256:
		privateKey, publicKey, err = generateECDSAKey(256)
	case AlgorithmES384:
		privateKey, publicKey, err = generateECDSAKey(384)
	case AlgorithmES512:
		privateKey, publicKey, err = generateECDSAKey(521)
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", config.Algorithm)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to generate key: %w", err)
	}

	key := &Key{
		TenantID:   tenantID,
		Type:       keyType,
		Algorithm:  config.Algorithm,
		KeyID:      keyID,
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Sequence:   int32(now.Unix()),
		CreatedAt:  now,
		ExpiresAt:  &expiresAt,
		Status:     1,
		IsActive:   true,
	}

	// 保存到仓库
	created, err := km.repo.Create(ctx, key)
	if err != nil {
		return nil, err
	}

	// 缓存密钥
	km.mu.Lock()
	km.keys[keyID] = created
	km.mu.Unlock()

	return created, nil
}

// GetKeyByKeyID 根据KeyID获取密钥
func (km *KeyManager) GetKeyByKeyID(ctx context.Context, keyID string) (*Key, error) {
	// 先从缓存获取
	km.mu.RLock()
	if key, ok := km.keys[keyID]; ok {
		km.mu.RUnlock()
		return key, nil
	}
	km.mu.RUnlock()

	// 从仓库获取
	key, err := km.repo.GetByKeyID(ctx, keyID)
	if err != nil {
		return nil, err
	}

	// 更新缓存
	km.mu.Lock()
	km.keys[keyID] = key
	km.mu.Unlock()

	return key, nil
}

// GetJWKS 获取 JWKS (包含所有有效密钥)
func (km *KeyManager) GetJWKS(ctx context.Context, tenantID int64, keyType KeyType) (*JWKS, error) {
	keys, err := km.repo.GetAllActiveKeys(ctx, tenantID, keyType)
	if err != nil {
		return nil, err
	}

	jwks := &JWKS{
		Keys: make([]JWK, 0, len(keys)),
	}

	for _, key := range keys {
		jwk, err := km.keyToJWK(key)
		if err != nil {
			km.logger.Warnf("Failed to convert key %s to JWK: %v", key.KeyID, err)
			continue
		}
		jwks.Keys = append(jwks.Keys, jwk)
	}

	return jwks, nil
}

// RevokeKey 撤销密钥
func (km *KeyManager) RevokeKey(ctx context.Context, id int64) error {
	if err := km.repo.Revoke(ctx, id); err != nil {
		return err
	}

	// 清理缓存
	km.mu.Lock()
	for keyID, key := range km.keys {
		if key.ID == id {
			delete(km.keys, keyID)
			break
		}
	}
	km.mu.Unlock()

	return nil
}

// CleanupExpiredKeys 清理过期密钥
func (km *KeyManager) CleanupExpiredKeys(ctx context.Context) (int, error) {
	return km.repo.DeleteExpiredKeys(ctx)
}

// keyToJWK 将密钥转换为 JWK
func (km *KeyManager) keyToJWK(key *Key) (JWK, error) {
	jwk := JWK{
		KeyID:     key.KeyID,
		Algorithm: string(key.Algorithm),
		Use:       "sig",
	}

	switch k := key.PublicKey.(type) {
	case *rsa.PublicKey:
		jwk.KeyType = "RSA"
		jwk.N = base64URLEncode(k.N.Bytes())
		jwk.E = base64URLEncode(bigIntToBytes(k.E))
	case *ecdsa.PublicKey:
		jwk.KeyType = "EC"
		// 设置曲线
		switch k.Params().BitSize {
		case 256:
			jwk.Crv = "P-256"
		case 384:
			jwk.Crv = "P-384"
		case 521:
			jwk.Crv = "P-521"
		}
		jwk.X = base64URLEncode(k.X.Bytes())
		jwk.Y = base64URLEncode(k.Y.Bytes())
	default:
		return JWK{}, fmt.Errorf("unsupported key type")
	}

	return jwk, nil
}

// GetPrivateKeyPEM 获取私钥 PEM 格式
func GetPrivateKeyPEM(key *Key) (string, error) {
	switch k := key.PrivateKey.(type) {
	case *rsa.PrivateKey:
		b := x509.MarshalPKCS1PrivateKey(k)
		block := &pem.Block{
			Type:  "RSA PRIVATE KEY",
			Bytes: b,
		}
		return string(pem.EncodeToMemory(block)), nil
	case *ecdsa.PrivateKey:
		b, err := x509.MarshalECPrivateKey(k)
		if err != nil {
			return "", err
		}
		block := &pem.Block{
			Type:  "EC PRIVATE KEY",
			Bytes: b,
		}
		return string(pem.EncodeToMemory(block)), nil
	default:
		return "", fmt.Errorf("unsupported key type")
	}
}

// GetPublicKeyPEM 获取公钥 PEM 格式
func GetPublicKeyPEM(key *Key) (string, error) {
	switch k := key.PublicKey.(type) {
	case *rsa.PublicKey:
		b, err := x509.MarshalPKIXPublicKey(k)
		if err != nil {
			return "", err
		}
		block := &pem.Block{
			Type:  "PUBLIC KEY",
			Bytes: b,
		}
		return string(pem.EncodeToMemory(block)), nil
	case *ecdsa.PublicKey:
		b, err := x509.MarshalPKIXPublicKey(k)
		if err != nil {
			return "", err
		}
		block := &pem.Block{
			Type:  "PUBLIC KEY",
			Bytes: b,
		}
		return string(pem.EncodeToMemory(block)), nil
	default:
		return "", fmt.Errorf("unsupported key type")
	}
}

// ParsePEMKeyPair 从 PEM 格式解析密钥对
func ParsePEMKeyPair(privateKeyPEM, publicKeyPEM, algorithm string) (interface{}, interface{}, error) {
	// 解析私钥
	privateKeyBlock, _ := pem.Decode([]byte(privateKeyPEM))
	if privateKeyBlock == nil {
		return nil, nil, fmt.Errorf("failed to decode private key PEM")
	}

	var privateKey interface{}
	var err error

	switch Algorithm(algorithm) {
	case AlgorithmRS256, AlgorithmRS384, AlgorithmRS512:
		privateKey, err = x509.ParsePKCS1PrivateKey(privateKeyBlock.Bytes)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to parse RSA private key: %w", err)
		}
	case AlgorithmES256, AlgorithmES384, AlgorithmES512:
		privateKey, err = x509.ParseECPrivateKey(privateKeyBlock.Bytes)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to parse ECDSA private key: %w", err)
		}
	default:
		return nil, nil, fmt.Errorf("unsupported algorithm: %s", algorithm)
	}

	// 解析公钥
	publicKeyBlock, _ := pem.Decode([]byte(publicKeyPEM))
	if publicKeyBlock == nil {
		return nil, nil, fmt.Errorf("failed to decode public key PEM")
	}

	publicKey, err := x509.ParsePKIXPublicKey(publicKeyBlock.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse public key: %w", err)
	}

	return privateKey, publicKey, nil
}

// 辅助函数

func generateKeyID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

func generateRSAKey(bits int) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	key, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, nil, err
	}
	return key, &key.PublicKey, nil
}

func generateECDSAKey(bits int) (*ecdsa.PrivateKey, *ecdsa.PublicKey, error) {
	var curve elliptic.Curve
	switch bits {
	case 256:
		curve = elliptic.P256()
	case 384:
		curve = elliptic.P384()
	case 521:
		curve = elliptic.P521()
	default:
		return nil, nil, fmt.Errorf("unsupported ECDSA key size: %d", bits)
	}

	key, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	return key, &key.PublicKey, nil
}

func base64URLEncode(data []byte) string {
	encoded := base64.URLEncoding.EncodeToString(data)
	for i := len(encoded) - 1; i >= 0; i-- {
		if encoded[i] != '=' {
			return encoded[:i+1]
		}
	}
	return encoded
}

func bigIntToBytes(n int) []byte {
	if n == 0 {
		return []byte{0}
	}

	size := 0
	temp := n
	for temp > 0 {
		temp >>= 8
		size++
	}

	result := make([]byte, size)
	for i := size - 1; i >= 0; i-- {
		result[i] = byte(n & 0xff)
		n >>= 8
	}

	return result
}