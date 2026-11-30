package biz

import (
	"time"

	"github.com/google/wire"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewFileUsecase,
	NewTenantStorageConfigUsecase,
)

// FileStatus 文件状态
type FileStatus int32

const (
	FileStatusPending  FileStatus = 0 // 待上传
	FileStatusUploaded FileStatus = 1 // 已上传
)

// FileVisibility 文件可见范围
type FileVisibility int32

const (
	FileVisibilityPrivate FileVisibility = 1 // 私有
	FileVisibilityTenant  FileVisibility = 2 // 租户内
	FileVisibilityPublic  FileVisibility = 3 // 公开
)

// BizType 业务类型
type BizType int32

const (
	BizTypeGeneral  BizType = 1 // 通用
	BizTypeAvatar   BizType = 2 // 头像
	BizTypeDocument BizType = 3 // 文档
)

// InitiateUploadRequest 申请上传请求
type InitiateUploadRequest struct {
	ParentID   int64
	Name       string
	Size       int64
	MimeType   string
	BizType    int32
	Visibility int32
	SHA256     string
}

// UploadInfo 上传信息
type UploadInfo struct {
	UploadID  string
	FileID    int64
	UploadURL string
	ExpiresAt time.Time
}

// DownloadInfo 下载信息
type DownloadInfo struct {
	DownloadURL string
	ExpiresAt   time.Time
}

// MultipartUploadInfo 分片上传信息
type MultipartUploadInfo struct {
	UploadID string         // S3 分片上传 ID
	FileID   int64          // 文件记录 ID
	PartSize int64          // 分片大小
	Parts    []PartInfo     // 分片上传 URL 列表
}

// PartInfo 分片信息
type PartInfo struct {
	PartNumber int32
	UploadURL  string
}

// CompleteMultipartUploadRequest 完成分片上传请求
type CompleteMultipartUploadRequest struct {
	FileID   int64
	UploadID string
	Parts    []CompletedPart
}

// MultipartThreshold 分片上传阈值 (5MB)
const MultipartThreshold int64 = 5 * 1024 * 1024

// DefaultPartSize 默认分片大小 (5MB)
const DefaultPartSize int64 = 5 * 1024 * 1024
