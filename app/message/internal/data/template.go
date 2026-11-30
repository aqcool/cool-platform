package data

import (
	"context"
	"log/slog"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	deliverybiz "github.com/aqcool/cool-platform/app/message/internal/biz/delivery"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/template"
	"github.com/yitter/idgenerator-go/idgen"
)

// templateRepo implements biz.TemplateRepo.
type templateRepo struct {
	data *Data
	log  *slog.Logger
}

// NewTemplateRepo creates a new TemplateRepo.
func NewTemplateRepo(data *Data, logger *slog.Logger) deliverybiz.TemplateRepo {
	return &templateRepo{
		data: data,
		log:  logger,
	}
}

// Create creates a new template.
func (r *templateRepo) Create(ctx context.Context, t *ent.Template) (*ent.Template, error) {
	po, err := r.data.db.Template.Create().
		SetID(idgen.NextId()).
		SetTenantID(t.TenantID).
		SetCode(t.Code).
		SetName(t.Name).
		SetChannel(int(t.Channel)).
		SetNillableSubject(t.Subject).
		SetContent(t.Content).
		SetNillableVariables(t.Variables).
		SetNillableDescription(t.Description).
		SetIsBuiltin(t.IsBuiltin).
		SetStatus(int(t.Status)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

// Update updates a template.
func (r *templateRepo) Update(ctx context.Context, t *ent.Template) (*ent.Template, error) {
	po, err := r.data.db.Template.UpdateOneID(t.ID).
		SetName(t.Name).
		SetChannel(int(t.Channel)).
		SetNillableSubject(t.Subject).
		SetContent(t.Content).
		SetNillableVariables(t.Variables).
		SetNillableDescription(t.Description).
		SetStatus(int(t.Status)).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, deliverybiz.ErrTemplateNotFound
		}
		return nil, err
	}
	return po, nil
}

// FindByID finds a template by ID.
func (r *templateRepo) FindByID(ctx context.Context, id int64) (*ent.Template, error) {
	po, err := r.data.db.Template.Query().
		Where(template.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, deliverybiz.ErrTemplateNotFound
		}
		return nil, err
	}
	return po, nil
}

// FindByCode finds a template by code.
func (r *templateRepo) FindByCode(ctx context.Context, tenantID int64, code string) (*ent.Template, error) {
	po, err := r.data.db.Template.Query().
		Where(
			template.TenantIDEQ(tenantID),
			template.CodeEQ(code),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, deliverybiz.ErrTemplateNotFound
		}
		return nil, err
	}
	return po, nil
}

// ExistsByCode checks if a template with the given code exists.
func (r *templateRepo) ExistsByCode(ctx context.Context, tenantID int64, code string) (bool, error) {
	count, err := r.data.db.Template.Query().
		Where(
			template.TenantIDEQ(tenantID),
			template.CodeEQ(code),
		).
		Count(ctx)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// List lists templates.
func (r *templateRepo) List(ctx context.Context, tenantID int64, opts ...biz.ListOption) ([]*ent.Template, int32, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}

	query := r.data.db.Template.Query().
		Where(template.TenantIDEQ(tenantID))

	// Apply AIP filter (预留扩展点)
	// 当需要支持Google AIP标准的过滤时,在此处实现
	// 例如: filter解析为ENT predicate

	// Default ordering by creation time (newest first)
	query.Order(template.ByCreatedAt(sql.OrderDesc()))

	// Get total count
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if o.Offset > 0 {
		query = query.Offset(o.Offset)
	}
	if o.Limit > 0 {
		query = query.Limit(o.Limit)
	}

	pos, err := query.All(ctx)
	if err != nil {
		return nil, 0, err
	}

	result := make([]*ent.Template, len(pos))
	for i, po := range pos {
		result[i] = po
	}
	return result, int32(total), nil
}

// Delete deletes a template.
func (r *templateRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.Template.DeleteOneID(id).Exec(ctx)
}
