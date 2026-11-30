package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/menu"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type menuRepo struct {
	data *Data
}

// NewMenuRepo creates a new MenuRepo instance.
func NewMenuRepo(data *Data) biz.MenuRepo {
	return &menuRepo{data: data}
}

func (r *menuRepo) FindByID(ctx context.Context, id int64) (*ent.Menu, error) {
	po, err := r.data.db.Menu.Query().
		Where(
			menu.IDEQ(id),
			menu.TypeIn(biz.MenuTypeDirectory, biz.MenuTypeMenu),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrMenuNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *menuRepo) FindByName(ctx context.Context, name string) (*ent.Menu, error) {
	po, err := r.data.db.Menu.Query().Where(menu.NameEQ(name)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrMenuNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *menuRepo) ListMenus(ctx context.Context, opts ...biz.ListOption) ([]*ent.Menu, error) {
	o := biz.ListOptions{Limit: 0} // 0 means no limit
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.Menu.Query().
		Where(
			menu.TypeIn(biz.MenuTypeDirectory, biz.MenuTypeMenu),
			ents.ApplyFilter(o.Filter),
		).
		Order(ents.ApplyOrderBy(o.OrderBy))

	// Only apply pagination if limit is set
	if o.Limit > 0 {
		query = query.Offset(o.Offset).Limit(o.Limit)
	}

	return query.All(ctx)
}

func (r *menuRepo) CreateMenu(ctx context.Context, m *ent.Menu) (*ent.Menu, error) {
	po, err := r.data.db.Menu.Create().
		SetID(idgen.NextId()).
		SetPid(m.Pid).
		SetTitle(m.Title).
		SetName(m.Name).
		SetPath(m.Path).
		SetIcon(m.Icon).
		SetType(m.Type).
		SetRedirect(m.Redirect).
		SetComponent(m.Component).
		SetAlwaysShow(m.AlwaysShow).
		SetIsRoot(m.IsRoot).
		SetIsFrame(m.IsFrame).
		SetFrameSrc(m.FrameSrc).
		SetKeepAlive(m.KeepAlive).
		SetHidden(m.Hidden).
		SetAffix(m.Affix).
		SetSort(m.Sort).
		SetRemark(m.Remark).
		SetStatus(m.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *menuRepo) UpdateMenu(ctx context.Context, m *ent.Menu) (*ent.Menu, error) {
	po, err := r.data.db.Menu.UpdateOneID(m.ID).
		SetPid(m.Pid).
		SetTitle(m.Title).
		SetName(m.Name).
		SetPath(m.Path).
		SetIcon(m.Icon).
		SetType(m.Type).
		SetRedirect(m.Redirect).
		SetComponent(m.Component).
		SetAlwaysShow(m.AlwaysShow).
		SetIsRoot(m.IsRoot).
		SetIsFrame(m.IsFrame).
		SetFrameSrc(m.FrameSrc).
		SetKeepAlive(m.KeepAlive).
		SetHidden(m.Hidden).
		SetAffix(m.Affix).
		SetSort(m.Sort).
		SetRemark(m.Remark).
		SetStatus(m.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *menuRepo) DeleteMenu(ctx context.Context, id int64) error {
	return r.data.db.Menu.DeleteOneID(id).Exec(ctx)
}

func (r *menuRepo) ListByPID(ctx context.Context, pid int64) ([]*ent.Menu, error) {
	return r.data.db.Menu.Query().Where(menu.PidEQ(pid)).All(ctx)
}

func (r *menuRepo) FindByIDs(ctx context.Context, ids []int64) ([]*ent.Menu, error) {
	if len(ids) == 0 {
		return []*ent.Menu{}, nil
	}
	return r.data.db.Menu.Query().
		Where(
			menu.IDIn(ids...),
			menu.TypeIn(biz.MenuTypeDirectory, biz.MenuTypeMenu),
		).
		All(ctx)
}
