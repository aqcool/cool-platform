package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	workflowgraph "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/nodes"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/go-kratos/kratos/v3/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"trpc.group/trpc-go/trpc-agent-go/session"
)

var (
	ErrWorkflowNotFound = errors.NotFound("WORKFLOW", "工作流不存在")

	ErrWorkflowNotRunnable = errors.BadRequest("WORKFLOW_NOT_RUNNABLE", "工作流不可运行")

	ErrRunNotFound = errors.NotFound("RUN", "运行记录不存在")

	ErrNodeExecutionNotFound = errors.NotFound("NODE_EXECUTION", "节点执行记录不存在")

	ErrWorkflowAlreadyRunning = errors.BadRequest("WORKFLOW", "工作流已在运行")

	// Workflow domain errors. Returned by *biz.WorkflowUsecase when wrapping
	// engine results into the public API contract. Phase 0.5 added the schema
	// / execution / cancel / timeout / interrupt variants so the biz layer
	// stops leaking infra/workflow/types codes upward.
	ErrWorkflowInvalidSchema = errors.BadRequest("WORKFLOW_SCHEMA", "工作流结构定义无效")

	ErrWorkflowCompileFailed = errors.BadRequest("WORKFLOW_COMPILE", "工作流编译失败")

	ErrWorkflowExecuteFailed = errors.InternalServer("WORKFLOW_EXECUTION", "工作流执行失败")

	ErrWorkflowNodeFailed = errors.InternalServer("WORKFLOW_NODE", "工作流节点执行失败")

	ErrWorkflowCanceled = errors.BadRequest("WORKFLOW_CANCELED", "工作流已被用户取消")

	ErrWorkflowTimeout = errors.GatewayTimeout("WORKFLOW_TIMEOUT", "工作流执行超时")

	ErrWorkflowInterruptNeeded = errors.BadRequest("WORKFLOW_INTERRUPT", "工作流需要用户交互")

	ErrWorkflowPluginAPI = errors.InternalServer("WORKFLOW_PLUGIN_API", "工作流插件 API 调用失败")

	ErrWorkflowCodeExecute = errors.InternalServer("WORKFLOW_CODE", "工作流代码节点执行失败")

	ErrWorkflowAuthRequired = errors.Unauthorized("WORKFLOW_AUTH", "工作流需要授权")
)

// ValidationError represents a validation error in workflow definition.
type ValidationError struct {
	NodeID    string
	NodeType  string
	ErrorType string
	Message   string
	FieldPath string
	Rule      string
}

// WorkflowRepo is a Workflow repo.
type WorkflowRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Workflow, error)
	ListWorkflows(ctx context.Context, opts ...querybiz.ListOption) ([]*ent.Workflow, int, error)
	CreateWorkflow(ctx context.Context, workflow *ent.Workflow) (*ent.Workflow, error)
	UpdateWorkflow(ctx context.Context, workflow *ent.Workflow) (*ent.Workflow, error)
	DeleteWorkflow(ctx context.Context, id int64) error
	FindByIDs(ctx context.Context, ids []int64) ([]*ent.Workflow, error)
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
	ListToolExecutions(ctx context.Context, runID int64) ([]*ent.ToolExecution, error)
	ListDatabaseQueryLogs(ctx context.Context, runID int64) ([]*ent.DatabaseQueryLog, error)
	CancelExecution(ctx context.Context, runID int64) error
	RequestPauseExecution(ctx context.Context, runID int64) error
	RecoverExpiredResumeExecution(ctx context.Context, runID int64, now time.Time, allowAutomaticCheckpoint bool) (bool, error)
	ClaimResumeExecution(ctx context.Context, runID int64, owner string, leaseUntil time.Time) error
}

// WorkflowUsecase is a Workflow usecase.
type WorkflowUsecase struct {
	repo      WorkflowRepo
	runRepo   WorkflowRunRepo
	engine    Engine
	sessionUC *biz.SessionUsecase
	log       *slog.Logger
}

// Engine is the workflow execution engine interface.
type Engine interface {
	RunWorkflow(ctx context.Context, workflowID int64, definition string, inputJSON string, triggerSource string, agentID int64) (int64, string, error)
	RunWorkflowWithContext(ctx context.Context, workflowID int64, definition string, inputJSON string, triggerSource string, agentID int64, runtime map[string]any) (int64, string, error)
	RunWorkflowStream(ctx context.Context, workflowID int64, definition string, inputJSON string, triggerSource string, agentID int64) (int64, *workflow.StreamReader, error)
	RunWorkflowStreamWithContext(ctx context.Context, workflowID int64, definition string, inputJSON string, triggerSource string, agentID int64, runtime map[string]any) (int64, *workflow.StreamReader, error)
	CancelRun(runID int64) bool
	PauseRun(runID int64) bool
	RuntimeOwner() string
	ResumeWorkflow(ctx context.Context, params workflow.ResumeParams) (int64, string, error)
}

// trpcDefinitionValidator is implemented by the production workflow engine.
// It intentionally stays optional so focused usecase tests can still use a
// nil/minimal execution engine while typed definitions receive the strongest
// validation available in production.
type trpcDefinitionValidator interface {
	ValidateTRPCDefinition(ctx context.Context, workflowID int64, definition string) error
}

// NewWorkflowUsecase new a Workflow usecase.
func NewWorkflowUsecase(repo WorkflowRepo, runRepo WorkflowRunRepo, engine Engine, sessionUC *biz.SessionUsecase, logger *slog.Logger) *WorkflowUsecase {
	return &WorkflowUsecase{repo: repo, runRepo: runRepo, engine: engine, sessionUC: sessionUC, log: logger}
}

func ensureWorkflowRunnable(w *ent.Workflow) error {
	if w == nil || w.Status != 1 {
		return ErrWorkflowNotRunnable
	}
	return nil
}

// ensureWorkflowRunOwnership 校验工作流运行记录的租户与操作者归属，非平台超管仅可操作本人发起的运行。
func ensureWorkflowRunOwnership(claims authn.Claims, exec *ent.WorkflowExecution) error {
	if exec == nil || exec.TenantID != claims.TenantID {
		return authz.ErrForbidden
	}
	if !claims.IsSuper && exec.OperatorID != claims.UserID {
		return authz.ErrForbidden
	}
	return nil
}

func (uc *WorkflowUsecase) validateDefinitionForWrite(ctx context.Context, workflowID int64, definition string) error {
	valid, validationErrors := uc.ValidateDefinitionDetailed(ctx, workflowID, definition)
	if valid {
		return nil
	}
	if len(validationErrors) == 0 {
		return errors.BadRequest("WORKFLOW", "工作流定义无效")
	}
	messages := make([]string, 0, len(validationErrors))
	for _, validationError := range validationErrors {
		message := validationError.Message
		location := validationError.FieldPath
		if validationError.NodeID != "" {
			if location != "" {
				location = validationError.NodeID + "." + location
			} else {
				location = validationError.NodeID
			}
		}
		if location != "" {
			message = location + ": " + message
		}
		if message != "" {
			messages = append(messages, message)
		}
	}
	if len(messages) == 0 {
		return errors.BadRequest("WORKFLOW", "工作流定义无效")
	}
	return errors.BadRequest("WORKFLOW", strings.Join(messages, "; "))
}

func (uc *WorkflowUsecase) RunWorkflowInternal(ctx context.Context, workflowID int64, inputJSON string) (int64, string, error) {
	current, err := uc.repo.FindByID(ctx, workflowID)
	if err != nil {
		return 0, "", err
	}
	if err := ensureWorkflowRunnable(current); err != nil {
		return 0, "", err
	}

	if err := uc.validateDefinitionForWrite(ctx, workflowID, current.Canvas); err != nil {
		return 0, "", err
	}

	runID, output, err := uc.engine.RunWorkflow(ctx, workflowID, current.Canvas, inputJSON, "api", 0)
	return runID, output, err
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
				Message:   fmt.Sprintf("工作流 %d 不存在", workflowID),
			})
			return false, errs
		}
		definition = workflow.Canvas
	}

	if definition == "" {
		errs = append(errs, ValidationError{
			ErrorType: "empty_definition",
			Message:   "工作流定义为空",
		})
		return false, errs
	}
	parsedGraph, graphErr := workflowgraph.Parse(definition)
	if graphErr != nil {
		errs = append(errs, ValidationError{
			ErrorType: "invalid_graph_contract",
			Message:   graphErr.Error(),
		})
		return false, errs
	}
	// Component field validation runs before graph compilation and runtime
	// validation so the frontend receives exact field paths and messages.
	return uc.validateComponentDefinition(ctx, workflowID, definition, parsedGraph)

}

func (uc *WorkflowUsecase) validateComponentDefinition(ctx context.Context, workflowID int64, definition string, graph *workflowgraph.Graph) (bool, []ValidationError) {
	registry := nodes.NewRegistry()
	var errs []ValidationError
	nodeIDs := make([]string, 0, len(graph.Nodes))
	for nodeID := range graph.Nodes {
		nodeIDs = append(nodeIDs, nodeID)
	}
	sort.Strings(nodeIDs)
	for _, nodeID := range nodeIDs {
		node := graph.Nodes[nodeID]
		for _, fieldErr := range registry.ValidateComponentTemplate(node.Type, node.Data) {
			errs = append(errs, ValidationError{
				NodeID:    nodeID,
				NodeType:  node.Type,
				ErrorType: "component_field",
				FieldPath: fieldErr.FieldPath,
				Message:   fieldErr.Message,
				Rule:      fieldErr.Rule,
			})
		}
	}
	if len(errs) > 0 {
		return false, errs
	}
	if _, err := workflowgraph.CompileAuthoringIR(graph); err != nil {
		return false, []ValidationError{{ErrorType: "invalid_typed_ir", Message: err.Error()}}
	}
	if plan := workflowgraph.AnalyzeTRPCGraphCompile(graph); !plan.Compilable {
		for _, reason := range plan.UnsupportedReasons {
			errs = append(errs, ValidationError{ErrorType: "runtime_incompatible", Message: reason})
		}
		return false, errs
	}
	if validator, ok := uc.engine.(trpcDefinitionValidator); ok {
		if err := validator.ValidateTRPCDefinition(ctx, workflowID, definition); err != nil {
			return false, []ValidationError{{ErrorType: "runtime_compile_failed", Message: err.Error()}}
		}
	}
	return true, nil
}

// TestRunWorkflow executes a workflow in test mode and returns node-level results.
func (uc *WorkflowUsecase) TestRunWorkflow(ctx context.Context, workflowID int64, inputJSON string, definition string) (int64, []*ent.NodeExecution, string, error) {
	// If definition not provided, get from workflow
	if definition == "" {
		workflow, err := uc.repo.FindByID(ctx, workflowID)
		if err != nil {
			return 0, nil, "", err
		}
		if err := ensureWorkflowRunnable(workflow); err != nil {
			return 0, nil, "", err
		}
		definition = workflow.Canvas
	}

	// Test runs must cross the same typed-IR and production GraphAgent compile
	// gate as saved/runnable workflows. Otherwise an unsupported topology is
	// only discovered after the test run has already started recording state.
	if valid, validationErrors := uc.ValidateDefinitionDetailed(ctx, workflowID, definition); !valid {
		if len(validationErrors) == 0 {
			return 0, nil, "", errors.BadRequest("WORKFLOW", "工作流定义无效")
		}
		return 0, nil, "", errors.BadRequest("WORKFLOW", validationErrors[0].Message)
	}

	// Execute the provided definition directly.
	runID, output, err := uc.engine.RunWorkflow(ctx, workflowID, definition, inputJSON, "test", 0)
	if err != nil {
		return runID, nil, "", err
	}

	nodeResults, err := uc.runRepo.ListNodeExecutions(ctx, runID)
	if err != nil {
		uc.log.Warn(fmt.Sprintf("list node executions for run %d: %v", runID, err))
		nodeResults = []*ent.NodeExecution{}
	}
	return runID, nodeResults, output, nil
}

func (uc *WorkflowUsecase) GetWorkflowDetailInfoInternal(ctx context.Context, ids []int64) ([]*ent.Workflow, error) {
	if len(ids) == 0 {
		return []*ent.Workflow{}, nil
	}
	return uc.repo.FindByIDs(ctx, ids)
}

func (uc *WorkflowUsecase) GetWorkflowReferencesInternal(ctx context.Context, workflowID int64) ([]*WorkflowReference, error) {
	return uc.repo.GetReferences(ctx, workflowID)
}

func (uc *WorkflowUsecase) QueryWorkflowNodeTypesInternal(ctx context.Context, workflowID int64) ([]string, error) {
	return uc.repo.QueryNodeTypes(ctx, workflowID)
}

// Service layer methods

func (uc *WorkflowUsecase) CreateWorkflow(ctx context.Context, req *v1.CreateWorkflowRequest) (*v1.Workflow, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID
	tenantID := claims.TenantID
	if req.Definition != "" {
		if err := uc.validateDefinitionForWrite(ctx, 0, req.Definition); err != nil {
			return nil, err
		}
	}

	w := &ent.Workflow{
		TenantID:  tenantID,
		OwnerID:   userID,
		CreatorID: userID,
		UpdaterID: userID,
		Name:      req.Name,
		Status:    1,
	}
	if req.Description != "" {
		w.Description = req.Description
	}
	if req.Definition != "" {
		w.Canvas = req.Definition
	}
	w.IconURI = req.IconUri

	created, err := uc.repo.CreateWorkflow(ctx, w)
	if err != nil {
		return nil, err
	}

	return convertWorkflowToProto(created), nil
}

func (uc *WorkflowUsecase) GetWorkflow(ctx context.Context, req *v1.GetWorkflowRequest) (*v1.Workflow, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	w, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if w.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}

	return convertWorkflowToProto(w), nil
}

func (uc *WorkflowUsecase) SaveWorkflow(ctx context.Context, req *v1.SaveWorkflowRequest) (*v1.Workflow, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if existing.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}

	if req.Definition != "" {
		if err := uc.validateDefinitionForWrite(ctx, req.Id, req.Definition); err != nil {
			return nil, err
		}
		existing.Canvas = req.Definition
	}
	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.IconUri != nil {
		existing.IconURI = *req.IconUri
	}

	updated, err := uc.repo.UpdateWorkflow(ctx, existing)
	if err != nil {
		return nil, err
	}

	return convertWorkflowToProto(updated), nil
}

func (uc *WorkflowUsecase) UpdateWorkflowMeta(ctx context.Context, req *v1.UpdateWorkflowMetaRequest) (*v1.Workflow, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if existing.TenantID != tenantID {
		return nil, authz.ErrForbidden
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
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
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

	opts := []querybiz.ListOption{
		querybiz.ListFilter(filter),
		querybiz.ListOrderBy(orderBy),
		querybiz.ListOffset(int((req.Page - 1) * req.PageSize)),
		querybiz.ListLimit(int(req.PageSize)),
	}

	workflows, total, err := uc.repo.ListWorkflows(ctx, opts...)
	if err != nil {
		return nil, err
	}

	filtered := make([]*ent.Workflow, 0)
	for _, w := range workflows {
		if w.TenantID == tenantID {
			filtered = append(filtered, w)
		}
	}

	items := make([]*v1.Workflow, 0, len(filtered))
	for _, w := range filtered {
		items = append(items, convertWorkflowToProto(w))
	}

	return &v1.ListWorkflowsResponse{Items: items, Total: int32(total)}, nil
}

func (uc *WorkflowUsecase) DeleteWorkflow(ctx context.Context, req *v1.DeleteWorkflowRequest) (*v1.Workflow, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	w, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if w.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}

	if err := uc.repo.DeleteWorkflow(ctx, req.Id); err != nil {
		return nil, err
	}

	w.Status = 3 // deleted
	return convertWorkflowToProto(w), nil
}

func (uc *WorkflowUsecase) RunWorkflow(ctx context.Context, req *v1.RunWorkflowRequest) (*v1.RunWorkflowResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	w, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if w.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}
	if err := ensureWorkflowRunnable(w); err != nil {
		return nil, err
	}

	sessionID := strings.TrimSpace(req.GetSessionId())
	runtime := map[string]any{}
	if sessionID != "" {
		if uc.sessionUC == nil {
			return nil, errors.BadRequest("SESSION", "会话运行环境未配置")
		}
		sess, err := uc.sessionUC.EnsureSession(ctx, sessionID, session.StateMap{
			"workflow_id": []byte(fmt.Sprintf("%d", req.GetId())),
		})
		if err != nil {
			return nil, err
		}
		sessionID = sess.ID
		runtime["session_id"] = sessionID
		runtime["trpc_session_id"] = sessionID
		runtime["trpc_session_app_name"] = sess.AppName
		runtime["trpc_session_user_id"] = sess.UserID
		if err := uc.sessionUC.AppendTextEvent(ctx, sessionID, "user", req.GetInputJson()); err != nil {
			return nil, err
		}
	}

	var runID int64
	var outputJSON string
	if sessionID == "" {
		runID, outputJSON, err = uc.RunWorkflowInternal(ctx, req.Id, req.InputJson)
	} else {
		if err := uc.validateDefinitionForWrite(ctx, req.Id, w.Canvas); err != nil {
			return nil, err
		}
		runID, outputJSON, err = uc.engine.RunWorkflowWithContext(ctx, req.Id, w.Canvas, req.GetInputJson(), "api", 0, runtime)
	}
	if err != nil {
		if workflow.IsInterrupted(err) {
			return &v1.RunWorkflowResponse{
				RunId:     runID,
				SessionId: sessionID,
				Status:    v1.WorkflowExeStatus_WORKFLOW_EXE_STATUS_INTERRUPTED,
			}, nil
		}
		return nil, err
	}
	if sessionID != "" {
		if err := uc.sessionUC.AppendTextEventWithMetadata(ctx, sessionID, "assistant", outputJSON, map[string]any{
			"run_id":      runID,
			"workflow_id": req.GetId(),
			"runtime":     "workflow",
		}); err != nil {
			return nil, err
		}
	}

	return &v1.RunWorkflowResponse{
		RunId:      runID,
		OutputJson: outputJSON,
		SessionId:  sessionID,
		Status:     v1.WorkflowExeStatus_WORKFLOW_EXE_STATUS_SUCCESS,
	}, nil
}

func (uc *WorkflowUsecase) CancelWorkflowRun(ctx context.Context, req *v1.CancelWorkflowRunRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	exec, err := uc.runRepo.FindExecutionByID(ctx, req.RunId)
	if err != nil {
		return nil, errors.NotFound("WORKFLOW_RUN", "工作流运行记录不存在")
	}
	if err := ensureWorkflowRunOwnership(claims, exec); err != nil {
		return nil, err
	}

	uc.engine.CancelRun(req.RunId)
	if err := uc.runRepo.CancelExecution(ctx, req.RunId); err != nil {
		return nil, errors.BadRequest("WORKFLOW_RUN", "取消工作流运行失败")
	}
	return &emptypb.Empty{}, nil
}

func (uc *WorkflowUsecase) PauseWorkflowRun(ctx context.Context, req *v1.PauseWorkflowRunRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	exec, err := uc.runRepo.FindExecutionByID(ctx, req.GetRunId())
	if err != nil {
		return nil, errors.NotFound("WORKFLOW_RUN", "工作流运行记录不存在")
	}
	if err := ensureWorkflowRunOwnership(claims, exec); err != nil {
		return nil, err
	}
	if exec.Status != int32(v1.WorkflowExeStatus_WORKFLOW_EXE_STATUS_RUNNING) {
		return nil, errors.BadRequest("WORKFLOW_RUN", "只有正在运行的工作流才能暂停")
	}
	if exec.RuntimeEngine != "trpc_graph" {
		return nil, errors.BadRequest("WORKFLOW_RUN", "只有类型化 TRPC 图工作流支持暂停")
	}
	if err := uc.runRepo.RequestPauseExecution(ctx, req.GetRunId()); err != nil {
		return nil, errors.BadRequest("WORKFLOW_RUN", "暂停工作流运行失败")
	}
	// Best-effort local/Redis notification. The durable control_action written
	// above is authoritative and will also be observed by the owner's lease
	// heartbeat if the notification is lost.
	uc.engine.PauseRun(req.GetRunId())
	return &emptypb.Empty{}, nil
}

func (uc *WorkflowUsecase) ResumeWorkflowRun(ctx context.Context, req *v1.ResumeWorkflowRunRequest) (*v1.ResumeWorkflowRunResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	exec, err := uc.runRepo.FindExecutionByID(ctx, req.GetRunId())
	if err != nil {
		return nil, errors.NotFound("WORKFLOW_RUN", "工作流运行记录不存在")
	}
	if err := ensureWorkflowRunOwnership(claims, exec); err != nil {
		return nil, err
	}
	recoveredAutomaticCheckpoint := false
	if exec.Status == int32(v1.WorkflowExeStatus_WORKFLOW_EXE_STATUS_RUNNING) {
		allowAutomaticCheckpoint := false
		if plan, analyzeErr := workflow.AnalyzeTRPCDefinitionSnapshot(exec.DefinitionSnapshot); analyzeErr == nil {
			allowAutomaticCheckpoint = plan.Compilable && plan.CrashRecovery == workflowgraph.CrashRecoveryAutomatic
		}
		recovered, recoverErr := uc.runRepo.RecoverExpiredResumeExecution(
			ctx,
			req.GetRunId(),
			time.Now(),
			allowAutomaticCheckpoint,
		)
		if recoverErr != nil {
			return nil, errors.InternalServer("WORKFLOW_RUN", "恢复工作流运行状态失败")
		}
		if recovered {
			recoveredAutomaticCheckpoint = allowAutomaticCheckpoint
			exec, err = uc.runRepo.FindExecutionByID(ctx, req.GetRunId())
			if err != nil {
				return nil, errors.NotFound("WORKFLOW_RUN", "工作流运行记录不存在")
			}
		}
	}
	if exec.Status != int32(v1.WorkflowExeStatus_WORKFLOW_EXE_STATUS_INTERRUPTED) {
		if strings.TrimSpace(exec.FailReason) != "" {
			return nil, errors.BadRequest("WORKFLOW_RUN", exec.FailReason)
		}
		return nil, errors.BadRequest("WORKFLOW_RUN", "工作流运行未处于中断状态")
	}
	if exec.RuntimeEngine != "trpc_graph" || strings.TrimSpace(exec.DefinitionSnapshot) == "" {
		return nil, errors.BadRequest("WORKFLOW_RUN", "工作流运行缺少可恢复的 TRPC 定义快照")
	}
	if exec.CheckpointLineageID == "" || exec.CheckpointNamespace == "" || exec.CurrentCheckpointID == "" {
		return nil, errors.BadRequest("WORKFLOW_RUN", "工作流运行缺少可恢复的检查点")
	}

	snapshotInfo, snapshotErr := workflow.InspectTRPCDefinitionSnapshot(exec.DefinitionSnapshot)
	if snapshotErr != nil {
		return nil, errors.BadRequest("WORKFLOW_RUN", "工作流定义快照无效")
	}
	parsed, parseErr := workflowgraph.Parse(snapshotInfo.RootDefinition)
	if parseErr != nil {
		return nil, errors.BadRequest("WORKFLOW_RUN", "工作流定义快照无效")
	}
	_, compileErr := workflowgraph.CompileAuthoringIR(parsed)
	if compileErr != nil || snapshotInfo.DefinitionHash != exec.DefinitionHash || snapshotInfo.DefinitionHash != exec.CheckpointNamespace {
		return nil, errors.BadRequest("WORKFLOW_RUN", "工作流定义快照与检查点不匹配")
	}
	snapshotPlan, snapshotPlanErr := workflow.AnalyzeTRPCDefinitionSnapshot(exec.DefinitionSnapshot)
	if snapshotPlanErr != nil {
		return nil, errors.BadRequest("WORKFLOW_RUN", "工作流定义快照无法恢复")
	}
	resumeValue, parseErr := parseResumeJSON(req.GetResumeJson())
	if parseErr != nil {
		return nil, errors.BadRequest("WORKFLOW_RUN", parseErr.Error())
	}
	resumeMap, parseErr := parseResumeMapJSON(req.GetResumeValuesJson())
	if parseErr != nil {
		return nil, errors.BadRequest("WORKFLOW_RUN", parseErr.Error())
	}
	confirmSideEffectReplay := false
	if resumeMap != nil {
		confirmSideEffectReplay, _ = resumeMap["confirm_side_effect_replay"].(bool)
		delete(resumeMap, "confirm_side_effect_replay")
	}
	if snapshotPlan.CrashRecovery == workflowgraph.CrashRecoveryReconcile && !confirmSideEffectReplay {
		return nil, errors.BadRequest("WORKFLOW_RUN", "工作流包含外部副作用，必须设置 resume_values_json.confirm_side_effect_replay=true")
	}
	runtime := map[string]any{}
	if strings.TrimSpace(exec.RuntimeContext) != "" {
		if err := json.Unmarshal([]byte(exec.RuntimeContext), &runtime); err != nil {
			return nil, errors.BadRequest("WORKFLOW_RUN", "已存储的工作流运行上下文无效")
		}
	}
	if err := uc.runRepo.ClaimResumeExecution(
		ctx,
		req.GetRunId(),
		uc.engine.RuntimeOwner(),
		time.Now().Add(30*time.Second),
	); err != nil {
		return nil, errors.BadRequest("WORKFLOW_RUN", "获取工作流恢复执行权失败")
	}
	agentID := int64(0)
	if exec.AgentID != nil {
		agentID = *exec.AgentID
	}
	runID, output, runErr := uc.engine.ResumeWorkflow(ctx, workflow.ResumeParams{
		RunID:                    exec.ID,
		WorkflowID:               exec.WorkflowID,
		Definition:               exec.DefinitionSnapshot,
		InputJSON:                exec.Input,
		AgentID:                  agentID,
		Runtime:                  runtime,
		LineageID:                exec.CheckpointLineageID,
		CheckpointNamespace:      exec.CheckpointNamespace,
		CheckpointID:             exec.CurrentCheckpointID,
		ResumeValue:              resumeValue,
		ResumeMap:                resumeMap,
		AllowAutomaticCheckpoint: recoveredAutomaticCheckpoint,
		AllowSideEffectReplay:    confirmSideEffectReplay,
	})
	if runErr != nil {
		if workflow.IsInterrupted(runErr) {
			return &v1.ResumeWorkflowRunResponse{
				RunId:  runID,
				Status: v1.WorkflowExeStatus_WORKFLOW_EXE_STATUS_INTERRUPTED,
			}, nil
		}
		return nil, runErr
	}
	if sessionID, _ := runtime["session_id"].(string); strings.TrimSpace(sessionID) != "" && uc.sessionUC != nil {
		if err := uc.sessionUC.AppendTextEventWithMetadata(ctx, sessionID, "assistant", output, map[string]any{
			"run_id":      runID,
			"workflow_id": exec.WorkflowID,
			"runtime":     "workflow",
			"resumed":     true,
		}); err != nil {
			return nil, err
		}
	}
	return &v1.ResumeWorkflowRunResponse{
		RunId:      runID,
		OutputJson: output,
		Status:     v1.WorkflowExeStatus_WORKFLOW_EXE_STATUS_SUCCESS,
	}, nil
}

func parseResumeJSON(raw string) (any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var value any
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return nil, fmt.Errorf("resume_json 必须是有效的 JSON")
	}
	return value, nil
}

func parseResumeMapJSON(raw string) (map[string]any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var values map[string]any
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return nil, fmt.Errorf("resume_values_json 必须是 JSON 对象")
	}
	return values, nil
}

func (uc *WorkflowUsecase) GetRunTrace(ctx context.Context, req *v1.GetRunTraceRequest) (*v1.GetRunTraceResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	exec, err := uc.runRepo.FindExecutionByID(ctx, req.RunId)
	if err != nil {
		return nil, errors.NotFound("WORKFLOW_RUN", "工作流运行记录不存在")
	}
	if err := ensureWorkflowRunOwnership(claims, exec); err != nil {
		return nil, err
	}

	nodes, err := uc.runRepo.ListNodeExecutions(ctx, req.RunId)
	if err != nil {
		return nil, err
	}
	tools, err := uc.runRepo.ListToolExecutions(ctx, req.RunId)
	if err != nil {
		return nil, err
	}
	databaseLogs, err := uc.runRepo.ListDatabaseQueryLogs(ctx, req.RunId)
	if err != nil {
		return nil, err
	}

	pbResults := make([]*v1.NodeExecutionResult, len(nodes))
	for i, n := range nodes {
		pbResults[i] = convertNodeExecutionResultToProto(n)
	}
	toolResults := make([]*v1.ToolExecutionResult, len(tools))
	for i, t := range tools {
		toolResults[i] = ConvertToolExecutionResultToProto(t)
	}
	databaseResults := make([]*v1.DatabaseQueryResult, len(databaseLogs))
	for i, d := range databaseLogs {
		databaseResults[i] = ConvertDatabaseQueryResultToProto(d)
	}

	return &v1.GetRunTraceResponse{
		RunId:           exec.ID,
		WorkflowId:      exec.WorkflowID,
		Status:          exec.Status,
		InputJson:       exec.Input,
		OutputJson:      exec.Output,
		DurationMs:      exec.Duration,
		FailReason:      exec.FailReason,
		NodeResults:     pbResults,
		ToolResults:     toolResults,
		DatabaseResults: databaseResults,
	}, nil
}

func (uc *WorkflowUsecase) ValidateWorkflowDefinition(ctx context.Context, req *v1.ValidateWorkflowDefinitionRequest) (*v1.ValidateWorkflowDefinitionResponse, error) {
	_, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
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
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	w, err := uc.repo.FindByID(ctx, req.WorkflowId)
	if err != nil {
		return nil, err
	}

	if w.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}
	if err := ensureWorkflowRunnable(w); err != nil {
		return nil, err
	}

	runID, nodeResults, outputJSON, err := uc.TestRunWorkflow(ctx, req.WorkflowId, req.InputJson, req.Definition)
	if err != nil {
		if runID == 0 {
			return nil, err
		}
		nodeResults, listErr := uc.runRepo.ListNodeExecutions(ctx, runID)
		if listErr != nil {
			uc.log.Warn(fmt.Sprintf("list node executions for failed test run %d: %v", runID, listErr))
			nodeResults = []*ent.NodeExecution{}
		}
		pbResults := make([]*v1.NodeExecutionResult, len(nodeResults))
		for i, r := range nodeResults {
			pbResults[i] = convertNodeExecutionResultToProto(r)
		}
		return &v1.TestRunWorkflowResponse{
			RunId:        runID,
			NodeResults:  pbResults,
			OutputJson:   outputJSON,
			ErrorMessage: err.Error(),
		}, nil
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

func (uc *WorkflowUsecase) GetWorkflowDetailInfo(ctx context.Context, req *v1.GetWorkflowDetailInfoRequest) (*v1.GetWorkflowDetailInfoResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	workflows, err := uc.GetWorkflowDetailInfoInternal(ctx, req.WorkflowIds)
	if err != nil {
		return nil, err
	}

	filtered := make([]*ent.Workflow, 0)
	for _, w := range workflows {
		if w.TenantID == tenantID {
			filtered = append(filtered, w)
		}
	}

	items := make([]*v1.Workflow, len(filtered))
	for i, w := range filtered {
		items[i] = convertWorkflowToProto(w)
	}

	return &v1.GetWorkflowDetailInfoResponse{Workflows: items}, nil
}

func (uc *WorkflowUsecase) GetWorkflowReferences(ctx context.Context, req *v1.GetWorkflowReferencesRequest) (*v1.GetWorkflowReferencesResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	w, err := uc.repo.FindByID(ctx, req.WorkflowId)
	if err != nil {
		return nil, err
	}

	if w.TenantID != tenantID {
		return nil, authz.ErrForbidden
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
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	w, err := uc.repo.FindByID(ctx, req.WorkflowId)
	if err != nil {
		return nil, err
	}

	if w.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}

	types, err := uc.QueryWorkflowNodeTypesInternal(ctx, req.WorkflowId)
	if err != nil {
		return nil, err
	}

	return &v1.QueryWorkflowNodeTypesResponse{NodeTypes: types}, nil
}

// ListWorkflowComponents exposes the complete Component contract used by the
// visual editor, validator and GraphAgent compiler.
func (uc *WorkflowUsecase) ListWorkflowComponents(ctx context.Context, req *v1.ListWorkflowComponentsRequest) (*v1.ListWorkflowComponentsResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	filterType := ""
	if req != nil && req.Type != nil {
		filterType = strings.TrimSpace(*req.Type)
	}
	definitions := nodes.NewRegistry().Components()
	components := make([]*v1.WorkflowComponent, 0, len(definitions))
	for _, definition := range definitions {
		if filterType != "" && definition.Type != filterType {
			continue
		}
		component := &v1.WorkflowComponent{
			Type:        definition.Type,
			DisplayName: definition.DisplayName,
			Description: definition.Description,
			Category:    definition.Category,
			Icon:        definition.Icon,
			Executable:  definition.Executable,
		}
		for _, input := range definition.Inputs {
			defaultJSON := ""
			if input.DefaultValue != nil {
				encoded, err := json.Marshal(input.DefaultValue)
				if err != nil {
					return nil, errors.InternalServer("WORKFLOW_COMPONENT", "组件默认值无效")
				}
				defaultJSON = string(encoded)
			}
			component.Inputs = append(component.Inputs, &v1.WorkflowComponentInput{
				Name:            input.Name,
				DisplayName:     input.DisplayName,
				DataType:        input.DataType,
				Control:         input.Control,
				DefaultJson:     defaultJSON,
				Options:         append([]string(nil), input.Options...),
				Required:        input.Required,
				Advanced:        input.Advanced,
				AllowConnection: input.AllowConnection,
				Multiple:        input.Multiple,
				Info:            input.Info,
				ValidationTag:   input.ValidationTag,
			})
		}
		for _, output := range definition.Outputs {
			component.Outputs = append(component.Outputs, &v1.WorkflowComponentOutput{
				Name:         output.Name,
				DisplayName:  output.DisplayName,
				DataType:     output.DataType,
				GroupOutputs: output.GroupOutputs,
			})
		}
		components = append(components, component)
	}
	return &v1.ListWorkflowComponentsResponse{Components: components}, nil
}

func (uc *WorkflowUsecase) NodePanelSearch(ctx context.Context, req *v1.NodePanelSearchRequest) (*v1.NodePanelSearchResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	if req.Page < 1 {
		req.Page = 1
	}

	workflows, _, err := uc.repo.ListWorkflows(ctx,
		querybiz.ListLimit(int(req.PageSize)),
		querybiz.ListOffset(int((req.Page-1)*req.PageSize)),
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
		if w.TenantID != tenantID {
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
		Id:          m.ID,
		TenantId:    m.TenantID,
		Name:        m.Name,
		Description: m.Description,
		OwnerId:     m.OwnerID,
		Definition:  m.Canvas,
		Status:      int32(m.Status),
		IconUri:     m.IconURI,
		CreatedAt:   timestamppb.New(m.CreatedAt),
		UpdatedAt:   timestamppb.New(m.UpdatedAt),
	}
}

func convertValidationErrorToProto(e ValidationError) *v1.ValidationError {
	return &v1.ValidationError{
		NodeId:    e.NodeID,
		NodeType:  e.NodeType,
		ErrorType: e.ErrorType,
		Message:   e.Message,
		FieldPath: e.FieldPath,
		Rule:      e.Rule,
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

func ConvertToolExecutionResultToProto(r *ent.ToolExecution) *v1.ToolExecutionResult {
	pb := &v1.ToolExecutionResult{
		Id:           r.ID,
		ToolId:       r.ToolID,
		PluginId:     r.PluginID,
		ToolName:     r.ToolName,
		RequestJson:  r.RequestJSON,
		ResponseJson: r.ResponseJSON,
		Status:       int32(r.Status),
		ErrorCode:    r.ErrorCode,
		ErrorMessage: r.ErrorMessage,
		DurationMs:   r.DurationMs,
	}
	if r.AgentID != nil {
		pb.AgentId = *r.AgentID
	}
	if r.WorkflowID != nil {
		pb.WorkflowId = *r.WorkflowID
	}
	if r.ExecutionID != nil {
		pb.ExecutionId = *r.ExecutionID
	}
	if !r.CreatedAt.IsZero() {
		pb.StartedAt = timestamppb.New(r.CreatedAt)
	}
	if r.DurationMs > 0 && !r.CreatedAt.IsZero() {
		pb.EndedAt = timestamppb.New(r.CreatedAt.Add(time.Duration(r.DurationMs) * time.Millisecond))
	}
	return pb
}

func ConvertDatabaseQueryResultToProto(r *ent.DatabaseQueryLog) *v1.DatabaseQueryResult {
	pb := &v1.DatabaseQueryResult{
		Id:           r.ID,
		SourceId:     r.SourceID,
		TableId:      r.TableID,
		Operation:    r.Operation,
		Query:        r.Query,
		InputJson:    r.InputJSON,
		OutputJson:   r.OutputJSON,
		Status:       int32(r.Status),
		ErrorCode:    r.ErrorCode,
		ErrorMessage: r.ErrorMessage,
		DurationMs:   r.DurationMs,
	}
	if r.AgentID != nil {
		pb.AgentId = *r.AgentID
	}
	if r.WorkflowID != nil {
		pb.WorkflowId = *r.WorkflowID
	}
	if r.ExecutionID != nil {
		pb.ExecutionId = *r.ExecutionID
	}
	if !r.CreatedAt.IsZero() {
		pb.StartedAt = timestamppb.New(r.CreatedAt)
	}
	if r.DurationMs > 0 && !r.CreatedAt.IsZero() {
		pb.EndedAt = timestamppb.New(r.CreatedAt.Add(time.Duration(r.DurationMs) * time.Millisecond))
	}
	return pb
}
