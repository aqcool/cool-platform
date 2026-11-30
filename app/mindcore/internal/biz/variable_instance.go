package biz

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// VariableInstance 别名，保持代码可读性（ENT 生成名为 MemoryVariable，表名 variable_instance）
type VariableInstance = ent.MemoryVariable

var ErrVariableInstanceNotFound = errors.NotFound("VariableInstance", "variable instance not found")

type VariableInstanceRepo interface {
	FindByID(ctx context.Context, id int64) (*VariableInstance, error)
	List(ctx context.Context, opts ...ListOption) ([]*VariableInstance, error)
	Count(ctx context.Context, opts ListOptions) (int, error)
	Create(ctx context.Context, v *VariableInstance) (*VariableInstance, error)
	Update(ctx context.Context, v *VariableInstance) (*VariableInstance, error)
	Delete(ctx context.Context, id int64) error
}

type VariableInstanceUsecase struct {
	repo VariableInstanceRepo
	log  *log.Helper
}

func NewVariableInstanceUsecase(repo VariableInstanceRepo, logger log.Logger) *VariableInstanceUsecase {
	return &VariableInstanceUsecase{repo: repo, log: log.NewHelper(logger)}
}

// Service layer methods

func (uc *VariableInstanceUsecase) CreateVariableInstance(ctx context.Context, req *v1.CreateVariableInstanceRequest) (*v1.VariableInstance, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	v := &VariableInstance{
		TenantID:   actor.TenantID,
		BizType:    req.BizType,
		BizID:      req.BizId,
		Version:    req.Version,
		Keyword:    req.Keyword,
		VarType:    int(req.VarType),
		Content:    req.Content,
		ChannelID:  req.ChannelId,
		ChannelUID: req.ChannelUid,
	}

	created, err := uc.repo.Create(ctx, v)
	if err != nil {
		return nil, err
	}

	return convertVariableInstanceToProto(created), nil
}

func (uc *VariableInstanceUsecase) GetVariableInstance(ctx context.Context, req *v1.GetVariableInstanceRequest) (*v1.VariableInstance, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	v, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if v.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	return convertVariableInstanceToProto(v), nil
}

func (uc *VariableInstanceUsecase) UpdateVariableInstance(ctx context.Context, req *v1.UpdateVariableInstanceRequest) (*v1.VariableInstance, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	v, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if v.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	if req.Keyword != nil {
		v.Keyword = *req.Keyword
	}
	if req.VarType != nil {
		v.VarType = int(*req.VarType)
	}
	if req.Content != nil {
		v.Content = *req.Content
	}

	updated, err := uc.repo.Update(ctx, v)
	if err != nil {
		return nil, err
	}

	return convertVariableInstanceToProto(updated), nil
}

func (uc *VariableInstanceUsecase) ListVariableInstances(ctx context.Context, req *v1.ListVariableInstancesRequest) (*v1.ListVariableInstancesResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if req.Page < 1 {
		req.Page = 1
	}

	opts := []ListOption{
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}

	vars, err := uc.repo.List(ctx, opts...)
	if err != nil {
		return nil, err
	}

	filtered := make([]*VariableInstance, 0)
	for _, v := range vars {
		if v.TenantID == actor.TenantID {
			filtered = append(filtered, v)
		}
	}

	items := make([]*v1.VariableInstance, 0, len(filtered))
	for _, v := range filtered {
		items = append(items, convertVariableInstanceToProto(v))
	}

	return &v1.ListVariableInstancesResponse{Items: items, Total: int32(len(items))}, nil
}

func (uc *VariableInstanceUsecase) DeleteVariableInstance(ctx context.Context, req *v1.DeleteVariableInstanceRequest) (*v1.VariableInstance, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	v, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if v.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	if err := uc.repo.Delete(ctx, req.Id); err != nil {
		return nil, err
	}

	return convertVariableInstanceToProto(v), nil
}

func convertVariableInstanceToProto(m *VariableInstance) *v1.VariableInstance {
	return &v1.VariableInstance{
		Id:         m.ID,
		TenantId:   m.TenantID,
		BizType:    m.BizType,
		BizId:      m.BizID,
		Version:    m.Version,
		Keyword:    m.Keyword,
		VarType:    int32(m.VarType),
		Content:    m.Content,
		ChannelId:  m.ChannelID,
		ChannelUid: m.ChannelUID,
		CreatedAt:  timestamppb.New(m.CreatedAt),
		UpdatedAt:  timestamppb.New(m.UpdatedAt),
	}
}