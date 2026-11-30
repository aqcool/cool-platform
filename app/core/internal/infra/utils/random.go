package utils

import (
	"crypto/rand"
	"encoding/hex"
)

// GenerateRandomString 生成随机字符串
func GenerateRandomString(size int) (string, error) {
	bytes := make([]byte, size)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes)[:size], nil
}
