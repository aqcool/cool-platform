package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
)

var (
	ErrInvalidKey        = errors.New("invalid key size: must be 16, 24, or 32 bytes")
	ErrInvalidCipherText = errors.New("invalid cipher text: too short")
)

// EncryptAESGCM 使用 AES-GCM 模式加密数据
// 返回 Base64 编码的密文（nonce + ciphertext + tag）
func EncryptAESGCM(plaintext, key string) (string, error) {
	keyBytes := []byte(key)
	if len(keyBytes) != 16 && len(keyBytes) != 24 && len(keyBytes) != 32 {
		return "", ErrInvalidKey
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptAESGCM 使用 AES-GCM 模式解密数据
// 输入 Base64 编码的密文（nonce + ciphertext + tag）
func DecryptAESGCM(ciphertext, key string) (string, error) {
	keyBytes := []byte(key)
	if len(keyBytes) != 16 && len(keyBytes) != 24 && len(keyBytes) != 32 {
		return "", ErrInvalidKey
	}

	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", ErrInvalidCipherText
	}

	nonce, cipherData := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, cipherData, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// EncryptJSON 加密 JSON 数据
func EncryptJSON(data []byte, key string) (string, error) {
	return EncryptAESGCM(string(data), key)
}

// DecryptJSON 解密 JSON 数据
func DecryptJSON(ciphertext, key string) ([]byte, error) {
	plaintext, err := DecryptAESGCM(ciphertext, key)
	if err != nil {
		return nil, err
	}
	return []byte(plaintext), nil
}
