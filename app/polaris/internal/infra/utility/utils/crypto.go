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

// DecryptAESECB 使用 AES ECB 模式解密（与前端 crypto-js 兼容）
func DecryptAESECB(encryptedBase64, key string) (string, error) {
	// Base64 解码
	encrypted, err := base64.StdEncoding.DecodeString(encryptedBase64)
	if err != nil {
		return "", err
	}

	// 创建 AES cipher
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}

	// ECB 模式解密：密文长度必须是分组长度的正整数倍，否则不是本系统加密的密码。
	blockSize := block.BlockSize()
	if len(encrypted) == 0 || len(encrypted)%blockSize != 0 {
		return "", ErrInvalidCipherText
	}
	decrypted := make([]byte, len(encrypted))

	// 分块解密
	for i := 0; i < len(encrypted); i += blockSize {
		block.Decrypt(decrypted[i:i+blockSize], encrypted[i:i+blockSize])
	}

	// 去除 PKCS7 填充
	decrypted, err = pkcs7Unpad(decrypted, blockSize)
	if err != nil {
		return "", err
	}

	return string(decrypted), nil
}

// pkcs7Unpad 去除并校验 PKCS7 填充
func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 {
		return nil, ErrInvalidCipherText
	}
	padding := int(data[len(data)-1])
	if padding < 1 || padding > blockSize || padding > len(data) {
		return nil, ErrInvalidCipherText
	}
	for _, b := range data[len(data)-padding:] {
		if int(b) != padding {
			return nil, ErrInvalidCipherText
		}
	}
	return data[:len(data)-padding], nil
}

// IsEncryptedPassword 检查密码是否是 AES 加密的（Base64 编码）
func IsEncryptedPassword(password string) bool {
	// AES 加密后的密码通常是 Base64 编码，长度较长
	if len(password) < 20 {
		return false
	}

	// 尝试 Base64 解码
	_, err := base64.StdEncoding.DecodeString(password)
	return err == nil
}
