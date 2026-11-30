package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
)

// WorkflowService is the workflow service.
type WorkflowService struct {
	v1.UnimplementedWorkflowServiceServer

	uc  *biz.WorkflowUsecase
	log *log.Helper
}

// NewWorkflowService new a WorkflowService.
func NewWorkflowService(uc *biz.WorkflowUsecase, logger log.Logger) *WorkflowService {
	return &WorkflowService{uc: uc, log: log.NewHelper(logger)}
}

func (s *WorkflowService) CreateWorkflow(ctx context.Context, req *v1.CreateWorkflowRequest) (*v1.Workflow, error) {
	return s.uc.CreateWorkflow(ctx, req)
}

func (s *WorkflowService) GetWorkflow(ctx context.Context, req *v1.GetWorkflowRequest) (*v1.Workflow, error) {
	return s.uc.GetWorkflow(ctx, req)
}

func (s *WorkflowService) SaveWorkflow(ctx context.Context, req *v1.SaveWorkflowRequest) (*v1.Workflow, error) {
	return s.uc.SaveWorkflow(ctx, req)
}

func (s *WorkflowService) UpdateWorkflowMeta(ctx context.Context, req *v1.UpdateWorkflowMetaRequest) (*v1.Workflow, error) {
	return s.uc.UpdateWorkflowMeta(ctx, req)
}

func (s *WorkflowService) ListWorkflows(ctx context.Context, req *v1.ListWorkflowsRequest) (*v1.ListWorkflowsResponse, error) {
	return s.uc.ListWorkflows(ctx, req)
}

func (s *WorkflowService) DeleteWorkflow(ctx context.Context, req *v1.DeleteWorkflowRequest) (*v1.Workflow, error) {
	return s.uc.DeleteWorkflow(ctx, req)
}

func (s *WorkflowService) PublishWorkflow(ctx context.Context, req *v1.PublishWorkflowRequest) (*v1.PublishWorkflowResponse, error) {
	return s.uc.PublishWorkflow(ctx, req)
}

func (s *WorkflowService) RunWorkflow(ctx context.Context, req *v1.RunWorkflowRequest) (*v1.RunWorkflowResponse, error) {
	return s.uc.RunWorkflow(ctx, req)
}

func (s *WorkflowService) CancelWorkflowRun(ctx context.Context, req *v1.CancelWorkflowRunRequest) (*emptypb.Empty, error) {
	return s.uc.CancelWorkflowRun(ctx, req)
}

func (s *WorkflowService) GetRunTrace(ctx context.Context, req *v1.GetRunTraceRequest) (*v1.GetRunTraceResponse, error) {
	return s.uc.GetRunTrace(ctx, req)
}

func (s *WorkflowService) ValidateWorkflowDefinition(ctx context.Context, req *v1.ValidateWorkflowDefinitionRequest) (*v1.ValidateWorkflowDefinitionResponse, error) {
	return s.uc.ValidateWorkflowDefinition(ctx, req)
}

func (s *WorkflowService) TestRunWorkflow(ctx context.Context, req *v1.TestRunWorkflowRequest) (*v1.TestRunWorkflowResponse, error) {
	return s.uc.TestRunWorkflowForService(ctx, req)
}

func (s *WorkflowService) DebugWorkflowNode(ctx context.Context, req *v1.DebugWorkflowNodeRequest) (*v1.DebugWorkflowNodeResponse, error) {
	return s.uc.DebugWorkflowNodeForService(ctx, req)
}

func (s *WorkflowService) CopyWorkflow(ctx context.Context, req *v1.CopyWorkflowRequest) (*v1.CopyWorkflowResponse, error) {
	return s.uc.CopyWorkflow(ctx, req)
}

func (s *WorkflowService) NodeTemplateList(ctx context.Context, req *v1.NodeTemplateListRequest) (*v1.NodeTemplateListResponse, error) {
	return s.uc.NodeTemplateList(ctx, req)
}

func (s *WorkflowService) GetWorkflowVersion(ctx context.Context, req *v1.GetWorkflowVersionRequest) (*v1.WorkflowVersion, error) {
	return s.uc.GetWorkflowVersion(ctx, req)
}

func (s *WorkflowService) GetWorkflowDetailInfo(ctx context.Context, req *v1.GetWorkflowDetailInfoRequest) (*v1.GetWorkflowDetailInfoResponse, error) {
	return s.uc.GetWorkflowDetailInfo(ctx, req)
}

func (s *WorkflowService) ListWorkflowVersions(ctx context.Context, req *v1.ListWorkflowVersionsRequest) (*v1.ListWorkflowVersionsResponse, error) {
	return s.uc.ListWorkflowVersions(ctx, req)
}

func (s *WorkflowService) GetWorkflowReferences(ctx context.Context, req *v1.GetWorkflowReferencesRequest) (*v1.GetWorkflowReferencesResponse, error) {
	return s.uc.GetWorkflowReferences(ctx, req)
}

func (s *WorkflowService) QueryWorkflowNodeTypes(ctx context.Context, req *v1.QueryWorkflowNodeTypesRequest) (*v1.QueryWorkflowNodeTypesResponse, error) {
	return s.uc.QueryWorkflowNodeTypes(ctx, req)
}

func (s *WorkflowService) NodePanelSearch(ctx context.Context, req *v1.NodePanelSearchRequest) (*v1.NodePanelSearchResponse, error) {
	return s.uc.NodePanelSearch(ctx, req)
}