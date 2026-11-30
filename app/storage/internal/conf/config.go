package conf

import (
	"github.com/aqcool/cool-platform/pkg/config"
)

// Bootstrap Application bootstrap configuration
type Bootstrap struct {
	Server        *config.Server `json:"server" yaml:"server"`
	Data          *Data          `json:"data" yaml:"data"`
	Storage       *Storage       `json:"storage" yaml:"storage"`
	Auth          *Auth          `json:"auth" yaml:"auth"`
	Core          *Core          `json:"core" yaml:"core"`
	Observability *Observability `json:"observability" yaml:"observability"`
}

// Observability 可观测性配置（OTel + Loki）
type Observability struct {
	Otel *Otel `json:"otel" yaml:"otel"`
	Loki *Loki `json:"loki" yaml:"loki"`
}

// Otel OpenTelemetry 配置
type Otel struct {
	Endpoint       string  `json:"endpoint" yaml:"endpoint"`
	TracingEnabled bool    `json:"tracing_enabled" yaml:"tracing_enabled"`
	SamplingRatio  float64 `json:"sampling_ratio" yaml:"sampling_ratio"`
}

// Loki 日志查询后端配置
type Loki struct {
	Endpoint     string `json:"endpoint" yaml:"endpoint"`
	QueryTimeout int    `json:"query_timeout" yaml:"query_timeout"`
}

// Data Data layer configuration
type Data struct {
	Database *config.Database `json:"database" yaml:"database"`
	Redis    *config.Redis    `json:"redis" yaml:"redis"`
}

// Auth Authentication configuration
type Auth struct {
	Secret  string `json:"secret" yaml:"secret"`   // JWT Secret
	Expires int64  `json:"expires" yaml:"expires"` // Token 过期时间（秒）
}

// Storage Storage configuration
type Storage struct {
	S3      *S3      `json:"s3" yaml:"s3"`
	Bucket  *Bucket  `json:"bucket" yaml:"bucket"`
	Presign *Presign `json:"presign" yaml:"presign"`
}

// S3 S3 configuration
type S3 struct {
	Endpoint       string          `json:"endpoint" yaml:"endpoint"`
	PublicEndpoint string          `json:"public_endpoint" yaml:"public_endpoint"` // 公网访问地址，用于生成预签名URL（为空时使用endpoint）
	AccessKey      string          `json:"access_key" yaml:"access_key"`
	SecretKey      string          `json:"secret_key" yaml:"secret_key"`
	UseSsl         bool            `json:"use_ssl" yaml:"use_ssl"`
	Region         string          `json:"region" yaml:"region"`
	Timeout        config.Duration `json:"timeout" yaml:"timeout"`
}

// Bucket Bucket configuration
type Bucket struct {
	Name       string `json:"name" yaml:"name"`
	AutoCreate bool   `json:"auto_create" yaml:"auto_create"`
}

// Presign Presign URL configuration
type Presign struct {
	UploadExpires   int64 `json:"upload_expires" yaml:"upload_expires"`     // 上传URL过期时间(秒)
	DownloadExpires int64 `json:"download_expires" yaml:"download_expires"` // 下载URL过期时间(秒)
}

// Core Core gRPC client configuration
type Core struct {
	Addr string `json:"addr" yaml:"addr"` // Core gRPC 地址，如 127.0.0.1:9101
}
