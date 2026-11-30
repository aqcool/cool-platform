package file

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path"
	"strings"
	"sync"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/storage/v1"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// FileRepo is a File repository interface.
type FileRepo interface {
	FindByID(ctx context.Context, tenantID int64, id int64) (*ent.File, error)
	FindByObjectKey(ctx context.Context, objectKey string) (*ent.File, error)
	List(ctx context.Context, tenantID int64, pageSize int32, page int32, parentID int64, fileType string, orderBy string) ([]*ent.File, int32, error)
	Create(ctx context.Context, file *ent.File) (*ent.File, error)
	Update(ctx context.Context, file *ent.File) (*ent.File, error)
	Delete(ctx context.Context, tenantID int64, id int64) error
	BatchDelete(ctx context.Context, tenantID int64, ids []int64) error
	FindBySHA256(ctx context.Context, tenantID int64, bizType int32, sha256 string) (*ent.File, error)
	ListByTreePrefix(ctx context.Context, tenantID int64, treePrefix string) ([]*ent.File, error)
	ListByParentID(ctx context.Context, tenantID int64, parentID int64) ([]*ent.File, error)
	HasChildren(ctx context.Context, tenantID int64, parentID int64) (bool, error)
	UpdateTreePath(ctx context.Context, id int64, level int32, tree string) error
	DeleteByTreePrefix(ctx context.Context, tenantID int64, treePrefix string) error
}

// S3ClientManager is an S3 client manager interface.
type S3ClientManager interface {
	GetClient(ctx context.Context, tenantID int64) (S3Client, error)
	GetDefaultBucket(tenantID int64) string
	GetPlatformClient() S3Client
	GetPlatformBucket() string
	InvalidateClient(tenantID int64)
}

// FileUsecase is a File usecase.
type FileUsecase struct {
	repo      FileRepo
	s3Manager S3ClientManager
	log       *slog.Logger
}

// NewFileUsecase creates a new File usecase.
func NewFileUsecase(repo FileRepo, s3Manager S3ClientManager, logger *slog.Logger) *FileUsecase {
	return &FileUsecase{
		repo:      repo,
		s3Manager: s3Manager,
		log:       logger.With("module", "biz/file"),
	}
}

// MaxFileSize is the maximum allowed file size (500MB).
const MaxFileSize int64 = 500 * 1024 * 1024

// maxBatchDownloadConcurrency 限制批量签发预签名下载链接的最大并发数，防止大批量请求打满连接池。
const maxBatchDownloadConcurrency = 10

// sanitizeObjectKeyFileName 清洗上传文件名，剥离路径分隔符与 ".." 路径段，防止构造路径穿越 object_key。
func sanitizeObjectKeyFileName(name string) (string, string) {
	normalized := strings.ReplaceAll(name, "\\", "/")
	base := path.Base(normalized)
	base = strings.ReplaceAll(base, "/", "")
	base = strings.ReplaceAll(base, "\\", "")
	for strings.Contains(base, "..") {
		base = strings.ReplaceAll(base, "..", "")
	}
	base = strings.TrimSpace(base)
	if base == "" || base == "." {
		base = "file"
	}

	ext := path.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	stem = strings.ReplaceAll(stem, " ", "_")
	if stem == "" {
		stem = "file"
	}
	ext = strings.ReplaceAll(ext, " ", "_")
	return stem, ext
}

// buildObjectKey 生成租户隔离的对象键：<tenantID>/<parentID>/<uuid>-<safeName><ext>。
func buildObjectKey(tenantID int64, parentID int64, name string) (string, string) {
	stem, ext := sanitizeObjectKeyFileName(name)
	uuid := fmt.Sprintf("%016x-%016x", time.Now().UnixNano(), uint64(tenantID)<<32|uint64(parentID))
	objectKey := fmt.Sprintf("%d/%d/%s-%s%s", tenantID, parentID, uuid, stem, ext)
	return objectKey, ext
}

// isSafeObjectKey 校验对象键不含路径穿越或非法分隔符，防止通过 ".." 或 "\" 越权访问其他租户对象。
func isSafeObjectKey(objectKey string) bool {
	if objectKey == "" || strings.HasPrefix(objectKey, "/") {
		return false
	}
	if strings.Contains(objectKey, "\\") || strings.Contains(objectKey, "..") || strings.ContainsRune(objectKey, '\x00') {
		return false
	}
	return true
}

// hasTenantObjectKeyPrefix 校验对象键严格以 "<tenantID>/" 开头。
func hasTenantObjectKeyPrefix(tenantID int64, objectKey string) bool {
	if tenantID <= 0 {
		return false
	}
	return strings.HasPrefix(objectKey, fmt.Sprintf("%d/", tenantID))
}

// InitiateUpload initiates a file upload.
func (uc *FileUsecase) InitiateUpload(ctx context.Context, tenantID int64, userID int64, req *InitiateUploadRequest) (*UploadInfo, error) {
	// Validate request
	if req.Name == "" || req.Size <= 0 || req.MimeType == "" {
		return nil, ErrInvalidFileName
	}

	// Check file size limit
	if req.Size > MaxFileSize {
		return nil, ErrFileSizeTooLarge
	}

	// Check if parent folder exists (if specified)
	if req.ParentID > 0 {
		parent, err := uc.repo.FindByID(ctx, tenantID, req.ParentID)
		if err != nil {
			return nil, ErrFolderNotFound
		}
		if parent.Type != "folder" {
			return nil, ErrInvalidFileName
		}
	}

	// Check for deduplication by SHA256.
	// Uploaded files are reused directly; pending files reuse the same record and object key
	// so a failed client upload can be retried without inserting a duplicate row.
	var pendingFile *ent.File
	if req.SHA256 != "" {
		existing, _ := uc.repo.FindBySHA256(ctx, tenantID, req.BizType, req.SHA256)
		if existing != nil {
			if existing.Status == int32(FileStatusUploaded) {
				return &UploadInfo{
					UploadID:  fmt.Sprintf("dup-%d", existing.ID),
					FileID:    existing.ID,
					UploadURL: "",
					ExpiresAt: time.Now().Add(24 * time.Hour),
				}, nil
			}
			pendingFile = existing
		}
	}

	// Get tenant S3 client
	s3Client, err := uc.s3Manager.GetClient(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if pendingFile != nil {
		uploadURL, err := s3Client.PresignedPutObjectWithContentType(
			ctx,
			pendingFile.Bucket,
			pendingFile.ObjectKey,
			req.MimeType,
			3600*time.Second,
		)
		if err != nil {
			return nil, err
		}
		return &UploadInfo{
			UploadID:  fmt.Sprintf("upload-%d", pendingFile.ID),
			FileID:    pendingFile.ID,
			UploadURL: uploadURL,
			ExpiresAt: time.Now().Add(3600 * time.Second),
		}, nil
	}

	// Generate object key with UUID to prevent prediction
	bucket := uc.s3Manager.GetDefaultBucket(tenantID)
	objectKey, ext := buildObjectKey(tenantID, req.ParentID, req.Name)

	// Create pending file record first (before S3 operation to avoid orphaned objects)
	file := &ent.File{
		TenantID:   tenantID,
		Type:       "file",
		ParentID:   req.ParentID,
		Bucket:     bucket,
		ObjectKey:  objectKey,
		Name:       req.Name,
		Ext:        ext,
		MimeType:   req.MimeType,
		Size:       req.Size,
		Sha256:     req.SHA256,
		Status:     int32(FileStatusPending),
		BizType:    int32(req.BizType),
		Visibility: int32(req.Visibility),
		UploadedBy: userID,
	}

	created, err := uc.repo.Create(ctx, file)
	if err != nil {
		return nil, err
	}

	// Generate presigned upload URL with content type restriction
	uploadURL, err := s3Client.PresignedPutObjectWithContentType(ctx, bucket, objectKey, req.MimeType, 3600*time.Second)
	if err != nil {
		// S3 operation failed, rollback DB record to avoid orphaned state
		if delErr := uc.repo.Delete(ctx, tenantID, created.ID); delErr != nil {
			uc.log.Warn(fmt.Sprintf("failed to rollback file record %d after S3 error: %v", created.ID, delErr))
		}
		return nil, err
	}

	return &UploadInfo{
		UploadID:  fmt.Sprintf("upload-%d", created.ID),
		FileID:    created.ID,
		UploadURL: uploadURL,
		ExpiresAt: time.Now().Add(3600 * time.Second),
	}, nil
}

// ConfirmUpload confirms a file upload.
func (uc *FileUsecase) ConfirmUpload(ctx context.Context, tenantID int64, fileID int64, sha256 string) (*ent.File, error) {
	// Get file
	file, err := uc.repo.FindByID(ctx, tenantID, fileID)
	if err != nil {
		return nil, err
	}

	if file.TenantID != tenantID {
		return nil, ErrTenantIsolation
	}

	if file.Status != int32(FileStatusPending) {
		return nil, ErrFileNotUploaded
	}

	// Verify file exists in S3
	s3Client, err := uc.s3Manager.GetClient(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	exists, err := s3Client.HeadObject(ctx, file.Bucket, file.ObjectKey)
	if err != nil {
		return nil, fmt.Errorf("failed to verify file in storage: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("file not found in storage, upload may have failed")
	}

	// Update file status
	file.Status = int32(FileStatusUploaded)
	if sha256 != "" {
		file.Sha256 = sha256
	}

	return uc.repo.Update(ctx, file)
}

// InitiateMultipartUpload initiates a multipart upload for large files.
func (uc *FileUsecase) InitiateMultipartUpload(ctx context.Context, tenantID int64, userID int64, req *InitiateUploadRequest) (*MultipartUploadInfo, error) {
	// Validate request
	if req.Name == "" || req.Size <= 0 || req.MimeType == "" {
		return nil, ErrInvalidFileName
	}

	// Check file size limit
	if req.Size > MaxFileSize {
		return nil, ErrFileSizeTooLarge
	}

	// Check if parent folder exists (if specified)
	if req.ParentID > 0 {
		parent, err := uc.repo.FindByID(ctx, tenantID, req.ParentID)
		if err != nil {
			return nil, ErrFolderNotFound
		}
		if parent.Type != "folder" {
			return nil, ErrInvalidFileName
		}
	}

	// Get tenant S3 client
	s3Client, err := uc.s3Manager.GetClient(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	// Generate object key
	bucket := uc.s3Manager.GetDefaultBucket(tenantID)
	objectKey, ext := buildObjectKey(tenantID, req.ParentID, req.Name)

	// Create S3 multipart upload
	uploadID, err := s3Client.CreateMultipartUpload(ctx, bucket, objectKey, req.MimeType)
	if err != nil {
		return nil, err
	}

	// Create pending file record
	file := &ent.File{
		TenantID:   tenantID,
		Type:       "file",
		ParentID:   req.ParentID,
		Bucket:     bucket,
		ObjectKey:  objectKey,
		Name:       req.Name,
		Ext:        ext,
		MimeType:   req.MimeType,
		Size:       req.Size,
		Sha256:     req.SHA256,
		Status:     int32(FileStatusPending),
		BizType:    int32(req.BizType),
		Visibility: int32(req.Visibility),
		UploadedBy: userID,
	}

	created, err := uc.repo.Create(ctx, file)
	if err != nil {
		// Abort S3 multipart upload on DB error
		_ = s3Client.AbortMultipartUpload(ctx, bucket, objectKey, uploadID)
		return nil, err
	}

	// Calculate part count and generate presigned URLs
	partSize := DefaultPartSize
	partCount := int32((req.Size + partSize - 1) / partSize)
	if partCount > 10000 {
		partCount = 10000 // S3 limit
	}

	parts := make([]PartInfo, 0, partCount)
	for i := int32(1); i <= partCount; i++ {
		presignURL, err := s3Client.PresignedUploadPart(ctx, bucket, objectKey, uploadID, i, 3600*time.Second)
		if err != nil {
			// Abort on error
			_ = s3Client.AbortMultipartUpload(ctx, bucket, objectKey, uploadID)
			return nil, err
		}
		parts = append(parts, PartInfo{
			PartNumber: i,
			UploadURL:  presignURL,
		})
	}

	return &MultipartUploadInfo{
		UploadID: uploadID,
		FileID:   created.ID,
		PartSize: partSize,
		Parts:    parts,
	}, nil
}

// CompleteMultipartUpload completes a multipart upload.
func (uc *FileUsecase) CompleteMultipartUpload(ctx context.Context, tenantID int64, req *CompleteMultipartUploadRequest) (*ent.File, error) {
	// Get file
	file, err := uc.repo.FindByID(ctx, tenantID, req.FileID)
	if err != nil {
		return nil, err
	}

	if file.TenantID != tenantID {
		return nil, ErrTenantIsolation
	}

	if file.Status != int32(FileStatusPending) {
		return nil, ErrFileNotUploaded
	}

	// Get tenant S3 client
	s3Client, err := uc.s3Manager.GetClient(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	// Complete S3 multipart upload
	err = s3Client.CompleteMultipartUpload(ctx, file.Bucket, file.ObjectKey, req.UploadID, req.Parts)
	if err != nil {
		return nil, fmt.Errorf("failed to complete multipart upload: %w", err)
	}

	// Verify file exists in S3
	exists, err := s3Client.HeadObject(ctx, file.Bucket, file.ObjectKey)
	if err != nil || !exists {
		return nil, fmt.Errorf("file not found in storage after completion")
	}

	// Update file status
	file.Status = int32(FileStatusUploaded)

	return uc.repo.Update(ctx, file)
}

// AbortMultipartUpload aborts a multipart upload.
func (uc *FileUsecase) AbortMultipartUpload(ctx context.Context, tenantID int64, fileID int64, uploadID string) error {
	// Get file
	file, err := uc.repo.FindByID(ctx, tenantID, fileID)
	if err != nil {
		return err
	}

	if file.TenantID != tenantID {
		return ErrTenantIsolation
	}

	// Get tenant S3 client
	s3Client, err := uc.s3Manager.GetClient(ctx, tenantID)
	if err != nil {
		return err
	}

	// Abort S3 multipart upload
	if err := s3Client.AbortMultipartUpload(ctx, file.Bucket, file.ObjectKey, uploadID); err != nil {
		uc.log.Warn(fmt.Sprintf("failed to abort multipart upload: %v", err))
	}

	// Delete file record
	return uc.repo.Delete(ctx, tenantID, fileID)
}

// GetDownloadUrl generates a presigned download URL for an object.
func (uc *FileUsecase) GetDownloadUrl(ctx context.Context, tenantID int64, objectKey string, expiresIn int32) (*DownloadInfo, error) {
	if objectKey == "" {
		return nil, fmt.Errorf("object_key is required")
	}
	if !isSafeObjectKey(objectKey) {
		return nil, ErrTenantIsolation
	}

	isSuper := false
	if claims, ok := authn.FromContext(ctx); ok && claims.IsSuper {
		isSuper = true
	}

	// 签发 S3 预签名下载链接前必须校验 object_key 的租户归属，防止跨租户越权读取：
	// 1. 优先查询数据库文件记录，非超管必须满足 file.TenantID == tenantID；
	// 2. 若数据库无记录（如兼容历史对象或未入库对象），非超管必须严格满足 "<tenantID>/" 前缀且不含路径穿越。
	targetTenantID := tenantID
	var targetBucket string
	if uc.repo != nil {
		fileRecord, err := uc.repo.FindByObjectKey(ctx, objectKey)
		if err != nil && !errors.Is(err, ErrFileNotFound) {
			return nil, err
		}
		if fileRecord != nil {
			if !isSuper && fileRecord.TenantID != tenantID {
				return nil, ErrTenantIsolation
			}
			targetTenantID = fileRecord.TenantID
			targetBucket = fileRecord.Bucket
		} else if !isSuper && !hasTenantObjectKeyPrefix(tenantID, objectKey) {
			return nil, ErrTenantIsolation
		}
	} else if !isSuper && !hasTenantObjectKeyPrefix(tenantID, objectKey) {
		return nil, ErrTenantIsolation
	}

	// Get tenant S3 client
	s3Client, err := uc.s3Manager.GetClient(ctx, targetTenantID)
	if err != nil {
		return nil, err
	}

	bucket := targetBucket
	if bucket == "" {
		bucket = uc.s3Manager.GetDefaultBucket(targetTenantID)
	}

	// Generate presigned download URL
	if expiresIn <= 0 {
		expiresIn = 3600
	}

	downloadURL, err := s3Client.PresignedGetObject(ctx, bucket, objectKey, time.Duration(expiresIn)*time.Second)
	if err != nil {
		return nil, err
	}

	return &DownloadInfo{
		DownloadURL: downloadURL,
		ExpiresAt:   time.Now().Add(time.Duration(expiresIn) * time.Second),
	}, nil
}

// ListFiles returns a list of files.
func (uc *FileUsecase) ListFiles(ctx context.Context, tenantID int64, pageSize int32, page int32, parentID int64, fileType string, orderBy string) ([]*ent.File, int32, error) {
	return uc.repo.List(ctx, tenantID, pageSize, page, parentID, fileType, orderBy)
}

// GetFile retrieves a file by ID.
func (uc *FileUsecase) GetFile(ctx context.Context, tenantID int64, fileID int64) (*ent.File, error) {
	file, err := uc.repo.FindByID(ctx, tenantID, fileID)
	if err != nil {
		return nil, err
	}

	if file.TenantID != tenantID {
		return nil, ErrTenantIsolation
	}

	return file, nil
}

// UpdateFile updates an existing file.
func (uc *FileUsecase) UpdateFile(ctx context.Context, tenantID int64, file *ent.File) (*ent.File, error) {
	// Verify file exists and belongs to tenant
	existing, err := uc.repo.FindByID(ctx, tenantID, file.ID)
	if err != nil {
		return nil, err
	}

	if existing.TenantID != tenantID {
		return nil, ErrTenantIsolation
	}

	if file.Name != "" {
		existing.Name = file.Name
	}
	if file.BizType != 0 {
		existing.BizType = file.BizType
	}
	if file.Visibility != 0 {
		existing.Visibility = file.Visibility
	}

	return uc.repo.Update(ctx, existing)
}

// DeleteFile deletes a file by ID.
func (uc *FileUsecase) DeleteFile(ctx context.Context, tenantID int64, fileID int64) error {
	// Verify file exists and belongs to tenant
	file, err := uc.repo.FindByID(ctx, tenantID, fileID)
	if err != nil {
		return err
	}

	if file.TenantID != tenantID {
		return ErrTenantIsolation
	}

	// Delete object from S3
	s3Client, err := uc.s3Manager.GetClient(ctx, tenantID)
	if err != nil {
		return err
	}

	err = s3Client.RemoveObject(ctx, file.Bucket, file.ObjectKey)
	if err != nil {
		// Log warning but continue to delete database record
		// This allows cleanup of orphaned database records
		if strings.Contains(err.Error(), "NoSuchBucket") || strings.Contains(err.Error(), "NoSuchKey") {
			uc.log.Warn(fmt.Sprintf("object already deleted or bucket not found: bucket=%s, key=%s", file.Bucket, file.ObjectKey))
		} else {
			uc.log.Warn(fmt.Sprintf("failed to delete object from S3: %v", err))
		}
	}

	// Delete file from database
	return uc.repo.Delete(ctx, tenantID, fileID)
}

// BatchDeleteFiles deletes multiple files.
func (uc *FileUsecase) BatchDeleteFiles(ctx context.Context, tenantID int64, fileIDs []int64) error {
	// Get file info before deletion (for S3 cleanup)
	files := make([]*ent.File, 0, len(fileIDs))
	for _, fileID := range fileIDs {
		file, err := uc.repo.FindByID(ctx, tenantID, fileID)
		if err != nil {
			continue
		}
		if file.TenantID != tenantID {
			continue
		}
		files = append(files, file)
	}

	// Delete S3 objects first (best effort)
	s3Client, err := uc.s3Manager.GetClient(ctx, tenantID)
	if err != nil {
		uc.log.Warn(fmt.Sprintf("failed to get S3 client for batch delete: %v", err))
	} else {
		for _, file := range files {
			if file.ObjectKey == "" {
				continue
			}
			if delErr := s3Client.RemoveObject(ctx, file.Bucket, file.ObjectKey); delErr != nil {
				uc.log.Warn(fmt.Sprintf("failed to delete S3 object %s: %v", file.ObjectKey, delErr))
			}
		}
	}

	// Delete files from database
	return uc.repo.BatchDelete(ctx, tenantID, fileIDs)
}

// MoveFile moves a file to a new parent folder.
func (uc *FileUsecase) MoveFile(ctx context.Context, tenantID int64, fileID int64, targetParentID int64) (*ent.File, error) {
	// Verify file exists and belongs to tenant
	file, err := uc.repo.FindByID(ctx, tenantID, fileID)
	if err != nil {
		return nil, err
	}

	if file.TenantID != tenantID {
		return nil, ErrTenantIsolation
	}

	// Verify target is a folder (if specified)
	if targetParentID > 0 {
		parent, err := uc.repo.FindByID(ctx, tenantID, targetParentID)
		if err != nil {
			return nil, ErrFolderNotFound
		}
		if parent.Type != "folder" {
			return nil, ErrInvalidFileName
		}
	}

	// Update file parent
	file.ParentID = targetParentID
	return uc.repo.Update(ctx, file)
}

// CreateFolder creates a new folder.
func (uc *FileUsecase) CreateFolder(ctx context.Context, tenantID int64, parentID int64, name string) (*ent.File, error) {
	if name == "" {
		return nil, ErrInvalidFileName
	}

	// Calculate level and tree
	level := int32(0)
	tree := ""
	if parentID > 0 {
		parent, err := uc.repo.FindByID(ctx, tenantID, parentID)
		if err != nil {
			return nil, ErrFolderNotFound
		}
		if parent.Type != "folder" {
			return nil, ErrInvalidFileName
		}
		level = parent.Level + 1
		tree = parent.Tree + "," + fmt.Sprintf("%d", parentID)
	}

	folder := &ent.File{
		TenantID: tenantID,
		Type:     "folder",
		ParentID: parentID,
		Level:    level,
		Tree:     tree,
		Name:     name,
		Status:   int32(FileStatusUploaded), // Folders are always "uploaded"
	}

	return uc.repo.Create(ctx, folder)
}

// DeleteFolder deletes a folder and all its descendants.
func (uc *FileUsecase) DeleteFolder(ctx context.Context, tenantID int64, folderID int64) error {
	// Verify folder exists and belongs to tenant
	folder, err := uc.repo.FindByID(ctx, tenantID, folderID)
	if err != nil {
		return err
	}
	if folder.TenantID != tenantID {
		return ErrTenantIsolation
	}
	if folder.Type != "folder" {
		return ErrInvalidFileName
	}

	// Build tree prefix with comma delimiter to avoid partial match
	// e.g., "1,2," won't match "1,20,"
	treePrefix := folder.Tree
	if treePrefix != "" {
		treePrefix += ","
	}
	treePrefix += fmt.Sprintf("%d", folderID)

	// Find all descendants for S3 cleanup
	descendants, err := uc.repo.ListByTreePrefix(ctx, tenantID, treePrefix)
	if err != nil {
		return err
	}

	// Delete S3 objects for file descendants (best effort)
	s3Client, s3Err := uc.s3Manager.GetClient(ctx, tenantID)
	if s3Err == nil {
		for _, d := range descendants {
			if d.Type == "file" && d.ObjectKey != "" {
				if delErr := s3Client.RemoveObject(ctx, d.Bucket, d.ObjectKey); delErr != nil {
					uc.log.Warn(fmt.Sprintf("failed to delete S3 object %s: %v", d.ObjectKey, delErr))
				}
			}
		}
	}

	// Delete all descendants and folder from DB in single operation
	if err := uc.repo.DeleteByTreePrefix(ctx, tenantID, treePrefix); err != nil {
		return err
	}

	// Delete the folder itself
	return uc.repo.Delete(ctx, tenantID, folderID)
}

// MoveFolder moves a folder to a new parent.
func (uc *FileUsecase) MoveFolder(ctx context.Context, tenantID int64, folderID int64, newParentID int64) (*ent.File, error) {
	// Verify folder exists
	folder, err := uc.repo.FindByID(ctx, tenantID, folderID)
	if err != nil {
		return nil, err
	}
	if folder.TenantID != tenantID {
		return nil, ErrTenantIsolation
	}
	if folder.Type != "folder" {
		return nil, ErrInvalidFileName
	}

	// Verify new parent exists and is a folder
	if newParentID > 0 {
		parent, err := uc.repo.FindByID(ctx, tenantID, newParentID)
		if err != nil {
			return nil, ErrFolderNotFound
		}
		if parent.Type != "folder" {
			return nil, ErrInvalidFileName
		}
		// Prevent moving to own descendant
		if strings.HasPrefix(parent.Tree, folder.Tree+","+fmt.Sprintf("%d", folderID)) {
			return nil, ErrInvalidFileName
		}
	}

	// Calculate new level and tree
	newLevel := int32(0)
	newTree := ""
	if newParentID > 0 {
		parent, _ := uc.repo.FindByID(ctx, tenantID, newParentID)
		newLevel = parent.Level + 1
		newTree = parent.Tree + "," + fmt.Sprintf("%d", newParentID)
	}

	// Update folder
	folder.ParentID = newParentID
	folder.Level = newLevel
	folder.Tree = newTree

	// Update tree path
	err = uc.repo.UpdateTreePath(ctx, folderID, newLevel, newTree)
	if err != nil {
		return nil, err
	}

	// Update all descendants' tree paths
	// Build tree prefix with comma delimiter to avoid partial match
	oldTreePrefix := folder.Tree
	if oldTreePrefix != "" {
		oldTreePrefix += ","
	}
	oldTreePrefix += fmt.Sprintf("%d", folderID)

	descendants, err := uc.repo.ListByTreePrefix(ctx, tenantID, oldTreePrefix)
	if err != nil {
		return nil, err
	}
	for _, desc := range descendants {
		levelDiff := newLevel - folder.Level
		newDescLevel := desc.Level + levelDiff
		// Replace the old tree prefix with the new one
		newDescTree := newTree + strings.TrimPrefix(desc.Tree, oldTreePrefix)

		err = uc.repo.UpdateTreePath(ctx, desc.ID, newDescLevel, newDescTree)
		if err != nil {
			uc.log.Warn(fmt.Sprintf("failed to update descendant tree path: %v", err))
		}
	}

	return uc.repo.Update(ctx, folder)
}

// BatchGetDownloadUrls gets download URLs for multiple objects.
func (uc *FileUsecase) BatchGetDownloadUrls(ctx context.Context, tenantID int64, objectKeys []string, expiresIn int32) (map[string]*DownloadInfo, error) {
	if expiresIn <= 0 {
		expiresIn = 3600
	}

	// Concurrently generate download URLs with bounded concurrency and panic recovery
	var wg sync.WaitGroup
	sem := make(chan struct{}, maxBatchDownloadConcurrency)
	urls := make(map[string]*DownloadInfo, len(objectKeys))
	var mu sync.Mutex
	errs := make([]error, 0, len(objectKeys))

loop:
	for _, key := range objectKeys {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			mu.Lock()
			errs = append(errs, ctx.Err())
			mu.Unlock()
			break loop
		}

		wg.Add(1)
		go func(objectKey string) {
			defer wg.Done()
			defer func() { <-sem }()
			defer func() {
				if r := recover(); r != nil {
					if uc.log != nil {
						uc.log.Error("panic in BatchGetDownloadUrls", "object_key", objectKey, "panic", r)
					}
					mu.Lock()
					errs = append(errs, fmt.Errorf("failed to generate download url: internal panic"))
					mu.Unlock()
				}
			}()

			info, err := uc.GetDownloadUrl(ctx, tenantID, objectKey, expiresIn)
			if err != nil {
				mu.Lock()
				errs = append(errs, err)
				mu.Unlock()
				return
			}

			mu.Lock()
			urls[objectKey] = info
			mu.Unlock()
		}(key)
	}

	wg.Wait()

	if len(errs) > 0 {
		return nil, errs[0]
	}

	return urls, nil
}

// InitiateUploadWithAuth initiates a file upload with auth check.
func (uc *FileUsecase) InitiateUploadWithAuth(ctx context.Context, req *v1.InitiateUploadRequest) (*v1.UploadInfo, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	userID := claims.UserID
	tenantID := claims.TenantID

	info, err := uc.InitiateUpload(ctx, tenantID, userID, &InitiateUploadRequest{
		ParentID:   req.ParentId,
		Name:       req.Name,
		Size:       req.Size,
		MimeType:   req.MimeType,
		BizType:    req.BizType,
		Visibility: req.Visibility,
		SHA256:     req.Sha256,
	})
	if err != nil {
		return nil, err
	}

	return &v1.UploadInfo{
		UploadId:  info.UploadID,
		FileId:    info.FileID,
		UploadUrl: info.UploadURL,
		ExpiresAt: timestamppb.New(info.ExpiresAt),
	}, nil
}

// ConfirmUploadWithAuth confirms a file upload with auth check.
func (uc *FileUsecase) ConfirmUploadWithAuth(ctx context.Context, req *v1.ConfirmUploadRequest) (*v1.File, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	file, err := uc.ConfirmUpload(ctx, tenantID, req.Id, req.Sha256)
	if err != nil {
		return nil, err
	}

	return convertFileToProto(file), nil
}

// GetDownloadUrlWithAuth gets the download URL with auth check.
func (uc *FileUsecase) GetDownloadUrlWithAuth(ctx context.Context, req *v1.GetDownloadUrlRequest) (*v1.DownloadInfo, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	info, err := uc.GetDownloadUrl(ctx, tenantID, req.ObjectKey, req.ExpiresIn)
	if err != nil {
		return nil, err
	}

	return &v1.DownloadInfo{
		DownloadUrl: info.DownloadURL,
		ExpiresAt:   timestamppb.New(info.ExpiresAt),
	}, nil
}

// ListFilesWithAuth lists files with auth check.
func (uc *FileUsecase) ListFilesWithAuth(ctx context.Context, req *v1.ListFilesRequest) (*v1.ListFilesResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	parentID := req.ParentId
	files, total, err := uc.ListFiles(ctx, tenantID, req.PageSize, req.Page, parentID, req.Type, req.OrderBy)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.File, 0, len(files))
	for _, file := range files {
		items = append(items, convertFileToProto(file))
	}

	return &v1.ListFilesResponse{
		Items: items,
		Total: total,
	}, nil
}

// GetFileWithAuth gets a file with auth check.
func (uc *FileUsecase) GetFileWithAuth(ctx context.Context, req *v1.GetFileRequest) (*v1.File, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	file, err := uc.GetFile(ctx, tenantID, req.Id)
	if err != nil {
		return nil, err
	}

	return convertFileToProto(file), nil
}

// UpdateFileWithAuth updates a file with auth check.
func (uc *FileUsecase) UpdateFileWithAuth(ctx context.Context, req *v1.UpdateFileRequest) (*v1.File, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	file := &ent.File{
		ID:         req.File.Id,
		Name:       req.File.Name,
		BizType:    int32(req.File.BizType),
		Visibility: int32(req.File.Visibility),
	}

	updated, err := uc.UpdateFile(ctx, tenantID, file)
	if err != nil {
		return nil, err
	}

	return convertFileToProto(updated), nil
}

// DeleteFileWithAuth deletes a file with auth check.
func (uc *FileUsecase) DeleteFileWithAuth(ctx context.Context, req *v1.DeleteFileRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	err := uc.DeleteFile(ctx, tenantID, req.Id)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// BatchDeleteFilesWithAuth batch deletes files with auth check.
func (uc *FileUsecase) BatchDeleteFilesWithAuth(ctx context.Context, req *v1.BatchDeleteFilesRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	err := uc.BatchDeleteFiles(ctx, tenantID, req.Ids)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// MoveFileWithAuth moves a file with auth check.
func (uc *FileUsecase) MoveFileWithAuth(ctx context.Context, req *v1.MoveFileRequest) (*v1.File, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	file, err := uc.MoveFile(ctx, tenantID, req.Id, req.TargetParentId)
	if err != nil {
		return nil, err
	}

	return convertFileToProto(file), nil
}

// BatchGetDownloadUrlsWithAuth batch gets download URLs with auth check.
func (uc *FileUsecase) BatchGetDownloadUrlsWithAuth(ctx context.Context, req *v1.BatchGetDownloadUrlsRequest) (*v1.BatchGetDownloadUrlsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	urls, err := uc.BatchGetDownloadUrls(ctx, tenantID, req.ObjectKeys, req.ExpiresIn)
	if err != nil {
		return nil, err
	}

	downloadUrls := make(map[string]*v1.DownloadInfo)
	for objectKey, info := range urls {
		downloadUrls[objectKey] = &v1.DownloadInfo{
			DownloadUrl: info.DownloadURL,
			ExpiresAt:   timestamppb.New(info.ExpiresAt),
		}
	}

	return &v1.BatchGetDownloadUrlsResponse{
		DownloadUrls: downloadUrls,
	}, nil
}

// CreateFolderWithAuth creates a folder with auth check.
func (uc *FileUsecase) CreateFolderWithAuth(ctx context.Context, req *v1.CreateFolderRequest) (*v1.CreateFolderResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	file, err := uc.CreateFolder(ctx, tenantID, req.ParentId, req.Name)
	if err != nil {
		return nil, err
	}

	return &v1.CreateFolderResponse{
		File: convertFileToProto(file),
	}, nil
}

// DeleteFolderWithAuth deletes a folder with auth check.
func (uc *FileUsecase) DeleteFolderWithAuth(ctx context.Context, req *v1.DeleteFolderRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	err := uc.DeleteFolder(ctx, tenantID, req.Id)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// MoveFolderWithAuth moves a folder with auth check.
func (uc *FileUsecase) MoveFolderWithAuth(ctx context.Context, req *v1.MoveFolderRequest) (*v1.File, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	file, err := uc.MoveFolder(ctx, tenantID, req.Id, req.NewParentId)
	if err != nil {
		return nil, err
	}

	return convertFileToProto(file), nil
}

// InitiateMultipartUploadWithAuth initiates a multipart upload with auth check.
func (uc *FileUsecase) InitiateMultipartUploadWithAuth(ctx context.Context, req *v1.InitiateUploadRequest) (*v1.MultipartUploadInfo, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	userID := claims.UserID
	tenantID := claims.TenantID

	info, err := uc.InitiateMultipartUpload(ctx, tenantID, userID, &InitiateUploadRequest{
		ParentID:   req.ParentId,
		Name:       req.Name,
		Size:       req.Size,
		MimeType:   req.MimeType,
		BizType:    req.BizType,
		Visibility: req.Visibility,
		SHA256:     req.Sha256,
	})
	if err != nil {
		return nil, err
	}

	parts := make([]*v1.PartInfo, 0, len(info.Parts))
	for _, p := range info.Parts {
		parts = append(parts, &v1.PartInfo{
			PartNumber: p.PartNumber,
			UploadUrl:  p.UploadURL,
		})
	}

	return &v1.MultipartUploadInfo{
		UploadId: info.UploadID,
		FileId:   info.FileID,
		PartSize: info.PartSize,
		Parts:    parts,
	}, nil
}

// CompleteMultipartUploadWithAuth completes a multipart upload with auth check.
func (uc *FileUsecase) CompleteMultipartUploadWithAuth(ctx context.Context, req *v1.CompleteMultipartUploadRequest) (*v1.File, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	parts := make([]CompletedPart, 0, len(req.Parts))
	for _, p := range req.Parts {
		parts = append(parts, CompletedPart{
			PartNumber: p.PartNumber,
			ETag:       p.Etag,
		})
	}

	file, err := uc.CompleteMultipartUpload(ctx, tenantID, &CompleteMultipartUploadRequest{
		FileID:   req.FileId,
		UploadID: req.UploadId,
		Parts:    parts,
	})
	if err != nil {
		return nil, err
	}

	return convertFileToProto(file), nil
}

// AbortMultipartUploadWithAuth aborts a multipart upload with auth check.
func (uc *FileUsecase) AbortMultipartUploadWithAuth(ctx context.Context, req *v1.AbortMultipartUploadRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID

	err := uc.AbortMultipartUpload(ctx, tenantID, req.FileId, req.UploadId)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// convertFileToProto converts a File to v1.File.
func convertFileToProto(file *ent.File) *v1.File {
	return &v1.File{
		Id:         file.ID,
		TenantId:   file.TenantID,
		Type:       file.Type,
		ParentId:   file.ParentID,
		Level:      file.Level,
		Tree:       file.Tree,
		Name:       file.Name,
		Ext:        file.Ext,
		MimeType:   file.MimeType,
		Size:       file.Size,
		Bucket:     file.Bucket,
		ObjectKey:  file.ObjectKey,
		Sha256:     file.Sha256,
		Status:     file.Status,
		BizType:    file.BizType,
		Visibility: file.Visibility,
		UploadedBy: file.UploadedBy,
		CreatedAt:  timestamppb.New(file.CreatedAt),
		UpdatedAt:  timestamppb.New(file.UpdatedAt),
	}
}
