package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/memoryvariable"
	"github.com/yitter/idgenerator-go/idgen"
)

type variableInstanceRepo struct {
	data *Data
}

func NewVariableInstanceRepo(data *Data) biz.VariableInstanceRepo {
	return &variableInstanceRepo{data: data}
}

func (r *variableInstanceRepo) FindByID(ctx context.Context, id int64) (*ent.MemoryVariable, error) {
	po, err := r.data.db.MemoryVariable.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrVariableInstanceNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *variableInstanceRepo) List(ctx context.Context, opts ...biz.ListOption) ([]*ent.MemoryVariable, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.MemoryVariable.Query().
		Order(ent.Desc(memoryvariable.FieldCreatedAt)).
		Offset(o.Offset).
		Limit(o.Limit)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(memoryvariable.TenantIDEQ(tenantID))
	}
	pos, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *variableInstanceRepo) Count(ctx context.Context, opts biz.ListOptions) (int, error) {
	query := r.data.db.MemoryVariable.Query()
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(memoryvariable.TenantIDEQ(tenantID))
	}
	return query.Count(ctx)
}

func (r *variableInstanceRepo) Create(ctx context.Context, v *ent.MemoryVariable) (*ent.MemoryVariable, error) {
	builder := r.data.db.MemoryVariable.Create().
		SetID(idgen.NextId()).
		SetBizType(v.BizType).
		SetBizID(v.BizID).
		SetVersion(v.Version).
		SetKeyword(v.Keyword).
		SetVarType(v.VarType).
		SetContent(v.Content).
		SetChannelID(v.ChannelID).
		SetChannelUID(v.ChannelUID)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	if v.TenantID > 0 {
		builder.SetTenantID(v.TenantID)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *variableInstanceRepo) Update(ctx context.Context, v *ent.MemoryVariable) (*ent.MemoryVariable, error) {
	builder := r.data.db.MemoryVariable.UpdateOneID(v.ID).
		SetKeyword(v.Keyword).
		SetVarType(v.VarType).
		SetContent(v.Content)
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *variableInstanceRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.MemoryVariable.DeleteOneID(id).Exec(ctx)
}

// 查询方法：按业务类型和业务ID查询
func (r *variableInstanceRepo) FindByBiz(ctx context.Context, bizType int32, bizID, version, channelUID string, channelID int64) ([]*ent.MemoryVariable, error) {
	query := r.data.db.MemoryVariable.Query().
		Where(
			memoryvariable.BizTypeEQ(bizType),
			memoryvariable.BizIDEQ(bizID),
			memoryvariable.VersionEQ(version),
		)
	if channelUID != "" {
		query = query.Where(memoryvariable.ChannelUIDEQ(channelUID))
	}
	if channelID > 0 {
		query = query.Where(memoryvariable.ChannelIDEQ(channelID))
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(memoryvariable.TenantIDEQ(tenantID))
	}
	return query.All(ctx)
}

// 查询方法：按关键字查询
func (r *variableInstanceRepo) FindByKeywords(ctx context.Context, bizType int32, bizID, version, channelUID string, channelID int64, keywords []string) ([]*ent.MemoryVariable, error) {
	query := r.data.db.MemoryVariable.Query().
		Where(
			memoryvariable.BizTypeEQ(bizType),
			memoryvariable.BizIDEQ(bizID),
			memoryvariable.VersionEQ(version),
			memoryvariable.KeywordIn(keywords...),
		)
	if channelUID != "" {
		query = query.Where(memoryvariable.ChannelUIDEQ(channelUID))
	}
	if channelID > 0 {
		query = query.Where(memoryvariable.ChannelIDEQ(channelID))
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(memoryvariable.TenantIDEQ(tenantID))
	}
	return query.All(ctx)
}