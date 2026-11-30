package socketio

import (
	adapter "github.com/zishang520/socket.io/adapters/adapter/v3"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

// AdapterConfig holds PostgreSQL adapter configuration.
type AdapterConfig struct {
	TableName string
}

// PostgreSQLAdapterConstructor creates PostgreSQL-based adapters for distributed Socket.IO deployment.
// For single-instance deployment, this is not needed.
type PostgreSQLAdapterConstructor struct {
	config *AdapterConfig
}

// NewPostgreSQLAdapter creates a PostgreSQL adapter constructor.
// Note: This requires a PostgreSQL connection pool to be set up separately.
func NewPostgreSQLAdapter(cfg *AdapterConfig) (socketio.AdapterConstructor, error) {
	// For now, return a simple in-memory adapter for single-instance deployment
	// In production with multiple instances, implement proper PostgreSQL adapter
	return &PostgreSQLAdapterConstructor{config: cfg}, nil
}

// New implements AdapterConstructor interface.
func (c *PostgreSQLAdapterConstructor) New(nsp socketio.Namespace) socketio.Adapter {
	// Return default in-memory adapter
	return adapter.NewAdapter(nsp)
}
