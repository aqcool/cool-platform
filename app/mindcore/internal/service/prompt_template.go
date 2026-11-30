package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
)

type PromptTemplateService struct {
	v1.UnimplementedPromptTemplateServiceServer
	uc *biz.PromptTemplateUsecase
}

func NewPromptTemplateService(uc *biz.PromptTemplateUsecase) *PromptTemplateService {
	return &PromptTemplateService{uc: uc}
}

func (s *PromptTemplateService) CreatePromptTemplate(ctx context.Context, req *v1.CreatePromptTemplateRequest) (*v1.PromptTemplate, error) {
	return s.uc.Create(ctx, req)
}
func (s *PromptTemplateService) GetPromptTemplate(ctx context.Context, req *v1.GetPromptTemplateRequest) (*v1.PromptTemplate, error) {
	return s.uc.Get(ctx, req)
}
func (s *PromptTemplateService) UpdatePromptTemplate(ctx context.Context, req *v1.UpdatePromptTemplateRequest) (*v1.PromptTemplate, error) {
	return s.uc.Update(ctx, req)
}
func (s *PromptTemplateService) ListPromptTemplates(ctx context.Context, req *v1.ListPromptTemplatesRequest) (*v1.ListPromptTemplatesResponse, error) {
	return s.uc.List(ctx, req)
}
func (s *PromptTemplateService) DeletePromptTemplate(ctx context.Context, req *v1.DeletePromptTemplateRequest) (*v1.PromptTemplate, error) {
	return s.uc.Delete(ctx, req)
}
