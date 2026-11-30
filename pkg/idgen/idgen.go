// Package idgen provides ID generation interfaces.
package idgen

import "context"

// IDGenerator defines the interface for generating unique IDs.
type IDGenerator interface {
	GenID(ctx context.Context) (int64, error)
	GenMultiIDs(ctx context.Context, count int) ([]int64, error)
}
