package conf

// Auth Authentication configuration for JWT token generation
type Auth struct {
	Secret      string `json:"secret" yaml:"secret"`             // JWT 密钥
	TokenExpire int64  `json:"token_expire" yaml:"token_expire"` // Token 过期时间(秒)
}
