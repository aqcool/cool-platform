// Package storage provides object storage interfaces.
package storage

import "context"

// GetOptFn is a functional option for GetObject operations.
type GetOptFn func(*GetOptions)

// GetOptions contains options for GetObject operations.
type GetOptions struct {
	Expires int
}

// WithExpires sets the expiration time for signed URLs.
func WithExpires(expires int) GetOptFn {
	return func(o *GetOptions) {
		o.Expires = expires
	}
}

// Storage defines the interface for storage operations.
type Storage interface {
	GetObjectURL(ctx context.Context, objectKey string, opts ...GetOptFn) (string, error)
}

// ObjectStorage defines the interface for object storage operations.
type ObjectStorage interface {
	GetObjectURL(ctx context.Context, objectKey string, opts ...GetOptFn) (string, error)
}
