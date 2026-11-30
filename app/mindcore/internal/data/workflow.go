package data

import (
	"context"
	"encoding/json"
	"time"

	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agentworkflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflow"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type workflowRepo struct {
	data *Data
}

func NewWorkflowRepo(data *Data) *workflowRepo {
	return &workflowRepo{data: data}
}

func (r *workflowRepo) FindByID(ctx context.Context, id int64) (*ent.Workflow, error) {
	conditions := []predicate.Workflow{workflow.IDEQ(id), workflow.StatusNEQ(3)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflow.TenantIDEQ(tenantID))
	}
	po, err := r.data.db.Workflow.Query().Where(conditions...).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, workflowbiz.ErrWorkflowNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *workflowRepo) ListWorkflows(ctx context.Context, opts ...querybiz.ListOption) ([]*ent.Workflow, int, error) {
	o := querybiz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.Workflow{ents.ApplyFilter(o.Filter), workflow.StatusNEQ(3)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflow.TenantIDEQ(tenantID))
	}
	if o.Name != "" {
		conditions = append(conditions, workflow.NameContains(o.Name))
	}
	query := r.data.db.Workflow.Query().Where(conditions...)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := query.Order(ents.ApplyOrderBy(o.OrderBy)).Offset(o.Offset).Limit(o.Limit).All(ctx)
	return items, total, err
}

func (r *workflowRepo) CreateWorkflow(ctx context.Context, w *ent.Workflow) (*ent.Workflow, error) {
	builder := r.data.db.Workflow.Create().
		SetID(idgen.NextId()).
		SetName(w.Name).
		SetDescription(w.Description).
		SetOwnerID(w.OwnerID).
		SetCanvas(w.Canvas).
		SetInputParams(w.InputParams).
		SetOutputParams(w.OutputParams).
		SetStatus(w.Status).
		SetSchemaType(w.SchemaType).
		SetCreatorID(w.CreatorID).
		SetIconURI(w.IconURI).
		SetUpdaterID(w.UpdaterID)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	} else if w.TenantID > 0 {
		builder.SetTenantID(w.TenantID)
	}
	return builder.Save(ctx)
}

func (r *workflowRepo) UpdateWorkflow(ctx context.Context, w *ent.Workflow) (*ent.Workflow, error) {
	if _, err := r.FindByID(ctx, w.ID); err != nil {
		return nil, err
	}
	builder := r.data.db.Workflow.UpdateOneID(w.ID).
		Where(workflow.IDEQ(w.ID), workflow.StatusNEQ(3)).
		SetName(w.Name).
		SetDescription(w.Description).
		SetCanvas(w.Canvas).
		SetInputParams(w.InputParams).
		SetOutputParams(w.OutputParams).
		SetStatus(w.Status).
		SetSchemaType(w.SchemaType).
		SetIconURI(w.IconURI).
		SetUpdaterID(w.UpdaterID)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.Where(workflow.TenantIDEQ(tenantID))
	}
	po, err := builder.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, workflowbiz.ErrWorkflowNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *workflowRepo) DeleteWorkflow(ctx context.Context, id int64) error {
	if _, err := r.FindByID(ctx, id); err != nil {
		return err
	}
	builder := r.data.db.Workflow.UpdateOneID(id).
		Where(workflow.IDEQ(id), workflow.StatusNEQ(3)).
		SetStatus(3).
		SetDeletedAt(time.Now())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.Where(workflow.TenantIDEQ(tenantID))
	}
	if err := builder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return workflowbiz.ErrWorkflowNotFound
		}
		return err
	}
	return nil
}

func (r *workflowRepo) FindByIDs(ctx context.Context, ids []int64) ([]*ent.Workflow, error) {
	if len(ids) == 0 {
		return []*ent.Workflow{}, nil
	}
	conditions := []predicate.Workflow{workflow.IDIn(ids...), workflow.StatusNEQ(3)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflow.TenantIDEQ(tenantID))
	}
	return r.data.db.Workflow.Query().Where(conditions...).All(ctx)
}

func (r *workflowRepo) GetReferences(ctx context.Context, workflowID int64) ([]*workflowbiz.WorkflowReference, error) {
	query := r.data.db.AgentWorkflow.Query().Where(agentworkflow.WorkflowIDEQ(workflowID), agentworkflow.EnabledEQ(true))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(agentworkflow.TenantIDEQ(tenantID))
	}
	bindings, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	refs := make([]*workflowbiz.WorkflowReference, 0, len(bindings))
	for _, binding := range bindings {
		refs = append(refs, &workflowbiz.WorkflowReference{RefType: "agent", RefID: binding.AgentID})
	}
	return refs, nil
}

func (r *workflowRepo) QueryNodeTypes(ctx context.Context, workflowID int64) ([]string, error) {
	wf, err := r.FindByID(ctx, workflowID)
	if err != nil {
		return nil, err
	}
	if wf.Canvas == "" {
		return []string{}, nil
	}
	var raw struct {
		Nodes []struct {
			Type string `json:"type"`
		} `json:"nodes"`
	}
	if err := json.Unmarshal([]byte(wf.Canvas), &raw); err != nil {
		return nil, err
	}
	seen := make(map[string]struct{})
	for _, node := range raw.Nodes {
		if node.Type != "" {
			seen[node.Type] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for typ := range seen {
		out = append(out, typ)
	}
	return out, nil
}

func (r *workflowRepo) CreateMetaForWorkflow(ctx context.Context, name string, tenantID, creatorID int64) (int64, error) {
	id := idgen.NextId()
	wf, err := r.data.db.Workflow.Create().
		SetID(id).
		SetName(name).
		SetTenantID(tenantID).
		SetCreatorID(creatorID).
		SetOwnerID(creatorID).
		SetStatus(1).
		Save(ctx)
	if err != nil {
		return 0, err
	}
	return wf.ID, nil
}

func (r *workflowRepo) GetMetaForWorkflow(ctx context.Context, id int64) (interface{}, error) {
	return r.FindByID(ctx, id)
}

func (r *workflowRepo) GetEntityForWorkflow(ctx context.Context, id int64) (interface{}, error) {
	return r.FindByID(ctx, id)
}

func (r *workflowRepo) UpdateMetaForWorkflow(ctx context.Context, id int64, name string) error {
	if _, err := r.FindByID(ctx, id); err != nil {
		return err
	}
	builder := r.data.db.Workflow.UpdateOneID(id).
		Where(workflow.IDEQ(id), workflow.StatusNEQ(3)).
		SetName(name)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.Where(workflow.TenantIDEQ(tenantID))
	}
	if err := builder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return workflowbiz.ErrWorkflowNotFound
		}
		return err
	}
	return nil
}

func (r *workflowRepo) MGetEntitiesForWorkflow(ctx context.Context, ids []int64) (interface{}, int64, error) {
	items, err := r.FindByIDs(ctx, ids)
	return items, int64(len(items)), err
}

func (r *workflowRepo) MDeleteWorkflows(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	conditions := []predicate.Workflow{workflow.IDIn(ids...)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflow.TenantIDEQ(tenantID))
	}
	_, err := r.data.db.Workflow.Update().Where(conditions...).SetStatus(3).SetDeletedAt(time.Now()).Save(ctx)
	return err
}
