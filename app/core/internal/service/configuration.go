package service

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/protobuf/types/known/emptypb"
)

// ConfigurationService is a configuration service.
type ConfigurationService struct {
	v1.UnimplementedConfigurationServiceServer
	uc       *biz.ConfigurationUsecase
	resolver middleware.TenantResolver
}

// NewConfigurationService creates a new configuration service.
func NewConfigurationService(uc *biz.ConfigurationUsecase, resolver middleware.TenantResolver) *ConfigurationService {
	return &ConfigurationService{
		uc:       uc,
		resolver: resolver,
	}
}

// GetConfiguration retrieves a configuration by key.
func (s *ConfigurationService) GetConfiguration(ctx context.Context, req *v1.GetConfigurationRequest) (*v1.Configuration, error) {
	return s.uc.GetConfigurationWithAuth(ctx, req)
}

// GetConfigurationByGroup retrieves configurations by group.
func (s *ConfigurationService) GetConfigurationByGroup(ctx context.Context, req *v1.GetConfigurationByGroupRequest) (*v1.ConfigurationList, error) {
	return s.uc.GetConfigurationByGroupWithAuth(ctx, req)
}

// ListConfigurations lists configurations with pagination.
func (s *ConfigurationService) ListConfigurations(ctx context.Context, req *v1.ListConfigurationsRequest) (*v1.ConfigurationList, error) {
	return s.uc.ListConfigurationsWithAuth(ctx, req)
}

// CreateConfiguration creates a new configuration.
func (s *ConfigurationService) CreateConfiguration(ctx context.Context, req *v1.Configuration) (*v1.Configuration, error) {
	return s.uc.CreateConfigurationWithAuth(ctx, req)
}

// UpdateConfiguration updates an existing configuration.
func (s *ConfigurationService) UpdateConfiguration(ctx context.Context, req *v1.Configuration) (*v1.Configuration, error) {
	return s.uc.UpdateConfigurationWithAuth(ctx, req)
}

// DeleteConfiguration deletes a configuration by key.
func (s *ConfigurationService) DeleteConfiguration(ctx context.Context, req *v1.DeleteConfigurationRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteConfigurationWithAuth(ctx, req)
}

// BatchUpdateConfigurations updates multiple configurations in a batch.
func (s *ConfigurationService) BatchUpdateConfigurations(ctx context.Context, req *v1.BatchUpdateConfigurationsRequest) (*v1.ConfigurationList, error) {
	return s.uc.BatchUpdateConfigurationsWithAuth(ctx, req)
}

// PublicLoginConfigHandler HTTP handler for public login config
func (s *ConfigurationService) PublicLoginConfigHandler(ctx http.Context) error {
	w := ctx.Response()
	r := ctx.Request()
	reqCtx := r.Context()

	// 从上下文获取租户ID
	tenantID := int64(0)
	if a, ok := auth.FromContext(reqCtx); ok && a.TenantID > 0 {
		tenantID = a.TenantID
	} else if slug := getTenantSlugFromRequest(ctx); slug != "" {
		// 从域名或Header获取租户标识
		if id, status, err := s.resolver.ResolveBySlug(reqCtx, slug); err == nil && status == 1 {
			tenantID = id
		}
	}

	configs, err := s.uc.GetConfigurationByGroup(reqCtx, tenantID, biz.ConfigurationGroupLogin)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(500)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":    500,
			"message": err.Error(),
		})
		return nil
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(buildPublicLoginConfig(configs))
	return nil
}

// getTenantSlugFromRequest 从HTTP请求获取租户标识
func getTenantSlugFromRequest(ctx http.Context) string {
	r := ctx.Request()

	// 1. 从Header获取
	if slug := r.Header.Get("X-Tenant-Slug"); slug != "" {
		return slug
	}

	// 2. 从域名获取
	host := r.Host
	if host == "" {
		return ""
	}
	host = strings.Split(host, ":")[0]
	parts := strings.Split(host, ".")
	if len(parts) >= 1 && parts[0] != "www" && parts[0] != "api" {
		return parts[0]
	}

	return ""
}

func buildPublicLoginConfig(configs []*ent.Configuration) map[string]any {
	result := map[string]any{
		"register_enable":  1,
		"captcha_enable":   1,
		"captcha_type":     1,
		"avatar":           "",
		"role_id":          nil,
		"dept_id":          nil,
		"post_ids":         []string{},
		"protocol":         "",
		"policy":           "",
		"sso_enable":       2,
		"sso_method":       "",
		"redirect_url":     "",
		"sso_jwt_secret":   "",
		"i18n_switch":      false,
		"default_language": "zh-CN",
		"projectName":      "Cool Platform",
	}

	for _, config := range configs {
		value := config.ConfigValue
		if value == "" {
			value = config.DefaultValue
		}

		switch config.Key {
		case "login.register_enable":
			result["register_enable"] = parsePublicInt(value, 1)
		case "login.captcha_enable":
			result["captcha_enable"] = parsePublicInt(value, 1)
		case "login.captcha_type":
			result["captcha_type"] = parsePublicInt(value, 1)
		case "login.avatar":
			result["avatar"] = value
		case "login.role_id":
			result["role_id"] = parseOptionalPublicInt(value)
		case "login.dept_id":
			result["dept_id"] = parseOptionalPublicInt(value)
		case "login.post_ids":
			result["post_ids"] = parsePublicArray(value)
		case "login.protocol":
			result["protocol"] = value
		case "login.policy":
			result["policy"] = value
		case "login.sso_enable":
			result["sso_enable"] = parsePublicInt(value, 2)
		case "login.sso_method":
			result["sso_method"] = value
		case "login.redirect_url":
			result["redirect_url"] = value
		case "login.sso_jwt_secret":
			// 敏感字段不返回给前端
			result["sso_jwt_secret"] = ""
		case "login.i18n_switch":
			result["i18n_switch"] = parsePublicBool(value)
		case "login.default_language":
			result["default_language"] = value
		case "login.project_name":
			result["projectName"] = value
		}
	}

	return result
}

func parsePublicInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func parseOptionalPublicInt(value string) any {
	if value == "" {
		return nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return nil
	}
	return parsed
}

func parsePublicBool(value string) bool {
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return parsed
}

func parsePublicArray(value string) []int {
	if value == "" {
		return []int{}
	}

	var raw []any
	if err := json.Unmarshal([]byte(value), &raw); err != nil {
		return []int{}
	}

	result := make([]int, 0, len(raw))
	for _, item := range raw {
		switch typed := item.(type) {
		case float64:
			result = append(result, int(typed))
		case string:
			if parsed, err := strconv.Atoi(typed); err == nil {
				result = append(result, parsed)
			}
		case int:
			result = append(result, typed)
		case int64:
			result = append(result, int(typed))
		}
	}
	return result
}
