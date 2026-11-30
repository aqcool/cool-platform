package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/memoryvariablemeta"
	"github.com/yitter/idgenerator-go/idgen"
)

type variablesMetaRepo struct {
	data *Data
}

func NewVariablesMetaRepo(data *Data) biz.VariablesMetaRepo {
	return &variablesMetaRepo{data: data}
}

func (r *variablesMetaRepo) FindByID(ctx context.Context, id int64) (*ent.MemoryVariableMeta, error) {
	po, err := r.data.db.MemoryVariableMeta.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrVariablesMetaNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *variablesMetaRepo) FindByBiz(ctx context.Context, bizType int32, bizID, version string) (*ent.MemoryVariableMeta, error) {
	query := r.data.db.MemoryVariableMeta.Query().
		Where(
			memoryvariablemeta.BizTypeEQ(bizType),
			memoryvariablemeta.BizIDEQ(bizID),
			memoryvariablemeta.VersionEQ(version),
		)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(memoryvariablemeta.TenantIDEQ(tenantID))
	}
	po, err := query.First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return po, nil
}

func (r *variablesMetaRepo) List(ctx context.Context, opts ...biz.ListOption) ([]*ent.MemoryVariableMeta, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.MemoryVariableMeta.Query().
		Order(ent.Desc(memoryvariablemeta.FieldCreatedAt)).
		Offset(o.Offset).
		Limit(o.Limit)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(memoryvariablemeta.TenantIDEQ(tenantID))
	}
	pos, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *variablesMetaRepo) Count(ctx context.Context, opts biz.ListOptions) (int, error) {
	query := r.data.db.MemoryVariableMeta.Query()
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(memoryvariablemeta.TenantIDEQ(tenantID))
	}
	return query.Count(ctx)
}

func (r *variablesMetaRepo) Create(ctx context.Context, v *ent.MemoryVariableMeta) (*ent.MemoryVariableMeta, error) {
	builder := r.data.db.MemoryVariableMeta.Create().
		SetID(idgen.NextId()).
		SetBizType(v.BizType).
		SetBizID(v.BizID).
		SetVersion(v.Version).
		SetCreatorID(v.CreatorID).
		SetVariableList(v.VariableList)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	if v.TenantID > 0 {
		builder.SetTenantID(v.TenantID)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			if existing, ferr := r.FindByBiz(ctx, v.BizType, v.BizID, v.Version); ferr == nil && existing != nil {
				v.ID = existing.ID
				return r.Update(ctx, v)
			}
		}
		return nil, err
	}
	return po, nil
}

func (r *variablesMetaRepo) Update(ctx context.Context, v *ent.MemoryVariableMeta) (*ent.MemoryVariableMeta, error) {
	builder := r.data.db.MemoryVariableMeta.UpdateOneID(v.ID).
		SetVersion(v.Version).
		SetVariableList(v.VariableList)
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *variablesMetaRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.MemoryVariableMeta.DeleteOneID(id).Exec(ctx)
}

// Upsert: 如果存在则更新，不存在则创建
func (r *variablesMetaRepo) Upsert(ctx context.Context, bizType int32, bizID, version string, v *ent.MemoryVariableMeta) (*ent.MemoryVariableMeta, error) {
	existing, err := r.FindByBiz(ctx, bizType, bizID, version)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		v.ID = existing.ID
		return r.Update(ctx, v)
	}
	return r.Create(ctx, v)
}
