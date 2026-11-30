package conf

// Auth Authentication configuration
type Auth struct {
	Secret string `json:"secret" yaml:"secret"` // 已废弃，改用 jwt_key_path
	Expire int64  `json:"expire" yaml:"expire"` // 已废弃

	// JWT configuration
	AccessTokenExpire  int64    `json:"access_token_expire" yaml:"access_token_expire"`     // 访问令牌过期时间(分钟)
	RefreshTokenExpire int64    `json:"refresh_token_expire" yaml:"refresh_token_expire"`   // 刷新令牌过期时间(天)
	Audience           []string `json:"audience" yaml:"audience"`                            // JWT Audience
	JwtKeyPath         string   `json:"jwt_key_path" yaml:"jwt_key_path"`                    // 已废弃
	JwtPrivateKeyPath  string   `json:"jwt_private_key_path" yaml:"jwt_private_key_path"`   // JWT RSA 私钥路径
	JwtPublicKeyPath   string   `json:"jwt_public_key_path" yaml:"jwt_public_key_path"`     // JWT RSA 公钥路径

	// Login restriction configuration
	MaxLoginFails    int64 `json:"max_login_fails" yaml:"max_login_fails"`       // 最大登录失败次数
	LockDuration     int64 `json:"lock_duration" yaml:"lock_duration"`           // 锁定时长(分钟)
	CaptchaDuration  int64 `json:"captcha_duration" yaml:"captcha_duration"`     // 验证码要求持续时间(分钟)

	// Cookie configuration
	CookieName    string `json:"cookie_name" yaml:"cookie_name"`       // Cookie 名称
	CookieSecure  bool   `json:"cookie_secure" yaml:"cookie_secure"`   // Cookie 安全标志
	CookieHttpOnly bool  `json:"cookie_http_only" yaml:"cookie_http_only"` // Cookie HttpOnly 标志

	// OIDC configuration
	OidcIssuer  string `json:"oidc_issuer" yaml:"oidc_issuer"`     // OIDC Issuer URL
	OidcKeyPath string `json:"oidc_key_path" yaml:"oidc_key_path"` // OIDC RSA 密钥存储路径

	// AES encryption configuration
	AesKey string `json:"aes_key" yaml:"aes_key"` // AES 加密密钥
}
