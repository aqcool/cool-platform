package biz

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
)

// ChatflowRoleRepo is the interface for chatflow role persistence.
type ChatflowRoleRepo interface {
	FindByWorkflowID(ctx context.Context, workflowID int64) (*ent.ChatFlowRoleConfig, error)
	Save(ctx context.Context, role *ent.ChatFlowRoleConfig) (*ent.ChatFlowRoleConfig, error)
	Update(ctx context.Context, role *ent.ChatFlowRoleConfig) (*ent.ChatFlowRoleConfig, error)
}

// ChatflowRoleUsecase handles chatflow role business logic.
type ChatflowRoleUsecase struct {
	repo   ChatflowRoleRepo
	wfRepo WorkflowRepo
	log    *log.Helper
}

func NewChatflowRoleUsecase(repo ChatflowRoleRepo, wfRepo WorkflowRepo, logger log.Logger) *ChatflowRoleUsecase {
	return &ChatflowRoleUsecase{repo: repo, wfRepo: wfRepo, log: log.NewHelper(logger)}
}

// Service layer methods

func (uc *ChatflowRoleUsecase) Get(ctx context.Context, workflowID int64) (*ent.ChatFlowRoleConfig, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	return uc.repo.FindByWorkflowID(ctx, workflowID)
}

func (uc *ChatflowRoleUsecase) Create(ctx context.Context, role *ent.ChatFlowRoleConfig) (*ent.ChatFlowRoleConfig, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// Verify workflow exists and belongs to tenant
	wf, err := uc.wfRepo.FindByID(ctx, role.WorkflowID)
	if err != nil {
		return nil, err
	}
	if wf.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	role.TenantID = actor.TenantID
	return uc.repo.Save(ctx, role)
}

func (uc *ChatflowRoleUsecase) Update(ctx context.Context, role *ent.ChatFlowRoleConfig) (*ent.ChatFlowRoleConfig, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// Verify workflow belongs to tenant
	wf, err := uc.wfRepo.FindByID(ctx, role.WorkflowID)
	if err != nil {
		return nil, err
	}
	if wf.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	existing, err := uc.repo.FindByWorkflowID(ctx, role.WorkflowID)
	if err != nil {
		return nil, err
	}
	existing.AvatarURI = role.AvatarURI
	existing.OpeningMessage = role.OpeningMessage
	existing.SuggestedQuestionsJSON = role.SuggestedQuestionsJSON
	existing.BackgroundImageURI = role.BackgroundImageURI
	existing.AudioConfigJSON = role.AudioConfigJSON
	existing.UserInputConfigJSON = role.UserInputConfigJSON
	return uc.repo.Update(ctx, existing)
}