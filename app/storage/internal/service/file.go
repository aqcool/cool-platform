package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/storage/v1"
	"github.com/aqcool/cool-platform/app/storage/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
)

type FileService struct {
	v1.UnimplementedFileServiceServer
	uc  *biz.FileUsecase
	log *log.Helper
}

// NewFileService creates a new file service.
func NewFileService(uc *biz.FileUsecase, logger log.Logger) *FileService {
	return &FileService{
		uc:  uc,
		log: log.NewHelper(log.With(logger, "module", "service/file")),
	}
}

// InitiateUpload initiates a file upload.
func (s *FileService) InitiateUpload(ctx context.Context, req *v1.InitiateUploadRequest) (*v1.UploadInfo, error) {
	return s.uc.InitiateUploadWithAuth(ctx, req)
}

// ConfirmUpload confirms a file upload.
func (s *FileService) ConfirmUpload(ctx context.Context, req *v1.ConfirmUploadRequest) (*v1.File, error) {
	return s.uc.ConfirmUploadWithAuth(ctx, req)
}

// GetDownloadUrl gets the download URL for a file.
func (s *FileService) GetDownloadUrl(ctx context.Context, req *v1.GetDownloadUrlRequest) (*v1.DownloadInfo, error) {
	return s.uc.GetDownloadUrlWithAuth(ctx, req)
}

// ListFiles returns a list of files.
func (s *FileService) ListFiles(ctx context.Context, req *v1.ListFilesRequest) (*v1.ListFilesResponse, error) {
	return s.uc.ListFilesWithAuth(ctx, req)
}

// GetFile retrieves a file by ID.
func (s *FileService) GetFile(ctx context.Context, req *v1.GetFileRequest) (*v1.File, error) {
	return s.uc.GetFileWithAuth(ctx, req)
}

// UpdateFile updates an existing file.
func (s *FileService) UpdateFile(ctx context.Context, req *v1.UpdateFileRequest) (*v1.File, error) {
	return s.uc.UpdateFileWithAuth(ctx, req)
}

// DeleteFile deletes a file by ID.
func (s *FileService) DeleteFile(ctx context.Context, req *v1.DeleteFileRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteFileWithAuth(ctx, req)
}

// BatchDeleteFiles deletes multiple files.
func (s *FileService) BatchDeleteFiles(ctx context.Context, req *v1.BatchDeleteFilesRequest) (*emptypb.Empty, error) {
	return s.uc.BatchDeleteFilesWithAuth(ctx, req)
}

// MoveFile moves a file to a new parent folder.
func (s *FileService) MoveFile(ctx context.Context, req *v1.MoveFileRequest) (*v1.File, error) {
	return s.uc.MoveFileWithAuth(ctx, req)
}

// BatchGetDownloadUrls gets download URLs for multiple files.
func (s *FileService) BatchGetDownloadUrls(ctx context.Context, req *v1.BatchGetDownloadUrlsRequest) (*v1.BatchGetDownloadUrlsResponse, error) {
	return s.uc.BatchGetDownloadUrlsWithAuth(ctx, req)
}

// CreateFolder creates a new folder.
func (s *FileService) CreateFolder(ctx context.Context, req *v1.CreateFolderRequest) (*v1.CreateFolderResponse, error) {
	return s.uc.CreateFolderWithAuth(ctx, req)
}

// DeleteFolder deletes a folder by ID.
func (s *FileService) DeleteFolder(ctx context.Context, req *v1.DeleteFolderRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteFolderWithAuth(ctx, req)
}

// MoveFolder moves a folder to a new parent.
func (s *FileService) MoveFolder(ctx context.Context, req *v1.MoveFolderRequest) (*v1.File, error) {
	return s.uc.MoveFolderWithAuth(ctx, req)
}

// InitiateMultipartUpload initiates a multipart upload for large files.
func (s *FileService) InitiateMultipartUpload(ctx context.Context, req *v1.InitiateUploadRequest) (*v1.MultipartUploadInfo, error) {
	return s.uc.InitiateMultipartUploadWithAuth(ctx, req)
}

// CompleteMultipartUpload completes a multipart upload.
func (s *FileService) CompleteMultipartUpload(ctx context.Context, req *v1.CompleteMultipartUploadRequest) (*v1.File, error) {
	return s.uc.CompleteMultipartUploadWithAuth(ctx, req)
}

// AbortMultipartUpload aborts a multipart upload.
func (s *FileService) AbortMultipartUpload(ctx context.Context, req *v1.AbortMultipartUploadRequest) (*emptypb.Empty, error) {
	return s.uc.AbortMultipartUploadWithAuth(ctx, req)
}
