package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/license/internal/biz"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/plan"
	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type planRepo struct {
	data *Data
}

func NewPlanRepo(data *Data) biz.PlanRepo {
	return &planRepo{data: data}
}

func (r *planRepo) List(ctx context.Context, filter biz.ListPlansFilter) ([]*biz.Plan, error) {
	q := r.data.db.Plan.Query()
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(plan.TenantIDEQ(tid))
	}
	if filter.ProductID > 0 {
		q = q.Where(plan.ProductIDEQ(filter.ProductID))
	}
	if filter.Status > 0 {
		q = q.Where(plan.StatusEQ(filter.Status))
	}
	rows, err := q.Order(ent.Asc(plan.FieldCreatedAt)).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*biz.Plan, 0, len(rows))
	for _, row := range rows {
		out = append(out, toBizPlan(row))
	}
	return out, nil
}

func (r *planRepo) GetByID(ctx context.Context, id int64) (*biz.Plan, error) {
	q := r.data.db.Plan.Query().Where(plan.IDEQ(id))
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(plan.TenantIDEQ(tid))
	}
	row, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, kerrors.NotFound("PLAN_NOT_FOUND", "plan not found")
		}
		return nil, err
	}
	return toBizPlan(row), nil
}

func (r *planRepo) Create(ctx context.Context, p *biz.Plan) (*biz.Plan, error) {
	id := p.ID
	if id == 0 {
		id = idgen.NextId()
	}
	row, err := r.data.db.Plan.Create().
		SetID(id).
		SetTenantID(p.TenantID).
		SetProductID(p.ProductID).
		SetName(p.Name).
		SetKind(p.Kind).
		SetDurationDays(p.DurationDays).
		SetMaxMachines(p.MaxMachines).
		SetMaxUses(p.MaxUses).
		SetFeatures(p.Features).
		SetPriceCents(p.PriceCents).
		SetStatus(p.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return toBizPlan(row), nil
}

func (r *planRepo) Update(ctx context.Context, p *biz.Plan) (*biz.Plan, error) {
	row, err := r.data.db.Plan.UpdateOneID(p.ID).
		SetName(p.Name).
		SetKind(p.Kind).
		SetDurationDays(p.DurationDays).
		SetMaxMachines(p.MaxMachines).
		SetMaxUses(p.MaxUses).
		SetFeatures(p.Features).
		SetPriceCents(p.PriceCents).
		SetStatus(p.Status).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, kerrors.NotFound("PLAN_NOT_FOUND", "plan not found")
		}
		return nil, err
	}
	return toBizPlan(row), nil
}

func (r *planRepo) Delete(ctx context.Context, id int64) error {
	q := r.data.db.Plan.Delete().Where(plan.IDEQ(id))
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(plan.TenantIDEQ(tid))
	}
	n, err := q.Exec(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return kerrors.NotFound("PLAN_NOT_FOUND", "plan not found")
	}
	return nil
}

func toBizPlan(row *ent.Plan) *biz.Plan {
	return &biz.Plan{
		ID:           row.ID,
		TenantID:     row.TenantID,
		ProductID:    row.ProductID,
		Name:         row.Name,
		Kind:         row.Kind,
		DurationDays: row.DurationDays,
		MaxMachines:  row.MaxMachines,
		MaxUses:      row.MaxUses,
		Features:     row.Features,
		PriceCents:   row.PriceCents,
		Status:       row.Status,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}
