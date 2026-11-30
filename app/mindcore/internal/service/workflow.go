package service

import (
	"context"
	"log/slog"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"google.golang.org/protobuf/types/known/emptypb"
)

// WorkflowService is the workflow service.
type WorkflowService struct {
	v1.UnimplementedWorkflowServiceServer

	uc  *workflowbiz.WorkflowUsecase
	log *slog.Logger
}

// NewWorkflowService new a WorkflowService.
func NewWorkflowService(uc *workflowbiz.WorkflowUsecase, logger *slog.Logger) *WorkflowService {
	return &WorkflowService{uc: uc, log: logger}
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

func (s *WorkflowService) RunWorkflow(ctx context.Context, req *v1.RunWorkflowRequest) (*v1.RunWorkflowResponse, error) {
	return s.uc.RunWorkflow(ctx, req)
}

func (s *WorkflowService) RunWorkflowStream(req *v1.RunWorkflowRequest, stream v1.WorkflowService_RunWorkflowStreamServer) error {
	errorEmitted := false
	err := s.uc.RunWorkflowStream(stream.Context(), req, func(event *workflowbiz.WorkflowRunEvent) error {
		if event == nil {
			return nil
		}
		if event.Event == "workflow.error" {
			errorEmitted = true
		}
		data, err := mapToStructPB(event.Data)
		if err != nil {
			return err
		}
		return stream.Send(&v1.WorkflowRunEvent{
			Event:     event.Event,
			RunId:     event.RunID,
			SessionId: event.SessionID,
			NodeId:    event.NodeID,
			Content:   event.Content,
			Data:      data,
		})
	})
	if err != nil && errorEmitted {
		return nil
	}
	return err
}

func (s *WorkflowService) CancelWorkflowRun(ctx context.Context, req *v1.CancelWorkflowRunRequest) (*emptypb.Empty, error) {
	return s.uc.CancelWorkflowRun(ctx, req)
}

func (s *WorkflowService) PauseWorkflowRun(ctx context.Context, req *v1.PauseWorkflowRunRequest) (*emptypb.Empty, error) {
	return s.uc.PauseWorkflowRun(ctx, req)
}

func (s *WorkflowService) ResumeWorkflowRun(ctx context.Context, req *v1.ResumeWorkflowRunRequest) (*v1.ResumeWorkflowRunResponse, error) {
	return s.uc.ResumeWorkflowRun(ctx, req)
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

func (s *WorkflowService) GetWorkflowDetailInfo(ctx context.Context, req *v1.GetWorkflowDetailInfoRequest) (*v1.GetWorkflowDetailInfoResponse, error) {
	return s.uc.GetWorkflowDetailInfo(ctx, req)
}

func (s *WorkflowService) GetWorkflowReferences(ctx context.Context, req *v1.GetWorkflowReferencesRequest) (*v1.GetWorkflowReferencesResponse, error) {
	return s.uc.GetWorkflowReferences(ctx, req)
}

func (s *WorkflowService) QueryWorkflowNodeTypes(ctx context.Context, req *v1.QueryWorkflowNodeTypesRequest) (*v1.QueryWorkflowNodeTypesResponse, error) {
	return s.uc.QueryWorkflowNodeTypes(ctx, req)
}

func (s *WorkflowService) ListWorkflowComponents(ctx context.Context, req *v1.ListWorkflowComponentsRequest) (*v1.ListWorkflowComponentsResponse, error) {
	return s.uc.ListWorkflowComponents(ctx, req)
}

func (s *WorkflowService) NodePanelSearch(ctx context.Context, req *v1.NodePanelSearchRequest) (*v1.NodePanelSearchResponse, error) {
	return s.uc.NodePanelSearch(ctx, req)
}
