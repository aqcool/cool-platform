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

type SkillRepo interface {
	FindSkill(context.Context, int64) (*ent.Skill, error)
	FindSkillByName(context.Context, string) (*ent.Skill, error)
	ListActiveSkills(context.Context) ([]*ent.Skill, error)
	ListSkills(context.Context, filtering.Filter, ordering.OrderBy, ...querybiz.ListOption) ([]*ent.Skill, int, error)
	CreateSkill(context.Context, *ent.Skill) (*ent.Skill, error)
	UpdateSkill(context.Context, *ent.Skill) (*ent.Skill, error)
	DeleteSkill(context.Context, int64) error
}

type SkillUsecase struct{ repo SkillRepo }

func NewSkillUsecase(repo SkillRepo) *SkillUsecase { return &SkillUsecase{repo: repo} }

func (uc *SkillUsecase) Create(ctx context.Context, req *v1.CreateSkillRequest) (*v1.Skill, error) {
	tenantID, creatorID, err := ResourceIdentity(ctx)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.GetName())
	description := strings.TrimSpace(req.GetDescription())
	content := strings.TrimSpace(req.GetContent())
	if name == "" || description == "" || content == "" {
		return nil, errors.BadRequest("SKILL_INVALID", "名称、描述和内容不能为空")
	}
	docs, err := NormalizeSkillFilesJSON(req.GetDocsJson())
	if err != nil {
		return nil, errors.BadRequest("SKILL_FILES_INVALID", err.Error())
	}
	item, err := uc.repo.CreateSkill(ctx, &ent.Skill{TenantID: tenantID, CreatorID: creatorID, Name: name, Description: description, Content: content, DocsJSON: docs, Status: 1})
	if err != nil {
		return nil, err
	}
	return skillProto(item), nil
}

func (uc *SkillUsecase) Get(ctx context.Context, req *v1.GetSkillRequest) (*v1.Skill, error) {
	if _, _, err := ResourceIdentity(ctx); err != nil {
		return nil, err
	}
	item, err := uc.repo.FindSkill(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return skillProto(item), nil
}

func (uc *SkillUsecase) Update(ctx context.Context, req *v1.UpdateSkillRequest) (*v1.Skill, error) {
	if _, _, err := ResourceIdentity(ctx); err != nil {
		return nil, err
	}
	item, err := uc.repo.FindSkill(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		item.Name = strings.TrimSpace(req.GetName())
	}
	if req.Description != nil {
		item.Description = strings.TrimSpace(req.GetDescription())
	}
	if req.Content != nil {
		item.Content = strings.TrimSpace(req.GetContent())
	}
	if req.DocsJson != nil {
		item.DocsJSON = req.GetDocsJson()
	}
	if req.Status != nil {
		item.Status = req.GetStatus()
	}
	if item.Name == "" || item.Description == "" || item.Content == "" {
		return nil, errors.BadRequest("SKILL_INVALID", "名称、描述和内容不能为空")
	}
	item.DocsJSON, err = NormalizeSkillFilesJSON(item.DocsJSON)
	if err != nil {
		return nil, errors.BadRequest("SKILL_FILES_INVALID", err.Error())
	}
	updated, err := uc.repo.UpdateSkill(ctx, item)
	if err != nil {
		return nil, err
	}
	return skillProto(updated), nil
}

func (uc *SkillUsecase) List(ctx context.Context, req *v1.ListSkillsRequest) (*v1.ListSkillsResponse, error) {
	if _, _, err := ResourceIdentity(ctx); err != nil {
		return nil, err
	}
	filter, orderBy, err := ParseResourceList(req)
	if err != nil {
		return nil, err
	}
	items, total, err := uc.repo.ListSkills(ctx, filter, orderBy, querybiz.WithPage(querybiz.DefaultPage(req.GetPage()), querybiz.DefaultPageSize(req.GetPageSize())))
	if err != nil {
		return nil, err
	}
	out := &v1.ListSkillsResponse{Total: int32(total)}
	for _, item := range items {
		out.Items = append(out.Items, skillProto(item))
	}
	return out, nil
}

func (uc *SkillUsecase) Delete(ctx context.Context, req *v1.DeleteSkillRequest) (*v1.Skill, error) {
	if _, _, err := ResourceIdentity(ctx); err != nil {
		return nil, err
	}
	item, err := uc.repo.FindSkill(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := uc.repo.DeleteSkill(ctx, req.GetId()); err != nil {
		return nil, err
	}
	item.Status = 3
	return skillProto(item), nil
}

func skillProto(item *ent.Skill) *v1.Skill {
	return &v1.Skill{Id: item.ID, TenantId: item.TenantID, Name: item.Name, Description: item.Description, Content: item.Content, DocsJson: item.DocsJSON, Status: item.Status, CreatorId: item.CreatorID, CreatedAt: timestamppb.New(item.CreatedAt), UpdatedAt: timestamppb.New(item.UpdatedAt)}
}
