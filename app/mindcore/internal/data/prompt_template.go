package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/prompttemplate"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
)

type promptTemplateRepo struct{ data *Data }

func NewPromptTemplateRepo(data *Data) biz.PromptTemplateRepo { return &promptTemplateRepo{data: data} }

func (r *promptTemplateRepo) FindPromptTemplate(ctx context.Context, id int64) (*ent.PromptTemplate, error) {
	q := r.data.db.PromptTemplate.Query().Where(prompttemplate.IDEQ(id), prompttemplate.StatusNEQ(3), prompttemplate.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(prompttemplate.TenantIDEQ(tenantID))
	}
	item, err := q.Only(ctx)
	if ent.IsNotFound(err) {
		return nil, biz.ErrResourceNotFound
	}
	return item, err
}

func (r *promptTemplateRepo) ListPromptTemplates(ctx context.Context, filter filtering.Filter, orderBy ordering.OrderBy, opts ...querybiz.ListOption) ([]*ent.PromptTemplate, int, error) {
	o := querybiz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.PromptTemplate{prompttemplate.StatusNEQ(3), prompttemplate.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, prompttemplate.TenantIDEQ(tenantID))
	}
	conditions = append(conditions, ents.ApplyFilter(filter))
	q := r.data.db.PromptTemplate.Query().Where(conditions...)
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := q.Order(ents.ApplyOrderBy(orderBy)).Offset(o.Offset).Limit(o.Limit).All(ctx)
	return items, total, err
}

func (r *promptTemplateRepo) CreatePromptTemplate(ctx context.Context, item *ent.PromptTemplate) (*ent.PromptTemplate, error) {
	return r.data.db.PromptTemplate.Create().SetID(idgen.NextId()).SetTenantID(item.TenantID).SetCreatorID(item.CreatorID).SetName(item.Name).SetContent(item.Content).SetStatus(item.Status).Save(ctx)
}

func (r *promptTemplateRepo) UpdatePromptTemplate(ctx context.Context, item *ent.PromptTemplate) (*ent.PromptTemplate, error) {
	return r.data.db.PromptTemplate.UpdateOneID(item.ID).Where(prompttemplate.TenantIDEQ(item.TenantID), prompttemplate.StatusNEQ(3), prompttemplate.DeletedAtIsNil()).SetName(item.Name).SetContent(item.Content).SetStatus(item.Status).Save(ctx)
}

func (r *promptTemplateRepo) DeletePromptTemplate(ctx context.Context, id int64) error {
	item, err := r.FindPromptTemplate(ctx, id)
	if err != nil {
		return err
	}
	_, err = r.data.db.PromptTemplate.UpdateOneID(item.ID).SetStatus(3).Save(ctx)
	return err
}
