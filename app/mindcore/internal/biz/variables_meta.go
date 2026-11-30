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

// VariablesMeta 别名（ENT 生成名为 MemoryVariableMeta，表名 variables_meta）
type VariablesMeta = ent.MemoryVariableMeta

var ErrVariablesMetaNotFound = errors.NotFound("VariablesMeta", "variables meta not found")

type VariablesMetaRepo interface {
	FindByID(ctx context.Context, id int64) (*VariablesMeta, error)
	FindByBiz(ctx context.Context, bizType int32, bizID, version string) (*VariablesMeta, error)
	List(ctx context.Context, opts ...ListOption) ([]*VariablesMeta, error)
	Count(ctx context.Context, opts ListOptions) (int, error)
	Create(ctx context.Context, v *VariablesMeta) (*VariablesMeta, error)
	Update(ctx context.Context, v *VariablesMeta) (*VariablesMeta, error)
	Delete(ctx context.Context, id int64) error
	Upsert(ctx context.Context, bizType int32, bizID, version string, v *VariablesMeta) (*VariablesMeta, error)
}

type VariablesMetaUsecase struct {
	repo VariablesMetaRepo
	log  *log.Helper
}

func NewVariablesMetaUsecase(repo VariablesMetaRepo, logger log.Logger) *VariablesMetaUsecase {
	return &VariablesMetaUsecase{repo: repo, log: log.NewHelper(logger)}
}

// PublishMeta copies draft variables meta to a new versioned row (Coze VariablesDomainSVC.PublishMeta).
func (uc *VariablesMetaUsecase) PublishMeta(ctx context.Context, variableMetaID int64, version string) (int64, error) {
	draft, err := uc.repo.FindByID(ctx, variableMetaID)
	if err != nil {
		return 0, err
	}
	if version == "" {
		return 0, errors.BadRequest("VariablesMeta", "publish version is required")
	}
	published := &VariablesMeta{
		TenantID:     draft.TenantID,
		BizType:      draft.BizType,
		BizID:        draft.BizID,
		Version:      version,
		CreatorID:    draft.CreatorID,
		VariableList: draft.VariableList,
	}
	// Coze variables_impl.PublishMeta: new row with version key (draft keeps empty version).
	created, err := uc.repo.Upsert(ctx, draft.BizType, draft.BizID, version, published)
	if err != nil {
		return 0, err
	}
	return created.ID, nil
}

// Service layer methods

func (uc *VariablesMetaUsecase) CreateVariablesMeta(ctx context.Context, req *v1.CreateVariablesMetaRequest) (*v1.VariablesMeta, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	v := &VariablesMeta{
		TenantID:     actor.TenantID,
		BizType:      req.BizType,
		BizID:        req.BizId,
		Version:      req.Version,
		CreatorID:    req.CreatorId,
		VariableList: req.VariableList,
	}
	if v.CreatorID == 0 {
		v.CreatorID = actor.UserID
	}

	created, err := uc.repo.Upsert(ctx, req.BizType, req.BizId, req.Version, v)
	if err != nil {
		return nil, err
	}

	return convertVariablesMetaToProto(created), nil
}

func (uc *VariablesMetaUsecase) GetVariablesMeta(ctx context.Context, req *v1.GetVariablesMetaRequest) (*v1.VariablesMeta, error) {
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

	return convertVariablesMetaToProto(v), nil
}

func (uc *VariablesMetaUsecase) UpdateVariablesMeta(ctx context.Context, req *v1.UpdateVariablesMetaRequest) (*v1.VariablesMeta, error) {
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

	if req.Version != nil {
		v.Version = *req.Version
	}
	if req.VariableList != nil {
		v.VariableList = *req.VariableList
	}

	updated, err := uc.repo.Update(ctx, v)
	if err != nil {
		return nil, err
	}

	return convertVariablesMetaToProto(updated), nil
}

func (uc *VariablesMetaUsecase) ListVariablesMetas(ctx context.Context, req *v1.ListVariablesMetaRequest) (*v1.ListVariablesMetaResponse, error) {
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

	filtered := make([]*VariablesMeta, 0)
	for _, v := range vars {
		if v.TenantID == actor.TenantID {
			filtered = append(filtered, v)
		}
	}

	items := make([]*v1.VariablesMeta, 0, len(filtered))
	for _, v := range filtered {
		items = append(items, convertVariablesMetaToProto(v))
	}

	return &v1.ListVariablesMetaResponse{Items: items, Total: int32(len(items))}, nil
}

func (uc *VariablesMetaUsecase) DeleteVariablesMeta(ctx context.Context, req *v1.DeleteVariablesMetaRequest) (*v1.VariablesMeta, error) {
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

	return convertVariablesMetaToProto(v), nil
}

func convertVariablesMetaToProto(m *VariablesMeta) *v1.VariablesMeta {
	return &v1.VariablesMeta{
		Id:           m.ID,
		TenantId:     m.TenantID,
		BizType:      m.BizType,
		BizId:        m.BizID,
		Version:      m.Version,
		CreatorId:    m.CreatorID,
		VariableList: m.VariableList,
		CreatedAt:    timestamppb.New(m.CreatedAt),
		UpdatedAt:    timestamppb.New(m.UpdatedAt),
	}
}