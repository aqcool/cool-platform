package external

import (
	"context"
	"io"
)

// ObjectRef identifies an object stored via pkg/storage.
type ObjectRef struct {
	FileID    int64
	ObjectKey string
	Bucket    string
}

// Storage uploads and fetches blobs through pkg/storage.
type Storage interface {
	Upload(ctx context.Context, name, mimeType string, size int64, body io.Reader) (*ObjectRef, error)
	Download(ctx context.Context, ref *ObjectRef) (io.ReadCloser, error)
}
