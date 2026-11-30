package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	entapikey "github.com/aqcool/cool-platform/app/core/internal/data/ent/apikey"
	pkgapikey "github.com/aqcool/cool-platform/app/core/internal/infra/apikey"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

// apiKeyRepo API Key 仓库
type apiKeyRepo struct {
	data    *Data
	manager *pkgapikey.Manager
	logger  *log.Helper
}

// NewAPIKeyRepo 创建 API Key 仓库
func NewAPIKeyRepo(data *Data, logger log.Logger) biz.APIKeyRepo {
	return &apiKeyRepo{
		data:    data,
		manager: pkgapikey.NewManager(),
		logger:  log.NewHelper(logger),
	}
}

// Create 创建 API Key
func (r *apiKeyRepo) Create(ctx context.Context, key *ent.Apikey) (*ent.Apikey, string, error) {
	// 生成 Key 和 Secret
	apiKey, secret, secretHash, err := r.manager.GenerateKeyPair()
	if err != nil {
		r.logger.Errorf("failed to generate key pair: %v", err)
		return nil, "", err
	}

	// 创建数据库记录
	create := r.data.db.Apikey.Create().
		SetID(idgen.NextId()).
		SetTenantID(key.TenantID).
		SetName(key.Name).
		SetKey(apiKey).
		SetSecret(secretHash).
		SetRateLimit(key.RateLimit).
		SetStatus(1) // 默认启用

	if key.Scopes != nil {
		create.SetScopes(key.Scopes)
	}
	if key.AllowedIps != nil {
		create.SetAllowedIps(key.AllowedIps)
	}
	if key.AllowedOrigins != nil {
		create.SetAllowedOrigins(key.AllowedOrigins)
	}
	if key.ExpiresAt != nil {
		create.SetExpiresAt(*key.ExpiresAt)
	}

	po, err := create.Save(ctx)

	if err != nil {
		r.logger.Errorf("failed to create api key: %v", err)
		return nil, "", errors.New(500, "APIKEY_CREATE_FAILED", "failed to create api key")
	}

	return po, secret, nil
}

// Update 更新 API Key
func (r *apiKeyRepo) Update(ctx context.Context, key *ent.Apikey) (*ent.Apikey, error) {
	update := r.data.db.Apikey.UpdateOneID(key.ID)

	if key.Name != "" {
		update.SetName(key.Name)
	}
	if key.Scopes != nil {
		update.SetScopes(key.Scopes)
	}
	if key.RateLimit > 0 {
		update.SetRateLimit(key.RateLimit)
	}
	if key.AllowedIps != nil {
		update.SetAllowedIps(key.AllowedIps)
	}
	if key.AllowedOrigins != nil {
		update.SetAllowedOrigins(key.AllowedOrigins)
	}
	if key.ExpiresAt != nil {
		update.SetExpiresAt(*key.ExpiresAt)
	}
	if key.Status > 0 {
		update.SetStatus(key.Status)
	}

	po, err := update.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAPIKeyNotFound
		}
		r.logger.Errorf("failed to update api key: %v", err)
		return nil, errors.New(500, "APIKEY_UPDATE_FAILED", "failed to update api key")
	}

	return po, nil
}

// Delete 删除 API Key
func (r *apiKeyRepo) Delete(ctx context.Context, id int64) error {
	err := r.data.db.Apikey.DeleteOneID(id).Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrAPIKeyNotFound
		}
		r.logger.Errorf("failed to delete api key: %v", err)
		return errors.New(500, "APIKEY_DELETE_FAILED", "failed to delete api key")
	}
	return nil
}

// FindByID 根据 ID 查询 API Key
func (r *apiKeyRepo) FindByID(ctx context.Context, id int64) (*ent.Apikey, error) {
	po, err := r.data.db.Apikey.Query().
		Where(entapikey.IDEQ(id)).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAPIKeyNotFound
		}
		r.logger.Errorf("failed to find api key by id: %v", err)
		return nil, errors.New(500, "APIKEY_QUERY_FAILED", "failed to query api key")
	}

	return po, nil
}

// FindByKey 根据 Key 查询 API Key
func (r *apiKeyRepo) FindByKey(ctx context.Context, key string) (*ent.Apikey, error) {
	po, err := r.data.db.Apikey.Query().
		Where(entapikey.KeyEQ(key)).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAPIKeyNotFound
		}
		r.logger.Errorf("failed to find api key by key: %v", err)
		return nil, errors.New(500, "APIKEY_QUERY_FAILED", "failed to query api key")
	}

	return po, nil
}

// List 列出 API Key
func (r *apiKeyRepo) List(ctx context.Context, tenantID int64, page, pageSize int) ([]*ent.Apikey, int, error) {
	query := r.data.db.Apikey.Query().
		Where(entapikey.TenantIDEQ(tenantID))

	// 状态过滤
	query.Where(entapikey.StatusNEQ(0)) // 过滤已删除的

	// 计算总数
	total, err := query.Count(ctx)
	if err != nil {
		r.logger.Errorf("failed to count api keys: %v", err)
		return nil, 0, errors.New(500, "APIKEY_COUNT_FAILED", "failed to count api keys")
	}

	// 分页查询
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	pos, err := query.
		Order(ent.Desc(entapikey.FieldCreatedAt)).
		Offset(offset).
		Limit(pageSize).
		All(ctx)

	if err != nil {
		r.logger.Errorf("failed to list api keys: %v", err)
		return nil, 0, errors.New(500, "APIKEY_QUERY_FAILED", "failed to query api keys")
	}

	return pos, total, nil
}

// RecordUsage 记录使用
func (r *apiKeyRepo) RecordUsage(ctx context.Context, id int64) error {
	now := time.Now()
	err := r.data.db.Apikey.UpdateOneID(id).
		SetLastUsedAt(now).
		Exec(ctx)

	if err != nil {
		r.logger.Warnf("failed to record api key usage: %v", err)
		// 使用记录失败不影响请求
	}
	return nil
}

// RegenerateSecret 重新生成 Secret
func (r *apiKeyRepo) RegenerateSecret(ctx context.Context, id int64) (string, error) {
	// 生成新的 Secret
	secret, err := r.manager.GenerateSecret()
	if err != nil {
		r.logger.Errorf("failed to generate secret: %v", err)
		return "", errors.New(500, "SECRET_GENERATE_FAILED", "failed to generate secret")
	}

	// 哈希 Secret
	secretHash, err := r.manager.HashSecret(secret)
	if err != nil {
		r.logger.Errorf("failed to hash secret: %v", err)
		return "", errors.New(500, "SECRET_HASH_FAILED", "failed to hash secret")
	}

	// 更新数据库
	err = r.data.db.Apikey.UpdateOneID(id).
		SetSecret(secretHash).
		Exec(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return "", biz.ErrAPIKeyNotFound
		}
		r.logger.Errorf("failed to update secret: %v", err)
		return "", errors.New(500, "APIKEY_UPDATE_FAILED", "failed to update secret")
	}

	return secret, nil
}

// LoadByKey 加载 API Key 信息（用于中间件）
func (r *apiKeyRepo) LoadByKey(ctx context.Context, key string) (*ent.Apikey, error) {
	return r.FindByKey(ctx, key)
}