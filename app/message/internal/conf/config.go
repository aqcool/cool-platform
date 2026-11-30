package conf

import (
	"github.com/aqcool/cool-platform/pkg/config"
)

// Bootstrap Application bootstrap configuration
type Bootstrap struct {
	Server        *config.Server `json:"server" yaml:"server"`
	Data          *Data          `json:"data" yaml:"data"`
	Email         *Email         `json:"email" yaml:"email"`
	Sms           *SMS           `json:"sms" yaml:"sms"`
	SocketIO      *SocketIO      `json:"socketio" yaml:"socketio"`
	Hatchet       *Hatchet       `json:"hatchet" yaml:"hatchet"`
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

// Email Email configuration
type Email struct {
	Provider string       `json:"provider" yaml:"provider"` // smtp, sendgrid, aliyun
	Smtp     *SMTP        `json:"smtp" yaml:"smtp"`
	Sendgrid *SendGrid    `json:"sendgrid" yaml:"sendgrid"`
	Aliyun   *AliyunEmail `json:"aliyun" yaml:"aliyun"`
}

// SMTP SMTP configuration
type SMTP struct {
	Host        string `json:"host" yaml:"host"`
	Port        int32  `json:"port" yaml:"port"`
	Username    string `json:"username" yaml:"username"`
	Password    string `json:"password" yaml:"password"`
	FromAddress string `json:"from_address" yaml:"from_address"`
	FromName    string `json:"from_name" yaml:"from_name"`
	UseTls      bool   `json:"use_tls" yaml:"use_tls"`
}

// SendGrid SendGrid configuration
type SendGrid struct {
	ApiKey      string `json:"api_key" yaml:"api_key"`
	FromAddress string `json:"from_address" yaml:"from_address"`
	FromName    string `json:"from_name" yaml:"from_name"`
}

// AliyunEmail Aliyun email configuration
type AliyunEmail struct {
	AccessKeyId     string `json:"access_key_id" yaml:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret" yaml:"access_key_secret"`
	Region          string `json:"region" yaml:"region"`
	FromAddress     string `json:"from_address" yaml:"from_address"`
	FromName        string `json:"from_name" yaml:"from_name"`
}

// SMS SMS configuration
type SMS struct {
	Provider     string        `json:"provider" yaml:"provider"` // aliyun, tencent, huawei
	Aliyun       *AliyunSMS    `json:"aliyun" yaml:"aliyun"`
	Tencent      *TencentSMS   `json:"tencent" yaml:"tencent"`
	Huawei       *HuaweiSMS    `json:"huawei" yaml:"huawei"`
	Verification *Verification `json:"verification" yaml:"verification"`
}

// AliyunSMS Aliyun SMS configuration
type AliyunSMS struct {
	AccessKeyId     string `json:"access_key_id" yaml:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret" yaml:"access_key_secret"`
	Region          string `json:"region" yaml:"region"`
	SignName        string `json:"sign_name" yaml:"sign_name"`
}

// TencentSMS Tencent SMS configuration
type TencentSMS struct {
	SecretId  string `json:"secret_id" yaml:"secret_id"`
	SecretKey string `json:"secret_key" yaml:"secret_key"`
	Region    string `json:"region" yaml:"region"`
	AppId     string `json:"app_id" yaml:"app_id"`
	SignName  string `json:"sign_name" yaml:"sign_name"`
}

// HuaweiSMS Huawei SMS configuration
type HuaweiSMS struct {
	AppKey    string `json:"app_key" yaml:"app_key"`
	AppSecret string `json:"app_secret" yaml:"app_secret"`
	Region    string `json:"region" yaml:"region"`
	Sender    string `json:"sender" yaml:"sender"`
}

// Verification SMS verification configuration
type Verification struct {
	CodeLength      int32 `json:"code_length" yaml:"code_length"`               // 验证码长度，默认 6
	ExpireMinutes   int32 `json:"expire_minutes" yaml:"expire_minutes"`         // 过期时间(分钟)，默认 5
	MaxSendPerHour  int32 `json:"max_send_per_hour" yaml:"max_send_per_hour"`   // 每小时最大发送次数，默认 3
	MaxVerifyPerDay int32 `json:"max_verify_per_day" yaml:"max_verify_per_day"` // 每天最大验证次数，默认 10
}

// SocketIO Socket.IO configuration
type SocketIO struct {
	Address        string `json:"address" yaml:"address"`                 // Socket.IO 服务地址
	EnablePresence bool   `json:"enable_presence" yaml:"enable_presence"` // 是否启用在线状态
	EnableHistory  bool   `json:"enable_history" yaml:"enable_history"`   // 是否启用消息历史
	HistorySize    int32  `json:"history_size" yaml:"history_size"`       // 历史消息保留数量
}

// Hatchet Hatchet task queue configuration
type Hatchet struct {
	Enabled     bool              `json:"enabled" yaml:"enabled"`           // Enable Hatchet integration
	GRPCAddress string            `json:"grpc_address" yaml:"grpc_address"` // Hatchet Engine gRPC endpoint
	APIToken    string            `json:"api_token" yaml:"api_token"`       // API token for authentication
	Namespace   string            `json:"namespace" yaml:"namespace"`       // Tenant namespace for isolation
	Worker      *HatchetWorker    `json:"worker" yaml:"worker"`
	Streaming   *HatchetStreaming `json:"streaming" yaml:"streaming"`
	Tenant      *HatchetTenant    `json:"tenant" yaml:"tenant"`
}

// HatchetWorker Worker configuration
type HatchetWorker struct {
	Count       int   `json:"count" yaml:"count"`             // Number of worker instances
	Concurrency int   `json:"concurrency" yaml:"concurrency"` // Concurrent tasks per worker
	Timeout     int64 `json:"timeout" yaml:"timeout"`         // Task execution timeout (seconds)
	MaxRetry    int   `json:"max_retry" yaml:"max_retry"`     // Maximum retry count
}

// HatchetStreaming Streaming configuration
type HatchetStreaming struct {
	Enabled           bool  `json:"enabled" yaml:"enabled"`                       // Enable streaming output
	SSETimeout        int64 `json:"sse_timeout" yaml:"sse_timeout"`               // SSE connection timeout (seconds)
	HeartbeatInterval int64 `json:"heartbeat_interval" yaml:"heartbeat_interval"` // Heartbeat interval (seconds)
}

// HatchetTenant Tenant isolation configuration
type HatchetTenant struct {
	IsolationEnabled       bool `json:"isolation_enabled" yaml:"isolation_enabled"`                   // Enable tenant isolation
	MaxConcurrentPerTenant int  `json:"max_concurrent_per_tenant" yaml:"max_concurrent_per_tenant"`   // Max concurrent per tenant
	MaxQueueDepthPerTenant int  `json:"max_queue_depth_per_tenant" yaml:"max_queue_depth_per_tenant"` // Max queue depth per tenant
}

// DefaultHatchetConfig returns default Hatchet configuration
func DefaultHatchetConfig() *Hatchet {
	return &Hatchet{
		Enabled:     false,
		GRPCAddress: "localhost:7070",
		Namespace:   "message",
		Worker: &HatchetWorker{
			Count:       5,
			Concurrency: 10,
			Timeout:     60,
			MaxRetry:    3,
		},
		Streaming: &HatchetStreaming{
			Enabled:           true,
			SSETimeout:        600,
			HeartbeatInterval: 30,
		},
		Tenant: &HatchetTenant{
			IsolationEnabled:       true,
			MaxConcurrentPerTenant: 10,
			MaxQueueDepthPerTenant: 100,
		},
	}
}
