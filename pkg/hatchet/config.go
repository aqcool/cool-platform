// Package hatchet provides a client wrapper for Hatchet distributed task queue.
// Hatchet is a durable, fault-tolerant task queue and workflow engine.
// https://hatchet.run
package hatchet

// Config holds the configuration for Hatchet client.
type Config struct {
	// Enabled controls whether Hatchet is enabled.
	Enabled bool `json:"enabled" yaml:"enabled"`

	// GRPCAddress is the Hatchet Engine gRPC endpoint.
	GRPCAddress string `json:"grpc_address" yaml:"grpc_address"`

	// APIToken is the authentication token for Hatchet API.
	// Can be set via environment variable HATCHET_API_TOKEN.
	APIToken string `json:"api_token" yaml:"api_token"`

	// Namespace is the tenant namespace for workflow isolation.
	Namespace string `json:"namespace" yaml:"namespace"`

	// Worker configuration
	Worker WorkerConfig `json:"worker" yaml:"worker"`

	// Streaming configuration
	Streaming StreamingConfig `json:"streaming" yaml:"streaming"`

	// Tenant isolation configuration
	Tenant TenantConfig `json:"tenant" yaml:"tenant"`
}

// WorkerConfig holds worker-specific configuration.
type WorkerConfig struct {
	// Count is the number of worker instances.
	Count int `json:"count" yaml:"count"`

	// Concurrency is the number of concurrent tasks per worker.
	Concurrency int `json:"concurrency" yaml:"concurrency"`

	// Timeout is the default task execution timeout in seconds.
	Timeout int64 `json:"timeout" yaml:"timeout"`

	// MaxRetry is the maximum number of retries for failed tasks.
	MaxRetry int `json:"max_retry" yaml:"max_retry"`
}

// StreamingConfig holds streaming-specific configuration.
type StreamingConfig struct {
	// Enabled controls whether streaming is enabled.
	Enabled bool `json:"enabled" yaml:"enabled"`

	// SSETimeout is the timeout for SSE connections in seconds.
	SSETimeout int64 `json:"sse_timeout" yaml:"sse_timeout"`

	// HeartbeatInterval is the interval for streaming heartbeats in seconds.
	HeartbeatInterval int64 `json:"heartbeat_interval" yaml:"heartbeat_interval"`
}

// TenantConfig holds tenant isolation configuration.
type TenantConfig struct {
	// IsolationEnabled controls whether tenant isolation is enabled.
	IsolationEnabled bool `json:"isolation_enabled" yaml:"isolation_enabled"`

	// MaxConcurrentPerTenant is the maximum concurrent workflows per tenant.
	MaxConcurrentPerTenant int `json:"max_concurrent_per_tenant" yaml:"max_concurrent_per_tenant"`

	// MaxQueueDepthPerTenant is the maximum queue depth per tenant.
	MaxQueueDepthPerTenant int `json:"max_queue_depth_per_tenant" yaml:"max_queue_depth_per_tenant"`
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Enabled:     false,
		Namespace:   "default",
		GRPCAddress: "localhost:7070",
		Worker: WorkerConfig{
			Count:       10,
			Concurrency: 5,
			Timeout:     300,
			MaxRetry:    3,
		},
		Streaming: StreamingConfig{
			Enabled:           true,
			SSETimeout:        600,
			HeartbeatInterval: 30,
		},
		Tenant: TenantConfig{
			IsolationEnabled:       true,
			MaxConcurrentPerTenant: 10,
			MaxQueueDepthPerTenant: 100,
		},
	}
}

// IsEnabled returns true if Hatchet is properly configured and enabled.
func (c *Config) IsEnabled() bool {
	return c.Enabled && c.GRPCAddress != "" && c.APIToken != ""
}
