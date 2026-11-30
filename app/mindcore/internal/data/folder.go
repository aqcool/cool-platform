package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/folder"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type folderRepo struct {
	data *Data
}

// NewFolderRepo creates a new FolderRepo instance.
func NewFolderRepo(data *Data) biz.FolderRepo {
	return &folderRepo{data: data}
}

func (r *folderRepo) FindByID(ctx context.Context, id int64) (*ent.Folder, error) {
	po, err := r.data.db.Folder.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, err
		}
		return nil, err
	}
	return po, nil
}

func (r *folderRepo) ListByParentID(ctx context.Context, parentID int64, opts ...biz.ListOption) ([]*ent.Folder, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}

	conditions := []predicate.Folder{
		folder.ParentIDEQ(parentID),
	}

	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, folder.TenantIDEQ(tenantID))
	}

	if o.Status != nil {
		conditions = append(conditions, folder.StatusEQ(*o.Status))
	}

	if o.Name != "" {
		conditions = append(conditions, folder.NameContains(o.Name))
	}

	conditions = append(conditions, folder.StatusNEQ(4))

	pos, err := r.data.db.Folder.Query().
		Where(conditions...).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	return pos, nil
}

func (r *folderRepo) CountByParentID(ctx context.Context, parentID int64, opts biz.ListOptions) (int, error) {
	conditions := []predicate.Folder{
		folder.ParentIDEQ(parentID),
	}

	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, folder.TenantIDEQ(tenantID))
	}

	if opts.Status != nil {
		conditions = append(conditions, folder.StatusEQ(*opts.Status))
	}

	if opts.Name != "" {
		conditions = append(conditions, folder.NameContains(opts.Name))
	}

	conditions = append(conditions, folder.StatusNEQ(4))

	return r.data.db.Folder.Query().Where(conditions...).Count(ctx)
}

func (r *folderRepo) Create(ctx context.Context, f *ent.Folder) (*ent.Folder, error) {
	builder := r.data.db.Folder.Create().
		SetID(idgen.NextId()).
		SetParentID(f.ParentID).
		SetName(f.Name).
		SetStatus(f.Status)

	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}

	if f.IconURI != "" {
		builder.SetIconURI(f.IconURI)
	}

	if f.Description != "" {
		builder.SetDescription(f.Description)
	}

	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *folderRepo) Update(ctx context.Context, f *ent.Folder) (*ent.Folder, error) {
	builder := r.data.db.Folder.UpdateOneID(f.ID).
		SetName(f.Name).
		SetStatus(f.Status)

	if f.IconURI != "" {
		builder.SetIconURI(f.IconURI)
	}

	if f.Description != "" {
		builder.SetDescription(f.Description)
	}

	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *folderRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.Folder.UpdateOneID(id).
		SetDeletedAt(time.Now()).
		SetStatus(4).
		Exec(ctx)
}

func (r *folderRepo) CountChildren(ctx context.Context, parentID int64) (int, error) {
	return r.data.db.Folder.Query().
		Where(
			folder.ParentIDEQ(parentID),
			folder.StatusNEQ(4),
		).
		Count(ctx)
}
