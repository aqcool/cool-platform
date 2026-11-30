package config

import (
	"encoding/json"
)

// AuthConfig 认证基础设施配置。
type AuthConfig struct {
	Redis *RedisConfig `json:"redis,omitempty" yaml:"redis,omitempty"`
	JWT   *JWTConfig   `json:"jwt,omitempty" yaml:"jwt,omitempty"`
}

// RedisConfig Redis 连接配置
type RedisConfig struct {
	Addr     string `json:"addr" yaml:"addr"`
	Password string `json:"password,omitempty" yaml:"password,omitempty"`
	DB       int    `json:"db,omitempty" yaml:"db,omitempty"`
}

// CorsConfig CORS 中间件配置
type CorsConfig struct {
	AllowCredentials    bool     `json:"allow_credentials,omitempty" yaml:"allow_credentials,omitempty"`
	AllowOrigins        []string `json:"allow_origins,omitempty" yaml:"allow_origins,omitempty"`
	AllowMethods        []string `json:"allow_methods,omitempty" yaml:"allow_methods,omitempty"`
	AllowHeaders        []string `json:"allow_headers,omitempty" yaml:"allow_headers,omitempty"`
	ExposeHeaders       []string `json:"expose_headers,omitempty" yaml:"expose_headers,omitempty"`
	MaxAge              Duration `json:"max_age,omitempty" yaml:"max_age,omitempty"`
	AllowPrivateNetwork bool     `json:"allow_private_network,omitempty" yaml:"allow_private_network,omitempty"`
}

// TracingConfig 追踪中间件配置
type TracingConfig struct {
	HTTPEndpoint    string   `json:"http_endpoint,omitempty" yaml:"http_endpoint,omitempty"`
	HTTPEndpointURL string   `json:"http_endpoint_url,omitempty" yaml:"http_endpoint_url,omitempty"`
	SampleRatio     *float32 `json:"sample_ratio,omitempty" yaml:"sample_ratio,omitempty"`
	Timeout         Duration `json:"timeout,omitempty" yaml:"timeout,omitempty"`
	Insecure        *bool    `json:"insecure,omitempty" yaml:"insecure,omitempty"`
}

// RewriteConfig 重写中间件配置
type RewriteConfig struct {
	PathRewrite            string         `json:"path_rewrite,omitempty" yaml:"path_rewrite,omitempty"`
	StripPrefix            string         `json:"strip_prefix,omitempty" yaml:"strip_prefix,omitempty"`
	HostRewrite            string         `json:"host_rewrite,omitempty" yaml:"host_rewrite,omitempty"`
	RequestHeadersRewrite  *HeadersPolicy `json:"request_headers_rewrite,omitempty" yaml:"request_headers_rewrite,omitempty"`
	ResponseHeadersRewrite *HeadersPolicy `json:"response_headers_rewrite,omitempty" yaml:"response_headers_rewrite,omitempty"`
}

// HeadersPolicy Header 操作策略
type HeadersPolicy struct {
	Set    map[string]string `json:"set,omitempty" yaml:"set,omitempty"`
	Add    map[string]string `json:"add,omitempty" yaml:"add,omitempty"`
	Remove []string          `json:"remove,omitempty" yaml:"remove,omitempty"`
}

// CircuitBreakerConfig 熔断中间件配置
type CircuitBreakerConfig struct {
	SuccessRatio     *SuccessRatioConfig  `json:"success_ratio,omitempty" yaml:"success_ratio,omitempty"`
	Ratio            *int64               `json:"ratio,omitempty" yaml:"ratio,omitempty"`
	ResponseData     *ResponseDataConfig  `json:"response_data,omitempty" yaml:"response_data,omitempty"`
	BackupService    *BackupServiceConfig `json:"backup_service,omitempty" yaml:"backup_service,omitempty"`
	AssertConditions []Condition          `json:"assert_condtions,omitempty" yaml:"assert_condtions,omitempty"`
}

// SuccessRatioConfig 成功率配置
type SuccessRatioConfig struct {
	Success float64  `json:"success" yaml:"success"`
	Request int32    `json:"request" yaml:"request"`
	Bucket  int32    `json:"bucket" yaml:"bucket"`
	Window  Duration `json:"window,omitempty" yaml:"window,omitempty"`
}

// ResponseDataConfig 响应数据配置
type ResponseDataConfig struct {
	StatusCode int32           `json:"status_code,omitempty" yaml:"status_code,omitempty"`
	Header     []*HeaderConfig `json:"header,omitempty" yaml:"header,omitempty"`
	Body       []byte          `json:"body,omitempty" yaml:"body,omitempty"`
}

// HeaderConfig Header 配置
type HeaderConfig struct {
	Key   string   `json:"key" yaml:"key"`
	Value []string `json:"value" yaml:"value"`
}

// BackupServiceConfig 备用服务配置
type BackupServiceConfig struct {
	Endpoint *Endpoint `json:"endpoint" yaml:"endpoint"`
}

// LoggingConfig 日志中间件配置（空配置）
type LoggingConfig struct{}

// BBRConfig BBR 限流中间件配置
type BBRConfig struct {
	Window   Duration `json:"window,omitempty" yaml:"window,omitempty"`
	WarmUp   Duration `json:"warmup,omitempty" yaml:"warmup,omitempty"`
	CPULimit float64  `json:"cpu_limit,omitempty" yaml:"cpu_limit,omitempty"`
	QUANTILE float64  `json:"quantile,omitempty" yaml:"quantile,omitempty"`
}

// JWTConfig Gateway 访问令牌验证配置。
type JWTConfig struct {
	JWKSURL   string   `json:"jwks_url,omitempty" yaml:"jwks_url,omitempty"`
	Issuer    string   `json:"issuer,omitempty" yaml:"issuer,omitempty"`
	Audience  string   `json:"audience,omitempty" yaml:"audience,omitempty"`
	CacheTTL  Duration `json:"cache_ttl,omitempty" yaml:"cache_ttl,omitempty"`
	MaxStale  Duration `json:"max_stale,omitempty" yaml:"max_stale,omitempty"`
	ClockSkew Duration `json:"clock_skew,omitempty" yaml:"clock_skew,omitempty"`
}

// ParseOptions 解析中间件配置选项
func ParseOptions[T any](raw json.RawMessage, defaults *T) (*T, error) {
	if raw == nil {
		return defaults, nil
	}

	var opts T
	if defaults != nil {
		// 先复制默认值
		opts = *defaults
	}

	if err := json.Unmarshal(raw, &opts); err != nil {
		return nil, err
	}

	return &opts, nil
}
