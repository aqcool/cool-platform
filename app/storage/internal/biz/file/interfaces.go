package file

import (
	"context"

	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"
)

// BucketManager Bucket 管理接口
type BucketManager interface {
	// GetDefaultBucket 获取默认bucket名称
	GetDefaultBucket() string
	// GenerateObjectKey 生成对象存储路径
	GenerateObjectKey(tenantID int64, bizType BizType, filename string) string
	// GenerateUploadURL 生成预签名上传URL
	GenerateUploadURL(ctx context.Context, bucket, objectKey string) (string, int64, error)
	// GenerateDownloadURL 生成预签名下载URL
	GenerateDownloadURL(ctx context.Context, bucket, objectKey string, expiresIn int64) (string, int64, error)
	// DeleteObject 删除对象
	DeleteObject(ctx context.Context, bucket, objectKey string) error
}

// Lifecycle 文件生命周期管理接口
type Lifecycle interface {
	// OnUploadComplete 上传完成处理
	OnUploadComplete(ctx context.Context, file *ent.File) error
	// SoftDelete 软删除文件
	SoftDelete(ctx context.Context, file *ent.File) error
	// Archive 归档文件
	Archive(ctx context.Context, file *ent.File) error
	// Restore 恢复文件
	Restore(ctx context.Context, file *ent.File) error
	// Cleanup 清理过期文件
	Cleanup(ctx context.Context) error
}
