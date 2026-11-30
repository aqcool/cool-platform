package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ValidationError represents a validation error in workflow definition.
type ValidationError struct {
	NodeID    string
	NodeType  string
	ErrorType string
	Message   string
	FieldPath string
}

// WorkflowRepo is a Workflow repo.
type WorkflowRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Workflow, error)
	ListWorkflows(ctx context.Context, opts ...ListOption) ([]*ent.Workflow, error)
	CountWorkflows(ctx context.Context, opts ListOptions) (int, error)
	CreateWorkflow(ctx context.Context, workflow *ent.Workflow) (*ent.Workflow, error)
	UpdateWorkflow(ctx context.Context, workflow *ent.Workflow) (*ent.Workflow, error)
	DeleteWorkflow(ctx context.Context, id int64) error
	PublishWorkflow(ctx context.Context, workflowID int64, version int, definition string, changeLog string, publishedBy int64) (*ent.WorkflowVersion, error)
	FindLatestVersion(ctx context.Context, workflowID int64) (*ent.WorkflowVersion, error)
	FindVersionByWorkflowID(ctx context.Context, workflowID int64, version int) (*ent.WorkflowVersion, error)
	FindByIDs(ctx context.Context, ids []int64) ([]*ent.Workflow, error)
	ListVersions(ctx context.Context, workflowID int64, opts ...ListOption) ([]*ent.WorkflowVersion, error)
	CountVersions(ctx context.Context, workflowID int64) (int, error)
	GetReferences(ctx context.Context, workflowID int64) ([]*WorkflowReference, error)
	QueryNodeTypes(ctx context.Context, workflowID int64) ([]string, error)
}

// WorkflowReference represents a reference to a workflow from another resource.
type WorkflowReference struct {
	RefType string // app, agent, sub_workflow
	RefID   int64
	RefName string
}

// WorkflowRunRepo queries workflow execution traces.
type WorkflowRunRepo interface {
	FindExecutionByID(ctx context.Context, runID int64) (*ent.WorkflowExecution, error)
	ListNodeExecutions(ctx context.Context, runID int64) ([]*ent.NodeExecution, error)
	CancelExecution(ctx context.Context, runID int64) error
}

// WorkflowUsecase is a Workflow usecase.
type WorkflowUsecase struct {
	repo    WorkflowRepo
	runRepo WorkflowRunRepo
	engine  Engine
	log     *log.Helper
}

// Engine is the workflow execution engine interface.
type Engine interface {
	RunWorkflow(ctx context.Context, workflowID int64, version int, definition string, inputJSON string, triggerSource string, conversationID int64, agentID int64) (int64, string, error)
	RunWorkflowStream(ctx context.Context, workflowID int64, version int, definition string, inputJSON string, triggerSource string, conversationID int64, agentID int64) (int64, *workflow.StreamReader, error)
	CancelRun(runID int64) bool
	DebugNode(ctx context.Context, definition, nodeID, inputJSON string) (outputJSON string, durationMs int64, err error)
}

// NewWorkflowUsecase new a Workflow usecase.
func NewWorkflowUsecase(repo WorkflowRepo, runRepo WorkflowRunRepo, engine Engine, logger log.Logger) *WorkflowUsecase {
	return &WorkflowUsecase{repo: repo, runRepo: runRepo, engine: engine, log: log.NewHelper(logger)}
}

func (uc *WorkflowUsecase) PublishWorkflowInternal(ctx context.Context, workflowID int64, version int, definition, changeLog string, publishedBy int64) (*ent.WorkflowVersion, error) {
	// Validate definition before publishing
	valid, errs := uc.ValidateDefinitionDetailed(ctx, 0, definition)
	if !valid && len(errs) > 0 {
		return nil, errors.BadRequest("WORKFLOW", errs[0].Message)
	}
	return uc.repo.PublishWorkflow(ctx, workflowID, version, definition, changeLog, publishedBy)
}

func (uc *WorkflowUsecase) RunWorkflowInternal(ctx context.Context, workflowID int64, inputJSON string) (int64, string, error) {
	// Get the latest published version
	version, err := uc.repo.FindLatestVersion(ctx, workflowID)
	if err != nil {
		return 0, "", err
	}

	// Validate definition before running
	valid, errs := uc.ValidateDefinitionDetailed(ctx, 0, version.Canvas)
	if !valid && len(errs) > 0 {
		return 0, "", errors.BadRequest("WORKFLOW", errs[0].Message)
	}

	// Parse version string to int (e.g., "v1" -> 1)
	var versionNum int
	if len(version.Version) > 1 && version.Version[0] == 'v' {
		fmt.Sscanf(version.Version[1:], "%d", &versionNum)
	}

	// Execute via engine
	runID, output, err := uc.engine.RunWorkflow(ctx, workflowID, versionNum, version.Canvas, inputJSON, "api", 0, 0)
	if err != nil {
		return 0, "", err
	}
	return runID, output, nil
}

// ExecutableNodeTypes are node types supported by infra/workflow (VueFlow canonical names).
var ExecutableNodeTypes = map[string]bool{
	"start": true, "end": true, "llm": true, "knowledge_retrieval": true,
	"condition": true, "http": true, "variable_assign": true,
	"code": true, "loop": true, "question_classifier": true, "sub_workflow": true,
	"text_processor": true, "json_stringify": true, "json_parser": true,
	"plugin": true, "database": true, "question": true, "input": true, "output": true,
	"variable_aggregator": true,
	"knowledge_indexer": true, "knowledge_deleter": true,
	"create_conversation": true, "conversation_history": true,
	"clear_conversation_history": true, "create_message": true,
	"batch": true, "break": true, "continue": true,
}

// AnnotationNodeTypes are allowed on canvas but skipped during execution.
var AnnotationNodeTypes = map[string]bool{
	"comment": true, "variable": true,
}

// ValidateDefinition validates a workflow definition JSON string.
func ValidateDefinition(definition string) error {
	if definition == "" {
		return errors.BadRequest("WORKFLOW", "definition is empty")
	}

	var def struct {
		Nodes []struct {
			ID   string         `json:"id"`
			Type string         `json:"type"`
			Data map[string]any `json:"data"`
		} `json:"nodes"`
		Edges []struct {
			Source string `json:"source"`
			Target string `json:"target"`
		} `json:"edges"`
	}

	if err := json.Unmarshal([]byte(definition), &def); err != nil {
		return errors.BadRequest("WORKFLOW", fmt.Sprintf("invalid definition JSON: %v", err))
	}

	if len(def.Nodes) == 0 {
		return errors.BadRequest("WORKFLOW", "definition has no nodes")
	}

	// Check node types and required fields
	var startCount, endCount int
	nodeIDs := make(map[string]bool)

	for _, node := range def.Nodes {
		if node.ID == "" {
			return errors.BadRequest("WORKFLOW", "node missing id")
		}
		if nodeIDs[node.ID] {
			return errors.BadRequest("WORKFLOW", fmt.Sprintf("duplicate node id: %s", node.ID))
		}
		nodeIDs[node.ID] = true

		if !ExecutableNodeTypes[node.Type] && !AnnotationNodeTypes[node.Type] {
			return errors.BadRequest("WORKFLOW", fmt.Sprintf("non-executable node type: %s (%s)", node.ID, node.Type))
		}

		switch node.Type {
		case "start":
			startCount++
		case "end":
			endCount++
		case "llm":
			if _, ok := node.Data["user_prompt_template"]; !ok {
				return errors.BadRequest("WORKFLOW", fmt.Sprintf("LLM node %s missing user_prompt_template", node.ID))
			}
			if _, ok := node.Data["output_variable"]; !ok {
				return errors.BadRequest("WORKFLOW", fmt.Sprintf("LLM node %s missing output_variable", node.ID))
			}
		case "http":
			if _, ok := node.Data["url"]; !ok {
				return errors.BadRequest("WORKFLOW", fmt.Sprintf("HTTP node %s missing url", node.ID))
			}
		case "knowledge_retrieval":
			if _, ok := node.Data["knowledge_id"]; !ok {
				return errors.BadRequest("WORKFLOW", fmt.Sprintf("knowledge_retrieval node %s missing knowledge_id", node.ID))
			}
			if _, ok := node.Data["query_variable"]; !ok {
				return errors.BadRequest("WORKFLOW", fmt.Sprintf("knowledge_retrieval node %s missing query_variable", node.ID))
			}
		case "condition":
			conditions, ok := node.Data["conditions"]
			if !ok || conditions == nil {
				return errors.BadRequest("WORKFLOW", fmt.Sprintf("condition node %s missing conditions", node.ID))
			}
		}
	}

	if startCount == 0 {
		return errors.BadRequest("WORKFLOW", "definition has no start node")
	}
	if startCount > 1 {
		return errors.BadRequest("WORKFLOW", "definition has multiple start nodes")
	}
	if endCount == 0 {
		return errors.BadRequest("WORKFLOW", "definition has no end node")
	}

	// Check edge references
	for _, edge := range def.Edges {
		if edge.Source == "" || edge.Target == "" {
			return errors.BadRequest("WORKFLOW", "edge missing source or target")
		}
		if !nodeIDs[edge.Source] {
			return errors.BadRequest("WORKFLOW", fmt.Sprintf("edge references non-existent source: %s", edge.Source))
		}
		if !nodeIDs[edge.Target] {
			return errors.BadRequest("WORKFLOW", fmt.Sprintf("edge references non-existent target: %s", edge.Target))
		}
		if edge.Source == edge.Target {
			return errors.BadRequest("WORKFLOW", fmt.Sprintf("self-referencing edge: %s", edge.Source))
		}
	}

	return nil
}

// ValidateDefinitionDetailed validates a workflow definition and returns detailed error list.
func (uc *WorkflowUsecase) ValidateDefinitionDetailed(ctx context.Context, workflowID int64, definition string) (bool, []ValidationError) {
	var errs []ValidationError

	// If workflow_id provided, get its definition
	if workflowID > 0 && definition == "" {
		workflow, err := uc.repo.FindByID(ctx, workflowID)
		if err != nil {
			errs = append(errs, ValidationError{
				ErrorType: "workflow_not_found",
				Message:   fmt.Sprintf("workflow %d not found", workflowID),
			})
			return false, errs
		}
		definition = workflow.DraftDefinition
	}

	if definition == "" {
		errs = append(errs, ValidationError{
			ErrorType: "empty_definition",
			Message:   "definition is empty",
		})
		return false, errs
	}

	var def struct {
		Nodes []struct {
			ID   string         `json:"id"`
			Type string         `json:"type"`
			Data map[string]any `json:"data"`
		} `json:"nodes"`
		Edges []struct {
			Source string `json:"source"`
			Target string `json:"target"`
		} `json:"edges"`
	}

	if err := json.Unmarshal([]byte(definition), &def); err != nil {
		errs = append(errs, ValidationError{
			ErrorType: "invalid_json",
			Message:   fmt.Sprintf("invalid definition JSON: %v", err),
		})
		return false, errs
	}

	if len(def.Nodes) == 0 {
		errs = append(errs, ValidationError{
			ErrorType: "no_nodes",
			Message:   "definition has no nodes",
		})
		return false, errs
	}

	// Check node types and required fields
	var startCount, endCount int
	nodeIDs := make(map[string]bool)

	for _, node := range def.Nodes {
		if node.ID == "" {
			errs = append(errs, ValidationError{
				ErrorType: "missing_node_id",
				Message:   "node missing id",
			})
			continue
		}
		if nodeIDs[node.ID] {
			errs = append(errs, ValidationError{
				NodeID:    node.ID,
				ErrorType: "duplicate_node_id",
				Message:   fmt.Sprintf("duplicate node id: %s", node.ID),
			})
			continue
		}
		nodeIDs[node.ID] = true

		if !ExecutableNodeTypes[node.Type] && !AnnotationNodeTypes[node.Type] {
			errs = append(errs, ValidationError{
				NodeID:    node.ID,
				NodeType:  node.Type,
				ErrorType: "invalid_node_type",
				Message:   fmt.Sprintf("non-executable node type: %s", node.Type),
			})
			continue
		}
		if AnnotationNodeTypes[node.Type] {
			continue
		}

		switch node.Type {
		case "start":
			startCount++
		case "end":
			endCount++
		case "llm":
			if _, ok := node.Data["user_prompt_template"]; !ok {
				errs = append(errs, ValidationError{
					NodeID:    node.ID,
					NodeType:  node.Type,
					ErrorType: "missing_field",
					FieldPath: "data.user_prompt_template",
					Message:   "LLM node missing user_prompt_template",
				})
			}
			if _, ok := node.Data["output_variable"]; !ok {
				errs = append(errs, ValidationError{
					NodeID:    node.ID,
					NodeType:  node.Type,
					ErrorType: "missing_field",
					FieldPath: "data.output_variable",
					Message:   "LLM node missing output_variable",
				})
			}
		case "http":
			if _, ok := node.Data["url"]; !ok {
				errs = append(errs, ValidationError{
					NodeID:    node.ID,
					NodeType:  node.Type,
					ErrorType: "missing_field",
					FieldPath: "data.url",
					Message:   "HTTP node missing url",
				})
			}
		case "knowledge_retrieval":
			if _, ok := node.Data["knowledge_id"]; !ok {
				errs = append(errs, ValidationError{
					NodeID:    node.ID,
					NodeType:  node.Type,
					ErrorType: "missing_field",
					FieldPath: "data.knowledge_id",
					Message:   "knowledge_retrieval node missing knowledge_id",
				})
			}
		}
	}

	if startCount == 0 {
		errs = append(errs, ValidationError{
			ErrorType: "missing_start_node",
			Message:   "definition has no start node",
		})
	}
	if startCount > 1 {
		errs = append(errs, ValidationError{
			ErrorType: "multiple_start_nodes",
			Message:   "definition has multiple start nodes",
		})
	}
	if endCount == 0 {
		errs = append(errs, ValidationError{
			ErrorType: "missing_end_node",
			Message:   "definition has no end node",
		})
	}

	return len(errs) == 0, errs
}

// TestRunWorkflow executes a workflow in test mode and returns node-level results.
func (uc *WorkflowUsecase) TestRunWorkflow(ctx context.Context, workflowID int64, inputJSON string, definition string) (int64, []*ent.NodeExecution, string, error) {
	// If definition not provided, get from workflow
	if definition == "" {
		workflow, err := uc.repo.FindByID(ctx, workflowID)
		if err != nil {
			return 0, nil, "", err
		}
		definition = workflow.DraftDefinition
	}

	// Validate definition
	if err := ValidateDefinition(definition); err != nil {
		return 0, nil, "", err
	}

	// Execute via engine (test mode uses version 0)
	runID, output, err := uc.engine.RunWorkflow(ctx, workflowID, 0, definition, inputJSON, "test", 0, 0)
	if err != nil {
		return runID, nil, "", err
	}

	nodeResults, err := uc.runRepo.ListNodeExecutions(ctx, runID)
	if err != nil {
		uc.log.Warnf("list node executions for run %d: %v", runID, err)
		nodeResults = []*ent.NodeExecution{}
	}
	return runID, nodeResults, output, nil
}

// DebugWorkflowNode executes a single node in isolation for debugging.
func (uc *WorkflowUsecase) DebugWorkflowNode(ctx context.Context, workflowID int64, nodeID string, inputJSON string, definition string) (string, string, int64, error) {
	// If definition not provided, get from workflow
	if definition == "" {
		workflow, err := uc.repo.FindByID(ctx, workflowID)
		if err != nil {
			return "", "", 0, err
		}
		definition = workflow.DraftDefinition
	}

	if uc.engine == nil {
		return nodeID, "", 0, errors.InternalServer("WORKFLOW", "workflow engine is not configured")
	}
	outputJSON, durationMs, err := uc.engine.DebugNode(ctx, definition, nodeID, inputJSON)
	return nodeID, outputJSON, durationMs, err
}

// CopyWorkflowInternal creates a copy of an existing workflow.
func (uc *WorkflowUsecase) CopyWorkflowInternal(ctx context.Context, workflowID int64, name string) (*ent.Workflow, error) {
	// Get original workflow
	original, err := uc.repo.FindByID(ctx, workflowID)
	if err != nil {
		return nil, err
	}

	// Create copy with new name
	copyName := name
	if copyName == "" {
		copyName = original.Name + " 副本"
	}

	now := time.Now()
	copy := &ent.Workflow{
		TenantID:         original.TenantID,
		Name:           copyName,
		Description:    original.Description,
		OwnerID:        original.OwnerID,
		DraftDefinition: original.DraftDefinition,
		CurrentVersion: 0,
		Status:         1, // draft
		FlowMode:       original.FlowMode,
		SchemaType:     original.SchemaType,
		CollaboratorMode: original.CollaboratorMode,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	return uc.repo.CreateWorkflow(ctx, copy)
}

// NodeTemplate represents a built-in workflow node template.
type NodeTemplate struct {
	ID           string
	Type         string
	Name         string
	Description  string
	IconURI      string
	SupportBatch bool
}

// GetNodeTemplates returns the list of built-in node templates.
func (uc *WorkflowUsecase) GetNodeTemplates(filterType string) []*NodeTemplate {
	templates := []*NodeTemplate{
		{ID: "start", Type: "start", Name: "Start", Description: "Workflow start node", IconURI: "icon-start", SupportBatch: false},
		{ID: "end", Type: "end", Name: "End", Description: "Workflow end node", IconURI: "icon-end", SupportBatch: false},
		{ID: "llm", Type: "llm", Name: "LLM", Description: "Large language model node", IconURI: "icon-llm", SupportBatch: false},
		{ID: "code", Type: "code", Name: "Code", Description: "Code execution node", IconURI: "icon-code", SupportBatch: false},
		{ID: "knowledge", Type: "knowledge", Name: "Knowledge", Description: "Knowledge base retrieval node", IconURI: "icon-knowledge", SupportBatch: false},
		{ID: "condition", Type: "condition", Name: "Condition", Description: "Conditional branching node", IconURI: "icon-condition", SupportBatch: false},
		{ID: "variable", Type: "variable", Name: "Variable", Description: "Variable assignment node", IconURI: "icon-variable", SupportBatch: false},
		{ID: "http_request", Type: "http_request", Name: "HTTP Request", Description: "HTTP request node", IconURI: "icon-http", SupportBatch: false},
	}

	if filterType == "" {
		return templates
	}

	filtered := make([]*NodeTemplate, 0)
	for _, t := range templates {
		if t.Type == filterType {
			filtered = append(filtered, t)
		}
	}
	return filtered
}

func (uc *WorkflowUsecase) GetWorkflowVersionInternal(ctx context.Context, workflowID int64, version int) (*ent.WorkflowVersion, error) {
	return uc.repo.FindVersionByWorkflowID(ctx, workflowID, version)
}

func (uc *WorkflowUsecase) GetWorkflowDetailInfoInternal(ctx context.Context, ids []int64) ([]*ent.Workflow, error) {
	if len(ids) == 0 {
		return []*ent.Workflow{}, nil
	}
	return uc.repo.FindByIDs(ctx, ids)
}

func (uc *WorkflowUsecase) ListWorkflowVersionsInternal(ctx context.Context, workflowID int64, opts ...ListOption) ([]*ent.WorkflowVersion, error) {
	return uc.repo.ListVersions(ctx, workflowID, opts...)
}

func (uc *WorkflowUsecase) CountWorkflowVersionsInternal(ctx context.Context, workflowID int64) (int, error) {
	return uc.repo.CountVersions(ctx, workflowID)
}

func (uc *WorkflowUsecase) GetWorkflowReferencesInternal(ctx context.Context, workflowID int64) ([]*WorkflowReference, error) {
	return uc.repo.GetReferences(ctx, workflowID)
}

func (uc *WorkflowUsecase) QueryWorkflowNodeTypesInternal(ctx context.Context, workflowID int64) ([]string, error) {
	return uc.repo.QueryNodeTypes(ctx, workflowID)
}

// Service layer methods

func (uc *WorkflowUsecase) CreateWorkflow(ctx context.Context, req *v1.CreateWorkflowRequest) (*v1.Workflow, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	w := &ent.Workflow{
		TenantID: actor.TenantID,
		OwnerID:  actor.UserID,
		Name:     req.Name,
		Status:   1, // draft
	}
	if req.Description != "" {
		w.Description = req.Description
	}
	if req.DraftDefinition != "" {
		w.DraftDefinition = req.DraftDefinition
	}
	if req.AppId > 0 {
		w.AppID = req.AppId
	}

	created, err := uc.repo.CreateWorkflow(ctx, w)
	if err != nil {
		return nil, err
	}

	return convertWorkflowToProto(created), nil
}

func (uc *WorkflowUsecase) GetWorkflow(ctx context.Context, req *v1.GetWorkflowRequest) (*v1.Workflow, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	w, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if w.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	return convertWorkflowToProto(w), nil
}

func (uc *WorkflowUsecase) SaveWorkflow(ctx context.Context, req *v1.SaveWorkflowRequest) (*v1.Workflow, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if existing.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	if req.DraftDefinition != "" {
		existing.DraftDefinition = req.DraftDefinition
	}
	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}

	updated, err := uc.repo.UpdateWorkflow(ctx, existing)
	if err != nil {
		return nil, err
	}

	return convertWorkflowToProto(updated), nil
}

func (uc *WorkflowUsecase) UpdateWorkflowMeta(ctx context.Context, req *v1.UpdateWorkflowMetaRequest) (*v1.Workflow, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if existing.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}

	updated, err := uc.repo.UpdateWorkflow(ctx, existing)
	if err != nil {
		return nil, err
	}

	return convertWorkflowToProto(updated), nil
}

func (uc *WorkflowUsecase) ListWorkflows(ctx context.Context, req *v1.ListWorkflowsRequest) (*v1.ListWorkflowsResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if req.Page < 1 {
		req.Page = 1
	}

	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("created_at", filtering.TypeTimestamp),
	)
	if err != nil {
		return nil, err
	}

	filter, err := filtering.ParseFilter(req, declarations)
	if err != nil {
		return nil, err
	}

	orderBy, err := ordering.ParseOrderBy(req)
	if err != nil {
		return nil, err
	}

	opts := []ListOption{
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}

	workflows, err := uc.repo.ListWorkflows(ctx, opts...)
	if err != nil {
		return nil, err
	}

	filtered := make([]*ent.Workflow, 0)
	for _, w := range workflows {
		if w.TenantID == actor.TenantID {
			filtered = append(filtered, w)
		}
	}

	total, err := uc.repo.CountWorkflows(ctx, ListOptions{})
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Workflow, 0, len(filtered))
	for _, w := range filtered {
		items = append(items, convertWorkflowToProto(w))
	}

	return &v1.ListWorkflowsResponse{Items: items, Total: int32(total)}, nil
}

func (uc *WorkflowUsecase) DeleteWorkflow(ctx context.Context, req *v1.DeleteWorkflowRequest) (*v1.Workflow, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	w, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if w.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	if err := uc.repo.DeleteWorkflow(ctx, req.Id); err != nil {
		return nil, err
	}

	w.Status = 4 // deleted
	return convertWorkflowToProto(w), nil
}

func (uc *WorkflowUsecase) PublishWorkflow(ctx context.Context, req *v1.PublishWorkflowRequest) (*v1.PublishWorkflowResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	w, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if w.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	version := w.CurrentVersion + 1
	definition := w.DraftDefinition
	changeLog := req.ChangeLog

	v, err := uc.PublishWorkflowInternal(ctx, req.Id, version, definition, changeLog, actor.UserID)
	if err != nil {
		return nil, err
	}

	return &v1.PublishWorkflowResponse{Version: convertWorkflowVersionToProto(v)}, nil
}

func (uc *WorkflowUsecase) RunWorkflow(ctx context.Context, req *v1.RunWorkflowRequest) (*v1.RunWorkflowResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	w, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if w.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	runID, outputJSON, err := uc.RunWorkflowInternal(ctx, req.Id, req.InputJson)
	if err != nil {
		return nil, err
	}

	return &v1.RunWorkflowResponse{
		RunId:      runID,
		OutputJson: outputJSON,
	}, nil
}

func (uc *WorkflowUsecase) CancelWorkflowRun(ctx context.Context, req *v1.CancelWorkflowRunRequest) (*emptypb.Empty, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	exec, err := uc.runRepo.FindExecutionByID(ctx, req.RunId)
	if err != nil {
		return nil, errors.NotFound("WORKFLOW_RUN", "run not found")
	}
	if exec.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	uc.engine.CancelRun(req.RunId)
	if err := uc.runRepo.CancelExecution(ctx, req.RunId); err != nil {
		return nil, errors.BadRequest("WORKFLOW_RUN", err.Error())
	}
	return &emptypb.Empty{}, nil
}

func (uc *WorkflowUsecase) GetRunTrace(ctx context.Context, req *v1.GetRunTraceRequest) (*v1.GetRunTraceResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	exec, err := uc.runRepo.FindExecutionByID(ctx, req.RunId)
	if err != nil {
		return nil, errors.NotFound("WORKFLOW_RUN", "run not found")
	}
	if exec.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	nodes, err := uc.runRepo.ListNodeExecutions(ctx, req.RunId)
	if err != nil {
		return nil, err
	}

	pbResults := make([]*v1.NodeExecutionResult, len(nodes))
	for i, n := range nodes {
		pbResults[i] = convertNodeExecutionResultToProto(n)
	}

	return &v1.GetRunTraceResponse{
		RunId:       exec.ID,
		WorkflowId:  exec.WorkflowID,
		Status:      exec.Status,
		InputJson:   exec.Input,
		OutputJson:  exec.Output,
		DurationMs:  exec.Duration,
		FailReason:  exec.FailReason,
		NodeResults: pbResults,
	}, nil
}

func (uc *WorkflowUsecase) ValidateWorkflowDefinition(ctx context.Context, req *v1.ValidateWorkflowDefinitionRequest) (*v1.ValidateWorkflowDefinitionResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	isValid, validationErrors := uc.ValidateDefinitionDetailed(ctx, req.WorkflowId, req.Definition)

	pbErrors := make([]*v1.ValidationError, len(validationErrors))
	for i, e := range validationErrors {
		pbErrors[i] = convertValidationErrorToProto(e)
	}

	return &v1.ValidateWorkflowDefinitionResponse{
		IsValid: isValid,
		Errors:  pbErrors,
	}, nil
}

func (uc *WorkflowUsecase) TestRunWorkflowForService(ctx context.Context, req *v1.TestRunWorkflowRequest) (*v1.TestRunWorkflowResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	w, err := uc.repo.FindByID(ctx, req.WorkflowId)
	if err != nil {
		return nil, err
	}

	if w.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	runID, nodeResults, outputJSON, err := uc.TestRunWorkflow(ctx, req.WorkflowId, req.InputJson, req.Definition)
	if err != nil {
		return nil, err
	}

	pbResults := make([]*v1.NodeExecutionResult, len(nodeResults))
	for i, r := range nodeResults {
		pbResults[i] = convertNodeExecutionResultToProto(r)
	}

	return &v1.TestRunWorkflowResponse{
		RunId:       runID,
		NodeResults: pbResults,
		OutputJson:  outputJSON,
	}, nil
}

func (uc *WorkflowUsecase) DebugWorkflowNodeForService(ctx context.Context, req *v1.DebugWorkflowNodeRequest) (*v1.DebugWorkflowNodeResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	w, err := uc.repo.FindByID(ctx, req.WorkflowId)
	if err != nil {
		return nil, err
	}

	if w.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	nodeID, outputJSON, durationMs, err := uc.DebugWorkflowNode(ctx, req.WorkflowId, req.NodeId, req.InputJson, req.Definition)
	if err != nil {
		return &v1.DebugWorkflowNodeResponse{
			NodeId:     nodeID,
			ErrorInfo:  err.Error(),
			DurationMs: durationMs,
		}, nil
	}

	return &v1.DebugWorkflowNodeResponse{
		NodeId:     nodeID,
		OutputJson: outputJSON,
		DurationMs: durationMs,
	}, nil
}

func (uc *WorkflowUsecase) CopyWorkflow(ctx context.Context, req *v1.CopyWorkflowRequest) (*v1.CopyWorkflowResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	w, err := uc.CopyWorkflowInternal(ctx, req.WorkflowId, req.Name)
	if err != nil {
		return nil, err
	}

	return &v1.CopyWorkflowResponse{Workflow: convertWorkflowToProto(w)}, nil
}

func (uc *WorkflowUsecase) NodeTemplateList(ctx context.Context, req *v1.NodeTemplateListRequest) (*v1.NodeTemplateListResponse, error) {
	filterType := ""
	if req.Type != nil {
		filterType = *req.Type
	}

	templates := uc.GetNodeTemplates(filterType)
	items := make([]*v1.NodeTemplate, len(templates))
	for i, t := range templates {
		items[i] = &v1.NodeTemplate{
			Id:            t.ID,
			Type:          t.Type,
			Name:          t.Name,
			Description:   t.Description,
			IconUri:       t.IconURI,
			SupportBatch: t.SupportBatch,
		}
	}

	return &v1.NodeTemplateListResponse{Templates: items}, nil
}

func (uc *WorkflowUsecase) GetWorkflowVersion(ctx context.Context, req *v1.GetWorkflowVersionRequest) (*v1.WorkflowVersion, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	w, err := uc.repo.FindByID(ctx, req.WorkflowId)
	if err != nil {
		return nil, err
	}

	if w.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	v, err := uc.GetWorkflowVersionInternal(ctx, req.WorkflowId, int(req.Version))
	if err != nil {
		return nil, err
	}

	return convertWorkflowVersionToProto(v), nil
}

func (uc *WorkflowUsecase) GetWorkflowDetailInfo(ctx context.Context, req *v1.GetWorkflowDetailInfoRequest) (*v1.GetWorkflowDetailInfoResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	workflows, err := uc.GetWorkflowDetailInfoInternal(ctx, req.WorkflowIds)
	if err != nil {
		return nil, err
	}

	filtered := make([]*ent.Workflow, 0)
	for _, w := range workflows {
		if w.TenantID == actor.TenantID {
			filtered = append(filtered, w)
		}
	}

	items := make([]*v1.Workflow, len(filtered))
	for i, w := range filtered {
		items[i] = convertWorkflowToProto(w)
	}

	return &v1.GetWorkflowDetailInfoResponse{Workflows: items}, nil
}

func (uc *WorkflowUsecase) ListWorkflowVersions(ctx context.Context, req *v1.ListWorkflowVersionsRequest) (*v1.ListWorkflowVersionsResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	w, err := uc.repo.FindByID(ctx, req.WorkflowId)
	if err != nil {
		return nil, err
	}

	if w.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	if req.Page < 1 {
		req.Page = 1
	}

	opts := []ListOption{
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}

	versions, err := uc.ListWorkflowVersionsInternal(ctx, req.WorkflowId, opts...)
	if err != nil {
		return nil, err
	}

	total, _ := uc.CountWorkflowVersionsInternal(ctx, req.WorkflowId)
	items := make([]*v1.WorkflowVersion, len(versions))
	for i, v := range versions {
		items[i] = convertWorkflowVersionToProto(v)
	}

	return &v1.ListWorkflowVersionsResponse{Items: items, Total: int32(total)}, nil
}

func (uc *WorkflowUsecase) GetWorkflowReferences(ctx context.Context, req *v1.GetWorkflowReferencesRequest) (*v1.GetWorkflowReferencesResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	w, err := uc.repo.FindByID(ctx, req.WorkflowId)
	if err != nil {
		return nil, err
	}

	if w.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	refs, err := uc.GetWorkflowReferencesInternal(ctx, req.WorkflowId)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.WorkflowReference, len(refs))
	for i, r := range refs {
		items[i] = &v1.WorkflowReference{
			RefType: r.RefType,
			RefId:   r.RefID,
			RefName: r.RefName,
		}
	}

	return &v1.GetWorkflowReferencesResponse{References: items}, nil
}

func (uc *WorkflowUsecase) QueryWorkflowNodeTypes(ctx context.Context, req *v1.QueryWorkflowNodeTypesRequest) (*v1.QueryWorkflowNodeTypesResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	w, err := uc.repo.FindByID(ctx, req.WorkflowId)
	if err != nil {
		return nil, err
	}

	if w.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	types, err := uc.QueryWorkflowNodeTypesInternal(ctx, req.WorkflowId)
	if err != nil {
		return nil, err
	}

	return &v1.QueryWorkflowNodeTypesResponse{NodeTypes: types}, nil
}

func (uc *WorkflowUsecase) NodePanelSearch(ctx context.Context, req *v1.NodePanelSearchRequest) (*v1.NodePanelSearchResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if req.Page < 1 {
		req.Page = 1
	}

	workflows, err := uc.repo.ListWorkflows(ctx,
		ListLimit(int(req.PageSize)),
		ListOffset(int((req.Page-1)*req.PageSize)),
	)
	if err != nil {
		return nil, err
	}

	resourceType := ""
	if req.ResourceType != nil {
		resourceType = *req.ResourceType
	}

	items := make([]*v1.NodePanelSearchResult, 0)
	for _, w := range workflows {
		if w.TenantID != actor.TenantID {
			continue
		}

		if resourceType != "" && resourceType != "workflow" {
			continue
		}
		if req.Keyword != "" && !strContains(w.Name, req.Keyword) && !strContains(w.Description, req.Keyword) {
			continue
		}
		items = append(items, &v1.NodePanelSearchResult{
			Id:           fmt.Sprintf("%d", w.ID),
			ResourceType: "workflow",
			Name:         w.Name,
			Description:  w.Description,
			IconUri:      "",
		})
	}

	return &v1.NodePanelSearchResponse{Items: items, Total: int32(len(items))}, nil
}

func strContains(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// Type conversion functions

func convertWorkflowToProto(m *ent.Workflow) *v1.Workflow {
	return &v1.Workflow{
		Id:              m.ID,
		TenantId:        m.TenantID,
		Name:            m.Name,
		Description:     m.Description,
		OwnerId:         m.OwnerID,
		AppId:           m.AppID,
		DraftDefinition: m.DraftDefinition,
		CurrentVersion:  int32(m.CurrentVersion),
		Status:          int32(m.Status),
		CreatedAt:       timestamppb.New(m.CreatedAt),
		UpdatedAt:       timestamppb.New(m.UpdatedAt),
	}
}

func convertWorkflowVersionToProto(m *ent.WorkflowVersion) *v1.WorkflowVersion {
	var versionNum int32
	if len(m.Version) > 1 && m.Version[0] == 'v' {
		fmt.Sscanf(m.Version[1:], "%d", &versionNum)
	}

	return &v1.WorkflowVersion{
		Id:          m.ID,
		WorkflowId:  m.WorkflowID,
		Version:     versionNum,
		Definition:  m.Canvas,
		ChangeLog:   m.VersionDescription,
	}
}

func convertValidationErrorToProto(e ValidationError) *v1.ValidationError {
	return &v1.ValidationError{
		NodeId:    e.NodeID,
		NodeType:  e.NodeType,
		ErrorType: e.ErrorType,
		Message:   e.Message,
		FieldPath: e.FieldPath,
	}
}

func convertNodeExecutionResultToProto(r *ent.NodeExecution) *v1.NodeExecutionResult {
	pb := &v1.NodeExecutionResult{
		NodeId:     r.NodeID,
		NodeType:   r.NodeType,
		NodeName:   r.NodeName,
		Status:     r.Status,
		InputJson:  r.Input,
		OutputJson: r.Output,
		ErrorInfo:  r.ErrorInfo,
		DurationMs: r.Duration,
	}
	if !r.CreatedAt.IsZero() {
		pb.StartedAt = timestamppb.New(r.CreatedAt)
	}
	if r.Duration > 0 && !r.CreatedAt.IsZero() {
		pb.EndedAt = timestamppb.New(r.CreatedAt.Add(time.Duration(r.Duration) * time.Millisecond))
	}
	return pb
}