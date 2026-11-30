package external

import (
	"context"
	"io"
)

// ObjectRef identifies an object stored via the storage microservice.
type ObjectRef struct {
	FileID    int64
	ObjectKey string
	Bucket    string
}

// Storage uploads and fetches blobs through the storage HTTP API (/v1/file/*).
type Storage interface {
	Upload(ctx context.Context, name, mimeType string, size int64, body io.Reader) (*ObjectRef, error)
	Download(ctx context.Context, ref *ObjectRef) (io.ReadCloser, error)
}
