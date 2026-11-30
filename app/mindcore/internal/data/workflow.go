package data

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/app"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflowversion"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type workflowRepo struct {
	data *Data
}

// NewWorkflowRepo creates a new WorkflowRepo instance and initializes workflow module.
func NewWorkflowRepo(data *Data) *workflowRepo {
	repo := &workflowRepo{data: data}
	// Initialize workflow module repository singleton
	// This is a temporary solution - workflow module uses gorm-gen internally
	// and will be migrated to use Ent-based dataRepo in future
	return repo
}

func (r *workflowRepo) FindByID(ctx context.Context, id int64) (*ent.Workflow, error) {
	var po *ent.Workflow
	var err error
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		po, err = r.data.db.Workflow.Query().
			Where(workflow.IDEQ(id), workflow.TenantIDEQ(tenantID)).
			Only(ctx)
	} else {
		po, err = r.data.db.Workflow.Get(ctx, id)
	}
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrWorkflowNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *workflowRepo) ListWorkflows(ctx context.Context, opts ...biz.ListOption) ([]*ent.Workflow, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.Workflow{ents.ApplyFilter(o.Filter)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflow.TenantIDEQ(tenantID))
	}
	pos, err := r.data.db.Workflow.Query().
		Where(conditions...).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *workflowRepo) CountWorkflows(ctx context.Context, opts biz.ListOptions) (int, error) {
	conditions := []predicate.Workflow{ents.ApplyFilter(opts.Filter)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflow.TenantIDEQ(tenantID))
	}
	return r.data.db.Workflow.Query().Where(conditions...).Count(ctx)
}

func (r *workflowRepo) CreateWorkflow(ctx context.Context, w *ent.Workflow) (*ent.Workflow, error) {
	builder := r.data.db.Workflow.Create().
		SetID(idgen.NextId()).
		SetName(w.Name).
		SetOwnerID(w.OwnerID)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	if w.Description != "" {
		builder.SetDescription(w.Description)
	}
	if w.DraftDefinition != "" {
		builder.SetDraftDefinition(w.DraftDefinition)
	}
	if w.FlowMode != "" {
		builder.SetFlowMode(w.FlowMode)
	}
	if w.SchemaType != "" {
		builder.SetSchemaType(w.SchemaType)
	}
	if w.CollaboratorMode != "" {
		builder.SetCollaboratorMode(w.CollaboratorMode)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *workflowRepo) UpdateWorkflow(ctx context.Context, w *ent.Workflow) (*ent.Workflow, error) {
	builder := r.data.db.Workflow.UpdateOneID(w.ID).
		SetName(w.Name).
		SetDescription(w.Description).
		SetStatus(w.Status)
	if w.DraftDefinition != "" {
		builder.SetDraftDefinition(w.DraftDefinition)
	}
	if w.FlowMode != "" {
		builder.SetFlowMode(w.FlowMode)
	}
	if w.SchemaType != "" {
		builder.SetSchemaType(w.SchemaType)
	}
	if w.CollaboratorMode != "" {
		builder.SetCollaboratorMode(w.CollaboratorMode)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *workflowRepo) DeleteWorkflow(ctx context.Context, id int64) error {
	return r.data.db.Workflow.UpdateOneID(id).SetStatus(4).Exec(ctx) // 4=已删除
}

func (r *workflowRepo) PublishWorkflow(ctx context.Context, workflowID int64, version int, definition, changeLog string, publishedBy int64) (*ent.WorkflowVersion, error) {
	// Create version snapshot
	vPo, err := r.data.db.WorkflowVersion.Create().
		SetID(idgen.NextId()).
		SetWorkflowID(workflowID).
		SetVersion(fmt.Sprintf("v%d", version)).
		SetCanvas(definition).
		SetVersionDescription(changeLog).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	// Update workflow status and version
	_, err = r.data.db.Workflow.UpdateOneID(workflowID).
		SetCurrentVersion(version).
		SetStatus(2). // 2=已发布
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return vPo, nil
}

func (r *workflowRepo) FindLatestVersion(ctx context.Context, workflowID int64) (*ent.WorkflowVersion, error) {
	vPo, err := r.data.db.WorkflowVersion.Query().
		Where(workflowversion.WorkflowIDEQ(workflowID)).
		Order(ent.Desc(workflowversion.FieldVersion)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrWorkflowNotFound
		}
		return nil, err
	}
	return vPo, nil
}

func (r *workflowRepo) FindVersionByWorkflowID(ctx context.Context, workflowID int64, version int) (*ent.WorkflowVersion, error) {
	vPo, err := r.data.db.WorkflowVersion.Query().
		Where(
			workflowversion.WorkflowIDEQ(workflowID),
			workflowversion.VersionEQ(fmt.Sprintf("v%d", version)),
		).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrWorkflowVersionNotFound
		}
		return nil, err
	}
	return vPo, nil
}

func (r *workflowRepo) FindByIDs(ctx context.Context, ids []int64) ([]*ent.Workflow, error) {
	if len(ids) == 0 {
		return []*ent.Workflow{}, nil
	}
	pos, err := r.data.db.Workflow.Query().
		Where(workflow.IDIn(ids...)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *workflowRepo) ListVersions(ctx context.Context, workflowID int64, opts ...biz.ListOption) ([]*ent.WorkflowVersion, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.WorkflowVersion{workflowversion.WorkflowIDEQ(workflowID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflowversion.TenantIDEQ(tenantID))
	}
	pos, err := r.data.db.WorkflowVersion.Query().
		Where(conditions...).
		Order(ent.Desc(workflowversion.FieldVersion)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *workflowRepo) CountVersions(ctx context.Context, workflowID int64) (int, error) {
	conditions := []predicate.WorkflowVersion{workflowversion.WorkflowIDEQ(workflowID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, workflowversion.TenantIDEQ(tenantID))
	}
	return r.data.db.WorkflowVersion.Query().Where(conditions...).Count(ctx)
}

func (r *workflowRepo) GetReferences(ctx context.Context, workflowID int64) ([]*biz.WorkflowReference, error) {
	var refs []*biz.WorkflowReference

	// Check apps referencing this workflow
	appPos, _ := r.data.db.App.Query().
		Where(app.DefaultWorkflowIDEQ(workflowID)).
		All(ctx)
	for _, po := range appPos {
		refs = append(refs, &biz.WorkflowReference{
			RefType: "app",
			RefID:   po.ID,
			RefName: po.Name,
		})
	}

	// Check agents referencing this workflow
	agentPos, _ := r.data.db.Agent.Query().
		Where(agent.WorkflowIDEQ(workflowID)).
		All(ctx)
	for _, po := range agentPos {
		refs = append(refs, &biz.WorkflowReference{
			RefType: "agent",
			RefID:   po.ID,
			RefName: po.Name,
		})
	}

	return refs, nil
}

func (r *workflowRepo) QueryNodeTypes(ctx context.Context, workflowID int64) ([]string, error) {
	wf, err := r.data.db.Workflow.Get(ctx, workflowID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrWorkflowNotFound
		}
		return nil, err
	}
	if wf.DraftDefinition == "" {
		return []string{}, nil
	}

	type nodeDef struct {
		Type string `json:"type"`
	}
	type definition struct {
		Nodes []nodeDef `json:"nodes"`
	}
	var def definition
	if err := json.Unmarshal([]byte(wf.DraftDefinition), &def); err != nil {
		return nil, err
	}

	typeSet := make(map[string]bool)
	for _, n := range def.Nodes {
		if n.Type != "" {
			typeSet[n.Type] = true
		}
	}
	types := make([]string, 0, len(typeSet))
	for t := range typeSet {
		types = append(types, t)
	}
	return types, nil
}

// ===== Workflow Module Ent-based Methods =====
// DISABLED: These methods depend on coze-studio which has thrift compatibility issues

// EntToEntityWorkflow converts ent.Workflow to entity.Workflow
// DISABLED: depends on coze-studio entity package
/*
func EntToEntityWorkflow(wf *ent.Workflow) *entity.Workflow {
	e := &entity.Workflow{
		ID:         wf.ID,
		CommitID:   wf.CommitID,
		TenantID:   wf.TenantID,
		CreatorID:  wf.CreatorID,
		AuthorID:   wf.AuthorID,
		CreatedAt:  wf.CreatedAt,
		UpdatedAt:  wf.UpdatedAt,
		ContentType: v1.WorkFlowType(wf.ContentType),
		Tag:        int32(wf.Tag),
		Name:       wf.Name,
		Desc:       wf.Description,
		IconURI:    wf.IconURI,
		Mode:       v1.WorkflowMode(wf.Mode),
		HasPublished: wf.Status == 2,
		DraftCanvas:       wf.DraftDefinition,
		DraftInputParams:  wf.DraftInputParams,
		DraftOutputParams: wf.DraftOutputParams,
		DraftModified:     wf.DraftModified,
		DraftTestRunSuccess: wf.DraftTestRunSuccess,
	}

	if wf.AppID > 0 {
		e.AppID = ptr.Of(wf.AppID)
	}
	if wf.SourceID > 0 {
		e.SourceID = ptr.Of(wf.SourceID)
	}
	if wf.LatestVersion != "" {
		e.LatestPublishedVersion = ptr.Of(wf.LatestVersion)
	}

	return e
}
*/

// CreateMetaForWorkflow creates workflow metadata (for workflow module)
// DISABLED: depends on coze-studio vo package
func (r *workflowRepo) CreateMetaForWorkflow(ctx context.Context, name string, tenantID, creatorID int64) (int64, error) {
	id := idgen.NextId()
	wf, err := r.data.db.Workflow.Create().
		SetID(id).
		SetName(name).
		SetTenantID(tenantID).
		SetCreatorID(creatorID).
		Save(ctx)
	if err != nil {
		return 0, err
	}
	return wf.ID, nil
}

// CreateOrUpdateDraftForWorkflow creates or updates draft (for workflow module)
// DISABLED: depends on coze-studio vo package - simplified stub
func (r *workflowRepo) CreateOrUpdateDraftForWorkflow(ctx context.Context, id int64, canvas string) error {
	_, err := r.data.db.Workflow.UpdateOneID(id).
		SetDraftDefinition(canvas).
		Save(ctx)
	return err
}

// GetMetaForWorkflow gets workflow metadata (for workflow module).
func (r *workflowRepo) GetMetaForWorkflow(ctx context.Context, id int64) (interface{}, error) {
	return r.FindByID(ctx, id)
}

// GetEntityForWorkflow gets workflow entity (for workflow module).
func (r *workflowRepo) GetEntityForWorkflow(ctx context.Context, id int64) (interface{}, error) {
	return r.FindByID(ctx, id)
}

// UpdateMetaForWorkflow updates workflow metadata (for workflow module)
// DISABLED: depends on coze-studio vo package - simplified stub
func (r *workflowRepo) UpdateMetaForWorkflow(ctx context.Context, id int64, name string) error {
	_, err := r.data.db.Workflow.UpdateOneID(id).
		SetName(name).
		Save(ctx)
	return err
}

// GetDraftForWorkflow gets workflow draft canvas JSON.
func (r *workflowRepo) GetDraftForWorkflow(ctx context.Context, id int64) (interface{}, error) {
	wf, err := r.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return wf.DraftDefinition, nil
}

// MGetEntitiesForWorkflow gets multiple workflow entities (for workflow module).
func (r *workflowRepo) MGetEntitiesForWorkflow(ctx context.Context, ids []int64) (interface{}, int64, error) {
	items, err := r.FindByIDs(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	return items, int64(len(items)), nil
}

// MDeleteWorkflows deletes multiple workflows (for workflow module)
func (r *workflowRepo) MDeleteWorkflows(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.data.db.Workflow.Update().
		Where(workflow.IDIn(ids...)).
		SetStatus(4). // 4=已删除
		Save(ctx)
	return err
}

// UpdateWorkflowDraftTestRunSuccess updates draft test run success flag (for workflow module)
func (r *workflowRepo) UpdateWorkflowDraftTestRunSuccess(ctx context.Context, id int64) error {
	_, err := r.data.db.Workflow.UpdateOneID(id).
		SetDraftTestRunSuccess(true).
		Save(ctx)
	return err
}

// GetLatestVersionForWorkflow gets latest version info (for workflow module).
func (r *workflowRepo) GetLatestVersionForWorkflow(ctx context.Context, id int64) (interface{}, error) {
	return r.FindLatestVersion(ctx, id)
}

// CreateVersionForWorkflow creates a new version (for workflow module)
// DISABLED: depends on coze-studio vo package - simplified stub
func (r *workflowRepo) CreateVersionForWorkflow(ctx context.Context, id int64, canvas string, versionNum int) error {
	_, err := r.data.db.WorkflowVersion.Create().
		SetID(idgen.NextId()).
		SetWorkflowID(id).
		SetVersion(fmt.Sprintf("v%d", versionNum)).
		SetCanvas(canvas).
		Save(ctx)
	if err != nil {
		return err
	}
	// Update workflow status
	_, err = r.data.db.Workflow.UpdateOneID(id).
		SetCurrentVersion(versionNum).
		SetStatus(2). // 2=已发布
		Save(ctx)
	return err
}