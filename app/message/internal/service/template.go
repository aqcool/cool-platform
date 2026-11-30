package service

import (
	"context"
	"log/slog"

	v1 "github.com/aqcool/cool-platform/api/gen/message/v1"
	deliverybiz "github.com/aqcool/cool-platform/app/message/internal/biz/delivery"
	"google.golang.org/protobuf/types/known/emptypb"
)

type TemplateService struct {
	v1.UnimplementedTemplateServiceServer

	uc  *deliverybiz.TemplateUsecase
	log *slog.Logger
}

// NewTemplateService creates a new TemplateService.
func NewTemplateService(uc *deliverybiz.TemplateUsecase, logger *slog.Logger) *TemplateService {
	return &TemplateService{
		uc:  uc,
		log: logger,
	}
}

// CreateTemplate creates a template.
func (s *TemplateService) CreateTemplate(ctx context.Context, req *v1.CreateTemplateRequest) (*v1.Template, error) {
	return s.uc.CreateTemplateWithAuth(ctx, req)
}

// UpdateTemplate updates a template.
func (s *TemplateService) UpdateTemplate(ctx context.Context, req *v1.UpdateTemplateRequest) (*v1.Template, error) {
	return s.uc.UpdateTemplateWithAuth(ctx, req)
}

// GetTemplate gets a template.
func (s *TemplateService) GetTemplate(ctx context.Context, req *v1.GetTemplateRequest) (*v1.Template, error) {
	return s.uc.GetTemplateWithAuth(ctx, req)
}

// GetTemplateByCode gets a template by code.
func (s *TemplateService) GetTemplateByCode(ctx context.Context, req *v1.GetTemplateByCodeRequest) (*v1.Template, error) {
	return s.uc.GetTemplateByCodeWithAuth(ctx, req)
}

// ListTemplates lists templates.
func (s *TemplateService) ListTemplates(ctx context.Context, req *v1.ListTemplatesRequest) (*v1.ListTemplatesResponse, error) {
	return s.uc.ListTemplatesWithAuth(ctx, req)
}

// DeleteTemplate deletes a template.
func (s *TemplateService) DeleteTemplate(ctx context.Context, req *v1.DeleteTemplateRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteTemplateWithAuth(ctx, req)
}

// PreviewTemplate previews a template.
func (s *TemplateService) PreviewTemplate(ctx context.Context, req *v1.PreviewTemplateRequest) (*v1.PreviewTemplateResponse, error) {
	return s.uc.PreviewTemplateWithAuth(ctx, req)
}
