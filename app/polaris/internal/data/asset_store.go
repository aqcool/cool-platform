package data

import (
	"bytes"
	"context"
	stderrors "errors"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	pkgStorage "github.com/aqcool/cool-platform/pkg/storage"
)

type assetStore struct {
	localDir   string
	configRepo biz.ConfigurationRepo
	log        *slog.Logger
}

// NewAssetStore 创建按租户生效存储配置或本地目录兜底的图片对象存储适配器。
func NewAssetStore(c *conf.Data, configRepo biz.ConfigurationRepo, logger *slog.Logger) biz.AssetStore {
	localDir := "./uploads/core"
	if c != nil && c.Storage != nil && strings.TrimSpace(c.Storage.LocalDir) != "" {
		localDir = strings.TrimSpace(c.Storage.LocalDir)
	}
	var log *slog.Logger
	if logger != nil {
		log = logger.With("module", "data/asset_store")
	}
	return &assetStore{
		localDir:   localDir,
		configRepo: configRepo,
		log:        log,
	}
}

func (s *assetStore) Put(ctx context.Context, tenantID int64, key, contentType string, data []byte) error {
	store, err := s.storeForTenant(ctx, tenantID)
	if err != nil {
		return err
	}
	return store.PutObject(ctx, key, bytes.NewReader(data), contentType)
}

func (s *assetStore) Get(ctx context.Context, tenantID int64, key string) (io.ReadCloser, error) {
	store, err := s.storeForTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	rc, err := store.GetObject(ctx, key)
	if err != nil {
		if isStorageNotFoundErr(err) {
			return nil, biz.ErrAssetNotFound
		}
		return nil, err
	}
	return rc, nil
}

func (s *assetStore) Delete(ctx context.Context, tenantID int64, key string) error {
	store, err := s.storeForTenant(ctx, tenantID)
	if err != nil {
		return err
	}
	if err := store.DeleteObject(ctx, key); err != nil && !isStorageNotFoundErr(err) {
		return err
	}
	return nil
}

func (s *assetStore) storeForTenant(ctx context.Context, tenantID int64) (pkgStorage.Store, error) {
	cfgMap, err := s.resolveEffectiveStorage(ctx, tenantID)
	if err != nil && s.log != nil {
		s.log.Warn("resolve tenant storage config failed, falling back to local dir", slog.Int64("tenant_id", tenantID), slog.Any("error", err))
	}

	endpoint := strings.TrimSpace(cfgMap[biz.ConfigStorageEndpoint])
	bucket := strings.TrimSpace(cfgMap[biz.ConfigStorageBucket])
	accessKey := strings.TrimSpace(cfgMap[biz.ConfigStorageAccessKey])
	secretKey := strings.TrimSpace(cfgMap[biz.ConfigStorageSecretKey])
	if endpoint != "" && bucket != "" && accessKey != "" && secretKey != "" {
		useSSLRaw := strings.TrimSpace(cfgMap[biz.ConfigStorageUseSSL])
		useSSL := useSSLRaw == "1" || strings.EqualFold(useSSLRaw, "true")
		return pkgStorage.NewStore(ctx, pkgStorage.Config{
			Driver: pkgStorage.DriverS3,
			Bucket: bucket,
			S3: pkgStorage.S3Config{
				Endpoint:  endpoint,
				AccessKey: accessKey,
				SecretKey: secretKey,
				Region:    strings.TrimSpace(cfgMap[biz.ConfigStorageRegion]),
				UseSSL:    useSSL,
			},
		})
	}

	return pkgStorage.NewStore(ctx, pkgStorage.Config{
		Driver:   pkgStorage.DriverLocal,
		LocalDir: s.localDir,
	})
}

func (s *assetStore) resolveEffectiveStorage(ctx context.Context, tenantID int64) (map[string]string, error) {
	if s.configRepo == nil || tenantID <= 0 {
		return map[string]string{}, nil
	}
	items, err := s.configRepo.FindByGroup(ctx, tenantID, biz.ConfigurationGroupStorage)
	if err != nil {
		if stderrors.Is(err, biz.ErrConfigurationNotFound) {
			return map[string]string{}, nil
		}
		return nil, err
	}
	return configItemsToValueMap(items), nil
}

func isStorageNotFoundErr(err error) bool {
	if err == nil {
		return false
	}
	if os.IsNotExist(err) || stderrors.Is(err, os.ErrNotExist) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "nosuchkey") || strings.Contains(msg, "not found") || strings.Contains(msg, "statuscode: 404")
}
