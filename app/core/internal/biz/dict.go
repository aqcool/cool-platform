package biz

import (
	"context"
	"encoding/json"
	"time"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/redis/go-redis/v9"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// DictRepo is a combined dictionary repository interface.
type DictRepo interface {
	// DictType methods
	FindTypeByID(ctx context.Context, id int64) (*ent.DictType, error)
	FindTypeByType(ctx context.Context, typ string) (*ent.DictType, error)
	ListDictTypes(ctx context.Context, opts ...ListOption) ([]*ent.DictType, error)
	CountDictTypes(ctx context.Context, opts ...ListOption) (int, error)
	CountTypesByPid(ctx context.Context, pid int64) (int, error)
	CreateDictType(ctx context.Context, dictType *ent.DictType) (*ent.DictType, error)
	UpdateDictType(ctx context.Context, dictType *ent.DictType) (*ent.DictType, error)
	DeleteDictType(ctx context.Context, id int64) error

	// DictData methods
	FindDataByID(ctx context.Context, id int64) (*ent.DictData, error)
	ListDictData(ctx context.Context, opts ...ListOption) ([]*ent.DictData, error)
	CountDictData(ctx context.Context, opts ...ListOption) (int, error)
	ListDataByType(ctx context.Context, typ string, opts ...ListOption) ([]*ent.DictData, error)
	CreateDictData(ctx context.Context, dictData *ent.DictData) (*ent.DictData, error)
	UpdateDictData(ctx context.Context, dictData *ent.DictData) (*ent.DictData, error)
	DeleteDictData(ctx context.Context, id int64) error
	CountDataByType(ctx context.Context, typ string) (int, error)
}

// DictUsecase is a combined dictionary usecase.
type DictUsecase struct {
	repo DictRepo
	rdb  *redis.Client
}

// NewDictUsecase creates a new DictUsecase.
func NewDictUsecase(repo DictRepo, rdb *redis.Client) *DictUsecase {
	return &DictUsecase{repo: repo, rdb: rdb}
}

// GetDictType retrieves a dictionary type by ID.
func (uc *DictUsecase) GetDictType(ctx context.Context, id int64) (*ent.DictType, error) {
	return uc.repo.FindTypeByID(ctx, id)
}

// GetDictTypeByType retrieves a dictionary type by type code.
func (uc *DictUsecase) GetDictTypeByType(ctx context.Context, typ string) (*ent.DictType, error) {
	return uc.repo.FindTypeByType(ctx, typ)
}

// ListDictTypes lists dictionary types with pagination.
func (uc *DictUsecase) ListDictTypes(ctx context.Context, opts ...ListOption) ([]*ent.DictType, error) {
	return uc.repo.ListDictTypes(ctx, opts...)
}

// CountDictTypes counts dictionary types.
func (uc *DictUsecase) CountDictTypes(ctx context.Context, opts ...ListOption) (int, error) {
	return uc.repo.CountDictTypes(ctx, opts...)
}

// CreateDictType creates a new dictionary type.
func (uc *DictUsecase) CreateDictType(ctx context.Context, dictType *ent.DictType) (*ent.DictType, error) {
	// Check if type already exists
	if existing, _ := uc.repo.FindTypeByType(ctx, dictType.Type); existing != nil {
		return nil, errors.Conflict("DICT_TYPE", "dictionary type already exists")
	}

	return uc.repo.CreateDictType(ctx, dictType)
}

// UpdateDictType updates an existing dictionary type.
func (uc *DictUsecase) UpdateDictType(ctx context.Context, dictType *ent.DictType) (*ent.DictType, error) {
	// Check if dict type exists
	existing, err := uc.repo.FindTypeByID(ctx, dictType.ID)
	if err != nil {
		return nil, err
	}

	// Check if type is being changed and if it conflicts
	if dictType.Type != existing.Type {
		if conflict, _ := uc.repo.FindTypeByType(ctx, dictType.Type); conflict != nil {
			return nil, errors.Conflict("DICT_TYPE", "dictionary type already exists")
		}
	}

	return uc.repo.UpdateDictType(ctx, dictType)
}

// DeleteDictType deletes a dictionary type by ID.
func (uc *DictUsecase) DeleteDictType(ctx context.Context, id int64) error {
	// 1. Get type info
	dt, err := uc.repo.FindTypeByID(ctx, id)
	if err != nil {
		return err
	}

	// 2. Check if there are child types
	childCount, _ := uc.repo.CountTypesByPid(ctx, dt.ID)
	if childCount > 0 {
		return errors.BadRequest("DICT_TYPE", "cannot delete type with child types")
	}

	// 3. Check if there are associated data
	dataCount, _ := uc.repo.CountDataByType(ctx, dt.Type)
	if dataCount > 0 {
		return errors.BadRequest("DICT_TYPE", "cannot delete type with associated data")
	}

	return uc.repo.DeleteDictType(ctx, id)
}

// GetDictData retrieves a dictionary data by ID.
func (uc *DictUsecase) GetDictData(ctx context.Context, id int64) (*ent.DictData, error) {
	return uc.repo.FindDataByID(ctx, id)
}

// ListDictData lists dictionary data with pagination.
func (uc *DictUsecase) ListDictData(ctx context.Context, opts ...ListOption) ([]*ent.DictData, error) {
	return uc.repo.ListDictData(ctx, opts...)
}

// CountDictData counts dictionary data.
func (uc *DictUsecase) CountDictData(ctx context.Context, opts ...ListOption) (int, error) {
	return uc.repo.CountDictData(ctx, opts...)
}

// CountDictDataByType counts dictionary data by type.
func (uc *DictUsecase) CountDictDataByType(ctx context.Context, typ string) (int, error) {
	return uc.repo.CountDataByType(ctx, typ)
}

// ListDictDataByType lists dictionary data by type with cache.
func (uc *DictUsecase) ListDictDataByType(ctx context.Context, typ string, opts ...ListOption) ([]*ent.DictData, error) {
	cacheKey := "dict:" + typ

	// 1. Try to get from cache
	data, err := uc.rdb.Get(ctx, cacheKey).Bytes()
	if err == nil {
		var result []*ent.DictData
		if err := json.Unmarshal(data, &result); err == nil {
			return result, nil
		}
	}

	// 2. Query from database
	result, err := uc.repo.ListDataByType(ctx, typ, opts...)
	if err != nil {
		return nil, err
	}

	// 3. Write to cache (5 minutes TTL)
	if data, err := json.Marshal(result); err == nil {
		uc.rdb.Set(ctx, cacheKey, data, 5*time.Minute)
	}

	return result, nil
}

// CreateDictData creates new dictionary data.
func (uc *DictUsecase) CreateDictData(ctx context.Context, dictData *ent.DictData) (*ent.DictData, error) {
	result, err := uc.repo.CreateDictData(ctx, dictData)
	if err != nil {
		return nil, err
	}
	// Clear cache for this type
	uc.rdb.Del(ctx, "dict:"+dictData.Type)
	return result, nil
}

// UpdateDictData updates an existing dictionary data.
func (uc *DictUsecase) UpdateDictData(ctx context.Context, dictData *ent.DictData) (*ent.DictData, error) {
	// Check if dict data exists
	existing, err := uc.repo.FindDataByID(ctx, dictData.ID)
	if err != nil {
		return nil, err
	}

	result, err := uc.repo.UpdateDictData(ctx, dictData)
	if err != nil {
		return nil, err
	}

	// Clear cache (type may have changed)
	uc.rdb.Del(ctx, "dict:"+existing.Type)
	if existing.Type != dictData.Type {
		uc.rdb.Del(ctx, "dict:"+dictData.Type)
	}

	return result, nil
}

// DeleteDictData deletes a dictionary data by ID.
func (uc *DictUsecase) DeleteDictData(ctx context.Context, id int64) error {
	// Get data to determine type
	existing, err := uc.repo.FindDataByID(ctx, id)
	if err != nil {
		return err
	}

	if err := uc.repo.DeleteDictData(ctx, id); err != nil {
		return err
	}

	// Clear cache for this type
	uc.rdb.Del(ctx, "dict:"+existing.Type)
	return nil
}

// ========== WithAuth 方法（接收 proto 类型，返回 proto 类型）==========

// ListDictTypesWithAuth 列出字典类型
func (uc *DictUsecase) ListDictTypesWithAuth(ctx context.Context, req *v1.ListDictTypesRequest) (*v1.ListDictTypesResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("type", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("pid", filtering.TypeInt),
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

	page := req.Page
	if page <= 0 {
		page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	offset := int((page - 1) * req.PageSize)

	items, err := uc.ListDictTypes(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListLimit(int(req.PageSize)),
		ListOffset(offset),
	)
	if err != nil {
		return nil, err
	}

	total, err := uc.CountDictTypes(ctx, ListFilter(filter))
	if err != nil {
		return nil, err
	}

	protoItems := make([]*v1.DictType, 0, len(items))
	for _, item := range items {
		protoItems = append(protoItems, convertDictType(item))
	}

	return &v1.ListDictTypesResponse{
		Items: protoItems,
		Total: int32(total),
	}, nil
}

// GetDictTypeWithAuth 获取字典类型
func (uc *DictUsecase) GetDictTypeWithAuth(ctx context.Context, req *v1.GetDictTypeRequest) (*v1.DictType, error) {
	item, err := uc.GetDictType(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertDictType(item), nil
}

// GetDictTypeByTypeWithAuth 通过类型获取字典类型
func (uc *DictUsecase) GetDictTypeByTypeWithAuth(ctx context.Context, req *v1.GetDictTypeByTypeRequest) (*v1.DictType, error) {
	item, err := uc.GetDictTypeByType(ctx, req.Type)
	if err != nil {
		return nil, err
	}
	return convertDictType(item), nil
}

// CreateDictTypeWithAuth 创建字典类型
func (uc *DictUsecase) CreateDictTypeWithAuth(ctx context.Context, req *v1.DictType) (*v1.DictType, error) {
	item := &ent.DictType{
		Pid:    req.Pid,
		Name:   req.Name,
		Type:   req.Type,
		Sort:   int(req.Sort),
		Remark: req.Remark,
		Status: int(req.Status),
	}

	created, err := uc.CreateDictType(ctx, item)
	if err != nil {
		return nil, err
	}
	return convertDictType(created), nil
}

// UpdateDictTypeWithAuth 更新字典类型
func (uc *DictUsecase) UpdateDictTypeWithAuth(ctx context.Context, req *v1.DictType) (*v1.DictType, error) {
	update := &ent.DictType{
		ID:     req.Id,
		Pid:    req.Pid,
		Name:   req.Name,
		Type:   req.Type,
		Sort:   int(req.Sort),
		Remark: req.Remark,
		Status: int(req.Status),
	}

	updated, err := uc.UpdateDictType(ctx, update)
	if err != nil {
		return nil, err
	}
	return convertDictType(updated), nil
}

// DeleteDictTypeWithAuth 删除字典类型
func (uc *DictUsecase) DeleteDictTypeWithAuth(ctx context.Context, req *v1.DeleteDictTypeRequest) (*emptypb.Empty, error) {
	if err := uc.DeleteDictType(ctx, req.Id); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// ListDictDataWithAuth 列出字典数据
func (uc *DictUsecase) ListDictDataWithAuth(ctx context.Context, req *v1.ListDictDataRequest) (*v1.ListDictDataResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("label", filtering.TypeString),
		filtering.DeclareIdent("type", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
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

	page := req.Page
	if page <= 0 {
		page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	offset := int((page - 1) * req.PageSize)

	items, err := uc.ListDictData(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListLimit(int(req.PageSize)),
		ListOffset(offset),
	)
	if err != nil {
		return nil, err
	}

	total, err := uc.CountDictData(ctx, ListFilter(filter))
	if err != nil {
		return nil, err
	}

	protoItems := make([]*v1.DictData, 0, len(items))
	for _, item := range items {
		protoItems = append(protoItems, convertDictData(item))
	}

	return &v1.ListDictDataResponse{
		Items: protoItems,
		Total: int32(total),
	}, nil
}

// GetDictDataWithAuth 获取字典数据
func (uc *DictUsecase) GetDictDataWithAuth(ctx context.Context, req *v1.GetDictDataRequest) (*v1.DictData, error) {
	item, err := uc.GetDictData(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertDictData(item), nil
}

// ListDictDataByTypeWithAuth 通过类型列出字典数据
func (uc *DictUsecase) ListDictDataByTypeWithAuth(ctx context.Context, req *v1.ListDictDataByTypeRequest) (*v1.ListDictDataResponse, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 100
	}
	offset := int((page - 1) * req.PageSize)

	items, err := uc.ListDictDataByType(ctx, req.Type,
		ListLimit(int(req.PageSize)),
		ListOffset(offset),
	)
	if err != nil {
		return nil, err
	}

	total, err := uc.CountDictDataByType(ctx, req.Type)
	if err != nil {
		return nil, err
	}

	protoItems := make([]*v1.DictData, 0, len(items))
	for _, item := range items {
		protoItems = append(protoItems, convertDictData(item))
	}

	return &v1.ListDictDataResponse{
		Items: protoItems,
		Total: int32(total),
	}, nil
}

// CreateDictDataWithAuth 创建字典数据
func (uc *DictUsecase) CreateDictDataWithAuth(ctx context.Context, req *v1.DictData) (*v1.DictData, error) {
	item := &ent.DictData{
		Label:     req.Label,
		Value:     req.Value,
		ValueType: req.ValueType,
		Type:      req.Type,
		ListClass: req.ListClass,
		IsDefault: int(req.IsDefault),
		Sort:      int(req.Sort),
		Remark:    req.Remark,
		Status:    int(req.Status),
	}

	created, err := uc.CreateDictData(ctx, item)
	if err != nil {
		return nil, err
	}
	return convertDictData(created), nil
}

// UpdateDictDataWithAuth 更新字典数据
func (uc *DictUsecase) UpdateDictDataWithAuth(ctx context.Context, req *v1.DictData) (*v1.DictData, error) {
	update := &ent.DictData{
		ID:        req.Id,
		Label:     req.Label,
		Value:     req.Value,
		ValueType: req.ValueType,
		Type:      req.Type,
		ListClass: req.ListClass,
		IsDefault: int(req.IsDefault),
		Sort:      int(req.Sort),
		Remark:    req.Remark,
		Status:    int(req.Status),
	}

	updated, err := uc.UpdateDictData(ctx, update)
	if err != nil {
		return nil, err
	}
	return convertDictData(updated), nil
}

// DeleteDictDataWithAuth 删除字典数据
func (uc *DictUsecase) DeleteDictDataWithAuth(ctx context.Context, req *v1.DeleteDictDataRequest) (*emptypb.Empty, error) {
	if err := uc.DeleteDictData(ctx, req.Id); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// convertDictType 转换字典类型对象为 Proto
func convertDictType(m *ent.DictType) *v1.DictType {
	return &v1.DictType{
		Id:        m.ID,
		Pid:       m.Pid,
		Name:      m.Name,
		Type:      m.Type,
		Sort:      int32(m.Sort),
		Remark:    m.Remark,
		Status:    int32(m.Status),
		CreatedAt: timestamppb.New(m.CreatedAt),
		UpdatedAt: timestamppb.New(m.UpdatedAt),
	}
}

// convertDictData 转换字典数据对象为 Proto
func convertDictData(m *ent.DictData) *v1.DictData {
	return &v1.DictData{
		Id:        m.ID,
		Label:     m.Label,
		Value:     m.Value,
		ValueType: m.ValueType,
		Type:      m.Type,
		ListClass: m.ListClass,
		IsDefault: int32(m.IsDefault),
		Sort:      int32(m.Sort),
		Remark:    m.Remark,
		Status:    int32(m.Status),
		CreatedAt: timestamppb.New(m.CreatedAt),
		UpdatedAt: timestamppb.New(m.UpdatedAt),
	}
}
