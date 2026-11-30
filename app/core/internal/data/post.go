package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/post"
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
	po, err := r.data.db.Post.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPostNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *postRepo) FindByCode(ctx context.Context, code string) (*ent.Post, error) {
	po, err := r.data.db.Post.Query().Where(post.CodeEQ(code)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPostNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *postRepo) ListPosts(ctx context.Context, opts ...biz.ListOption) ([]*ent.Post, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	pos, err := r.data.db.Post.Query().
		Where(ents.ApplyFilter(o.Filter)).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	posts := make([]*ent.Post, 0, len(pos))
	for _, po := range pos {
		posts = append(posts, po)
	}
	return posts, nil
}

func (r *postRepo) CountPosts(ctx context.Context, opts ...biz.ListOption) (int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.Post.Query().Where(ents.ApplyFilter(o.Filter))
	return query.Count(ctx)
}

func (r *postRepo) CreatePost(ctx context.Context, post *ent.Post) (*ent.Post, error) {
	po, err := r.data.db.Post.Create().
		SetID(idgen.NextId()).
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

func (r *postRepo) UpdatePost(ctx context.Context, post *ent.Post) (*ent.Post, error) {
	po, err := r.data.db.Post.UpdateOneID(post.ID).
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

func (r *postRepo) DeletePost(ctx context.Context, id int64) error {
	return r.data.db.Post.DeleteOneID(id).Exec(ctx)
}