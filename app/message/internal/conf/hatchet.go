package conf

// Hatchet Hatchet task queue configuration
type Hatchet struct {
	Enabled     bool   `json:"enabled" yaml:"enabled"`           // Enable Hatchet integration
	GRPCAddress string `json:"grpc_address" yaml:"grpc_address"` // Hatchet Engine gRPC endpoint
	APIToken    string `json:"api_token" yaml:"api_token"`       // API token for authentication
	Namespace   string `json:"namespace" yaml:"namespace"`       // Tenant namespace for isolation
	Worker      *HatchetWorker    `json:"worker" yaml:"worker"`
	Streaming   *HatchetStreaming `json:"streaming" yaml:"streaming"`
	Tenant      *HatchetTenant    `json:"tenant" yaml:"tenant"`
}

// HatchetWorker Worker configuration
type HatchetWorker struct {
	Count        int   `json:"count" yaml:"count"`                 // Number of worker instances
	Concurrency  int   `json:"concurrency" yaml:"concurrency"`     // Concurrent tasks per worker
	Timeout      int64 `json:"timeout" yaml:"timeout"`             // Task execution timeout (seconds)
	MaxRetry     int   `json:"max_retry" yaml:"max_retry"`         // Maximum retry count
}

// HatchetStreaming Streaming configuration
type HatchetStreaming struct {
	Enabled           bool  `json:"enabled" yaml:"enabled"`                         // Enable streaming output
	SSETimeout        int64 `json:"sse_timeout" yaml:"sse_timeout"`                 // SSE connection timeout (seconds)
	HeartbeatInterval int64 `json:"heartbeat_interval" yaml:"heartbeat_interval"`   // Heartbeat interval (seconds)
}

// HatchetTenant Tenant isolation configuration
type HatchetTenant struct {
	IsolationEnabled       bool `json:"isolation_enabled" yaml:"isolation_enabled"`             // Enable tenant isolation
	MaxConcurrentPerTenant int  `json:"max_concurrent_per_tenant" yaml:"max_concurrent_per_tenant"` // Max concurrent per tenant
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