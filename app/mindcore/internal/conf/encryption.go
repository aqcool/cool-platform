package conf

// Encryption Encryption configuration
type Encryption struct {
	SecretKey string `json:"secret_key" yaml:"secret_key"` // 32 字节密钥，用于 AES-256-GCM 加密
}
