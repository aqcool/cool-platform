package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/app"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/appreleaserecord"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type appRepo struct {
	data *Data
}

// NewAppRepo creates a new AppRepo instance.
func NewAppRepo(data *Data) biz.AppRepo {
	return &appRepo{data: data}
}

func (r *appRepo) FindByID(ctx context.Context, id int64) (*ent.App, error) {
	var po *ent.App
	var err error
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		po, err = r.data.db.App.Query().
			Where(app.IDEQ(id), app.TenantIDEQ(tenantID)).
			Only(ctx)
	} else {
		po, err = r.data.db.App.Get(ctx, id)
	}
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAppNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *appRepo) ListApps(ctx context.Context, opts ...biz.ListOption) ([]*ent.App, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.App{ents.ApplyFilter(o.Filter)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, app.TenantIDEQ(tenantID))
	}
	return r.data.db.App.Query().
		Where(conditions...).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
}

func (r *appRepo) CountApps(ctx context.Context, opts biz.ListOptions) (int, error) {
	conditions := []predicate.App{ents.ApplyFilter(opts.Filter)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, app.TenantIDEQ(tenantID))
	}
	return r.data.db.App.Query().Where(conditions...).Count(ctx)
}

func (r *appRepo) ListByFolderID(ctx context.Context, folderID int64, status int, name string, page, pageSize int32, orderBy string) ([]*ent.App, error) {
	conditions := []predicate.App{
		app.FolderIDEQ(folderID),
		app.StatusNEQ(4),
	}

	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, app.TenantIDEQ(tenantID))
	}

	if status > 0 {
		conditions = append(conditions, app.StatusEQ(status))
	}

	if name != "" {
		conditions = append(conditions, app.NameContains(name))
	}

	offset := 0
	if page > 0 && pageSize > 0 {
		offset = int((page - 1) * pageSize)
	}

	limit := 20
	if pageSize > 0 {
		limit = int(pageSize)
	}

	return r.data.db.App.Query().
		Where(conditions...).
		Order(ent.Desc(app.FieldCreatedAt)).
		Offset(offset).
		Limit(limit).
		All(ctx)
}

func (r *appRepo) CreateApp(ctx context.Context, a *ent.App) (*ent.App, error) {
	builder := r.data.db.App.Create().
		SetID(idgen.NextId()).
		SetName(a.Name).
		SetOwnerID(a.OwnerID)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	if a.FolderID != nil {
		builder.SetFolderID(*a.FolderID)
	}
	if a.Description != "" {
		builder.SetDescription(a.Description)
	}
	if a.IconURI != "" {
		builder.SetIconURI(a.IconURI)
	}
	if a.DefaultWorkflowID != nil {
		builder.SetDefaultWorkflowID(*a.DefaultWorkflowID)
	}
	return builder.Save(ctx)
}

func (r *appRepo) UpdateApp(ctx context.Context, a *ent.App) (*ent.App, error) {
	builder := r.data.db.App.UpdateOneID(a.ID).
		SetName(a.Name).
		SetStatus(a.Status)
	if a.FolderID != nil {
		builder.SetFolderID(*a.FolderID)
	}
	if a.Description != "" {
		builder.SetDescription(a.Description)
	}
	if a.IconURI != "" {
		builder.SetIconURI(a.IconURI)
	}
	if a.DefaultWorkflowID != nil {
		builder.SetDefaultWorkflowID(*a.DefaultWorkflowID)
	} else {
		builder.ClearDefaultWorkflowID()
	}
	return builder.Save(ctx)
}

func (r *appRepo) DeleteApp(ctx context.Context, id int64) error {
	return r.data.db.App.UpdateOneID(id).SetStatus(4).Exec(ctx)
}

// appReleaseRecordRepo implements biz.AppReleaseRecordRepo.
type appReleaseRecordRepo struct {
	data *Data
}

// NewAppReleaseRecordRepo creates a new AppReleaseRecordRepo instance.
func NewAppReleaseRecordRepo(data *Data) biz.AppReleaseRecordRepo {
	return &appReleaseRecordRepo{data: data}
}

func (r *appReleaseRecordRepo) FindByID(ctx context.Context, id int64) (*ent.AppReleaseRecord, error) {
	po, err := r.data.db.AppReleaseRecord.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAppNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *appReleaseRecordRepo) ListByAppID(ctx context.Context, appID int64, opts ...biz.ListOption) ([]*ent.AppReleaseRecord, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.AppReleaseRecord.Query().
		Where(appreleaserecord.AppIDEQ(appID)).
		Order(ent.Desc(appreleaserecord.FieldCreatedAt)).
		Offset(o.Offset).
		Limit(o.Limit)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(appreleaserecord.TenantIDEQ(tenantID))
	}
	return query.All(ctx)
}

func (r *appReleaseRecordRepo) CountByAppID(ctx context.Context, appID int64) (int, error) {
	query := r.data.db.AppReleaseRecord.Query().Where(appreleaserecord.AppIDEQ(appID))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(appreleaserecord.TenantIDEQ(tenantID))
	}
	return query.Count(ctx)
}

func (r *appReleaseRecordRepo) Create(ctx context.Context, rec *ent.AppReleaseRecord) (*ent.AppReleaseRecord, error) {
	builder := r.data.db.AppReleaseRecord.Create().
		SetID(idgen.NextId()).
		SetAppID(rec.AppID).
		SetOwnerID(rec.OwnerID).
		SetName(rec.Name).
		SetIconURI(rec.IconURI).
		SetVersion(rec.Version).
		SetWorkflowVersion(rec.WorkflowVersion).
		SetChangeLog(rec.ChangeLog).
		SetPublishAt(rec.PublishAt).
		SetPublishStatus(rec.PublishStatus)
	if rec.Description != "" {
		builder.SetDescription(rec.Description)
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	} else if rec.TenantID > 0 {
		builder.SetTenantID(rec.TenantID)
	}
	if rec.WorkflowID != nil && *rec.WorkflowID > 0 {
		builder.SetWorkflowID(*rec.WorkflowID)
	}
	if rec.PublishedBy > 0 {
		builder.SetPublishedBy(rec.PublishedBy)
	}
	return builder.Save(ctx)
}