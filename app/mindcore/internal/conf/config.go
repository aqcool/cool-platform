package conf

import (
	"github.com/aqcool/cool-platform/pkg/config"
)

// Bootstrap Application bootstrap configuration
type Bootstrap struct {
	Server        *config.Server    `json:"server" yaml:"server"`
	Data          *Data             `json:"data" yaml:"data"`
	Encryption    *Encryption       `json:"encryption" yaml:"encryption"`
	Auth          *Auth             `json:"auth" yaml:"auth"`
	Storage       *Storage          `json:"storage" yaml:"storage"`
	Hatchet       *Hatchet          `json:"hatchet" yaml:"hatchet"`
	Knowledge     *KnowledgeRuntime `json:"knowledge" yaml:"knowledge"`
	Observability *Observability    `json:"observability" yaml:"observability"`
}

// KnowledgeRuntime configures the built-in document parser and the only
// supported retrieval stack: Qdrant for vectors and Neo4j for graph traversal.
type KnowledgeRuntime struct {
	Qdrant         *KnowledgeQdrant         `json:"qdrant" yaml:"qdrant"`
	Neo4j          *KnowledgeNeo4j          `json:"neo4j" yaml:"neo4j"`
	DocumentParser *KnowledgeDocumentParser `json:"document_parser" yaml:"document_parser"`
	MediaParser    *KnowledgeMediaParser    `json:"media_parser" yaml:"media_parser"`
}

type KnowledgeMediaParser struct {
	FFmpegExecutable   string `json:"ffmpeg_executable" yaml:"ffmpeg_executable"`
	FFprobeExecutable  string `json:"ffprobe_executable" yaml:"ffprobe_executable"`
	TemporaryDirectory string `json:"temporary_directory" yaml:"temporary_directory"`
	TimeoutSeconds     int    `json:"timeout_seconds" yaml:"timeout_seconds"`
	MaxSourceBytes     int64  `json:"max_source_bytes" yaml:"max_source_bytes"`
}

type KnowledgeDocumentParser struct {
	Executable         string `json:"executable" yaml:"executable"`
	TemporaryDirectory string `json:"temporary_directory" yaml:"temporary_directory"`
	TimeoutSeconds     int    `json:"timeout_seconds" yaml:"timeout_seconds"`
	MaxSourceBytes     int64  `json:"max_source_bytes" yaml:"max_source_bytes"`
	MaxAssetBytes      int64  `json:"max_asset_bytes" yaml:"max_asset_bytes"`
	MaxTotalAssetBytes int64  `json:"max_total_asset_bytes" yaml:"max_total_asset_bytes"`
	MaxConcurrent      int    `json:"max_concurrent" yaml:"max_concurrent"`
}

type KnowledgeQdrant struct {
	Endpoint         string `json:"endpoint" yaml:"endpoint"`
	APIKey           string `json:"api_key" yaml:"api_key"`
	CollectionPrefix string `json:"collection_prefix" yaml:"collection_prefix"`
	TimeoutSeconds   int    `json:"timeout_seconds" yaml:"timeout_seconds"`
}

type KnowledgeNeo4j struct {
	URI            string `json:"uri" yaml:"uri"`
	Username       string `json:"username" yaml:"username"`
	Password       string `json:"password" yaml:"password"`
	Database       string `json:"database" yaml:"database"`
	TimeoutSeconds int    `json:"timeout_seconds" yaml:"timeout_seconds"`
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
	Llm      *LLM             `json:"llm" yaml:"llm"`
}

// LLM LLM configuration
type LLM struct {
	Endpoint     string `json:"endpoint" yaml:"endpoint"`
	ApiKey       string `json:"api_key" yaml:"api_key"`
	DefaultModel string `json:"default_model" yaml:"default_model"`
}

// Auth Authentication configuration
type Auth struct {
	Secret  string `json:"secret" yaml:"secret"`   // JWT Secret
	Expires int64  `json:"expires" yaml:"expires"` // Token 过期时间（秒）
}

// Encryption Encryption configuration
type Encryption struct {
	SecretKey string `json:"secret_key" yaml:"secret_key"` // 32 字节密钥，用于 AES-256-GCM 加密
}

// Storage Storage configuration
type Storage struct {
	// ServiceURL is the storage microservice base URL (e.g. http://127.0.0.1:8103).
	// When set, knowledge uploads use POST /v1/file/initiate-upload instead of direct S3.
	ServiceURL string  `json:"service_url" yaml:"service_url"`
	S3         *S3     `json:"s3" yaml:"s3"`
	Bucket     *Bucket `json:"bucket" yaml:"bucket"`
}

// S3 S3 configuration
type S3 struct {
	Endpoint  string `json:"endpoint" yaml:"endpoint"`
	AccessKey string `json:"access_key" yaml:"access_key"`
	SecretKey string `json:"secret_key" yaml:"secret_key"`
	UseSsl    bool   `json:"use_ssl" yaml:"use_ssl"`
	Region    string `json:"region" yaml:"region"`
}

// Bucket Bucket configuration
type Bucket struct {
	Name       string `json:"name" yaml:"name"`
	AutoCreate bool   `json:"auto_create" yaml:"auto_create"`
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
		Namespace:   "mindcore",
		Worker: &HatchetWorker{
			Count:       10,
			Concurrency: 5,
			Timeout:     300,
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
