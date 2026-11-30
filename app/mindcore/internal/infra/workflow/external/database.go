package external

import "context"

// DatabaseRecord is a row returned from table-type database query.
type DatabaseRecord struct {
	ID     string            `json:"id"`
	Values map[string]string `json:"values"`
}

// Database queries Cool database resources for workflow nodes.
type Database interface {
	QueryRecords(ctx context.Context, databaseID int64, operation, filter string, limit int) ([]DatabaseRecord, error)
}
