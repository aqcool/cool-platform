package biz

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PromptRepo interface {
	Save(context.Context, *ent.Prompt) (*ent.Prompt, error)
	Update(context.Context, *ent.Prompt) (*ent.Prompt, error)
	FindByID(context.Context, int64) (*ent.Prompt, error)
	List(context.Context, int64, string, string) ([]*ent.Prompt, error)
	Delete(context.Context, int64) error
}

type PromptUsecase struct {
	repo PromptRepo
	log  *log.Helper
}

func NewPromptUsecase(repo PromptRepo, logger log.Logger) *PromptUsecase {
	return &PromptUsecase{repo: repo, log: log.NewHelper(logger)}
}

func (uc *PromptUsecase) CreatePrompt(ctx context.Context, req *v1.CreatePromptRequest) error {
	p := &ent.Prompt{
		TenantID:    auth.GetTenantID(ctx),
		OwnerID:     req.OwnerId,
		Name:        req.Name,
		Description: req.Description,
		PromptText:  req.PromptText,
		CreatorID:   int(auth.GetUserID(ctx)),
		Status:      1,
	}
	_, err := uc.repo.Save(ctx, p)
	return err
}

func (uc *PromptUsecase) GetPrompt(ctx context.Context, req *v1.GetPromptRequest) (*v1.GetPromptResponse, error) {
	p, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertPromptToProto(p), nil
}

func (uc *PromptUsecase) UpdatePrompt(ctx context.Context, req *v1.UpdatePromptRequest) error {
	p, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return err
	}

	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Description != nil {
		p.Description = *req.Description
	}
	if req.PromptText != nil {
		p.PromptText = *req.PromptText
	}
	if req.OwnerId != nil {
		p.OwnerID = *req.OwnerId
	}
	if req.Status != nil {
		p.Status = int(*req.Status)
	}
	_, err = uc.repo.Update(ctx, p)
	return err
}

func (uc *PromptUsecase) ListPrompts(ctx context.Context, req *v1.ListPromptsRequest) (*v1.ListPromptsResponse, error) {
	prompts, err := uc.repo.List(ctx, auth.GetTenantID(ctx), req.Name, req.Keyword)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.GetPromptResponse, 0, len(prompts))
	for _, p := range prompts {
		items = append(items, convertPromptToProto(p))
	}

	return &v1.ListPromptsResponse{Items: items, Total: int32(len(items))}, nil
}

func (uc *PromptUsecase) DeletePrompt(ctx context.Context, req *v1.DeletePromptRequest) error {
	_, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return err
	}

	if err := uc.repo.Delete(ctx, req.Id); err != nil {
		return err
	}
	return err
}

func convertPromptToProto(p *ent.Prompt) *v1.GetPromptResponse {
	return &v1.GetPromptResponse{
		Id:          p.ID,
		TenantId:    p.TenantID,
		Name:        p.Name,
		Description: p.Description,
		PromptText:  p.PromptText,
		OwnerId:     p.OwnerID,
		Status:      int32(p.Status),
		CreatorId:   int64(p.CreatorID),
		CreatedAt:   timestamppb.New(p.CreatedAt),
		UpdatedAt:   timestamppb.New(p.UpdatedAt),
	}
}
