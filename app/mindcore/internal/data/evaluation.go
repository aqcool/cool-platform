package data

import (
	"context"
	"log/slog"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/evaluationcase"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/evaluationrun"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/evaluationset"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/yitter/idgenerator-go/idgen"
)

type evaluationRepo struct {
	data *Data
	log  *slog.Logger
}

func NewEvaluationRepo(data *Data, logger *slog.Logger) biz.EvaluationRepo {
	return &evaluationRepo{data: data, log: logger.With("module", "data/mindcore/evaluation")}
}

func (r *evaluationRepo) CreateSet(ctx context.Context, e *ent.EvaluationSet) (*ent.EvaluationSet, error) {
	return r.data.db.EvaluationSet.Create().
		SetID(idgen.NextId()).
		SetTenantID(e.TenantID).
		SetName(e.Name).
		SetDescription(e.Description).
		SetTargetType(e.TargetType).
		SetTargetID(e.TargetID).
		SetConfigJSON(e.ConfigJSON).
		SetStatus(e.Status).
		Save(ctx)
}

func (r *evaluationRepo) GetSet(ctx context.Context, id int64) (*ent.EvaluationSet, error) {
	q := r.data.db.EvaluationSet.Query().Where(evaluationset.IDEQ(id))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(evaluationset.TenantIDEQ(tenantID))
	}
	item, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrResourceNotFound
		}
		return nil, err
	}
	return item, nil
}

func (r *evaluationRepo) ListSets(ctx context.Context, filter biz.EvaluationSetFilter, opts ...querybiz.ListOption) ([]*ent.EvaluationSet, int, error) {
	o := querybiz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	q := r.data.db.EvaluationSet.Query()
	conds := []predicate.EvaluationSet{evaluationset.TenantIDEQ(filter.TenantID)}
	if filter.TargetType != "" {
		conds = append(conds, evaluationset.TargetTypeEQ(filter.TargetType))
	}
	if filter.TargetID > 0 {
		conds = append(conds, evaluationset.TargetIDEQ(filter.TargetID))
	}
	if filter.Status > 0 {
		conds = append(conds, evaluationset.StatusEQ(filter.Status))
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		conds = append(conds, evaluationset.Or(evaluationset.NameContains(keyword), evaluationset.DescriptionContains(keyword)))
	}
	q = q.Where(conds...)
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := q.Order(ent.Desc(evaluationset.FieldCreatedAt)).Offset(o.Offset).Limit(o.Limit).All(ctx)
	return items, total, err
}

func (r *evaluationRepo) CreateCase(ctx context.Context, e *ent.EvaluationCase) (*ent.EvaluationCase, error) {
	return r.data.db.EvaluationCase.Create().
		SetID(idgen.NextId()).
		SetTenantID(e.TenantID).
		SetEvalSetID(e.EvalSetID).
		SetName(e.Name).
		SetInputJSON(e.InputJSON).
		SetExpectedJSON(e.ExpectedJSON).
		SetRubricsJSON(e.RubricsJSON).
		SetToolFixtureJSON(e.ToolFixtureJSON).
		SetMetadataJSON(e.MetadataJSON).
		SetStatus(e.Status).
		Save(ctx)
}

func (r *evaluationRepo) ListCases(ctx context.Context, filter biz.EvaluationCaseFilter, opts ...querybiz.ListOption) ([]*ent.EvaluationCase, int, error) {
	o := querybiz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	q := r.data.db.EvaluationCase.Query()
	conds := []predicate.EvaluationCase{
		evaluationcase.TenantIDEQ(filter.TenantID),
		evaluationcase.EvalSetIDEQ(filter.EvalSetID),
	}
	if filter.Status > 0 {
		conds = append(conds, evaluationcase.StatusEQ(filter.Status))
	}
	q = q.Where(conds...)
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := q.Order(ent.Asc(evaluationcase.FieldCreatedAt)).Offset(o.Offset).Limit(o.Limit).All(ctx)
	return items, total, err
}

func (r *evaluationRepo) CreateRun(ctx context.Context, e *ent.EvaluationRun) (*ent.EvaluationRun, error) {
	return r.data.db.EvaluationRun.Create().
		SetID(idgen.NextId()).
		SetTenantID(e.TenantID).
		SetEvalSetID(e.EvalSetID).
		SetCaseID(e.CaseID).
		SetTargetType(e.TargetType).
		SetTargetID(e.TargetID).
		SetStatus(e.Status).
		SetMetricResultsJSON(e.MetricResultsJSON).
		SetResultJSON(e.ResultJSON).
		SetToolTrajectoryJSON(e.ToolTrajectoryJSON).
		SetTraceID(e.TraceID).
		SetSpanID(e.SpanID).
		SetErrorMessage(e.ErrorMessage).
		SetDurationMs(e.DurationMs).
		Save(ctx)
}

func (r *evaluationRepo) UpdateRun(ctx context.Context, e *ent.EvaluationRun) (*ent.EvaluationRun, error) {
	update := r.data.db.EvaluationRun.UpdateOneID(e.ID).
		SetStatus(e.Status).
		SetMetricResultsJSON(e.MetricResultsJSON).
		SetResultJSON(e.ResultJSON).
		SetToolTrajectoryJSON(e.ToolTrajectoryJSON).
		SetTraceID(e.TraceID).
		SetSpanID(e.SpanID).
		SetErrorMessage(e.ErrorMessage).
		SetDurationMs(e.DurationMs)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		update = update.Where(evaluationrun.TenantIDEQ(tenantID))
	}
	item, err := update.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrResourceNotFound
		}
		return nil, err
	}
	return item, nil
}

func (r *evaluationRepo) ListRuns(ctx context.Context, filter biz.EvaluationRunFilter, opts ...querybiz.ListOption) ([]*ent.EvaluationRun, int, error) {
	o := querybiz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	q := r.data.db.EvaluationRun.Query()
	conds := []predicate.EvaluationRun{evaluationrun.TenantIDEQ(filter.TenantID)}
	if filter.EvalSetID > 0 {
		conds = append(conds, evaluationrun.EvalSetIDEQ(filter.EvalSetID))
	}
	if filter.CaseID > 0 {
		conds = append(conds, evaluationrun.CaseIDEQ(filter.CaseID))
	}
	if filter.TargetType != "" {
		conds = append(conds, evaluationrun.TargetTypeEQ(filter.TargetType))
	}
	if filter.TargetID > 0 {
		conds = append(conds, evaluationrun.TargetIDEQ(filter.TargetID))
	}
	if filter.Status > 0 {
		conds = append(conds, evaluationrun.StatusEQ(filter.Status))
	}
	q = q.Where(conds...)
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := q.Order(ent.Desc(evaluationrun.FieldCreatedAt)).Offset(o.Offset).Limit(o.Limit).All(ctx)
	return items, total, err
}

func (r *evaluationRepo) CountCases(ctx context.Context, evalSetID int64) (int, error) {
	q := r.data.db.EvaluationCase.Query().Where(evaluationcase.EvalSetIDEQ(evalSetID))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(evaluationcase.TenantIDEQ(tenantID))
	}
	return q.Count(ctx)
}

func (r *evaluationRepo) CountCasesBySetIDs(ctx context.Context, tenantID int64, setIDs []int64) (map[int64]int, error) {
	counts := make(map[int64]int, len(setIDs))
	if len(setIDs) == 0 {
		return counts, nil
	}
	q := r.data.db.EvaluationCase.Query().Where(evaluationcase.EvalSetIDIn(setIDs...))
	if tenantID > 0 {
		q = q.Where(evaluationcase.TenantIDEQ(tenantID))
	} else if ctxTenantID := TenantIDFromCtx(ctx); ctxTenantID > 0 {
		q = q.Where(evaluationcase.TenantIDEQ(ctxTenantID))
	}
	var rows []struct {
		EvalSetID int64 `sql:"eval_set_id" json:"eval_set_id"`
		Count     int   `sql:"count" json:"count"`
	}
	if err := q.GroupBy(evaluationcase.FieldEvalSetID).Aggregate(ent.Count()).Scan(ctx, &rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		counts[row.EvalSetID] = row.Count
	}
	return counts, nil
}
