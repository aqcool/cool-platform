package data

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	pkgStorage "github.com/aqcool/cool-platform/pkg/storage"
)

// s3Uploader implements biz.S3Uploader using pkg/storage (S3 or local directory).
type s3Uploader struct {
	store pkgStorage.Store
	log   *slog.Logger
}

// NewS3Uploader creates an uploader backed by pkg/storage (S3 or local directory).
func NewS3Uploader(c *conf.Storage, logger *slog.Logger) knowledgebiz.S3Uploader {
	l := logger.With("module", "data/s3_uploader")
	if c == nil {
		l.Warn("storage not configured; knowledge uploads will fail until storage is set")
		return &noopS3Uploader{log: l}
	}

	driver := strings.ToLower(strings.TrimSpace(c.Driver))
	if driver == pkgStorage.DriverLocal || (driver == "" && strings.TrimSpace(c.LocalDir) != "" && (c.S3 == nil || c.S3.Endpoint == "")) {
		store, err := pkgStorage.NewStore(context.Background(), pkgStorage.Config{
			Driver:   pkgStorage.DriverLocal,
			LocalDir: c.LocalDir,
		})
		if err != nil {
			l.Error(fmt.Sprintf("failed to init local storage: %v", err))
			return &noopS3Uploader{log: l}
		}
		return &s3Uploader{
			store: store,
			log:   l,
		}
	}

	if c.S3 == nil || c.S3.Endpoint == "" {
		l.Warn("storage S3 not configured; knowledge uploads will fail until storage is set")
		return &noopS3Uploader{log: l}
	}
	if c.Bucket == nil || c.Bucket.Name == "" {
		l.Warn("storage bucket not configured; knowledge uploads will fail")
		return &noopS3Uploader{log: l}
	}

	store, err := pkgStorage.NewStore(context.Background(), pkgStorage.Config{
		Driver: driver,
		Bucket: c.Bucket.Name,
		S3: pkgStorage.S3Config{
			Endpoint:  c.S3.Endpoint,
			AccessKey: c.S3.AccessKey,
			SecretKey: c.S3.SecretKey,
			Region:    c.S3.Region,
			UseSSL:    c.S3.UseSsl,
		},
	})
	if err != nil {
		l.Error(fmt.Sprintf("failed to init S3 storage: %v", err))
		return &noopS3Uploader{log: l}
	}

	return &s3Uploader{
		store: store,
		log:   l,
	}
}

func (u *s3Uploader) PutObject(ctx context.Context, key string, reader io.Reader, contentType string) (string, error) {
	if u.store == nil {
		return "", fmt.Errorf("storage not configured")
	}
	if err := u.store.PutObject(ctx, key, reader, contentType); err != nil {
		return "", err
	}
	return key, nil
}

func (u *s3Uploader) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	if u.store == nil {
		return nil, fmt.Errorf("storage not configured")
	}
	return u.store.GetObject(ctx, key)
}

func (u *s3Uploader) DeleteObject(ctx context.Context, key string) error {
	if u.store == nil {
		return fmt.Errorf("storage not configured")
	}
	return u.store.DeleteObject(ctx, key)
}

func (u *s3Uploader) GenerateObjectKey(tenantID int64, knowledgeID int64, itemID int64, filename string) string {
	return fmt.Sprintf("%d/%d/%d/%s", tenantID, knowledgeID, itemID, filename)
}

// noopS3Uploader fails loudly when storage is not configured.
type noopS3Uploader struct {
	log *slog.Logger
}

func (u *noopS3Uploader) PutObject(ctx context.Context, key string, reader io.Reader, contentType string) (string, error) {
	return "", fmt.Errorf("object storage is not configured: set storage.driver=local or storage.s3.endpoint and storage.bucket.name in mindcore config")
}

func (u *noopS3Uploader) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("object storage is not configured")
}

func (u *noopS3Uploader) DeleteObject(ctx context.Context, key string) error {
	return fmt.Errorf("object storage is not configured")
}

func (u *noopS3Uploader) GenerateObjectKey(tenantID int64, knowledgeID int64, itemID int64, filename string) string {
	return fmt.Sprintf("%d/%d/%d/%s", tenantID, knowledgeID, itemID, filename)
}
