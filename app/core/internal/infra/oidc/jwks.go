package oidc

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/google/uuid"
)

// JWK JSON Web Key
type JWK struct {
	KeyType             string `json:"kty"`
	KeyID               string `json:"kid,omitempty"`
	Algorithm           string `json:"alg,omitempty"`
	Use                 string `json:"use,omitempty"`
	N                   string `json:"n,omitempty"` // RSA modulus
	E                   string `json:"e,omitempty"` // RSA exponent
	X5C                 []string `json:"x5c,omitempty"` // X.509 certificate chain
	X5T                 string `json:"x5t,omitempty"` // X.509 certificate thumbprint
	X5T256              string `json:"x5t#S256,omitempty"` // X.509 certificate SHA-256 thumbprint
}

// JWKS JSON Web Key Set
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// KeyManager RSA 密钥对管理器
type KeyManager struct {
	privateKey *rsa.PrivateKey
	keyID      string
	mu         sync.RWMutex
}

// NewKeyManager 创建密钥管理器
func NewKeyManager() *KeyManager {
	return &KeyManager{}
}

// GenerateKeyPair 生成 RSA 密钥对（2048 位）
func (km *KeyManager) GenerateKeyPair() error {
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
func (km *KeyManager) LoadKeyPairFromFile(privateKeyPath string) error {
	data, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return fmt.Errorf("failed to read private key file: %w", err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return ErrInvalidPEM
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("failed to parse private key: %w", err)
	}

	km.mu.Lock()
	km.privateKey = privateKey
	km.keyID = uuid.NewString()
	km.mu.Unlock()

	return nil
}

// SaveKeyPairToFile 保存 RSA 密钥对到文件
func (km *KeyManager) SaveKeyPairToFile(privateKeyPath string) error {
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

// GetPrivateKey 获取私钥
func (km *KeyManager) GetPrivateKey() *rsa.PrivateKey {
	km.mu.RLock()
	defer km.mu.RUnlock()
	return km.privateKey
}

// GetPublicKey 获取公钥
func (km *KeyManager) GetPublicKey() *rsa.PublicKey {
	km.mu.RLock()
	defer km.mu.RUnlock()
	if km.privateKey == nil {
		return nil
	}
	return &km.privateKey.PublicKey
}

// GetKeyID 获取密钥 ID
func (km *KeyManager) GetKeyID() string {
	km.mu.RLock()
	defer km.mu.RUnlock()
	return km.keyID
}

// RotateKey 轮换密钥（生成新的密钥对）
func (km *KeyManager) RotateKey() error {
	return km.GenerateKeyPair()
}

// JWKSHandler JWKS 端点处理器
type JWKSHandler struct {
	keyManager *KeyManager
}

// NewJWKSHandler 创建 JWKS 处理器
func NewJWKSHandler(keyManager *KeyManager) *JWKSHandler {
	return &JWKSHandler{
		keyManager: keyManager,
	}
}

// ServeHTTP 处理 JWKS 请求
// GET /oauth/jwks
func (h *JWKSHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	publicKey := h.keyManager.GetPublicKey()
	if publicKey == nil {
		http.Error(w, "no key available", http.StatusInternalServerError)
		return
	}

	keyID := h.keyManager.GetKeyID()

	// 生成 JWK
	jwk := h.generateJWK(publicKey, keyID)

	// 构建 JWKS
	jwks := JWKS{
		Keys: []JWK{jwk},
	}

	// 设置响应头
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=86400") // 缓存 24 小时
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// 返回 JWKS
	_ = json.NewEncoder(w).Encode(jwks)
}

// generateJWK 生成 JWK
func (h *JWKSHandler) generateJWK(publicKey *rsa.PublicKey, keyID string) JWK {
	// 将 RSA 公钥转换为 JWK 格式
	n := base64URLEncode(publicKey.N.Bytes())
	e := base64URLEncode(bigIntToBytes(publicKey.E))

	return JWK{
		KeyType:   "RSA",
		KeyID:     keyID,
		Algorithm: "RS256",
		Use:       "sig",
		N:         n,
		E:         e,
	}
}

// base64URLEncode Base64 URL 安全编码（无填充）
func base64URLEncode(data []byte) string {
	encoded := base64.URLEncoding.EncodeToString(data)
	// 移除填充字符 '='
	for i := len(encoded) - 1; i >= 0; i-- {
		if encoded[i] != '=' {
			return encoded[:i+1]
		}
	}
	return encoded
}

// bigIntToBytes 将整数转换为字节切片
func bigIntToBytes(n int) []byte {
	if n == 0 {
		return []byte{0}
	}

	// 计算需要的字节数
	size := 0
	temp := n
	for temp > 0 {
		temp >>= 8
		size++
	}

	// 转换为字节
	result := make([]byte, size)
	for i := size - 1; i >= 0; i-- {
		result[i] = byte(n & 0xff)
		n >>= 8
	}

	return result
}

// GetPublicKeyFromPEM 从 PEM 格式获取公钥
func GetPublicKeyFromPEM(pemData []byte) (*rsa.PublicKey, error) {
	// 解析 PEM 块
	block, _ := pem.Decode(pemData)
	if block == nil {
		return nil, ErrInvalidPEM
	}

	// 解析公钥
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	// 类型断言为 RSA 公钥
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, ErrNotRSAPublicKey
	}

	return rsaPub, nil
}

// 错误定义
var (
	ErrInvalidPEM       = &JWKError{Message: "invalid PEM data"}
	ErrNotRSAPublicKey  = &JWKError{Message: "not an RSA public key"}
)

// JWKError JWK 错误
type JWKError struct {
	Message string
}

func (e *JWKError) Error() string {
	return e.Message
}