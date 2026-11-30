package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

// DictService is a unified dictionary service.
type DictService struct {
	v1.UnimplementedDictServiceServer
	uc *biz.DictUsecase
}

// NewDictService creates a new DictService.
func NewDictService(uc *biz.DictUsecase) *DictService {
	return &DictService{uc: uc}
}

// ============== DictType methods ==============

// ListDictTypes returns a list of dictionary types.
func (s *DictService) ListDictTypes(ctx context.Context, req *v1.ListDictTypesRequest) (*v1.ListDictTypesResponse, error) {
	return s.uc.ListDictTypesWithAuth(ctx, req)
}

// GetDictType retrieves a dictionary type by ID.
func (s *DictService) GetDictType(ctx context.Context, req *v1.GetDictTypeRequest) (*v1.DictType, error) {
	return s.uc.GetDictTypeWithAuth(ctx, req)
}

// GetDictTypeByType retrieves a dictionary type by type code.
func (s *DictService) GetDictTypeByType(ctx context.Context, req *v1.GetDictTypeByTypeRequest) (*v1.DictType, error) {
	return s.uc.GetDictTypeByTypeWithAuth(ctx, req)
}

// CreateDictType creates a new dictionary type.
func (s *DictService) CreateDictType(ctx context.Context, req *v1.DictType) (*v1.DictType, error) {
	return s.uc.CreateDictTypeWithAuth(ctx, req)
}

// UpdateDictType updates an existing dictionary type.
func (s *DictService) UpdateDictType(ctx context.Context, req *v1.DictType) (*v1.DictType, error) {
	return s.uc.UpdateDictTypeWithAuth(ctx, req)
}

// DeleteDictType deletes a dictionary type by ID.
func (s *DictService) DeleteDictType(ctx context.Context, req *v1.DeleteDictTypeRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteDictTypeWithAuth(ctx, req)
}

// ============== DictData methods ==============

// ListDictData returns a list of dictionary data.
func (s *DictService) ListDictData(ctx context.Context, req *v1.ListDictDataRequest) (*v1.ListDictDataResponse, error) {
	return s.uc.ListDictDataWithAuth(ctx, req)
}

// GetDictData retrieves a dictionary data by ID.
func (s *DictService) GetDictData(ctx context.Context, req *v1.GetDictDataRequest) (*v1.DictData, error) {
	return s.uc.GetDictDataWithAuth(ctx, req)
}

// ListDictDataByType returns a list of dictionary data by type.
func (s *DictService) ListDictDataByType(ctx context.Context, req *v1.ListDictDataByTypeRequest) (*v1.ListDictDataResponse, error) {
	return s.uc.ListDictDataByTypeWithAuth(ctx, req)
}

// CreateDictData creates new dictionary data.
func (s *DictService) CreateDictData(ctx context.Context, req *v1.DictData) (*v1.DictData, error) {
	return s.uc.CreateDictDataWithAuth(ctx, req)
}

// UpdateDictData updates an existing dictionary data.
func (s *DictService) UpdateDictData(ctx context.Context, req *v1.DictData) (*v1.DictData, error) {
	return s.uc.UpdateDictDataWithAuth(ctx, req)
}

// DeleteDictData deletes a dictionary data by ID.
func (s *DictService) DeleteDictData(ctx context.Context, req *v1.DeleteDictDataRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteDictDataWithAuth(ctx, req)
}
