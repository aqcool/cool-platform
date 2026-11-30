package conf

// Auth Authentication configuration
type Auth struct {
	Secret string `json:"secret" yaml:"secret"` // JWT Secret
	Expires int64  `json:"expires" yaml:"expires"` // Token 过期时间（秒）
}
