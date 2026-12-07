package storage

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"
)

const (
	// DriverS3 使用 S3 协议兼容对象存储。
	DriverS3 = "s3"
	// DriverLocal 使用本地目录存储。
	DriverLocal = "local"
)

// S3Config 定义 S3 协议对象存储连接配置。
type S3Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Region    string
	UseSSL    bool
}

// Config 定义通用存储后端配置。
type Config struct {
	Driver   string
	S3       S3Config
	Bucket   string
	LocalDir string
}

// ObjectInfo 描述对象元数据。
type ObjectInfo struct {
	Key          string
	Size         int64
	ContentType  string
	ETag         string
	LastModified time.Time
}

// Store 抽象跨服务复用的对象/文件读写能力（S3 与本地目录）。
type Store interface {
	PutObject(ctx context.Context, key string, body io.Reader, contentType string) error
	GetObject(ctx context.Context, key string) (io.ReadCloser, error)
	DeleteObject(ctx context.Context, key string) error
	HeadObject(ctx context.Context, key string) (*ObjectInfo, error)
	CopyObject(ctx context.Context, srcKey, dstKey string) error
}

// NewStore 根据驱动类型初始化存储实例。
func NewStore(ctx context.Context, cfg Config) (Store, error) {
	driver := strings.ToLower(strings.TrimSpace(cfg.Driver))
	if driver == "" {
		if strings.TrimSpace(cfg.LocalDir) != "" && strings.TrimSpace(cfg.S3.Endpoint) == "" {
			driver = DriverLocal
		} else {
			driver = DriverS3
		}
	}

	switch driver {
	case DriverLocal:
		return NewLocalStore(cfg.LocalDir)
	case DriverS3:
		return NewS3Store(ctx, cfg.S3, cfg.Bucket)
	default:
		return nil, fmt.Errorf("unsupported storage driver: %s", driver)
	}
}
