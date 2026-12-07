package conf

import (
	"github.com/aqcool/cool-platform/pkg/config"
)

// Bootstrap Application bootstrap configuration
type Bootstrap struct {
	Server *config.Server `json:"server" yaml:"server"`
	Data   *Data          `json:"data" yaml:"data"`
	Auth   *Auth          `json:"auth" yaml:"auth"`
	Tenant *Tenant        `json:"tenant" yaml:"tenant"`

	Registry      *config.Registry `json:"registry" yaml:"registry"`
	Observability *Observability   `json:"observability" yaml:"observability"`
}

// Observability 可观测性配置（OTel）
type Observability struct {
	Otel *Otel `json:"otel" yaml:"otel"`
}

// Otel OpenTelemetry 配置
type Otel struct {
	// OTLP 导出端点，留空则不启用 OTel（仅输出 stdout）
	Endpoint string `json:"endpoint" yaml:"endpoint"`
	// 是否启用链路追踪
	TracingEnabled bool `json:"tracing_enabled" yaml:"tracing_enabled"`
	// 采样率 0.0-1.0，默认 1.0（全量）
	SamplingRatio float64 `json:"sampling_ratio" yaml:"sampling_ratio"`
}

// Data Data layer configuration
type Data struct {
	Database *config.Database `json:"database" yaml:"database"`
	Redis    *config.Redis    `json:"redis" yaml:"redis"`
	Geoip    *GeoIP           `json:"geoip" yaml:"geoip"`
	OpenFGA  *config.OpenFGA  `json:"openfga" yaml:"openfga"`
	Storage  *Storage         `json:"storage" yaml:"storage"`
}

// Storage 本地资产存储兜底目录配置（租户未配置 S3 时使用）
type Storage struct {
	LocalDir string `json:"local_dir" yaml:"local_dir"`
}

// GeoIP GeoIP database configuration
type GeoIP struct {
	DbPath string `json:"db_path" yaml:"db_path"` // GeoIP MMDB 数据库文件路径
}

// Auth Authentication configuration
type Auth struct {
	// JWT configuration
	AccessTokenExpire  int64    `json:"access_token_expire" yaml:"access_token_expire"`   // 访问令牌过期时间(分钟)
	RefreshTokenExpire int64    `json:"refresh_token_expire" yaml:"refresh_token_expire"` // 刷新令牌过期时间(天)
	Issuer             string   `json:"issuer" yaml:"issuer"`                             // 平台 Access/Refresh Token issuer
	Audience           []string `json:"audience" yaml:"audience"`                         // JWT Audience

	// Login restriction configuration
	MaxLoginFails   int64 `json:"max_login_fails" yaml:"max_login_fails"`   // 最大登录失败次数
	LockDuration    int64 `json:"lock_duration" yaml:"lock_duration"`       // 锁定时长(分钟)
	CaptchaDuration int64 `json:"captcha_duration" yaml:"captcha_duration"` // 验证码要求持续时间(分钟)

	// OIDC configuration
	OidcIssuer string `json:"oidc_issuer" yaml:"oidc_issuer"` // OIDC Issuer URL
	ConsoleURL string `json:"console_url" yaml:"console_url"` // 控制台前端基础 URL

	// AES encryption configuration
	AesKey string `json:"aes_key" yaml:"aes_key"` // AES 加密密钥

	// WebAuthN / Passkey configuration (optional; defaults to trusted request origin when unset)
	WebAuthnRPID      string   `json:"webauthn_rp_id" yaml:"webauthn_rp_id"`
	WebAuthnRPName    string   `json:"webauthn_rp_name" yaml:"webauthn_rp_name"`
	WebAuthnRPOrigins []string `json:"webauthn_rp_origins" yaml:"webauthn_rp_origins"`
}

// Tenant Tenant configuration
type Tenant struct {
	DefaultTenantSlug string `json:"default_tenant_slug" yaml:"default_tenant_slug"` // 默认租户标识
	EnableHeaderMode  bool   `json:"enable_header_mode" yaml:"enable_header_mode"`   // 启用 Header 模式
	EnableDomainMode  bool   `json:"enable_domain_mode" yaml:"enable_domain_mode"`   // 启用域名模式
}
