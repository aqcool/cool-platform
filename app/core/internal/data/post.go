package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/post"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type postRepo struct {
	data *Data
}

// NewPostRepo creates a new PostRepo instance.
func NewPostRepo(data *Data) biz.PostRepo {
	return &postRepo{data: data}
}

func (r *postRepo) FindByID(ctx context.Context, id int64) (*ent.Post, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	po, err := r.data.db.Post.Query().Where(post.IDEQ(id), post.TenantIDEQ(tenantID)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPostNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *postRepo) FindByIDs(ctx context.Context, ids []int64) ([]*ent.Post, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	if len(ids) == 0 {
		return []*ent.Post{}, nil
	}
	return r.data.db.Post.Query().
		Where(post.IDIn(ids...), post.TenantIDEQ(tenantID)).
		All(ctx)
}

func (r *postRepo) FindByCode(ctx context.Context, code string) (*ent.Post, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	po, err := r.data.db.Post.Query().Where(post.CodeEQ(code), post.TenantIDEQ(tenantID)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPostNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *postRepo) ListPosts(ctx context.Context, opts ...biz.ListOption) ([]*ent.Post, int, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, 0, middleware.ErrTenantNotFound
	}
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}

	query := r.data.db.Post.Query().Where(post.TenantIDEQ(tenantID), ents.ApplyFilter(o.Filter))

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	pos, err := query.
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	posts := make([]*ent.Post, 0, len(pos))
	for _, po := range pos {
		posts = append(posts, po)
	}
	return posts, total, nil
}

func (r *postRepo) CreatePost(ctx context.Context, post *ent.Post) (*ent.Post, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	po, err := r.data.db.Post.Create().
		SetID(idgen.NextId()).
		SetTenantID(tenantID).
		SetCode(post.Code).
		SetName(post.Name).
		SetRemark(post.Remark).
		SetSort(post.Sort).
		SetStatus(post.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *postRepo) UpdatePost(ctx context.Context, p *ent.Post) (*ent.Post, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	po, err := r.data.db.Post.UpdateOneID(p.ID).
		Where(post.TenantIDEQ(tenantID)).
		SetCode(p.Code).
		SetName(p.Name).
		SetRemark(p.Remark).
		SetSort(p.Sort).
		SetStatus(p.Status).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPostNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *postRepo) DeletePost(ctx context.Context, id int64) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return middleware.ErrTenantNotFound
	}
	err := r.data.db.Post.DeleteOneID(id).Where(post.TenantIDEQ(tenantID)).Exec(ctx)
	if ent.IsNotFound(err) {
		return biz.ErrPostNotFound
	}
	return err
}
