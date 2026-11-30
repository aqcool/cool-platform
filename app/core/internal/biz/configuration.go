package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	ConfigurationGroupBasic    = "basic"
	ConfigurationGroupLogin    = "login"
	ConfigurationGroupStorage  = "storage"
	ConfigurationGroupPreview  = "preview"
	ConfigurationGroupSecurity = "security"
)

// 安全配置项 Key（存入 security 分组）
const (
	ConfigSecurityIPBlacklist            = "security.ip_blacklist"             // IP 黑名单（JSON 数组）
	ConfigSecurityIPWhitelist            = "security.ip_whitelist"             // IP 白名单（JSON 数组）
	ConfigSecurityMaxLoginAttempts       = "security.max_login_attempts"       // 最大登录尝试次数
	ConfigSecurityLockoutDuration        = "security.lockout_duration"         // 账户锁定时长（分钟）
	ConfigSecuritySessionTimeout         = "security.session_timeout"          // 会话超时（分钟）
	ConfigSecurityPasswordMinLength      = "security.password_min_length"      // 密码最小长度
	ConfigSecurityPasswordRequireSpecial = "security.password_require_special" // 密码需含特殊字符
	ConfigSecurityPasswordHistoryCount   = "security.password_history_count"   // 禁止复用的历史密码数量
	ConfigSecurityPasswordMaxAgeDays     = "security.password_max_age_days"    // 密码最长使用天数（0=关闭）
	ConfigSecurityPasswordReminderDays   = "security.password_reminder_days"   // 到期前提醒天数
)

// MFA 配置项 Key（存入 login 分组）
const (
	ConfigMfaEnable              = "login.mfa_enable"                // MFA 策略开关（2=关闭, 1=开启）
	ConfigMfaTriggerNewDevice    = "login.mfa_trigger_new_device"    // 新设备触发（1=开启, 0=关闭）
	ConfigMfaTriggerNewIP        = "login.mfa_trigger_new_ip"        // 新 IP 触发（1=开启, 0=关闭）
	ConfigMfaTriggerBlacklist    = "login.mfa_trigger_blacklist"     // 黑名单触发（1=开启, 0=关闭）
	ConfigMfaRiskThreshold       = "login.mfa_risk_threshold"        // 风险评分阈值（0-100）
	ConfigMfaSensitiveActions    = "login.mfa_sensitive_actions"     // 敏感操作列表（JSON 数组）
	ConfigMfaMethods             = "login.mfa_methods"               // 验证方式（JSON 数组）
	ConfigMfaTrustDays           = "login.mfa_trust_days"            // 可信设备有效期（天）
	ConfigMfaIPWhitelist         = "login.mfa_ip_whitelist"          // IP 白名单（JSON 数组）
	ConfigMfaGeoAllowedCountries = "login.mfa_geo_allowed_countries" // 允许的国家列表（JSON 数组）
)

var AllConfigurationGroups = []string{
	ConfigurationGroupBasic,
	ConfigurationGroupLogin,
	ConfigurationGroupStorage,
	ConfigurationGroupPreview,
	ConfigurationGroupSecurity,
}

// storage 分组配置项 Key
const (
	ConfigStorageEndpoint       = "storage.endpoint"
	ConfigStorageAccessKey      = "storage.access_key"
	ConfigStorageSecretKey      = "storage.secret_key"
	ConfigStorageBucket         = "storage.bucket"
	ConfigStorageRegion         = "storage.region"
	ConfigStorageUseSSL         = "storage.use_ssl"
	ConfigStorageUploadExpire   = "storage.upload_expire"
	ConfigStorageDownloadExpire = "storage.download_expire"
	ConfigStorageIsCustom       = "storage.is_custom"
)

func IsValidConfigurationGroup(group string) bool {
	for _, candidate := range AllConfigurationGroups {
		if candidate == group {
			return true
		}
	}
	return false
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// tenantIDFromContext 从上下文获取租户ID，未认证时返回0（全局配置）。
func tenantIDFromContext(ctx context.Context) int64 {
	if claims, ok := authn.FromContext(ctx); ok {
		return claims.TenantID
	}
	return 0
}

// ConfigurationFilter is the filter for listing configurations.
type ConfigurationFilter struct {
	TenantID int64
	Group    string
	Key      string
	Name     string
	Status   *int
}

// ConfigurationRepo is a Configuration repo.
type ConfigurationRepo interface {
	FindByKey(ctx context.Context, tenantID int64, key string) (*ent.Configuration, error)
	FindByGroup(ctx context.Context, tenantID int64, group string) ([]*ent.Configuration, error)
	List(ctx context.Context, filter *ConfigurationFilter, offset, limit int) ([]*ent.Configuration, int64, error)
	Create(ctx context.Context, config *ent.Configuration) (*ent.Configuration, error)
	Update(ctx context.Context, config *ent.Configuration) (*ent.Configuration, error)
	BatchUpdate(ctx context.Context, configs []*ent.Configuration) ([]*ent.Configuration, error)
	Delete(ctx context.Context, tenantID int64, key string) error

	GetCachedValue(ctx context.Context, tenantID int64, key string) (string, bool, error)
	SetCachedValue(ctx context.Context, tenantID int64, key, value string, ttl time.Duration) error
	DeleteCachedValue(ctx context.Context, tenantID int64, key string) error
	DeleteCachedGroup(ctx context.Context, tenantID int64, group string) error
}

// ConfigurationUsecase is a Configuration usecase.
type ConfigurationUsecase struct {
	repo     ConfigurationRepo
	resolver middleware.TenantResolver
	log      *slog.Logger
}

// NewConfigurationUsecase new a Configuration usecase.
func NewConfigurationUsecase(repo ConfigurationRepo, resolver middleware.TenantResolver, logger *slog.Logger) *ConfigurationUsecase {
	return &ConfigurationUsecase{
		repo:     repo,
		resolver: resolver,
		log:      logger,
	}
}

// getConfigurationByGroup retrieves configurations by group (private method).
func (uc *ConfigurationUsecase) getConfigurationByGroup(ctx context.Context, tenantID int64, group string) ([]*ent.Configuration, error) {
	if !IsValidConfigurationGroup(group) {
		return nil, ErrInvalidConfigurationGroup
	}
	return uc.repo.FindByGroup(ctx, tenantID, group)
}

// listConfigurations lists configurations with pagination (private method).
func (uc *ConfigurationUsecase) listConfigurations(ctx context.Context, filter *ConfigurationFilter, offset, limit int) ([]*ent.Configuration, int64, error) {
	if filter != nil && filter.Group != "" && !IsValidConfigurationGroup(filter.Group) {
		return nil, 0, ErrInvalidConfigurationGroup
	}
	return uc.repo.List(ctx, filter, offset, limit)
}

// createConfiguration creates a new configuration (private method).
func (uc *ConfigurationUsecase) createConfiguration(ctx context.Context, config *ent.Configuration) (*ent.Configuration, error) {
	if !IsValidConfigurationGroup(config.Group) {
		return nil, ErrInvalidConfigurationGroup
	}

	if err := uc.validateValue(config.Type, config.ConfigValue); err != nil {
		return nil, err
	}

	created, err := uc.repo.Create(ctx, config)
	if err != nil {
		return nil, err
	}

	uc.log.Info(fmt.Sprintf("Configuration created: tenant_id=%d, key=%s", config.TenantID, config.Key))
	return created, nil
}

// updateConfiguration updates an existing configuration (private method).
func (uc *ConfigurationUsecase) updateConfiguration(ctx context.Context, config *ent.Configuration) (*ent.Configuration, error) {
	existing, err := uc.repo.FindByKey(ctx, config.TenantID, config.Key)
	if err != nil {
		return nil, err
	}

	if err := uc.validateValue(existing.Type, config.ConfigValue); err != nil {
		return nil, err
	}

	config.ID = existing.ID
	if config.Group == "" {
		config.Group = existing.Group
	}
	if config.Name == "" {
		config.Name = existing.Name
	}
	if config.Type == "" {
		config.Type = existing.Type
	}
	if config.DefaultValue == "" {
		config.DefaultValue = existing.DefaultValue
	}
	if config.Sort == 0 {
		config.Sort = existing.Sort
	}
	if config.Tip == "" {
		config.Tip = existing.Tip
	}
	if config.Status == 0 {
		config.Status = existing.Status
	}
	updated, err := uc.repo.Update(ctx, config)
	if err != nil {
		return nil, err
	}

	if err := uc.repo.DeleteCachedValue(ctx, config.TenantID, config.Key); err != nil {
		uc.log.Warn(fmt.Sprintf("Failed to clear cache for key config:%d:%s: %v", config.TenantID, config.Key, err))
	}

	uc.log.Info(fmt.Sprintf("Configuration updated: tenant_id=%d, key=%s", config.TenantID, config.Key))
	return updated, nil
}

// deleteConfiguration deletes a configuration by key (private method).
func (uc *ConfigurationUsecase) deleteConfiguration(ctx context.Context, tenantID int64, key string) error {
	config, err := uc.repo.FindByKey(ctx, tenantID, key)
	if err != nil {
		return err
	}

	if config.IsDefault == 1 {
		return errors.BadRequest("CONFIG", "不能删除系统默认配置")
	}

	if err := uc.repo.Delete(ctx, tenantID, key); err != nil {
		return err
	}

	if err := uc.repo.DeleteCachedValue(ctx, tenantID, key); err != nil {
		uc.log.Warn(fmt.Sprintf("Failed to clear cache for key config:%d:%s: %v", tenantID, key, err))
	}

	uc.log.Info(fmt.Sprintf("Configuration deleted: tenant_id=%d, key=%s", tenantID, key))
	return nil
}

// batchUpdateConfigurations updates multiple configurations in a batch (private method).
func (uc *ConfigurationUsecase) batchUpdateConfigurations(ctx context.Context, tenantID int64, configs []*ent.Configuration) ([]*ent.Configuration, error) {
	if len(configs) == 0 {
		return nil, errors.BadRequest("CONFIG", "批量配置不能为空")
	}

	var group string
	normalized := make([]*ent.Configuration, 0, len(configs))
	for _, config := range configs {
		if config == nil || config.Key == "" {
			return nil, errors.BadRequest("CONFIG", "配置键不能为空")
		}

		existing, err := uc.repo.FindByKey(ctx, tenantID, config.Key)
		if err != nil {
			return nil, err
		}

		if group == "" {
			group = existing.Group
		}
		if existing.Group != group {
			return nil, errors.BadRequest("CONFIG", "批量配置必须属于同一配置组")
		}
		if !IsValidConfigurationGroup(existing.Group) {
			return nil, ErrInvalidConfigurationGroup
		}
		if err := uc.validateValue(existing.Type, config.ConfigValue); err != nil {
			return nil, err
		}

		normalized = append(normalized, &ent.Configuration{
			ID:           existing.ID,
			TenantID:     tenantID,
			Group:        existing.Group,
			Name:         existing.Name,
			Type:         existing.Type,
			Key:          existing.Key,
			ConfigValue:  config.ConfigValue,
			DefaultValue: existing.DefaultValue,
			Sort:         existing.Sort,
			Tip:          existing.Tip,
			IsDefault:    existing.IsDefault,
			Status:       existing.Status,
		})
	}

	updated, err := uc.repo.BatchUpdate(ctx, normalized)
	if err != nil {
		return nil, err
	}

	for _, config := range updated {
		if err := uc.repo.DeleteCachedValue(ctx, tenantID, config.Key); err != nil {
			uc.log.Warn(fmt.Sprintf("Failed to clear cache for key config:%d:%s: %v", tenantID, config.Key, err))
		}
	}

	if group != "" {
		if err := uc.repo.DeleteCachedGroup(ctx, tenantID, group); err != nil {
			uc.log.Warn(fmt.Sprintf("Failed to clear cache for group %s: %v", group, err))
		}
	}

	return updated, nil
}

// GetValue retrieves a configuration value by key (with cache).
func (uc *ConfigurationUsecase) GetValue(ctx context.Context, tenantID int64, key string) (string, error) {
	val, hit, err := uc.repo.GetCachedValue(ctx, tenantID, key)
	if err == nil && hit {
		return val, nil
	}
	if err != nil {
		uc.log.Warn(fmt.Sprintf("Failed to get cache for key config:%d:%s: %v", tenantID, key, err))
	}

	config, err := uc.repo.FindByKey(ctx, tenantID, key)
	if err != nil {
		return "", err
	}

	value := config.ConfigValue
	if value == "" {
		value = config.DefaultValue
	}

	if err := uc.repo.SetCachedValue(ctx, tenantID, key, value, 5*time.Minute); err != nil {
		uc.log.Warn(fmt.Sprintf("Failed to cache configuration %s: %v", key, err))
	}

	return value, nil
}

// GetInt retrieves an integer configuration value.
func (uc *ConfigurationUsecase) GetInt(ctx context.Context, tenantID int64, key string) (int64, error) {
	val, err := uc.GetValue(ctx, tenantID, key)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(val, 10, 64)
}

// GetBool retrieves a boolean configuration value.
func (uc *ConfigurationUsecase) GetBool(ctx context.Context, tenantID int64, key string) (bool, error) {
	val, err := uc.GetValue(ctx, tenantID, key)
	if err != nil {
		return false, err
	}
	return strconv.ParseBool(val)
}

// validateValue validates the configuration value based on its type.
func (uc *ConfigurationUsecase) validateValue(configType, value string) error {
	if value == "" {
		return nil
	}

	switch configType {
	case "int":
		if _, err := strconv.ParseInt(value, 10, 64); err != nil {
			return errors.BadRequest("CONFIG", fmt.Sprintf("整数配置值无效：%v", err))
		}
		return nil
	case "uint":
		if _, err := strconv.ParseUint(value, 10, 64); err != nil {
			return errors.BadRequest("CONFIG", fmt.Sprintf("无符号整数配置值无效：%v", err))
		}
		return nil
	case "bool":
		if _, err := strconv.ParseBool(value); err != nil {
			return errors.BadRequest("CONFIG", fmt.Sprintf("布尔配置值无效：%v", err))
		}
		return nil
	case "json":
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(value), &m); err != nil {
			return errors.BadRequest("CONFIG", "JSON 配置值无效")
		}
		return nil
	case "array":
		var a []any
		if err := json.Unmarshal([]byte(value), &a); err != nil {
			return errors.BadRequest("CONFIG", "数组配置值无效")
		}
		return nil
	case "TIMESTAMP":
		if _, err := time.Parse(time.RFC3339, value); err != nil {
			return errors.BadRequest("CONFIG", fmt.Sprintf("时间戳配置值无效：%v", err))
		}
		return nil
	case "date":
		if _, err := time.Parse("2006-01-02", value); err != nil {
			return errors.BadRequest("CONFIG", fmt.Sprintf("日期配置值无效：%v", err))
		}
		return nil
	default:
		if configType == "string" || configType == "" {
			return nil
		}
		return errors.BadRequest("CONFIG", fmt.Sprintf("不支持的配置类型：%s", configType))
	}
}

// GetConfiguration 获取配置
func (uc *ConfigurationUsecase) GetConfiguration(ctx context.Context, req *v1.GetConfigurationRequest) (*v1.Configuration, error) {
	tenantID := tenantIDFromContext(ctx)
	config, err := uc.repo.FindByKey(ctx, tenantID, req.Key)
	if err != nil {
		return nil, err
	}
	return convertConfiguration(config), nil
}

// GetConfigurationValueFromProto 获取配置值（Proto 入口）
func (uc *ConfigurationUsecase) GetConfigurationValueFromProto(ctx context.Context, req *v1.GetConfigurationValueRequest) (*v1.GetConfigurationValueResponse, error) {
	tenantID := tenantIDFromContext(ctx)
	config, err := uc.repo.FindByKey(ctx, tenantID, req.Key)
	if err != nil {
		if errors.IsNotFound(err) && req.Default != "" {
			return &v1.GetConfigurationValueResponse{
				Value: req.Default,
				Type:  "string",
			}, nil
		}
		return nil, err
	}
	val := config.ConfigValue
	if val == "" {
		val = config.DefaultValue
	}
	if val == "" {
		val = req.Default
	}
	return &v1.GetConfigurationValueResponse{
		Value: val,
		Type:  config.Type,
	}, nil
}

// GetConfigurationByGroup 通过组获取配置
func (uc *ConfigurationUsecase) GetConfigurationByGroup(ctx context.Context, tenantID int64, group string) ([]*ent.Configuration, error) {
	return uc.getConfigurationByGroup(ctx, tenantID, group)
}

// ListConfigurations 列出配置
func (uc *ConfigurationUsecase) ListConfigurations(ctx context.Context, req *v1.ListConfigurationsRequest) (*v1.ConfigurationList, error) {
	tenantID := tenantIDFromContext(ctx)
	filter := &ConfigurationFilter{
		TenantID: tenantID,
	}
	if req.Group != "" {
		filter.Group = req.Group
	}
	if req.Key != "" {
		filter.Key = req.Key
	}
	if req.Name != "" {
		filter.Name = req.Name
	}
	if req.Status != 0 {
		status := int(req.Status)
		filter.Status = &status
	}

	size := int(req.PageSize)
	if size > 100 {
		size = 100
	}
	configs, total, err := uc.listConfigurations(ctx, filter, int(req.Page), size)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Configuration, 0, len(configs))
	for _, config := range configs {
		items = append(items, convertConfiguration(config))
	}

	return &v1.ConfigurationList{
		Items: items,
		Total: int32(total),
	}, nil
}

// CreateConfiguration 创建配置
func (uc *ConfigurationUsecase) CreateConfiguration(ctx context.Context, req *v1.Configuration) (*v1.Configuration, error) {
	tenantID := tenantIDFromContext(ctx)
	config := &ent.Configuration{
		TenantID:     tenantID,
		Group:        req.Group,
		Name:         req.Name,
		Type:         req.Type,
		Key:          req.Key,
		ConfigValue:  req.ConfigValue,
		DefaultValue: req.DefaultValue,
		Sort:         int(req.Sort),
		Tip:          req.Tip,
		IsDefault:    boolToInt(req.IsDefault),
		Status:       int(req.Status),
	}

	created, err := uc.createConfiguration(ctx, config)
	if err != nil {
		return nil, err
	}

	return convertConfiguration(created), nil
}

// UpdateConfiguration 更新配置
func (uc *ConfigurationUsecase) UpdateConfiguration(ctx context.Context, req *v1.Configuration) (*v1.Configuration, error) {
	tenantID := tenantIDFromContext(ctx)
	config := &ent.Configuration{
		TenantID:     tenantID,
		Group:        req.Group,
		Key:          req.Key,
		Name:         req.Name,
		Type:         req.Type,
		ConfigValue:  req.ConfigValue,
		DefaultValue: req.DefaultValue,
		Sort:         int(req.Sort),
		Tip:          req.Tip,
		Status:       int(req.Status),
	}

	updated, err := uc.updateConfiguration(ctx, config)
	if err != nil {
		return nil, err
	}

	return convertConfiguration(updated), nil
}

// DeleteConfiguration 删除配置
func (uc *ConfigurationUsecase) DeleteConfiguration(ctx context.Context, req *v1.DeleteConfigurationRequest) (*emptypb.Empty, error) {
	tenantID := tenantIDFromContext(ctx)
	if err := uc.deleteConfiguration(ctx, tenantID, req.Key); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// BatchUpdateConfigurations 批量更新配置
func (uc *ConfigurationUsecase) BatchUpdateConfigurations(ctx context.Context, req *v1.BatchUpdateConfigurationsRequest) (*v1.ConfigurationList, error) {
	if len(req.Items) == 0 {
		return nil, errors.BadRequest("CONFIG", "批量配置不能为空")
	}

	tenantID := tenantIDFromContext(ctx)
	configs := make([]*ent.Configuration, 0, len(req.Items))
	for _, item := range req.Items {
		if item == nil || item.Key == "" {
			return nil, errors.BadRequest("CONFIG", "配置键不能为空")
		}

		configs = append(configs, &ent.Configuration{
			Key:         item.Key,
			ConfigValue: item.ConfigValue,
		})
	}

	updated, err := uc.batchUpdateConfigurations(ctx, tenantID, configs)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Configuration, 0, len(updated))
	for _, config := range updated {
		items = append(items, convertConfiguration(config))
	}

	return &v1.ConfigurationList{
		Items: items,
	}, nil
}

// convertConfiguration 转换配置对象为 Proto
func convertConfiguration(m *ent.Configuration) *v1.Configuration {
	return &v1.Configuration{
		Id:           m.ID,
		Group:        m.Group,
		Name:         m.Name,
		Type:         m.Type,
		Key:          m.Key,
		ConfigValue:  m.ConfigValue,
		DefaultValue: m.DefaultValue,
		Sort:         int32(m.Sort),
		Tip:          m.Tip,
		IsDefault:    m.IsDefault == 1,
		Status:       int32(m.Status),
		CreatedAt:    timestamppb.New(m.CreatedAt),
		UpdatedAt:    timestamppb.New(m.UpdatedAt),
	}
}

// GetConfigurationByGroupFromProto 通过组获取配置（Proto 入口）
func (uc *ConfigurationUsecase) GetConfigurationByGroupFromProto(ctx context.Context, req *v1.GetConfigurationByGroupRequest) (*v1.ConfigurationList, error) {
	tenantID := tenantIDFromContext(ctx)
	configs, err := uc.getConfigurationByGroup(ctx, tenantID, req.Group)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Configuration, 0, len(configs))
	for _, config := range configs {
		items = append(items, convertConfiguration(config))
	}

	return &v1.ConfigurationList{
		Items: items,
	}, nil
}

// GetPublicLoginConfig 获取公开登录配置
func (uc *ConfigurationUsecase) GetPublicLoginConfig(ctx context.Context, tenantID int64) (map[string]any, error) {
	configs, err := uc.getConfigurationByGroup(ctx, tenantID, ConfigurationGroupLogin)
	if err != nil {
		return nil, err
	}
	return buildPublicLoginConfig(configs), nil
}

// GetPublicLoginConfigFromProto 获取公开登录配置（Proto 入口）
func (uc *ConfigurationUsecase) GetPublicLoginConfigFromProto(ctx context.Context, req *emptypb.Empty) (*v1.PublicLoginConfig, error) {
	// 创建一个空的 extractor（公开接口不需要 slug）
	tenantID, err := uc.ResolvePublicTenantID(ctx, nil)
	if err != nil {
		return nil, err
	}

	configs, err := uc.getConfigurationByGroup(ctx, tenantID, ConfigurationGroupLogin)
	if err != nil {
		return nil, err
	}

	return buildPublicLoginConfigProto(configs), nil
}

// SlugExtractor 定义从 HTTP 上下文提取租户标识的接口
type SlugExtractor interface {
	ExtractSlug(ctx context.Context) string
}

// ResolvePublicTenantID 解析公开访问的租户ID
// 优先级：认证上下文 > slug解析
func (uc *ConfigurationUsecase) ResolvePublicTenantID(ctx context.Context, extractor SlugExtractor) (int64, error) {
	// 1. 尝试从认证上下文获取
	if tenantID := tenantIDFromContext(ctx); tenantID > 0 {
		return tenantID, nil
	}

	// 2. 如果提供了 extractor，提取 slug 并解析
	if extractor != nil && uc.resolver != nil {
		slug := extractor.ExtractSlug(ctx)
		if slug != "" {
			if id, status, err := uc.resolver.ResolveBySlug(ctx, slug); err == nil && status == 1 {
				return id, nil
			}
		}
	}

	// 3. 返回 0（全局配置）
	return 0, nil
}

// buildPublicLoginConfig 构建公开登录配置响应
func buildPublicLoginConfig(configs []*ent.Configuration) map[string]any {
	result := map[string]any{
		"register_enable":  1,
		"captcha_enable":   1,
		"captcha_type":     0,
		"avatar":           "",
		"role_id":          nil,
		"dept_id":          nil,
		"post_ids":         []int{},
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
			result["captcha_type"] = parsePublicInt(value, 0)
		case "login.avatar":
			result["avatar"] = value
		case "login.role_id":
			result["role_id"] = parseOptionalPublicInt(value)
		case "login.dept_id":
			result["dept_id"] = parseOptionalPublicInt(value)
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

// buildPublicLoginConfigProto 构建公开登录配置 Proto 响应
func buildPublicLoginConfigProto(configs []*ent.Configuration) *v1.PublicLoginConfig {
	result := &v1.PublicLoginConfig{
		RegisterEnable:  1,
		CaptchaEnable:   1,
		CaptchaType:     0,
		Avatar:          "",
		PostIds:         []int64{},
		I18NSwitch:      false,
		DefaultLanguage: "zh-CN",
		ProjectName:     "Cool Platform",
	}

	for _, config := range configs {
		value := config.ConfigValue
		if value == "" {
			value = config.DefaultValue
		}

		switch config.Key {
		case "login.register_enable":
			result.RegisterEnable = int32(parsePublicInt(value, 1))
		case "login.captcha_enable":
			result.CaptchaEnable = int32(parsePublicInt(value, 1))
		case "login.captcha_type":
			result.CaptchaType = int32(parsePublicInt(value, 0))
		case "login.avatar":
			result.Avatar = value
		case "login.role_id":
			if v := parseOptionalPublicInt(value); v != nil {
				id := int64(v.(int))
				result.RoleId = &id
			}
		case "login.dept_id":
			if v := parseOptionalPublicInt(value); v != nil {
				id := int64(v.(int))
				result.DeptId = &id
			}
		case "login.i18n_switch":
			result.I18NSwitch = parsePublicBool(value)
		case "login.default_language":
			result.DefaultLanguage = value
		case "login.project_name":
			result.ProjectName = value
		}
	}

	return result
}

// parseInt64Array 解析 int64 数组
func parseInt64Array(value string) []int64 {
	if value == "" {
		return []int64{}
	}

	var raw []any
	if err := json.Unmarshal([]byte(value), &raw); err != nil {
		return []int64{}
	}

	result := make([]int64, 0, len(raw))
	for _, item := range raw {
		switch typed := item.(type) {
		case float64:
			result = append(result, int64(typed))
		case string:
			if parsed, err := strconv.ParseInt(typed, 10, 64); err == nil {
				result = append(result, parsed)
			}
		case int:
			result = append(result, int64(typed))
		case int64:
			result = append(result, typed)
		}
	}
	return result
}

// parsePublicInt 解析整型配置值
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

// parseOptionalPublicInt 解析可选整型配置值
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

// parsePublicBool 解析布尔型配置值
func parsePublicBool(value string) bool {
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return parsed
}

// parsePublicArray 解析数组型配置值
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

// GetTenantStorageConfig 获取租户存储配置。
// 优先返回租户级配置（is_custom=true），否则回退到全局默认配置（tenantID=0）。
func (uc *ConfigurationUsecase) GetTenantStorageConfig(ctx context.Context, tenantID int64) (*v1.TenantStorageConfigResponse, error) {
	// 1. 查询租户级 storage 配置
	tenantConfigs, err := uc.getConfigurationByGroup(ctx, tenantID, ConfigurationGroupStorage)
	if err != nil {
		return nil, err
	}

	tenantMap := indexConfigByKey(tenantConfigs)

	// 2. 判断租户是否使用自定义配置
	isCustom := false
	if c, ok := tenantMap[ConfigStorageIsCustom]; ok {
		val := c.ConfigValue
		if val == "" {
			val = c.DefaultValue
		}
		isCustom = parsePublicBool(val)
	}

	// 3. 如果租户使用自定义配置，解析并返回
	if isCustom && tenantID > 0 {
		return uc.buildTenantStorageConfigResponse(tenantMap, true), nil
	}

	// 4. 回退到全局默认配置
	globalConfigs, err := uc.getConfigurationByGroup(ctx, 0, ConfigurationGroupStorage)
	if err != nil {
		return nil, err
	}
	globalMap := indexConfigByKey(globalConfigs)
	return uc.buildTenantStorageConfigResponse(globalMap, false), nil
}

// GetTenantStorageConfigFromProto 获取租户存储配置（Proto 入口）
func (uc *ConfigurationUsecase) GetTenantStorageConfigFromProto(ctx context.Context, req *v1.GetTenantStorageConfigRequest) (*v1.TenantStorageConfigResponse, error) {
	return uc.GetTenantStorageConfig(ctx, req.TenantId)
}

// indexConfigByKey 将配置列表按 key 索引
func indexConfigByKey(configs []*ent.Configuration) map[string]*ent.Configuration {
	m := make(map[string]*ent.Configuration, len(configs))
	for _, c := range configs {
		m[c.Key] = c
	}
	return m
}

// buildTenantStorageConfigResponse 从配置 map 构建 TenantStorageConfigResponse
func (uc *ConfigurationUsecase) buildTenantStorageConfigResponse(m map[string]*ent.Configuration, isCustom bool) *v1.TenantStorageConfigResponse {
	getVal := func(key string) string {
		if c, ok := m[key]; ok {
			val := c.ConfigValue
			if val == "" {
				val = c.DefaultValue
			}
			return val
		}
		return ""
	}

	return &v1.TenantStorageConfigResponse{
		Endpoint:       getVal(ConfigStorageEndpoint),
		AccessKey:      maskStorageCredential(getVal(ConfigStorageAccessKey)),
		SecretKey:      maskStorageCredential(getVal(ConfigStorageSecretKey)),
		Bucket:         getVal(ConfigStorageBucket),
		Region:         getVal(ConfigStorageRegion),
		UseSsl:         parsePublicBool(getVal(ConfigStorageUseSSL)),
		UploadExpire:   int32(parsePublicInt(getVal(ConfigStorageUploadExpire), 3600)),
		DownloadExpire: int32(parsePublicInt(getVal(ConfigStorageDownloadExpire), 3600)),
		IsCustom:       isCustom,
	}
}

// maskStorageCredential 脱敏存储凭证
func maskStorageCredential(key string) string {
	if len(key) <= 8 {
		return "****"
	}
	return key[:4] + "****" + key[len(key)-4:]
}

var (
	// ErrConfigurationNotFound error configuration not found.
	ErrConfigurationNotFound = errors.NotFound("Configuration", "配置不存在")

	// === Configuration 相关错误 ===
	// ErrInvalidConfigurationGroup error invalid configuration group.
	ErrInvalidConfigurationGroup = errors.BadRequest("ConfigurationGroup", "配置组无效")
)
