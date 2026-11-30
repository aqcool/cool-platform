package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/chatflowroleconfig"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

type chatflowRoleRepo struct {
	data *Data
	log  *log.Helper
}

func NewChatflowRoleRepo(data *Data, logger log.Logger) biz.ChatflowRoleRepo {
	return &chatflowRoleRepo{data: data, log: log.NewHelper(logger)}
}

func (r *chatflowRoleRepo) FindByWorkflowID(ctx context.Context, workflowID int64) (*ent.ChatFlowRoleConfig, error) {
	po, err := r.data.db.ChatFlowRoleConfig.Query().
		Where(chatflowroleconfig.WorkflowIDEQ(workflowID)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrResourceNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *chatflowRoleRepo) Save(ctx context.Context, role *ent.ChatFlowRoleConfig) (*ent.ChatFlowRoleConfig, error) {
	builder := r.data.db.ChatFlowRoleConfig.Create().
		SetID(idgen.NextId()).
		SetWorkflowID(role.WorkflowID).
		SetAvatarURI(role.AvatarURI).
		SetOpeningMessage(role.OpeningMessage).
		SetSuggestedQuestionsJSON(role.SuggestedQuestionsJSON).
		SetBackgroundImageURI(role.BackgroundImageURI).
		SetAudioConfigJSON(role.AudioConfigJSON).
		SetUserInputConfigJSON(role.UserInputConfigJSON)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *chatflowRoleRepo) Update(ctx context.Context, role *ent.ChatFlowRoleConfig) (*ent.ChatFlowRoleConfig, error) {
	po, err := r.data.db.ChatFlowRoleConfig.UpdateOneID(role.ID).
		SetAvatarURI(role.AvatarURI).
		SetOpeningMessage(role.OpeningMessage).
		SetSuggestedQuestionsJSON(role.SuggestedQuestionsJSON).
		SetBackgroundImageURI(role.BackgroundImageURI).
		SetAudioConfigJSON(role.AudioConfigJSON).
		SetUserInputConfigJSON(role.UserInputConfigJSON).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}