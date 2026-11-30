package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type PostService struct {
	v1.UnimplementedPostServiceServer
	uc *biz.PostUsecase
}

func NewPostService(uc *biz.PostUsecase) *PostService {
	return &PostService{uc: uc}
}

func (s *PostService) ListPosts(ctx context.Context, req *v1.ListPostsRequest) (*v1.ListPostsResponse, error) {
	return s.uc.ListPosts(ctx, req)
}

func (s *PostService) GetPost(ctx context.Context, req *v1.GetPostRequest) (*v1.Post, error) {
	return s.uc.GetPost(ctx, req)
}

func (s *PostService) CreatePost(ctx context.Context, req *v1.Post) (*v1.Post, error) {
	return s.uc.CreatePost(ctx, req)
}

func (s *PostService) UpdatePost(ctx context.Context, req *v1.Post) (*v1.Post, error) {
	return s.uc.UpdatePost(ctx, req)
}

func (s *PostService) DeletePost(ctx context.Context, req *v1.DeletePostRequest) (*emptypb.Empty, error) {
	return s.uc.DeletePost(ctx, req)
}
