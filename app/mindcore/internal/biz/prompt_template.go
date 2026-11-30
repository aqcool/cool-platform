package biz

import (
	"context"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/go-kratos/kratos/v3/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PromptTemplateRepo interface {
	FindPromptTemplate(context.Context, int64) (*ent.PromptTemplate, error)
	ListPromptTemplates(context.Context, filtering.Filter, ordering.OrderBy, ...querybiz.ListOption) ([]*ent.PromptTemplate, int, error)
	CreatePromptTemplate(context.Context, *ent.PromptTemplate) (*ent.PromptTemplate, error)
	UpdatePromptTemplate(context.Context, *ent.PromptTemplate) (*ent.PromptTemplate, error)
	DeletePromptTemplate(context.Context, int64) error
}

type PromptTemplateUsecase struct{ repo PromptTemplateRepo }

func NewPromptTemplateUsecase(repo PromptTemplateRepo) *PromptTemplateUsecase {
	return &PromptTemplateUsecase{repo: repo}
}

func (uc *PromptTemplateUsecase) Create(ctx context.Context, req *v1.CreatePromptTemplateRequest) (*v1.PromptTemplate, error) {
	tenantID, creatorID, err := ResourceIdentity(ctx)
	if err != nil {
		return nil, err
	}
	name, content := strings.TrimSpace(req.GetName()), strings.TrimSpace(req.GetContent())
	if name == "" || content == "" {
		return nil, errors.BadRequest("PROMPT_TEMPLATE_INVALID", "名称和内容不能为空")
	}
	item, err := uc.repo.CreatePromptTemplate(ctx, &ent.PromptTemplate{TenantID: tenantID, CreatorID: creatorID, Name: name, Content: content, Status: 1})
	if err != nil {
		return nil, err
	}
	return promptTemplateProto(item), nil
}

func (uc *PromptTemplateUsecase) Get(ctx context.Context, req *v1.GetPromptTemplateRequest) (*v1.PromptTemplate, error) {
	if _, _, err := ResourceIdentity(ctx); err != nil {
		return nil, err
	}
	item, err := uc.repo.FindPromptTemplate(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return promptTemplateProto(item), nil
}

func (uc *PromptTemplateUsecase) Update(ctx context.Context, req *v1.UpdatePromptTemplateRequest) (*v1.PromptTemplate, error) {
	if _, _, err := ResourceIdentity(ctx); err != nil {
		return nil, err
	}
	item, err := uc.repo.FindPromptTemplate(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		item.Name = strings.TrimSpace(req.GetName())
	}
	if req.Content != nil {
		item.Content = strings.TrimSpace(req.GetContent())
	}
	if req.Status != nil {
		item.Status = req.GetStatus()
	}
	if item.Name == "" || item.Content == "" {
		return nil, errors.BadRequest("PROMPT_TEMPLATE_INVALID", "名称和内容不能为空")
	}
	updated, err := uc.repo.UpdatePromptTemplate(ctx, item)
	if err != nil {
		return nil, err
	}
	return promptTemplateProto(updated), nil
}

func (uc *PromptTemplateUsecase) List(ctx context.Context, req *v1.ListPromptTemplatesRequest) (*v1.ListPromptTemplatesResponse, error) {
	if _, _, err := ResourceIdentity(ctx); err != nil {
		return nil, err
	}
	filter, orderBy, err := ParseResourceList(req)
	if err != nil {
		return nil, err
	}
	items, total, err := uc.repo.ListPromptTemplates(ctx, filter, orderBy, querybiz.WithPage(querybiz.DefaultPage(req.GetPage()), querybiz.DefaultPageSize(req.GetPageSize())))
	if err != nil {
		return nil, err
	}
	out := &v1.ListPromptTemplatesResponse{Total: int32(total)}
	for _, item := range items {
		out.Items = append(out.Items, promptTemplateProto(item))
	}
	return out, nil
}

func (uc *PromptTemplateUsecase) Delete(ctx context.Context, req *v1.DeletePromptTemplateRequest) (*v1.PromptTemplate, error) {
	if _, _, err := ResourceIdentity(ctx); err != nil {
		return nil, err
	}
	item, err := uc.repo.FindPromptTemplate(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := uc.repo.DeletePromptTemplate(ctx, req.GetId()); err != nil {
		return nil, err
	}
	item.Status = 3
	return promptTemplateProto(item), nil
}

func promptTemplateProto(item *ent.PromptTemplate) *v1.PromptTemplate {
	return &v1.PromptTemplate{Id: item.ID, TenantId: item.TenantID, Name: item.Name, Content: item.Content, Status: item.Status, CreatorId: item.CreatorID, CreatedAt: timestamppb.New(item.CreatedAt), UpdatedAt: timestamppb.New(item.UpdatedAt)}
}
