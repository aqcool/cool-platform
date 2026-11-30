package biz

import (
	"context"
	stderrors "errors"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/go-kratos/kratos/v3/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	// ErrPostNotFound error post not found.
	ErrPostNotFound = errors.NotFound("Post", "岗位不存在")
)

// PostRepo is a Post repo.
type PostRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Post, error)
	FindByIDs(ctx context.Context, ids []int64) ([]*ent.Post, error)
	FindByCode(ctx context.Context, code string) (*ent.Post, error)
	ListPosts(ctx context.Context, opts ...ListOption) ([]*ent.Post, int, error)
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

// ListPosts 列出岗位
func (uc *PostUsecase) ListPosts(ctx context.Context, req *v1.ListPostsRequest) (*v1.ListPostsResponse, error) {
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

	posts, total, err := uc.post.ListPosts(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListPage(req.Page),
		ListPageSize(req.PageSize),
	)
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

// GetPost 获取岗位
func (uc *PostUsecase) GetPost(ctx context.Context, req *v1.GetPostRequest) (*v1.Post, error) {
	post, err := uc.post.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertPost(post), nil
}

// CreatePost 创建岗位
func (uc *PostUsecase) CreatePost(ctx context.Context, req *v1.Post) (*v1.Post, error) {
	// Check if code already exists
	existing, err := uc.post.FindByCode(ctx, req.Code)
	if err != nil && !stderrors.Is(err, ErrPostNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.Conflict("POST", "岗位编码已存在")
	}

	post := &ent.Post{
		Code:   req.Code,
		Name:   req.Name,
		Remark: req.Remark,
		Sort:   int(req.Sort),
		Status: int(req.Status),
	}

	created, err := uc.post.CreatePost(ctx, post)
	if err != nil {
		return nil, err
	}
	return convertPost(created), nil
}

// UpdatePost 更新岗位
func (uc *PostUsecase) UpdatePost(ctx context.Context, req *v1.Post) (*v1.Post, error) {
	// Check if post exists
	existing, err := uc.post.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	// Check if code is being changed and if it conflicts
	if req.Code != existing.Code {
		conflict, err := uc.post.FindByCode(ctx, req.Code)
		if err != nil && !stderrors.Is(err, ErrPostNotFound) {
			return nil, err
		}
		if conflict != nil {
			return nil, errors.Conflict("POST", "岗位编码已存在")
		}
	}

	post := &ent.Post{
		ID:     req.Id,
		Code:   req.Code,
		Name:   req.Name,
		Remark: req.Remark,
		Sort:   int(req.Sort),
		Status: int(req.Status),
	}

	updated, err := uc.post.UpdatePost(ctx, post)
	if err != nil {
		return nil, err
	}
	return convertPost(updated), nil
}

// DeletePost 删除岗位
func (uc *PostUsecase) DeletePost(ctx context.Context, req *v1.DeletePostRequest) (*emptypb.Empty, error) {
	if err := uc.post.DeletePost(ctx, req.Id); err != nil {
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
