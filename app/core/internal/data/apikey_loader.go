package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	entapikey "github.com/aqcool/cool-platform/app/core/internal/data/ent/apikey"
	pkgapikey "github.com/aqcool/cool-platform/app/core/internal/infra/apikey"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
)

// apiKeyLoader 实现 pkg/apikey.APIKeyLoader 接口
type apiKeyLoader struct {
	data   *Data
	logger *log.Helper
}

// NewAPIKeyLoader 创建 API Key 加载器
func NewAPIKeyLoader(data *Data, logger log.Logger) pkgapikey.APIKeyLoader {
	return &apiKeyLoader{
		data:   data,
		logger: log.NewHelper(logger),
	}
}

// LoadByKey 根据 Key 加载 API Key 信息
func (l *apiKeyLoader) LoadByKey(ctx context.Context, key string) (*pkgapikey.APIKeyInfo, error) {
	po, err := l.data.db.Apikey.Query().
		Where(entapikey.KeyEQ(key)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, pkgapikey.ErrKeyNotFound
		}
		l.logger.Warnf("failed to load api key: %v", err)
		return nil, err
	}

	return &pkgapikey.APIKeyInfo{
		KeyID:          po.ID,
		Key:            po.Key,
		SecretHash:     po.Secret,
		TenantID:       po.TenantID,
		Scopes:         po.Scopes,
		RateLimit:      po.RateLimit,
		AllowedIPs:     po.AllowedIps,
		AllowedOrigins: po.AllowedOrigins,
		ExpiresAt:      expiresAtPtr(po.ExpiresAt),
		Status:         po.Status,
	}, nil
}

// RecordUsage 记录使用
func (l *apiKeyLoader) RecordUsage(ctx context.Context, keyID int64) error {
	now := time.Now()
	err := l.data.db.Apikey.UpdateOneID(keyID).
		SetLastUsedAt(now).
		Exec(ctx)
	if err != nil {
		l.logger.Warnf("failed to record api key usage: %v", err)
	}
	return nil
}

// NewAPIKeyValidator 创建 API Key 验证器
func NewAPIKeyValidator(loader pkgapikey.APIKeyLoader, rdb *redis.Client, logger log.Logger) *pkgapikey.Validator {
	return pkgapikey.NewValidator(
		pkgapikey.NewManager(),
		pkgapikey.NewSigner(),
		rdb,
		logger,
	)
}

func expiresAtPtr(t *time.Time) *time.Time {
	if t == nil || t.IsZero() {
		return nil
	}
	return t
}
