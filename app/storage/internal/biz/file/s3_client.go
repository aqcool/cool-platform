package file

import (
	"context"
	"time"
)

// S3Client 是 S3 操作的接口定义
type S3Client interface {
	// BucketExists 检查 bucket 是否存在
	BucketExists(ctx context.Context, bucket string) (bool, error)
	// MakeBucket 创建 bucket
	MakeBucket(ctx context.Context, bucket string, region string) error
	// PresignedPutObject 生成预签名上传 URL
	PresignedPutObject(ctx context.Context, bucket, key string, expires time.Duration) (string, error)
	// PresignedPutObjectWithContentType 生成带内容类型限制的预签名上传 URL
	PresignedPutObjectWithContentType(ctx context.Context, bucket, key, contentType string, expires time.Duration) (string, error)
	// PresignedGetObject 生成预签名下载 URL
	PresignedGetObject(ctx context.Context, bucket, key string, expires time.Duration) (string, error)
	// RemoveObject 删除对象
	RemoveObject(ctx context.Context, bucket, key string) error
	// CopyObject 复制对象
	CopyObject(ctx context.Context, srcBucket, srcKey, dstBucket, dstKey string) error
	// HeadObject 检查对象是否存在
	HeadObject(ctx context.Context, bucket, key string) (bool, error)
	// CreateMultipartUpload 初始化分片上传
	CreateMultipartUpload(ctx context.Context, bucket, key, contentType string) (string, error)
	// PresignedUploadPart 生成分片上传预签名 URL
	PresignedUploadPart(ctx context.Context, bucket, key, uploadID string, partNumber int32, expires time.Duration) (string, error)
	// CompleteMultipartUpload 完成分片上传
	CompleteMultipartUpload(ctx context.Context, bucket, key, uploadID string, parts []CompletedPart) error
	// AbortMultipartUpload 取消分片上传
	AbortMultipartUpload(ctx context.Context, bucket, key, uploadID string) error
}

// CompletedPart 已完成的分片
type CompletedPart struct {
	PartNumber int32
	ETag       string
}
