package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
)

type FavoriteService struct {
	v1.UnimplementedFavoriteServiceServer
	uc *biz.FavoriteUsecase
}

func NewFavoriteService(uc *biz.FavoriteUsecase) *FavoriteService { return &FavoriteService{uc: uc} }
func (s *FavoriteService) SetFavorite(ctx context.Context, req *v1.SetFavoriteRequest) (*v1.SetFavoriteResponse, error) {
	return s.uc.SetFavorite(ctx, req)
}
func (s *FavoriteService) ListFavorites(ctx context.Context, req *v1.ListFavoritesRequest) (*v1.ListFavoritesResponse, error) {
	return s.uc.ListFavorites(ctx, req)
}
func (s *FavoriteService) GetFavorite(ctx context.Context, req *v1.GetFavoriteRequest) (*v1.GetFavoriteResponse, error) {
	return s.uc.GetFavorite(ctx, req)
}
