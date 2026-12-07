package data

import (
	"context"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/configuration"
	"github.com/redis/go-redis/v9"
	"github.com/yitter/idgenerator-go/idgen"
)

type configurationRepo struct {
	data   *Data
	aesKey string
}

// NewConfigurationRepo creates a new ConfigurationRepo instance.
func NewConfigurationRepo(data *Data, auth *conf.Auth) biz.ConfigurationRepo {
	var aesKey string
	if auth != nil {
		aesKey = auth.AesKey
	}
	return &configurationRepo{
		data:   data,
		aesKey: aesKey,
	}
}

func (r *configurationRepo) encryptConfigValue(key, val string) (string, error) {
	if !biz.IsSecretConfigurationKey(key) || val == "" {
		return val, nil
	}
	return encryptAtRest(val, r.aesKey)
}

func (r *configurationRepo) decryptConfigEntity(po *ent.Configuration) *ent.Configuration {
	if po == nil {
		return nil
	}
	if biz.IsSecretConfigurationKey(po.Key) && po.ConfigValue != "" {
		po.ConfigValue = decryptAtRest(po.ConfigValue, r.aesKey)
	}
	return po
}

func (r *configurationRepo) FindByKey(ctx context.Context, tenantID int64, key string) (*ent.Configuration, error) {
	po, err := r.data.db.Configuration.Query().
		Where(
			configuration.TenantID(tenantID),
			configuration.KeyEQ(key),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrConfigurationNotFound
		}
		return nil, err
	}
	return r.decryptConfigEntity(po), nil
}

func (r *configurationRepo) FindByGroup(ctx context.Context, tenantID int64, group string) ([]*ent.Configuration, error) {
	pos, err := r.data.db.Configuration.Query().
		Where(
			configuration.TenantID(tenantID),
			configuration.GroupEQ(group),
		).
		Order(ent.Asc(configuration.FieldSort), ent.Asc(configuration.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	configs := make([]*ent.Configuration, 0, len(pos))
	for _, po := range pos {
		configs = append(configs, r.decryptConfigEntity(po))
	}
	return configs, nil
}

func (r *configurationRepo) List(ctx context.Context, filter *biz.ConfigurationFilter, offset, limit int) ([]*ent.Configuration, int64, error) {
	query := r.data.db.Configuration.Query()

	if filter != nil {
		if filter.TenantID != 0 {
			query = query.Where(configuration.TenantID(filter.TenantID))
		}
		if filter.Group != "" {
			query = query.Where(configuration.GroupEQ(filter.Group))
		}
		if filter.Key != "" {
			query = query.Where(configuration.KeyContains(filter.Key))
		}
		if filter.Name != "" {
			query = query.Where(configuration.NameContains(filter.Name))
		}
		if filter.Status != nil {
			query = query.Where(configuration.StatusEQ(*filter.Status))
		}
	}

	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	pos, err := query.
		Order(ent.Asc(configuration.FieldTenantID), ent.Asc(configuration.FieldGroup), ent.Asc(configuration.FieldSort)).
		Offset(offset).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	configs := make([]*ent.Configuration, 0, len(pos))
	for _, po := range pos {
		configs = append(configs, r.decryptConfigEntity(po))
	}
	return configs, int64(total), nil
}

func (r *configurationRepo) Create(ctx context.Context, config *ent.Configuration) (*ent.Configuration, error) {
	storedVal, err := r.encryptConfigValue(config.Key, config.ConfigValue)
	if err != nil {
		return nil, err
	}
	po, err := r.data.db.Configuration.Create().
		SetID(idgen.NextId()).
		SetTenantID(config.TenantID).
		SetGroup(config.Group).
		SetName(config.Name).
		SetType(config.Type).
		SetKey(config.Key).
		SetConfigValue(storedVal).
		SetDefaultValue(config.DefaultValue).
		SetSort(config.Sort).
		SetTip(config.Tip).
		SetIsDefault(config.IsDefault).
		SetStatus(config.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.decryptConfigEntity(po), nil
}

func (r *configurationRepo) Update(ctx context.Context, config *ent.Configuration) (*ent.Configuration, error) {
	storedVal, err := r.encryptConfigValue(config.Key, config.ConfigValue)
	if err != nil {
		return nil, err
	}
	po, err := r.data.db.Configuration.UpdateOneID(config.ID).
		SetGroup(config.Group).
		SetName(config.Name).
		SetType(config.Type).
		SetConfigValue(storedVal).
		SetDefaultValue(config.DefaultValue).
		SetSort(config.Sort).
		SetTip(config.Tip).
		SetStatus(config.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.decryptConfigEntity(po), nil
}

func (r *configurationRepo) BatchUpdate(ctx context.Context, configs []*ent.Configuration) ([]*ent.Configuration, error) {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, err
	}

	updated := make([]*ent.Configuration, 0, len(configs))
	for _, config := range configs {
		storedVal, encErr := r.encryptConfigValue(config.Key, config.ConfigValue)
		if encErr != nil {
			_ = tx.Rollback()
			return nil, encErr
		}
		var (
			po      *ent.Configuration
			saveErr error
		)
		if config.ID == 0 {
			po, saveErr = tx.Configuration.Create().
				SetID(idgen.NextId()).
				SetTenantID(config.TenantID).
				SetGroup(config.Group).
				SetName(config.Name).
				SetType(config.Type).
				SetKey(config.Key).
				SetConfigValue(storedVal).
				SetDefaultValue(config.DefaultValue).
				SetSort(config.Sort).
				SetTip(config.Tip).
				SetIsDefault(config.IsDefault).
				SetStatus(config.Status).
				Save(ctx)
		} else {
			po, saveErr = tx.Configuration.UpdateOneID(config.ID).
				SetGroup(config.Group).
				SetName(config.Name).
				SetType(config.Type).
				SetConfigValue(storedVal).
				SetDefaultValue(config.DefaultValue).
				SetSort(config.Sort).
				SetTip(config.Tip).
				SetStatus(config.Status).
				Save(ctx)
		}
		if saveErr != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				return nil, rollbackErr
			}
			return nil, saveErr
		}
		updated = append(updated, r.decryptConfigEntity(po))
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return updated, nil
}

func (r *configurationRepo) Delete(ctx context.Context, tenantID int64, key string) error {
	config, err := r.FindByKey(ctx, tenantID, key)
	if err != nil {
		return err
	}

	return r.data.db.Configuration.DeleteOneID(config.ID).Exec(ctx)
}

func (r *configurationRepo) GetCachedValue(ctx context.Context, tenantID int64, key string) (string, bool, error) {
	if r.data.redis == nil {
		return "", false, nil
	}
	cacheKey := fmt.Sprintf("config:%d:%s", tenantID, key)
	val, err := r.data.redis.Get(ctx, cacheKey).Result()
	if err == redis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if biz.IsSecretConfigurationKey(key) && val != "" {
		val = decryptAtRest(val, r.aesKey)
	}
	return val, true, nil
}

func (r *configurationRepo) SetCachedValue(ctx context.Context, tenantID int64, key, value string, ttl time.Duration) error {
	if r.data.redis == nil {
		return nil
	}
	storedVal, err := r.encryptConfigValue(key, value)
	if err != nil {
		return err
	}
	cacheKey := fmt.Sprintf("config:%d:%s", tenantID, key)
	return r.data.redis.Set(ctx, cacheKey, storedVal, ttl).Err()
}

func (r *configurationRepo) DeleteCachedValue(ctx context.Context, tenantID int64, key string) error {
	if r.data.redis == nil {
		return nil
	}
	cacheKey := fmt.Sprintf("config:%d:%s", tenantID, key)
	return r.data.redis.Del(ctx, cacheKey).Err()
}

func (r *configurationRepo) DeleteCachedGroup(ctx context.Context, tenantID int64, group string) error {
	if r.data.redis == nil {
		return nil
	}
	groupCacheKey := fmt.Sprintf("config:%d:group:%s", tenantID, group)
	return r.data.redis.Del(ctx, groupCacheKey).Err()
}
