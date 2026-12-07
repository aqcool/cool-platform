package data

import (
	"strings"

	"github.com/aqcool/cool-platform/app/polaris/internal/infra/utility/utils"
)

const encryptedValuePrefix = "enc:v1:"

// encryptAtRest 使用 AES-GCM 为敏感字段静态加密；未配置 AesKey 时保留原值以兼容本地开发环境。
func encryptAtRest(plaintext, aesKey string) (string, error) {
	if plaintext == "" || strings.HasPrefix(plaintext, encryptedValuePrefix) {
		return plaintext, nil
	}
	trimmedKey := strings.TrimSpace(aesKey)
	if trimmedKey == "" {
		return plaintext, nil
	}
	encrypted, err := utils.EncryptAESGCM(plaintext, trimmedKey)
	if err != nil {
		return "", err
	}
	return encryptedValuePrefix + encrypted, nil
}

// decryptAtRest 解密带 enc:v1: 前缀的静态密文；历史明文值直接透传，保证平滑迁移。
func decryptAtRest(stored, aesKey string) string {
	if stored == "" || !strings.HasPrefix(stored, encryptedValuePrefix) {
		return stored
	}
	trimmedKey := strings.TrimSpace(aesKey)
	if trimmedKey == "" {
		return ""
	}
	payload := strings.TrimPrefix(stored, encryptedValuePrefix)
	decrypted, err := utils.DecryptAESGCM(payload, trimmedKey)
	if err != nil {
		return ""
	}
	return decrypted
}
