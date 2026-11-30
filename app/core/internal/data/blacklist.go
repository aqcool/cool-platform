package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/blacklist"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type blacklistRepo struct {
	data *Data
}

// NewBlacklistRepo creates a new BlacklistRepo instance.
func NewBlacklistRepo(data *Data) biz.BlacklistRepo {
	return &blacklistRepo{data: data}
}

func (r *blacklistRepo) FindByID(ctx context.Context, id int64) (*ent.Blacklist, error) {
	po, err := r.data.db.Blacklist.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrBlacklistNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *blacklistRepo) FindByIP(ctx context.Context, ip string) (*ent.Blacklist, error) {
	po, err := r.data.db.Blacklist.Query().Where(blacklist.IPEQ(ip)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrBlacklistNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *blacklistRepo) ListBlacklists(ctx context.Context, opts ...biz.ListOption) ([]*ent.Blacklist, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	pos, err := r.data.db.Blacklist.Query().
		Where(ents.ApplyFilter(o.Filter)).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *blacklistRepo) CountBlacklists(ctx context.Context, opts ...biz.ListOption) (int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.Blacklist.Query().Where(ents.ApplyFilter(o.Filter))
	return query.Count(ctx)
}

func (r *blacklistRepo) CreateBlacklist(ctx context.Context, bl *ent.Blacklist) (*ent.Blacklist, error) {
	po, err := r.data.db.Blacklist.Create().
		SetID(idgen.NextId()).
		SetIP(bl.IP).
		SetRemark(bl.Remark).
		SetStatus(bl.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *blacklistRepo) UpdateBlacklist(ctx context.Context, bl *ent.Blacklist) (*ent.Blacklist, error) {
	po, err := r.data.db.Blacklist.UpdateOneID(bl.ID).
		SetIP(bl.IP).
		SetRemark(bl.Remark).
		SetStatus(bl.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *blacklistRepo) DeleteBlacklist(ctx context.Context, id int64) error {
	return r.data.db.Blacklist.DeleteOneID(id).Exec(ctx)
}