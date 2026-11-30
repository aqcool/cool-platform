package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
)

type SkillService struct {
	v1.UnimplementedSkillServiceServer
	uc *biz.SkillUsecase
}

func NewSkillService(uc *biz.SkillUsecase) *SkillService { return &SkillService{uc: uc} }

func (s *SkillService) CreateSkill(ctx context.Context, req *v1.CreateSkillRequest) (*v1.Skill, error) {
	return s.uc.Create(ctx, req)
}

func (s *SkillService) GetSkill(ctx context.Context, req *v1.GetSkillRequest) (*v1.Skill, error) {
	return s.uc.Get(ctx, req)
}

func (s *SkillService) UpdateSkill(ctx context.Context, req *v1.UpdateSkillRequest) (*v1.Skill, error) {
	return s.uc.Update(ctx, req)
}

func (s *SkillService) ListSkills(ctx context.Context, req *v1.ListSkillsRequest) (*v1.ListSkillsResponse, error) {
	return s.uc.List(ctx, req)
}

func (s *SkillService) DeleteSkill(ctx context.Context, req *v1.DeleteSkillRequest) (*v1.Skill, error) {
	return s.uc.Delete(ctx, req)
}
