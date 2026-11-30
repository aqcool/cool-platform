package biz

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"github.com/go-kratos/kratos/v2/errors"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// PostRepo is a Post repo.
type PostRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Post, error)
	FindByCode(ctx context.Context, code string) (*ent.Post, error)
	ListPosts(ctx context.Context, opts ...ListOption) ([]*ent.Post, error)
	CountPosts(ctx context.Context, opts ...ListOption) (int, error)
	CreatePost(ctx context.Context, post *ent.Post) (*ent.Post, error)
	UpdatePost(ctx context.Context, post *ent.Post) (*ent.Post, error)
	DeletePost(ctx context.Context, id int64) error
}

// PostUsecase is a Post usecase.
type PostUsecase struct {
	post PostRepo
}

// NewPostUsecase new a Post usecase.
func NewPostUsecase(repo PostRepo) *PostUsecase {
	return &PostUsecase{post: repo}
}

// GetPost retrieves a post by ID.
func (uc *PostUsecase) GetPost(ctx context.Context, id int64) (*ent.Post, error) {
	return uc.post.FindByID(ctx, id)
}

// ListPosts lists posts with pagination.
func (uc *PostUsecase) ListPosts(ctx context.Context, opts ...ListOption) ([]*ent.Post, error) {
	return uc.post.ListPosts(ctx, opts...)
}

// CountPosts counts posts.
func (uc *PostUsecase) CountPosts(ctx context.Context, opts ...ListOption) (int, error) {
	return uc.post.CountPosts(ctx, opts...)
}

// CreatePost creates a new post.
func (uc *PostUsecase) CreatePost(ctx context.Context, post *ent.Post) (*ent.Post, error) {
	// Check if code already exists
	if existing, _ := uc.post.FindByCode(ctx, post.Code); existing != nil {
		return nil, errors.Conflict("POST", "post code already exists")
	}

	return uc.post.CreatePost(ctx, post)
}

// UpdatePost updates an existing post.
func (uc *PostUsecase) UpdatePost(ctx context.Context, post *ent.Post) (*ent.Post, error) {
	// Check if post exists
	existing, err := uc.post.FindByID(ctx, post.ID)
	if err != nil {
		return nil, err
	}

	// Check if code is being changed and if it conflicts
	if post.Code != existing.Code {
		if conflict, _ := uc.post.FindByCode(ctx, post.Code); conflict != nil {
			return nil, errors.Conflict("POST", "post code already exists")
		}
	}

	return uc.post.UpdatePost(ctx, post)
}

// DeletePost deletes a post by ID.
func (uc *PostUsecase) DeletePost(ctx context.Context, id int64) error {
	return uc.post.DeletePost(ctx, id)
}

// ========== WithAuth 方法（接收 proto 类型，返回 proto 类型）==========

// ListPostsWithAuth 列出岗位
func (uc *PostUsecase) ListPostsWithAuth(ctx context.Context, req *v1.ListPostsRequest) (*v1.ListPostsResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("code", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("created_at", filtering.TypeTimestamp),
	)
	if err != nil {
		return nil, err
	}
	filter, err := filtering.ParseFilter(req, declarations)
	if err != nil {
		return nil, err
	}
	orderBy, err := ordering.ParseOrderBy(req)
	if err != nil {
		return nil, err
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	offset := int((page - 1) * req.PageSize)

	posts, err := uc.ListPosts(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListLimit(int(req.PageSize)),
		ListOffset(offset),
	)
	if err != nil {
		return nil, err
	}

	total, err := uc.CountPosts(ctx, ListFilter(filter))
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Post, 0, len(posts))
	for _, post := range posts {
		items = append(items, convertPost(post))
	}

	return &v1.ListPostsResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

// GetPostWithAuth 获取岗位
func (uc *PostUsecase) GetPostWithAuth(ctx context.Context, req *v1.GetPostRequest) (*v1.Post, error) {
	post, err := uc.GetPost(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertPost(post), nil
}

// CreatePostWithAuth 创建岗位
func (uc *PostUsecase) CreatePostWithAuth(ctx context.Context, req *v1.Post) (*v1.Post, error) {
	post := &ent.Post{
		Code:   req.Code,
		Name:   req.Name,
		Remark: req.Remark,
		Sort:   int(req.Sort),
		Status: int(req.Status),
	}

	created, err := uc.CreatePost(ctx, post)
	if err != nil {
		return nil, err
	}
	return convertPost(created), nil
}

// UpdatePostWithAuth 更新岗位
func (uc *PostUsecase) UpdatePostWithAuth(ctx context.Context, req *v1.Post) (*v1.Post, error) {
	update := &ent.Post{
		ID:     req.Id,
		Code:   req.Code,
		Name:   req.Name,
		Remark: req.Remark,
		Sort:   int(req.Sort),
		Status: int(req.Status),
	}

	updated, err := uc.UpdatePost(ctx, update)
	if err != nil {
		return nil, err
	}
	return convertPost(updated), nil
}

// DeletePostWithAuth 删除岗位
func (uc *PostUsecase) DeletePostWithAuth(ctx context.Context, req *v1.DeletePostRequest) (*emptypb.Empty, error) {
	if err := uc.DeletePost(ctx, req.Id); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// convertPost 转换岗位对象为 Proto
func convertPost(m *ent.Post) *v1.Post {
	return &v1.Post{
		Id:        m.ID,
		Code:      m.Code,
		Name:      m.Name,
		Remark:    m.Remark,
		Sort:      int32(m.Sort),
		Status:    int32(m.Status),
		CreatedAt: timestamppb.New(m.CreatedAt),
		UpdatedAt: timestamppb.New(m.UpdatedAt),
	}
}