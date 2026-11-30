package delivery

import (
	"context"
	"log/slog"
	"regexp"
	"strings"
	"text/template"

	v1 "github.com/aqcool/cool-platform/api/gen/message/v1"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TemplateChannel is the channel of template.
type TemplateChannel int

const (
	TemplateChannelNotification TemplateChannel = 1 // 站内信
	TemplateChannelEmail        TemplateChannel = 2 // 邮件
	TemplateChannelSMS          TemplateChannel = 3 // 短信
)

// TemplateStatus is the status of template.
type TemplateStatus int

const (
	TemplateStatusEnabled  TemplateStatus = 1 // 启用
	TemplateStatusDisabled TemplateStatus = 2 // 禁用
)

// TemplateRepo is the template repository interface.
type TemplateRepo interface {
	Create(ctx context.Context, template *ent.Template) (*ent.Template, error)
	Update(ctx context.Context, template *ent.Template) (*ent.Template, error)
	FindByID(ctx context.Context, id int64) (*ent.Template, error)
	FindByCode(ctx context.Context, tenantID int64, code string) (*ent.Template, error)
	ExistsByCode(ctx context.Context, tenantID int64, code string) (bool, error)
	List(ctx context.Context, tenantID int64, opts ...biz.ListOption) ([]*ent.Template, int32, error)
	Delete(ctx context.Context, id int64) error
}

// TemplateUsecase is the template usecase.
type TemplateUsecase struct {
	repo TemplateRepo
	log  *slog.Logger
}

// NewTemplateUsecase creates a new TemplateUsecase.
func NewTemplateUsecase(repo TemplateRepo, logger *slog.Logger) *TemplateUsecase {
	return &TemplateUsecase{
		repo: repo,
		log:  logger,
	}
}

// CreateTemplate creates a new template.
func (uc *TemplateUsecase) CreateTemplate(ctx context.Context, template *ent.Template) (*ent.Template, error) {
	// Check if code already exists
	exists, err := uc.repo.ExistsByCode(ctx, template.TenantID, template.Code)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrTemplateCodeExists
	}

	// Extract variables from content if not provided
	if template.Variables == nil || *template.Variables == "" {
		variables := uc.extractVariables(template.Content)
		if template.Subject != nil {
			variables = append(variables, uc.extractVariables(*template.Subject)...)
		}
		variables = uniqueStrings(variables)
		if len(variables) > 0 {
			// Store as JSON array string
			varStr := "[" + strings.Join(variables, ",") + "]"
			template.Variables = &varStr
		}
	}

	return uc.repo.Create(ctx, template)
}

// UpdateTemplate updates a template.
func (uc *TemplateUsecase) UpdateTemplate(ctx context.Context, template *ent.Template) (*ent.Template, error) {
	return uc.repo.Update(ctx, template)
}

// GetTemplate gets a template by ID.
func (uc *TemplateUsecase) GetTemplate(ctx context.Context, id int64) (*ent.Template, error) {
	return uc.repo.FindByID(ctx, id)
}

// GetTemplateByCode gets a template by code.
func (uc *TemplateUsecase) GetTemplateByCode(ctx context.Context, tenantID int64, code string) (*ent.Template, error) {
	return uc.repo.FindByCode(ctx, tenantID, code)
}

// ListTemplates lists templates.
func (uc *TemplateUsecase) ListTemplates(ctx context.Context, tenantID int64, opts ...biz.ListOption) ([]*ent.Template, int32, error) {
	return uc.repo.List(ctx, tenantID, opts...)
}

// DeleteTemplate deletes a template.
func (uc *TemplateUsecase) DeleteTemplate(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}

// RenderTemplate renders a template with variables.
func (uc *TemplateUsecase) RenderTemplate(ctx context.Context, tenantID int64, code string, variables map[string]string) (string, *string, error) {
	template, err := uc.repo.FindByCode(ctx, tenantID, code)
	if err != nil {
		return "", nil, err
	}

	if template.Status == int(TemplateStatusDisabled) {
		return "", nil, ErrTemplateNotFound
	}

	content, err := uc.render(template.Content, variables)
	if err != nil {
		return "", nil, err
	}

	var subject *string
	if template.Subject != nil {
		s, err := uc.render(*template.Subject, variables)
		if err != nil {
			return "", nil, err
		}
		subject = &s
	}

	return content, subject, nil
}

// PreviewTemplate previews a template with variables.
func (uc *TemplateUsecase) PreviewTemplate(ctx context.Context, tenantID int64, code string, variables map[string]string) (string, *string, error) {
	return uc.RenderTemplate(ctx, tenantID, code, variables)
}

// render renders a template string with variables.
func (uc *TemplateUsecase) render(content string, variables map[string]string) (string, error) {
	// Simple variable replacement: {{variable}} -> value
	result := content
	for k, v := range variables {
		result = strings.ReplaceAll(result, "{{"+k+"}}", v)
	}

	// Also support Go template syntax
	tmpl, err := template.New("content").Parse(result)
	if err != nil {
		// If parsing fails, return the simple replaced version
		return result, nil
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, variables); err != nil {
		return result, nil
	}

	return buf.String(), nil
}

// extractVariables extracts variable names from template content.
// Variables are in the format {{.variable}} or {{variable}}
func (uc *TemplateUsecase) extractVariables(content string) []string {
	// Match both {{.variable}} and {{variable}} patterns
	re := regexp.MustCompile(`\{\{\.?(\w+)\}\}`)
	matches := re.FindAllStringSubmatch(content, -1)

	variables := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) > 1 {
			variables = append(variables, match[1])
		}
	}
	return variables
}

// uniqueStrings returns unique strings from a slice.
func uniqueStrings(strs []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)
	for _, s := range strs {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}

// getDefaultVariables returns default values for common variables.
func (uc *TemplateUsecase) getDefaultVariables(variables []string) map[string]string {
	defaults := make(map[string]string)
	for _, v := range variables {
		switch v {
		case "username":
			defaults[v] = "用户"
		case "name":
			defaults[v] = "用户"
		case "code":
			defaults[v] = "123456"
		case "expire_minutes":
			defaults[v] = "5"
		case "email":
			defaults[v] = "user@example.com"
		case "order_id":
			defaults[v] = "ORD123456"
		case "delivery_date":
			defaults[v] = "2024-01-01"
		case "reset_link":
			defaults[v] = "https://example.com/reset?token=xxx"
		case "amount":
			defaults[v] = "100.00"
		case "title":
			defaults[v] = "标题"
		case "message":
			defaults[v] = "消息内容"
		default:
			defaults[v] = "示例值"
		}
	}
	return defaults
}

// CreateTemplateWithAuth creates a template with auth check.
func (uc *TemplateUsecase) CreateTemplateWithAuth(ctx context.Context, req *v1.CreateTemplateRequest) (*v1.Template, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	template := &ent.Template{
		TenantID:    tenantID,
		Code:        req.Code,
		Name:        req.Name,
		Channel:     int(req.Channel),
		Subject:     biz.OptionalString(req.Subject),
		Content:     req.Content,
		Variables:   biz.OptionalString(req.Variables),
		Description: biz.OptionalString(req.Description),
		Status:      int(TemplateStatusEnabled),
	}

	result, err := uc.CreateTemplate(ctx, template)
	if err != nil {
		return nil, err
	}

	return convertTemplateToProto(result), nil
}

// UpdateTemplateWithAuth updates a template with auth check.
func (uc *TemplateUsecase) UpdateTemplateWithAuth(ctx context.Context, req *v1.UpdateTemplateRequest) (*v1.Template, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	// Get existing template to check tenant
	existing, err := uc.GetTemplate(ctx, req.Template.Id)
	if err != nil {
		return nil, err
	}

	if existing.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}

	template := &ent.Template{
		ID:          req.Template.Id,
		TenantID:    tenantID,
		Name:        req.Template.Name,
		Channel:     int(req.Template.Channel),
		Subject:     biz.OptionalString(req.Template.Subject),
		Content:     req.Template.Content,
		Variables:   biz.OptionalString(req.Template.Variables),
		Description: biz.OptionalString(req.Template.Description),
	}
	if req.Template.Status > 0 {
		template.Status = int(req.Template.Status)
	}

	result, err := uc.UpdateTemplate(ctx, template)
	if err != nil {
		return nil, err
	}

	return convertTemplateToProto(result), nil
}

// GetTemplateWithAuth gets a template with auth check.
func (uc *TemplateUsecase) GetTemplateWithAuth(ctx context.Context, req *v1.GetTemplateRequest) (*v1.Template, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	template, err := uc.GetTemplate(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if template.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}

	return convertTemplateToProto(template), nil
}

// GetTemplateByCodeWithAuth gets a template by code with auth check.
func (uc *TemplateUsecase) GetTemplateByCodeWithAuth(ctx context.Context, req *v1.GetTemplateByCodeRequest) (*v1.Template, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	template, err := uc.GetTemplateByCode(ctx, tenantID, req.Code)
	if err != nil {
		return nil, err
	}

	return convertTemplateToProto(template), nil
}

// ListTemplatesWithAuth lists templates with auth check.
func (uc *TemplateUsecase) ListTemplatesWithAuth(ctx context.Context, req *v1.ListTemplatesRequest) (*v1.ListTemplatesResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	offset := int((page - 1) * pageSize)

	templates, total, err := uc.ListTemplates(ctx, tenantID,
		biz.ListLimit(int(pageSize)),
		biz.ListOffset(offset),
	)
	if err != nil {
		return nil, err
	}

	templateSet := &v1.ListTemplatesResponse{
		Items: make([]*v1.Template, len(templates)),
		Total: total,
	}
	for i, t := range templates {
		templateSet.Items[i] = convertTemplateToProto(t)
	}

	return templateSet, nil
}

// DeleteTemplateWithAuth deletes a template with auth check.
func (uc *TemplateUsecase) DeleteTemplateWithAuth(ctx context.Context, req *v1.DeleteTemplateRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	// Get existing template to check tenant
	existing, err := uc.GetTemplate(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if existing.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}

	// Don't allow deleting builtin templates
	if existing.IsBuiltin {
		return nil, ErrBuiltinTemplateProtected
	}

	err = uc.DeleteTemplate(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// PreviewTemplateWithAuth previews a template with auth check.
func (uc *TemplateUsecase) PreviewTemplateWithAuth(ctx context.Context, req *v1.PreviewTemplateRequest) (*v1.PreviewTemplateResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID

	content, subject, err := uc.PreviewTemplate(ctx, tenantID, req.Code, req.Variables)
	if err != nil {
		return nil, err
	}

	response := &v1.PreviewTemplateResponse{
		RenderedContent: content,
	}
	if subject != nil {
		response.Subject = *subject
	}

	return response, nil
}

// convertTemplateToProto converts a Template to v1.Template.
func convertTemplateToProto(t *ent.Template) *v1.Template {
	template := &v1.Template{
		Id:        t.ID,
		TenantId:  t.TenantID,
		Code:      t.Code,
		Name:      t.Name,
		Channel:   int32(t.Channel),
		Content:   t.Content,
		IsBuiltin: t.IsBuiltin,
		Status:    int32(t.Status),
		CreatedAt: timestamppb.New(t.CreatedAt),
		UpdatedAt: timestamppb.New(t.UpdatedAt),
	}
	if t.Subject != nil {
		template.Subject = *t.Subject
	}
	if t.Variables != nil {
		template.Variables = *t.Variables
	}
	if t.Description != nil {
		template.Description = *t.Description
	}
	return template
}
