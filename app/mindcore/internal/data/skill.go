package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/skill"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
)

type skillRepo struct{ data *Data }

func NewSkillRepo(data *Data) biz.SkillRepo { return &skillRepo{data: data} }

func (r *skillRepo) FindSkill(ctx context.Context, id int64) (*ent.Skill, error) {
	q := r.data.db.Skill.Query().Where(skill.IDEQ(id), skill.StatusNEQ(3), skill.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(skill.TenantIDEQ(tenantID))
	}
	item, err := q.Only(ctx)
	if ent.IsNotFound(err) {
		return nil, biz.ErrResourceNotFound
	}
	return item, err
}

func (r *skillRepo) FindSkillByName(ctx context.Context, name string) (*ent.Skill, error) {
	q := r.data.db.Skill.Query().Where(skill.NameEQ(name), skill.StatusEQ(1), skill.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(skill.TenantIDEQ(tenantID))
	}
	item, err := q.Only(ctx)
	if ent.IsNotFound(err) {
		return nil, biz.ErrResourceNotFound
	}
	return item, err
}

func (r *skillRepo) ListActiveSkills(ctx context.Context) ([]*ent.Skill, error) {
	tenantID := TenantIDFromCtx(ctx)
	if tenantID <= 0 {
		return nil, nil
	}
	return r.data.db.Skill.Query().Where(skill.StatusEQ(1), skill.DeletedAtIsNil(), skill.TenantIDEQ(tenantID)).Order(ent.Asc(skill.FieldName)).All(ctx)
}

func (r *skillRepo) ListSkills(ctx context.Context, filter filtering.Filter, orderBy ordering.OrderBy, opts ...querybiz.ListOption) ([]*ent.Skill, int, error) {
	o := querybiz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.Skill{skill.StatusNEQ(3), skill.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, skill.TenantIDEQ(tenantID))
	}
	conditions = append(conditions, ents.ApplyFilter(filter))
	q := r.data.db.Skill.Query().Where(conditions...)
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := q.Order(ents.ApplyOrderBy(orderBy)).Offset(o.Offset).Limit(o.Limit).All(ctx)
	return items, total, err
}

func (r *skillRepo) CreateSkill(ctx context.Context, item *ent.Skill) (*ent.Skill, error) {
	return r.data.db.Skill.Create().SetID(idgen.NextId()).SetTenantID(item.TenantID).SetCreatorID(item.CreatorID).SetName(item.Name).SetDescription(item.Description).SetContent(item.Content).SetDocsJSON(item.DocsJSON).SetStatus(item.Status).Save(ctx)
}

func (r *skillRepo) UpdateSkill(ctx context.Context, item *ent.Skill) (*ent.Skill, error) {
	return r.data.db.Skill.UpdateOneID(item.ID).Where(skill.TenantIDEQ(item.TenantID), skill.StatusNEQ(3), skill.DeletedAtIsNil()).SetName(item.Name).SetDescription(item.Description).SetContent(item.Content).SetDocsJSON(item.DocsJSON).SetStatus(item.Status).Save(ctx)
}

func (r *skillRepo) DeleteSkill(ctx context.Context, id int64) error {
	item, err := r.FindSkill(ctx, id)
	if err != nil {
		return err
	}
	_, err = r.data.db.Skill.UpdateOneID(item.ID).SetStatus(3).Save(ctx)
	return err
}
