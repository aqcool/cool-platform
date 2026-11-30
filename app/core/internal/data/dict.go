package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/dictdata"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/dicttype"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)



type dictRepo struct {
	data *Data
}

// NewDictRepo creates a new DictRepo instance.
func NewDictRepo(data *Data) biz.DictRepo {
	return &dictRepo{data: data}
}

// ============== DictType methods ==============

func (r *dictRepo) FindTypeByID(ctx context.Context, id int64) (*ent.DictType, error) {
	po, err := r.data.db.DictType.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrDictTypeNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *dictRepo) FindTypeByType(ctx context.Context, typ string) (*ent.DictType, error) {
	po, err := r.data.db.DictType.Query().Where(dicttype.TypeEQ(typ)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrDictTypeNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *dictRepo) ListDictTypes(ctx context.Context, opts ...biz.ListOption) ([]*ent.DictType, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	pos, err := r.data.db.DictType.Query().
		Where(ents.ApplyFilter(o.Filter)).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]*ent.DictType, 0, len(pos))
	for _, po := range pos {
		items = append(items, po)
	}
	return items, nil
}

func (r *dictRepo) CountDictTypes(ctx context.Context, opts ...biz.ListOption) (int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.DictType.Query().Where(ents.ApplyFilter(o.Filter))
	return query.Count(ctx)
}

func (r *dictRepo) CountTypesByPid(ctx context.Context, pid int64) (int, error) {
	return r.data.db.DictType.Query().
		Where(dicttype.PidEQ(pid)).
		Count(ctx)
}

func (r *dictRepo) CreateDictType(ctx context.Context, dictType *ent.DictType) (*ent.DictType, error) {
	po, err := r.data.db.DictType.Create().
		SetID(idgen.NextId()).
		SetPid(dictType.Pid).
		SetName(dictType.Name).
		SetType(dictType.Type).
		SetSort(dictType.Sort).
		SetRemark(dictType.Remark).
		SetStatus(dictType.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *dictRepo) UpdateDictType(ctx context.Context, dictType *ent.DictType) (*ent.DictType, error) {
	po, err := r.data.db.DictType.UpdateOneID(dictType.ID).
		SetPid(dictType.Pid).
		SetName(dictType.Name).
		SetType(dictType.Type).
		SetSort(dictType.Sort).
		SetRemark(dictType.Remark).
		SetStatus(dictType.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *dictRepo) DeleteDictType(ctx context.Context, id int64) error {
	return r.data.db.DictType.DeleteOneID(id).Exec(ctx)
}

// ============== DictData methods ==============

func (r *dictRepo) FindDataByID(ctx context.Context, id int64) (*ent.DictData, error) {
	po, err := r.data.db.DictData.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrDictDataNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *dictRepo) ListDictData(ctx context.Context, opts ...biz.ListOption) ([]*ent.DictData, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	pos, err := r.data.db.DictData.Query().
		Where(ents.ApplyFilter(o.Filter)).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]*ent.DictData, 0, len(pos))
	for _, po := range pos {
		items = append(items, po)
	}
	return items, nil
}

func (r *dictRepo) CountDictData(ctx context.Context, opts ...biz.ListOption) (int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.DictData.Query().Where(ents.ApplyFilter(o.Filter))
	return query.Count(ctx)
}

func (r *dictRepo) ListDataByType(ctx context.Context, typ string, opts ...biz.ListOption) ([]*ent.DictData, error) {
	o := biz.ListOptions{Limit: 100}
	for _, opt := range opts {
		opt(&o)
	}
	pos, err := r.data.db.DictData.Query().
		Where(dictdata.TypeEQ(typ), dictdata.StatusEQ(1)).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]*ent.DictData, 0, len(pos))
	for _, po := range pos {
		items = append(items, po)
	}
	return items, nil
}

func (r *dictRepo) CreateDictData(ctx context.Context, dictData *ent.DictData) (*ent.DictData, error) {
	po, err := r.data.db.DictData.Create().
		SetID(idgen.NextId()).
		SetLabel(dictData.Label).
		SetValue(dictData.Value).
		SetValueType(dictData.ValueType).
		SetType(dictData.Type).
		SetListClass(dictData.ListClass).
		SetIsDefault(dictData.IsDefault).
		SetSort(dictData.Sort).
		SetRemark(dictData.Remark).
		SetStatus(dictData.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *dictRepo) UpdateDictData(ctx context.Context, dictData *ent.DictData) (*ent.DictData, error) {
	po, err := r.data.db.DictData.UpdateOneID(dictData.ID).
		SetLabel(dictData.Label).
		SetValue(dictData.Value).
		SetValueType(dictData.ValueType).
		SetType(dictData.Type).
		SetListClass(dictData.ListClass).
		SetIsDefault(dictData.IsDefault).
		SetSort(dictData.Sort).
		SetRemark(dictData.Remark).
		SetStatus(dictData.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *dictRepo) DeleteDictData(ctx context.Context, id int64) error {
	return r.data.db.DictData.DeleteOneID(id).Exec(ctx)
}

func (r *dictRepo) CountDataByType(ctx context.Context, typ string) (int, error) {
	return r.data.db.DictData.Query().
		Where(dictdata.TypeEQ(typ)).
		Count(ctx)
}
