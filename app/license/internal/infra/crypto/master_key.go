package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"strings"
)

var (
	ErrInvalidMasterKey  = errors.New("license master key must be 32 raw bytes, 64-char hex, or 32-byte base64")
	ErrInvalidCiphertext = errors.New("invalid encrypted private key payload")
	ErrInvalidEd25519Key = errors.New("invalid ed25519 private key format")
)

// ParseMasterKey 支持 32 字节原文、64 字符 Hex 或 Base64 编码的 32 字节主密钥。
func ParseMasterKey(raw string) ([]byte, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, ErrInvalidMasterKey
	}
	if len(trimmed) == 32 {
		return []byte(trimmed), nil
	}
	if len(trimmed) == 64 {
		if b, err := hex.DecodeString(trimmed); err == nil && len(b) == 32 {
			return b, nil
		}
	}
	if b, err := base64.StdEncoding.DecodeString(trimmed); err == nil && len(b) == 32 {
		return b, nil
	}
	if b, err := base64.RawStdEncoding.DecodeString(trimmed); err == nil && len(b) == 32 {
		return b, nil
	}
	return nil, ErrInvalidMasterKey
}

// EncryptBytes 使用 AES-256-GCM 加密敏感字节（格式：12 字节 nonce + ciphertext + tag）。
func EncryptBytes(masterKey, plaintext []byte) ([]byte, error) {
	if len(masterKey) != 32 {
		return nil, ErrInvalidMasterKey
	}
	block, err := aes.NewCipher(masterKey)
	if err != nil {
		return nil, fmt.Errorf("create aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// DecryptBytes 解密 EncryptBytes 生成的 AES-256-GCM 密文。
func DecryptBytes(masterKey, ciphertext []byte) ([]byte, error) {
	if len(masterKey) != 32 {
		return nil, ErrInvalidMasterKey
	}
	block, err := aes.NewCipher(masterKey)
	if err != nil {
		return nil, fmt.Errorf("create aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize+gcm.Overhead() {
		return nil, ErrInvalidCiphertext
	}
	nonce, body := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plain, err := gcm.Open(nil, nonce, body, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt private key: %w", err)
	}
	return plain, nil
}

// GenerateEd25519KeyPair 生成新的 Ed25519 密钥对，返回 64 字符小写 Hex 公钥与原始 64 字节私钥。
func GenerateEd25519KeyPair() (publicKeyHex string, privateKey ed25519.PrivateKey, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", nil, fmt.Errorf("generate ed25519 key pair: %w", err)
	}
	return hex.EncodeToString(pub), priv, nil
}

// ParseEd25519PrivateKey 解析导入的 Ed25519 私钥，兼容：
// - Keygen Hex 格式（64 字符 32B seed 或 128 字符 64B private key）
// - Base64 格式（32B seed 或 64B private key）
// - PKCS#8 PEM 格式
// 返回标准 64 字节 ed25519.PrivateKey 以及对应的 64 字符小写 Hex 公钥。
func ParseEd25519PrivateKey(input string) (ed25519.PrivateKey, string, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return nil, "", ErrInvalidEd25519Key
	}

	if strings.Contains(s, "BEGIN") {
		block, _ := pem.Decode([]byte(s))
		if block == nil {
			return nil, "", ErrInvalidEd25519Key
		}
		parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, "", fmt.Errorf("%w: %v", ErrInvalidEd25519Key, err)
		}
		priv, ok := parsed.(ed25519.PrivateKey)
		if !ok {
			return nil, "", ErrInvalidEd25519Key
		}
		pub := priv.Public().(ed25519.PublicKey)
		return priv, hex.EncodeToString(pub), nil
	}

	if b, err := hex.DecodeString(s); err == nil {
		if priv, pubHex, ok := buildEd25519FromBytes(b); ok {
			return priv, pubHex, nil
		}
	}
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		if priv, pubHex, ok := buildEd25519FromBytes(b); ok {
			return priv, pubHex, nil
		}
	}
	if b, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		if priv, pubHex, ok := buildEd25519FromBytes(b); ok {
			return priv, pubHex, nil
		}
	}

	return nil, "", ErrInvalidEd25519Key
}

func buildEd25519FromBytes(b []byte) (ed25519.PrivateKey, string, bool) {
	switch len(b) {
	case ed25519.SeedSize:
		priv := ed25519.NewKeyFromSeed(b)
		pub := priv.Public().(ed25519.PublicKey)
		return priv, hex.EncodeToString(pub), true
	case ed25519.PrivateKeySize:
		priv := ed25519.PrivateKey(b)
		pub := priv.Public().(ed25519.PublicKey)
		return priv, hex.EncodeToString(pub), true
	default:
		return nil, "", false
	}
}
