package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
)

type MemoryVariableService struct {
	v1.UnimplementedMemoryVariableServiceServer
	variableUC *biz.VariableInstanceUsecase
	metaUC     *biz.VariablesMetaUsecase
	log        *log.Helper
}

func NewMemoryVariableService(variableUC *biz.VariableInstanceUsecase, metaUC *biz.VariablesMetaUsecase, logger log.Logger) *MemoryVariableService {
	return &MemoryVariableService{variableUC: variableUC, metaUC: metaUC, log: log.NewHelper(logger)}
}

// VariableInstance RPCs

func (s *MemoryVariableService) CreateVariableInstance(ctx context.Context, req *v1.CreateVariableInstanceRequest) (*v1.VariableInstance, error) {
	return s.variableUC.CreateVariableInstance(ctx, req)
}

func (s *MemoryVariableService) GetVariableInstance(ctx context.Context, req *v1.GetVariableInstanceRequest) (*v1.VariableInstance, error) {
	return s.variableUC.GetVariableInstance(ctx, req)
}

func (s *MemoryVariableService) UpdateVariableInstance(ctx context.Context, req *v1.UpdateVariableInstanceRequest) (*v1.VariableInstance, error) {
	return s.variableUC.UpdateVariableInstance(ctx, req)
}

func (s *MemoryVariableService) ListVariableInstances(ctx context.Context, req *v1.ListVariableInstancesRequest) (*v1.ListVariableInstancesResponse, error) {
	return s.variableUC.ListVariableInstances(ctx, req)
}

func (s *MemoryVariableService) DeleteVariableInstance(ctx context.Context, req *v1.DeleteVariableInstanceRequest) (*v1.VariableInstance, error) {
	return s.variableUC.DeleteVariableInstance(ctx, req)
}

// VariablesMeta RPCs

func (s *MemoryVariableService) CreateVariablesMeta(ctx context.Context, req *v1.CreateVariablesMetaRequest) (*v1.VariablesMeta, error) {
	return s.metaUC.CreateVariablesMeta(ctx, req)
}

func (s *MemoryVariableService) GetVariablesMeta(ctx context.Context, req *v1.GetVariablesMetaRequest) (*v1.VariablesMeta, error) {
	return s.metaUC.GetVariablesMeta(ctx, req)
}

func (s *MemoryVariableService) UpdateVariablesMeta(ctx context.Context, req *v1.UpdateVariablesMetaRequest) (*v1.VariablesMeta, error) {
	return s.metaUC.UpdateVariablesMeta(ctx, req)
}

func (s *MemoryVariableService) ListVariablesMeta(ctx context.Context, req *v1.ListVariablesMetaRequest) (*v1.ListVariablesMetaResponse, error) {
	return s.metaUC.ListVariablesMetas(ctx, req)
}

func (s *MemoryVariableService) DeleteVariablesMeta(ctx context.Context, req *v1.DeleteVariablesMetaRequest) (*v1.VariablesMeta, error) {
	return s.metaUC.DeleteVariablesMeta(ctx, req)
}

// Deprecated: MemoryVariable RPCs - kept for backward compatibility

func (s *MemoryVariableService) CreateMemoryVariable(ctx context.Context, req *v1.CreateMemoryVariableRequest) (*v1.MemoryVariable, error) {
	// Deprecated - return not implemented
	return nil, nil
}

func (s *MemoryVariableService) GetMemoryVariable(ctx context.Context, req *v1.GetMemoryVariableRequest) (*v1.MemoryVariable, error) {
	// Deprecated - return not implemented
	return nil, nil
}

func (s *MemoryVariableService) UpdateMemoryVariable(ctx context.Context, req *v1.UpdateMemoryVariableRequest) (*v1.MemoryVariable, error) {
	// Deprecated - return not implemented
	return nil, nil
}

func (s *MemoryVariableService) ListMemoryVariables(ctx context.Context, req *v1.ListMemoryVariablesRequest) (*v1.ListMemoryVariablesResponse, error) {
	// Deprecated - return not implemented
	return &v1.ListMemoryVariablesResponse{}, nil
}

func (s *MemoryVariableService) DeleteMemoryVariable(ctx context.Context, req *v1.DeleteMemoryVariableRequest) (*v1.MemoryVariable, error) {
	// Deprecated - return not implemented
	return nil, nil
}