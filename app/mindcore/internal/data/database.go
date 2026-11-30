package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/database"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/go-kratos/aip-go/ents"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

type databaseInfoRepo struct {
	data *Data
	log  *log.Helper
}

func NewDatabaseRepo(data *Data, logger log.Logger) biz.DatabaseRepo {
	return &databaseInfoRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *databaseInfoRepo) Save(ctx context.Context, g *ent.Database) (*ent.Database, error) {
	po, err := r.data.db.Database.Create().
		SetID(idgen.NextId()).
		SetTenantID(g.TenantID).
		SetName(g.Name).
		SetType(g.Type).
		SetHost(g.Host).
		SetPort(g.Port).
		SetUsername(g.Username).
		SetPassword(g.Password).
		SetDatabase(g.Database).
		SetTableDesc(g.TableDesc).
		SetIconURI(g.IconURI).
		SetFieldListJSON(g.FieldListJSON).
		SetRecordsJSON(g.RecordsJSON).
		SetRwMode(g.RwMode).
		SetPromptDisabled(g.PromptDisabled).
		SetStatus(g.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *databaseInfoRepo) Update(ctx context.Context, g *ent.Database) (*ent.Database, error) {
	po, err := r.data.db.Database.UpdateOneID(g.ID).
		SetName(g.Name).
		SetType(g.Type).
		SetHost(g.Host).
		SetPort(g.Port).
		SetUsername(g.Username).
		SetPassword(g.Password).
		SetDatabase(g.Database).
		SetTableDesc(g.TableDesc).
		SetIconURI(g.IconURI).
		SetFieldListJSON(g.FieldListJSON).
		SetRwMode(g.RwMode).
		SetPromptDisabled(g.PromptDisabled).
		SetStatus(g.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *databaseInfoRepo) FindByID(ctx context.Context, id int64) (*ent.Database, error) {
	po, err := r.data.db.Database.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrResourceNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *databaseInfoRepo) List(ctx context.Context, opts ...biz.ListOption) ([]*ent.Database, error) {
	options := biz.ListOptions{}
	for _, opt := range opts {
		opt(&options)
	}
	conditions := []predicate.Database{
		ents.ApplyFilter(options.Filter),
		database.StatusNEQ(3),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, database.TenantIDEQ(tenantID))
	}
	pos, err := r.data.db.Database.Query().
		Where(conditions...).
		Order(ents.ApplyOrderBy(options.OrderBy)).
		Offset(options.Offset).
		Limit(options.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *databaseInfoRepo) Count(ctx context.Context, opts biz.ListOptions) (int, error) {
	conditions := []predicate.Database{
		ents.ApplyFilter(opts.Filter),
		database.StatusNEQ(3),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, database.TenantIDEQ(tenantID))
	}
	return r.data.db.Database.Query().Where(conditions...).Count(ctx)
}

func (r *databaseInfoRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.data.db.Database.UpdateOneID(id).SetStatus(3).Save(ctx)
	return err
}

