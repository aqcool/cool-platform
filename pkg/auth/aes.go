package auth

import (
	"crypto/aes"
	"encoding/base64"
)

// AESDecrypt AES ECB 模式解密（与前端 crypto-js 兼容）
func AESDecrypt(encryptedBase64, key string) (string, error) {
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

	// ECB 模式解密
	decrypted := make([]byte, len(encrypted))
	blockSize := block.BlockSize()

	// 分块解密
	for i := 0; i < len(encrypted); i += blockSize {
		block.Decrypt(decrypted[i:i+blockSize], encrypted[i:i+blockSize])
	}

	// 去除 PKCS7 填充
	decrypted = pkcs7Unpad(decrypted, blockSize)

	return string(decrypted), nil
}

// pkcs7Unpad 去除 PKCS7 填充
func pkcs7Unpad(data []byte, blockSize int) []byte {
	padding := int(data[len(data)-1])
	return data[:len(data)-padding]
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
