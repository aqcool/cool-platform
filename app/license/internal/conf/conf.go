package conf

import "github.com/aqcool/cool-platform/pkg/config"

// Bootstrap 应用启动根配置。
type Bootstrap struct {
	Server        *config.Server `json:"server" yaml:"server"`
	Data          *Data          `json:"data" yaml:"data"`
	Auth          *Auth          `json:"auth" yaml:"auth"`
	Encryption    *Encryption    `json:"encryption" yaml:"encryption"`
	Observability *Observability `json:"observability" yaml:"observability"`
}

// Data 数据源与授权引擎配置。
type Data struct {
	Database *config.Database `json:"database" yaml:"database"`
	OpenFGA  *config.OpenFGA  `json:"openfga" yaml:"openfga"`
}

// Auth 内部 JWT 鉴权配置。
type Auth struct {
	InternalJWT *InternalJWT `json:"internal_jwt" yaml:"internal_jwt"`
}

// InternalJWT 网关与下游之间的内部短生命周期签名密钥。
type InternalJWT struct {
	Secret string `json:"secret" yaml:"secret"`
}

// Encryption Ed25519 私钥落库加密配置（AES-256-GCM）。
type Encryption struct {
	MasterKey string `json:"master_key" yaml:"master_key"`
}

// Observability 可观测性配置。
type Observability struct {
	Otel *Otel `json:"otel" yaml:"otel"`
}

// Otel OpenTelemetry 链路追踪配置。
type Otel struct {
	Endpoint       string  `json:"endpoint" yaml:"endpoint"`
	TracingEnabled bool    `json:"tracing_enabled" yaml:"tracing_enabled"`
	SamplingRatio  float64 `json:"sampling_ratio" yaml:"sampling_ratio"`
}
