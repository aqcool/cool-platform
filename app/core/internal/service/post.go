package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

// PostService is a post service.
type PostService struct {
	v1.UnimplementedPostServiceServer
	uc *biz.PostUsecase
}

// NewPostService creates a new post service.
func NewPostService(uc *biz.PostUsecase) *PostService {
	return &PostService{uc: uc}
}

// ListPosts returns a list of posts.
func (s *PostService) ListPosts(ctx context.Context, req *v1.ListPostsRequest) (*v1.ListPostsResponse, error) {
	return s.uc.ListPostsWithAuth(ctx, req)
}

// GetPost retrieves a post by ID.
func (s *PostService) GetPost(ctx context.Context, req *v1.GetPostRequest) (*v1.Post, error) {
	return s.uc.GetPostWithAuth(ctx, req)
}

// CreatePost creates a new post.
func (s *PostService) CreatePost(ctx context.Context, req *v1.Post) (*v1.Post, error) {
	return s.uc.CreatePostWithAuth(ctx, req)
}

// UpdatePost updates an existing post.
func (s *PostService) UpdatePost(ctx context.Context, req *v1.Post) (*v1.Post, error) {
	return s.uc.UpdatePostWithAuth(ctx, req)
}

// DeletePost deletes a post by ID.
func (s *PostService) DeletePost(ctx context.Context, req *v1.DeletePostRequest) (*emptypb.Empty, error) {
	return s.uc.DeletePostWithAuth(ctx, req)
}
