package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
)

// FolderService is the folder service.
type FolderService struct {
	v1.UnimplementedFolderServiceServer
	uc *biz.FolderUsecase
}

// NewFolderService creates a new FolderService.
func NewFolderService(uc *biz.FolderUsecase) *FolderService {
	return &FolderService{uc: uc}
}

func (s *FolderService) ListFolder(ctx context.Context, req *v1.ListFolderRequest) (*v1.ListFolderResponse, error) {
	return s.uc.ListFolder(ctx, req)
}

func (s *FolderService) CreateFolder(ctx context.Context, req *v1.CreateFolderRequest) (*v1.FolderItem, error) {
	return s.uc.CreateFolder(ctx, req)
}

func (s *FolderService) UpdateFolder(ctx context.Context, req *v1.UpdateFolderRequest) (*v1.FolderItem, error) {
	return s.uc.UpdateFolder(ctx, req)
}

func (s *FolderService) DeleteFolder(ctx context.Context, req *v1.DeleteFolderRequest) (*v1.DeleteFolderResponse, error) {
	return s.uc.DeleteFolder(ctx, req)
}

func (s *FolderService) GetFolder(ctx context.Context, req *v1.GetFolderRequest) (*v1.FolderItem, error) {
	return s.uc.GetFolder(ctx, req)
}