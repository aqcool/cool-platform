package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
)

type EvaluationService struct {
	v1.UnimplementedEvaluationServiceServer

	uc *biz.EvaluationUsecase
}

func NewEvaluationService(uc *biz.EvaluationUsecase) *EvaluationService {
	return &EvaluationService{uc: uc}
}

func (s *EvaluationService) CreateEvaluationSet(ctx context.Context, req *v1.CreateEvaluationSetRequest) (*v1.EvaluationSet, error) {
	return s.uc.CreateEvaluationSet(ctx, req)
}

func (s *EvaluationService) GetEvaluationSet(ctx context.Context, req *v1.GetEvaluationSetRequest) (*v1.GetEvaluationSetResponse, error) {
	return s.uc.GetEvaluationSet(ctx, req)
}

func (s *EvaluationService) ListEvaluationSets(ctx context.Context, req *v1.ListEvaluationSetsRequest) (*v1.ListEvaluationSetsResponse, error) {
	return s.uc.ListEvaluationSets(ctx, req)
}

func (s *EvaluationService) AddEvaluationCase(ctx context.Context, req *v1.AddEvaluationCaseRequest) (*v1.EvaluationCase, error) {
	return s.uc.AddEvaluationCase(ctx, req)
}

func (s *EvaluationService) ListEvaluationCases(ctx context.Context, req *v1.ListEvaluationCasesRequest) (*v1.ListEvaluationCasesResponse, error) {
	return s.uc.ListEvaluationCases(ctx, req)
}

func (s *EvaluationService) CreateEvaluationRun(ctx context.Context, req *v1.CreateEvaluationRunRequest) (*v1.EvaluationRun, error) {
	return s.uc.CreateEvaluationRun(ctx, req)
}

func (s *EvaluationService) ListEvaluationRuns(ctx context.Context, req *v1.ListEvaluationRunsRequest) (*v1.ListEvaluationRunsResponse, error) {
	return s.uc.ListEvaluationRuns(ctx, req)
}

func (s *EvaluationService) RunEvaluationSet(ctx context.Context, req *v1.RunEvaluationSetRequest) (*v1.RunEvaluationSetResponse, error) {
	return s.uc.RunEvaluationSet(ctx, req)
}
