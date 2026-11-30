package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	ConfigurationGroupBasic   = "basic"
	ConfigurationGroupLogin   = "login"
	ConfigurationGroupStorage = "storage"
	ConfigurationGroupPreview = "preview"
)

var AllConfigurationGroups = []string{
	ConfigurationGroupBasic,
	ConfigurationGroupLogin,
	ConfigurationGroupStorage,
	ConfigurationGroupPreview,
}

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
	if a, ok := auth.FromContext(ctx); ok {
		return a.TenantID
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
}

// ConfigurationUsecase is a Configuration usecase.
type ConfigurationUsecase struct {
	repo ConfigurationRepo
	rdb  *redis.Client
	log  *log.Helper
}

// NewConfigurationUsecase new a Configuration usecase.
func NewConfigurationUsecase(repo ConfigurationRepo, rdb *redis.Client, logger log.Logger) *ConfigurationUsecase {
	return &ConfigurationUsecase{
		repo: repo,
		rdb:  rdb,
		log:  log.NewHelper(logger),
	}
}

// GetConfiguration retrieves a configuration by key.
func (uc *ConfigurationUsecase) GetConfiguration(ctx context.Context, tenantID int64, key string) (*ent.Configuration, error) {
	return uc.repo.FindByKey(ctx, tenantID, key)
}

// GetConfigurationByGroup retrieves configurations by group.
func (uc *ConfigurationUsecase) GetConfigurationByGroup(ctx context.Context, tenantID int64, group string) ([]*ent.Configuration, error) {
	if !IsValidConfigurationGroup(group) {
		return nil, ErrInvalidConfigurationGroup
	}
	return uc.repo.FindByGroup(ctx, tenantID, group)
}

// ListConfigurations lists configurations with pagination.
func (uc *ConfigurationUsecase) ListConfigurations(ctx context.Context, filter *ConfigurationFilter, offset, limit int) ([]*ent.Configuration, int64, error) {
	if filter != nil && filter.Group != "" && !IsValidConfigurationGroup(filter.Group) {
		return nil, 0, ErrInvalidConfigurationGroup
	}
	return uc.repo.List(ctx, filter, offset, limit)
}

// CreateConfiguration creates a new configuration.
func (uc *ConfigurationUsecase) CreateConfiguration(ctx context.Context, config *ent.Configuration) (*ent.Configuration, error) {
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

	uc.log.Infof("Configuration created: tenant_id=%d, key=%s", config.TenantID, config.Key)
	return created, nil
}

// UpdateConfiguration updates an existing configuration.
func (uc *ConfigurationUsecase) UpdateConfiguration(ctx context.Context, config *ent.Configuration) (*ent.Configuration, error) {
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

	cacheKey := fmt.Sprintf("config:%d:%s", config.TenantID, config.Key)
	if err := uc.rdb.Del(ctx, cacheKey).Err(); err != nil {
		uc.log.Warnf("Failed to clear cache for key %s: %v", cacheKey, err)
	}

	uc.log.Infof("Configuration updated: tenant_id=%d, key=%s", config.TenantID, config.Key)
	return updated, nil
}

// DeleteConfiguration deletes a configuration by key.
func (uc *ConfigurationUsecase) DeleteConfiguration(ctx context.Context, tenantID int64, key string) error {
	config, err := uc.repo.FindByKey(ctx, tenantID, key)
	if err != nil {
		return err
	}

	if config.IsDefault == 1 {
		return errors.BadRequest("CONFIG", "cannot delete system default configuration")
	}

	if err := uc.repo.Delete(ctx, tenantID, key); err != nil {
		return err
	}

	cacheKey := fmt.Sprintf("config:%d:%s", tenantID, key)
	if err := uc.rdb.Del(ctx, cacheKey).Err(); err != nil {
		uc.log.Warnf("Failed to clear cache for key %s: %v", cacheKey, err)
	}

	uc.log.Infof("Configuration deleted: tenant_id=%d, key=%s", tenantID, key)
	return nil
}

// BatchUpdateConfigurations updates multiple configurations in a batch.
func (uc *ConfigurationUsecase) BatchUpdateConfigurations(ctx context.Context, tenantID int64, configs []*ent.Configuration) ([]*ent.Configuration, error) {
	if len(configs) == 0 {
		return nil, errors.BadRequest("CONFIG", "empty configuration batch")
	}

	var group string
	normalized := make([]*ent.Configuration, 0, len(configs))
	for _, config := range configs {
		if config == nil || config.Key == "" {
			return nil, errors.BadRequest("CONFIG", "configuration key is required")
		}

		existing, err := uc.repo.FindByKey(ctx, tenantID, config.Key)
		if err != nil {
			return nil, err
		}

		if group == "" {
			group = existing.Group
		}
		if existing.Group != group {
			return nil, errors.BadRequest("CONFIG", "configuration batch must belong to the same group")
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
		cacheKey := fmt.Sprintf("config:%d:%s", tenantID, config.Key)
		if err := uc.rdb.Del(ctx, cacheKey).Err(); err != nil {
			uc.log.Warnf("Failed to clear cache for key %s: %v", cacheKey, err)
		}
	}

	if group != "" {
		groupCacheKey := fmt.Sprintf("config:%d:group:%s", tenantID, group)
		if err := uc.rdb.Del(ctx, groupCacheKey).Err(); err != nil {
			uc.log.Warnf("Failed to clear cache for group %s: %v", group, err)
		}
	}

	return updated, nil
}

// GetValue retrieves a configuration value by key (with cache).
func (uc *ConfigurationUsecase) GetValue(ctx context.Context, tenantID int64, key string) (string, error) {
	cacheKey := fmt.Sprintf("config:%d:%s", tenantID, key)

	val, err := uc.rdb.Get(ctx, cacheKey).Result()
	if err == nil {
		return val, nil
	}
	if err != redis.Nil {
		uc.log.Warnf("Failed to get cache for key %s: %v", cacheKey, err)
	}

	config, err := uc.repo.FindByKey(ctx, tenantID, key)
	if err != nil {
		return "", err
	}

	value := config.ConfigValue
	if value == "" {
		value = config.DefaultValue
	}

	if err := uc.rdb.Set(ctx, cacheKey, value, 5*time.Minute).Err(); err != nil {
		uc.log.Warnf("Failed to cache configuration %s: %v", key, err)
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
			return errors.BadRequest("CONFIG", fmt.Sprintf("invalid int configuration value: %v", err))
		}
		return nil
	case "uint":
		if _, err := strconv.ParseUint(value, 10, 64); err != nil {
			return errors.BadRequest("CONFIG", fmt.Sprintf("invalid uint configuration value: %v", err))
		}
		return nil
	case "bool":
		if _, err := strconv.ParseBool(value); err != nil {
			return errors.BadRequest("CONFIG", fmt.Sprintf("invalid bool configuration value: %v", err))
		}
		return nil
	case "json":
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(value), &m); err != nil {
			return errors.BadRequest("CONFIG", "invalid JSON configuration value")
		}
		return nil
	case "array":
		var a []string
		if err := json.Unmarshal([]byte(value), &a); err != nil {
			return errors.BadRequest("CONFIG", "invalid array configuration value")
		}
		return nil
	case "TIMESTAMP":
		if _, err := time.Parse(time.RFC3339, value); err != nil {
			return errors.BadRequest("CONFIG", fmt.Sprintf("invalid timestamp configuration value: %v", err))
		}
		return nil
	case "date":
		if _, err := time.Parse("2006-01-02", value); err != nil {
			return errors.BadRequest("CONFIG", fmt.Sprintf("invalid date configuration value: %v", err))
		}
		return nil
	default:
		if configType == "string" || configType == "" {
			return nil
		}
		return errors.BadRequest("CONFIG", fmt.Sprintf("unsupported configuration type: %s", configType))
	}
}

// ========== WithAuth 方法（接收 proto 类型，返回 proto 类型）==========

// GetConfigurationWithAuth 获取配置
func (uc *ConfigurationUsecase) GetConfigurationWithAuth(ctx context.Context, req *v1.GetConfigurationRequest) (*v1.Configuration, error) {
	tenantID := tenantIDFromContext(ctx)
	config, err := uc.GetConfiguration(ctx, tenantID, req.Key)
	if err != nil {
		return nil, err
	}
	return convertConfiguration(config), nil
}

// GetConfigurationByGroupWithAuth 通过组获取配置
func (uc *ConfigurationUsecase) GetConfigurationByGroupWithAuth(ctx context.Context, req *v1.GetConfigurationByGroupRequest) (*v1.ConfigurationList, error) {
	if !IsValidConfigurationGroup(req.Group) {
		return nil, ErrInvalidConfigurationGroup
	}

	tenantID := tenantIDFromContext(ctx)
	configs, err := uc.GetConfigurationByGroup(ctx, tenantID, req.Group)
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

// ListConfigurationsWithAuth 列出配置
func (uc *ConfigurationUsecase) ListConfigurationsWithAuth(ctx context.Context, req *v1.ListConfigurationsRequest) (*v1.ConfigurationList, error) {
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

	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := int((page - 1) * req.PageSize)

	configs, total, err := uc.ListConfigurations(ctx, filter, offset, pageSize)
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

// CreateConfigurationWithAuth 创建配置
func (uc *ConfigurationUsecase) CreateConfigurationWithAuth(ctx context.Context, req *v1.Configuration) (*v1.Configuration, error) {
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

	created, err := uc.CreateConfiguration(ctx, config)
	if err != nil {
		return nil, err
	}

	return convertConfiguration(created), nil
}

// UpdateConfigurationWithAuth 更新配置
func (uc *ConfigurationUsecase) UpdateConfigurationWithAuth(ctx context.Context, req *v1.Configuration) (*v1.Configuration, error) {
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

	updated, err := uc.UpdateConfiguration(ctx, config)
	if err != nil {
		return nil, err
	}

	return convertConfiguration(updated), nil
}

// DeleteConfigurationWithAuth 删除配置
func (uc *ConfigurationUsecase) DeleteConfigurationWithAuth(ctx context.Context, req *v1.DeleteConfigurationRequest) (*emptypb.Empty, error) {
	tenantID := tenantIDFromContext(ctx)
	if err := uc.DeleteConfiguration(ctx, tenantID, req.Key); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// BatchUpdateConfigurationsWithAuth 批量更新配置
func (uc *ConfigurationUsecase) BatchUpdateConfigurationsWithAuth(ctx context.Context, req *v1.BatchUpdateConfigurationsRequest) (*v1.ConfigurationList, error) {
	if len(req.Items) == 0 {
		return nil, errors.BadRequest("CONFIG", "empty configuration batch")
	}

	tenantID := tenantIDFromContext(ctx)
	configs := make([]*ent.Configuration, 0, len(req.Items))
	for _, item := range req.Items {
		if item == nil || item.Key == "" {
			return nil, errors.BadRequest("CONFIG", "configuration key is required")
		}

		configs = append(configs, &ent.Configuration{
			Key:         item.Key,
			ConfigValue: item.ConfigValue,
		})
	}

	updated, err := uc.BatchUpdateConfigurations(ctx, tenantID, configs)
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
