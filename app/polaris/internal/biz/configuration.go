package biz

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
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
	ConfigurationGroupSecurity = "security"
	ConfigurationGroupEmail    = "email"
	ConfigurationGroupSMS      = "sms"

	ConfigSecretMask = "********"
)

// IsSecretConfigurationKey 判断配置键是否为需要静态加密且读取时脱敏的敏感凭据。
func IsSecretConfigurationKey(key string) bool {
	switch key {
	case "email.smtp_password",
		"storage.access_key",
		"storage.secret_key",
		"sms.aliyun_access_key_secret",
		"sms.tencent_secret_key",
		"sms.huawei_app_secret":
		return true
	default:
		return false
	}
}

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
	ConfigSecurityPasswordExpireAction   = "security.password_expire_action"   // 密码到期处理方式（enforce=登录强制改密, remind=仅登录提醒）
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
	ConfigLoginPasskeyEnable     = "login.passkey_enable"            // 通行密钥（Passkey）免密登录开关
)

var AllConfigurationGroups = []string{
	ConfigurationGroupBasic,
	ConfigurationGroupLogin,
	ConfigurationGroupStorage,
	ConfigurationGroupSecurity,
	ConfigurationGroupEmail,
	ConfigurationGroupSMS,
}

// storage 分组配置项 Key
const (
	ConfigStorageEndpoint  = "storage.endpoint"
	ConfigStorageAccessKey = "storage.access_key"
	ConfigStorageSecretKey = "storage.secret_key"
	ConfigStorageBucket    = "storage.bucket"
	ConfigStorageRegion    = "storage.region"
	ConfigStorageUseSSL    = "storage.use_ssl"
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

// tenantIDFromContext 从上下文获取租户 ID，未认证或缺少上下文时返回 0。
func tenantIDFromContext(ctx context.Context) int64 {
	if claims, ok := authn.FromContext(ctx); ok {
		return claims.TenantID
	}
	return 0
}

// requireConfigTenantID 要求配置读写必须处于有效租户上下文中。
func requireConfigTenantID(ctx context.Context) (int64, error) {
	tenantID := tenantIDFromContext(ctx)
	if tenantID <= 0 {
		return 0, errors.Forbidden("TENANT_REQUIRED", "缺少有效的租户上下文")
	}
	return tenantID, nil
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
	repo          ConfigurationRepo
	resolver      middleware.TenantResolver
	messageSender MessageSender
	log           *slog.Logger
}

// NewConfigurationUsecase new a Configuration usecase.
func NewConfigurationUsecase(
	repo ConfigurationRepo,
	resolver middleware.TenantResolver,
	messageSender MessageSender,
	logger *slog.Logger,
) *ConfigurationUsecase {
	return &ConfigurationUsecase{
		repo:          repo,
		resolver:      resolver,
		messageSender: messageSender,
		log:           logger,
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
	if IsSecretConfigurationKey(config.Key) && config.ConfigValue == ConfigSecretMask {
		config.ConfigValue = ""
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
	if IsSecretConfigurationKey(existing.Key) && config.ConfigValue == ConfigSecretMask {
		config.ConfigValue = existing.ConfigValue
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
			// 允许批量更新在缺失配置键且携带合法元数据时自动创建，避免新增配置项后旧库保存失败
			if stderrors.Is(err, ErrConfigurationNotFound) && config.Group != "" && config.Name != "" {
				if group == "" {
					group = config.Group
				}
				if config.Group != group {
					return nil, errors.BadRequest("CONFIG", "批量配置必须属于同一配置组")
				}
				if !IsValidConfigurationGroup(config.Group) {
					return nil, ErrInvalidConfigurationGroup
				}
				configType := config.Type
				if configType == "" {
					configType = "string"
				}
				if err := uc.validateValue(configType, config.ConfigValue); err != nil {
					return nil, err
				}
				val := config.ConfigValue
				if IsSecretConfigurationKey(config.Key) && val == ConfigSecretMask {
					val = ""
				}
				status := config.Status
				if status == 0 {
					status = 1
				}
				normalized = append(normalized, &ent.Configuration{
					ID:           0,
					TenantID:     tenantID,
					Group:        config.Group,
					Name:         config.Name,
					Type:         configType,
					Key:          config.Key,
					ConfigValue:  val,
					DefaultValue: config.DefaultValue,
					Sort:         config.Sort,
					Tip:          config.Tip,
					IsDefault:    config.IsDefault,
					Status:       status,
				})
				continue
			}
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

		val := config.ConfigValue
		if IsSecretConfigurationKey(existing.Key) && val == ConfigSecretMask {
			val = existing.ConfigValue
		}

		normalized = append(normalized, &ent.Configuration{
			ID:           existing.ID,
			TenantID:     tenantID,
			Group:        existing.Group,
			Name:         existing.Name,
			Type:         existing.Type,
			Key:          existing.Key,
			ConfigValue:  val,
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
		if !json.Valid([]byte(value)) {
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
	tenantID, err := requireConfigTenantID(ctx)
	if err != nil {
		return nil, err
	}
	config, err := uc.repo.FindByKey(ctx, tenantID, req.Key)
	if err != nil {
		return nil, err
	}
	return convertConfiguration(config), nil
}

// GetConfigurationValueFromProto 获取配置值（Proto 入口）
func (uc *ConfigurationUsecase) GetConfigurationValueFromProto(ctx context.Context, req *v1.GetConfigurationValueRequest) (*v1.GetConfigurationValueResponse, error) {
	tenantID, err := requireConfigTenantID(ctx)
	if err != nil {
		return nil, err
	}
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
	// 敏感凭据只写不读，与列表接口保持一致的脱敏处理。
	if val != "" && IsSecretConfigurationKey(req.Key) {
		val = ConfigSecretMask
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
	tenantID, err := requireConfigTenantID(ctx)
	if err != nil {
		return nil, err
	}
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
	tenantID, err := requireConfigTenantID(ctx)
	if err != nil {
		return nil, err
	}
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

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      created.TenantID,
		EventType:     "config.created",
		OperationType: AdminOperationCreate,
		ResourceType:  AdminResourceConfig,
		TargetType:    "config",
		TargetID:      created.Key,
		TargetName:    created.Name,
		Summary:       fmt.Sprintf("新增配置项 %s/%s", created.Group, created.Key),
		Representation: map[string]any{
			"group":  created.Group,
			"key":    created.Key,
			"status": created.Status,
		},
	})

	return convertConfiguration(created), nil
}

// UpdateConfiguration 更新配置
func (uc *ConfigurationUsecase) UpdateConfiguration(ctx context.Context, req *v1.Configuration) (*v1.Configuration, error) {
	tenantID, err := requireConfigTenantID(ctx)
	if err != nil {
		return nil, err
	}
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

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      updated.TenantID,
		EventType:     "config.updated",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceConfig,
		TargetType:    "config",
		TargetID:      updated.Key,
		TargetName:    updated.Name,
		Summary:       fmt.Sprintf("更新配置项 %s/%s", updated.Group, updated.Key),
		Representation: map[string]any{
			"group":  updated.Group,
			"key":    updated.Key,
			"status": updated.Status,
		},
	})

	return convertConfiguration(updated), nil
}

// DeleteConfiguration 删除配置
func (uc *ConfigurationUsecase) DeleteConfiguration(ctx context.Context, req *v1.DeleteConfigurationRequest) (*emptypb.Empty, error) {
	tenantID, err := requireConfigTenantID(ctx)
	if err != nil {
		return nil, err
	}
	if err := uc.deleteConfiguration(ctx, tenantID, req.Key); err != nil {
		return nil, err
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      tenantID,
		EventType:     "config.deleted",
		OperationType: AdminOperationDelete,
		ResourceType:  AdminResourceConfig,
		TargetType:    "config",
		TargetID:      req.Key,
		Summary:       fmt.Sprintf("删除配置项 %s", req.Key),
		Representation: map[string]any{
			"key": req.Key,
		},
	})
	return &emptypb.Empty{}, nil
}

// BatchUpdateConfigurations 批量更新配置
func (uc *ConfigurationUsecase) BatchUpdateConfigurations(ctx context.Context, req *v1.BatchUpdateConfigurationsRequest) (*v1.ConfigurationList, error) {
	if len(req.Items) == 0 {
		return nil, errors.BadRequest("CONFIG", "批量配置不能为空")
	}

	tenantID, err := requireConfigTenantID(ctx)
	if err != nil {
		return nil, err
	}
	configs := make([]*ent.Configuration, 0, len(req.Items))
	for _, item := range req.Items {
		if item == nil || item.Key == "" {
			return nil, errors.BadRequest("CONFIG", "配置键不能为空")
		}

		isDefault := 0
		if item.IsDefault {
			isDefault = 1
		}
		configs = append(configs, &ent.Configuration{
			Group:        item.Group,
			Name:         item.Name,
			Type:         item.Type,
			Key:          item.Key,
			ConfigValue:  item.ConfigValue,
			DefaultValue: item.DefaultValue,
			Sort:         int(item.Sort),
			Tip:          item.Tip,
			IsDefault:    isDefault,
			Status:       int(item.Status),
		})
	}

	updated, err := uc.batchUpdateConfigurations(ctx, tenantID, configs)
	if err != nil {
		return nil, err
	}

	groupSet := make(map[string]struct{})
	groups := make([]string, 0, 2)
	keys := make([]string, 0, len(updated))
	targets := make([]AuditTarget, 0, len(updated))
	for _, cfg := range updated {
		if cfg.Group != "" {
			if _, ok := groupSet[cfg.Group]; !ok {
				groupSet[cfg.Group] = struct{}{}
				groups = append(groups, cfg.Group)
			}
		}
		keys = append(keys, cfg.Key)
		targets = append(targets, AuditTarget{Type: "config", ID: cfg.Key, Name: cfg.Name})
	}
	primaryID := strings.Join(groups, ",")
	if primaryID == "" && len(keys) > 0 {
		primaryID = keys[0]
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      tenantID,
		EventType:     "config.batch_updated",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceConfig,
		TargetType:    "config",
		TargetID:      primaryID,
		TargetName:    strings.Join(groups, ","),
		Targets:       targets,
		Summary:       fmt.Sprintf("批量更新系统配置（分组：%s，共 %d 项）", primaryID, len(keys)),
		Representation: map[string]any{
			"groups": groups,
			"keys":   keys,
		},
	})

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
	configValue := m.ConfigValue
	if IsSecretConfigurationKey(m.Key) && configValue != "" {
		configValue = ConfigSecretMask
	}
	return &v1.Configuration{
		Id:           m.ID,
		Group:        m.Group,
		Name:         m.Name,
		Type:         m.Type,
		Key:          m.Key,
		ConfigValue:  configValue,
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
	tenantID, err := requireConfigTenantID(ctx)
	if err != nil {
		return nil, err
	}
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
// 优先级：认证上下文 > 请求中间件解析的租户 > slug解析
func (uc *ConfigurationUsecase) ResolvePublicTenantID(ctx context.Context, extractor SlugExtractor) (int64, error) {
	// 1. 尝试从认证上下文获取
	if tenantID := tenantIDFromContext(ctx); tenantID > 0 {
		return tenantID, nil
	}

	// 2. 从 HTTP 租户中间件解析出的租户上下文获取（支持默认租户与 X-Tenant-Slug）
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		return tenantID, nil
	}

	// 3. 如果提供了 extractor，提取 slug 并解析
	if extractor != nil && uc.resolver != nil {
		slug := extractor.ExtractSlug(ctx)
		if slug != "" {
			if id, status, err := uc.resolver.ResolveBySlug(ctx, slug); err == nil && status == 1 {
				return id, nil
			}
		}
	}

	// 4. 无法解析有效租户上下文时明确拒绝
	return 0, errors.Forbidden("TENANT_REQUIRED", "无法解析当前访问的租户上下文")
}

const (
	defaultBrandColor         = "#18181B"
	defaultSignInMethodsJSON  = `[{"identifier":"username","password":true,"verification_code":false},{"identifier":"email","password":true,"verification_code":true},{"identifier":"mobile","password":false,"verification_code":true}]`
	defaultUsernamePolicyJSON = `{"min_length":3,"max_length":32,"allow_uppercase":true,"allow_lowercase":true,"allow_numbers":true,"allow_underscore":true,"case_sensitive":false}`
	defaultAgreeToTermsPolicy = "manual"
)

// buildPublicLoginConfig 构建公开登录配置响应
func buildPublicLoginConfig(configs []*ent.Configuration) map[string]any {
	defaultSignupIdentifiers := []string{"username"}
	defaultForgotMethods := []string{"email"}

	result := map[string]any{
		"register_enable":              1,
		"captcha_enable":               1,
		"captcha_type":                 0,
		"avatar":                       "",
		"role_id":                      nil,
		"group_ids":                    []int64{},
		"i18n_switch":                  false,
		"default_language":             "zh-CN",
		"projectName":                  "Cool Platform",
		"brand_color":                  defaultBrandColor,
		"logo_url":                     "",
		"favicon_url":                  "",
		"dark_mode_enable":             true,
		"custom_css":                   "",
		"signup_identifiers":           defaultSignupIdentifiers,
		"signup_require_password":      true,
		"signup_verify_required":       false,
		"signin_methods":               defaultSignInMethodsJSON,
		"forgot_password_methods":      defaultForgotMethods,
		"social_login_enable":          true,
		"passkey_enable":               false,
		"sso_enable":                   false,
		"username_policy":              defaultUsernamePolicyJSON,
		"unknown_session_redirect_url": "",
		"terms_of_use_url":             "",
		"privacy_policy_url":           "",
		"agree_to_terms_policy":        defaultAgreeToTermsPolicy,
		"support_email":                "",
		"support_website_url":          "",
		"auto_detect_language":         true,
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
		case "login.group_ids":
			result["group_ids"] = parsePublicInt64Array(value)
		case "login.i18n_switch":
			result["i18n_switch"] = parsePublicBool(value)
		case "login.default_language":
			if value != "" {
				result["default_language"] = value
			}
		case "login.project_name":
			if value != "" {
				result["projectName"] = value
			}
		case "login.brand_color":
			if value != "" {
				result["brand_color"] = value
			}
		case "login.logo_url":
			result["logo_url"] = value
		case "login.favicon_url":
			result["favicon_url"] = value
		case "login.dark_mode_enable":
			result["dark_mode_enable"] = parsePublicBoolWithDefault(value, true)
		case "login.custom_css":
			result["custom_css"] = value
		case "login.signup_identifiers":
			result["signup_identifiers"] = parseStringArray(value, defaultSignupIdentifiers)
		case "login.signup_require_password":
			result["signup_require_password"] = parsePublicBoolWithDefault(value, true)
		case "login.signup_verify_required":
			result["signup_verify_required"] = parsePublicBool(value)
		case "login.signin_methods":
			if value != "" {
				result["signin_methods"] = value
			}
		case "login.forgot_password_methods":
			result["forgot_password_methods"] = parseStringArray(value, defaultForgotMethods)
		case "login.social_login_enable":
			result["social_login_enable"] = parsePublicBoolWithDefault(value, true)
		case "login.passkey_enable":
			result["passkey_enable"] = parsePublicBool(value)
		case "login.sso_enable":
			result["sso_enable"] = parsePublicBool(value)
		case "login.username_policy":
			if value != "" {
				result["username_policy"] = value
			}
		case "login.unknown_session_redirect_url":
			result["unknown_session_redirect_url"] = value
		case "login.terms_of_use_url":
			result["terms_of_use_url"] = value
		case "login.privacy_policy_url":
			result["privacy_policy_url"] = value
		case "login.agree_to_terms_policy":
			if value != "" {
				result["agree_to_terms_policy"] = value
			}
		case "login.support_email":
			result["support_email"] = value
		case "login.support_website_url":
			result["support_website_url"] = value
		case "login.auto_detect_language":
			result["auto_detect_language"] = parsePublicBoolWithDefault(value, true)
		}
	}

	return result
}

// buildPublicLoginConfigProto 构建公开登录配置 Proto 响应
func buildPublicLoginConfigProto(configs []*ent.Configuration) *v1.PublicLoginConfig {
	defaultSignupIdentifiers := []string{"username"}
	defaultForgotMethods := []string{"email"}

	result := &v1.PublicLoginConfig{
		RegisterEnable:        1,
		CaptchaEnable:         1,
		CaptchaType:           0,
		Avatar:                "",
		I18NSwitch:            false,
		DefaultLanguage:       "zh-CN",
		ProjectName:           "Cool Platform",
		BrandColor:            defaultBrandColor,
		DarkModeEnable:        true,
		SignupIdentifiers:     defaultSignupIdentifiers,
		SignupRequirePassword: true,
		SigninMethods:         defaultSignInMethodsJSON,
		ForgotPasswordMethods: defaultForgotMethods,
		SocialLoginEnable:     true,
		UsernamePolicy:        defaultUsernamePolicyJSON,
		AgreeToTermsPolicy:    defaultAgreeToTermsPolicy,
		AutoDetectLanguage:    true,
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
		case "login.group_ids":
			result.GroupIds = parsePublicInt64Array(value)
		case "login.i18n_switch":
			result.I18NSwitch = parsePublicBool(value)
		case "login.default_language":
			if value != "" {
				result.DefaultLanguage = value
			}
		case "login.project_name":
			if value != "" {
				result.ProjectName = value
			}
		case "login.brand_color":
			if value != "" {
				result.BrandColor = value
			}
		case "login.logo_url":
			result.LogoUrl = value
		case "login.favicon_url":
			result.FaviconUrl = value
		case "login.dark_mode_enable":
			result.DarkModeEnable = parsePublicBoolWithDefault(value, true)
		case "login.custom_css":
			result.CustomCss = value
		case "login.signup_identifiers":
			result.SignupIdentifiers = parseStringArray(value, defaultSignupIdentifiers)
		case "login.signup_require_password":
			result.SignupRequirePassword = parsePublicBoolWithDefault(value, true)
		case "login.signup_verify_required":
			result.SignupVerifyRequired = parsePublicBool(value)
		case "login.signin_methods":
			if value != "" {
				result.SigninMethods = value
			}
		case "login.forgot_password_methods":
			result.ForgotPasswordMethods = parseStringArray(value, defaultForgotMethods)
		case "login.social_login_enable":
			result.SocialLoginEnable = parsePublicBoolWithDefault(value, true)
		case "login.passkey_enable":
			result.PasskeyEnable = parsePublicBool(value)
		case "login.sso_enable":
			result.SsoEnable = parsePublicBool(value)
		case "login.username_policy":
			if value != "" {
				result.UsernamePolicy = value
			}
		case "login.unknown_session_redirect_url":
			result.UnknownSessionRedirectUrl = value
		case "login.terms_of_use_url":
			result.TermsOfUseUrl = value
		case "login.privacy_policy_url":
			result.PrivacyPolicyUrl = value
		case "login.agree_to_terms_policy":
			if value != "" {
				result.AgreeToTermsPolicy = value
			}
		case "login.support_email":
			result.SupportEmail = value
		case "login.support_website_url":
			result.SupportWebsiteUrl = value
		case "login.auto_detect_language":
			result.AutoDetectLanguage = parsePublicBoolWithDefault(value, true)
		}
	}

	return result
}

// parsePublicBoolWithDefault 解析布尔配置，空值或非法值回退默认值
func parsePublicBoolWithDefault(value string, fallback bool) bool {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

// parseStringArray 解析字符串数组 JSON，失败或空值回退默认值
func parseStringArray(value string, fallback []string) []string {
	if value == "" {
		return fallback
	}
	var items []string
	if err := json.Unmarshal([]byte(value), &items); err != nil {
		return fallback
	}
	if items == nil {
		return []string{}
	}
	return items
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

// parsePublicInt64Array 解析正整数数组配置（兼容 JSON 数字数组或字符串 ID 数组）
func parsePublicInt64Array(value string) []int64 {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return []int64{}
	}
	var raw []any
	if err := json.Unmarshal([]byte(trimmed), &raw); err != nil {
		return []int64{}
	}
	seen := make(map[int64]struct{}, len(raw))
	ids := make([]int64, 0, len(raw))
	for _, item := range raw {
		var id int64
		switch v := item.(type) {
		case string:
			if parsed, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
				id = parsed
			}
		case float64:
			id = int64(v)
		}
		if id > 0 {
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// parsePublicBool 解析布尔型配置值
func parsePublicBool(value string) bool {
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return parsed
}

// TestEmailConfig 使用当前生效配置发送测试邮件。
func (uc *ConfigurationUsecase) TestEmailConfig(ctx context.Context, req *v1.TestEmailConfigRequest) (*emptypb.Empty, error) {
	if uc.messageSender == nil {
		return nil, errors.InternalServer("MESSAGE_SENDER_UNAVAILABLE", "邮件发送器未初始化")
	}
	to := strings.TrimSpace(req.GetTo())
	if to == "" {
		return nil, errors.BadRequest("EMAIL_RECIPIENT_EMPTY", "请输入接收测试邮件的邮箱地址")
	}
	tenantID, err := requireConfigTenantID(ctx)
	if err != nil {
		return nil, err
	}
	subject := strings.TrimSpace(req.GetSubject())
	if subject == "" {
		subject = "Cool Platform 邮件配置测试"
	}
	content := strings.TrimSpace(req.GetContent())
	if content == "" {
		content = `<div style="padding:16px;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;"><h3>Cool Platform 邮件发送测试</h3><p>恭喜！如果您收到此邮件，说明系统邮件服务（SMTP）已配置成功并可正常工作。</p></div>`
		if err := uc.messageSender.SendEmailHTML(ctx, tenantID, to, subject, content); err != nil {
			return nil, err
		}
		return &emptypb.Empty{}, nil
	}
	if strings.Contains(content, "<") && strings.Contains(content, ">") {
		if err := uc.messageSender.SendEmailHTML(ctx, tenantID, to, subject, content); err != nil {
			return nil, err
		}
		return &emptypb.Empty{}, nil
	}
	if err := uc.messageSender.SendEmail(ctx, tenantID, to, subject, content); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// TestSMSConfig 使用当前生效配置发送测试短信。
func (uc *ConfigurationUsecase) TestSMSConfig(ctx context.Context, req *v1.TestSMSConfigRequest) (*emptypb.Empty, error) {
	if uc.messageSender == nil {
		return nil, errors.InternalServer("MESSAGE_SENDER_UNAVAILABLE", "短信发送器未初始化")
	}
	phone := strings.TrimSpace(req.GetPhone())
	if phone == "" {
		return nil, errors.BadRequest("SMS_RECIPIENT_EMPTY", "请输入接收测试短信的手机号")
	}
	tenantID, err := requireConfigTenantID(ctx)
	if err != nil {
		return nil, err
	}
	templateCode := strings.TrimSpace(req.GetTemplateCode())
	if templateCode != "" {
		params := req.GetTemplateParams()
		if len(params) == 0 {
			params = map[string]string{
				"code":           "123456",
				"expire_minutes": "5",
				"username":       "测试用户",
			}
		}
		if err := uc.messageSender.SendSMSTemplate(ctx, tenantID, phone, templateCode, params); err != nil {
			return nil, err
		}
		return &emptypb.Empty{}, nil
	}
	content := strings.TrimSpace(req.GetContent())
	if content == "" {
		content = "【Cool Platform】这是一条测试短信，您的短信通道配置已生效。"
	}
	if err := uc.messageSender.SendSMS(ctx, tenantID, phone, content); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

var (
	// ErrConfigurationNotFound error configuration not found.
	ErrConfigurationNotFound = errors.NotFound("Configuration", "配置不存在")

	// === Configuration 相关错误 ===
	// ErrInvalidConfigurationGroup error invalid configuration group.
	ErrInvalidConfigurationGroup = errors.BadRequest("ConfigurationGroup", "配置组无效")
)
