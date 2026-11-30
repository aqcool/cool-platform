package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/storage/internal/biz"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent/tenantstorageconfig"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

// tenantStorageConfigRepo is the TenantStorageConfig repository.
type tenantStorageConfigRepo struct {
	data *Data
	log  *log.Helper
}

// NewTenantStorageConfigRepo creates a new TenantStorageConfig repository.
func NewTenantStorageConfigRepo(data *Data, logger log.Logger) biz.TenantStorageConfigRepo {
	return &tenantStorageConfigRepo{
		data: data,
		log:  log.NewHelper(log.With(logger, "module", "data/tenant-storage-config")),
	}
}

// FindByTenantID retrieves a tenant storage config by tenant ID.
func (r *tenantStorageConfigRepo) FindByTenantID(ctx context.Context, tenantID int64) (*ent.TenantStorageConfig, error) {
	po, err := r.data.db.TenantStorageConfig.Query().
		Where(tenantstorageconfig.TenantID(tenantID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrTenantStorageConfigNotFound
		}
		return nil, err
	}

	return po, nil
}

// Create creates a new tenant storage config.
func (r *tenantStorageConfigRepo) Create(ctx context.Context, config *ent.TenantStorageConfig) (*ent.TenantStorageConfig, error) {
	po, err := r.data.db.TenantStorageConfig.Create().
		SetID(idgen.NextId()).
		SetTenantID(config.TenantID).
		SetEndpoint(config.Endpoint).
		SetAccessKey(config.AccessKey).
		SetSecretKey(config.SecretKey).
		SetBucket(config.Bucket).
		SetRegion(config.Region).
		SetUseSsl(config.UseSsl).
		SetUploadExpire(config.UploadExpire).
		SetDownloadExpire(config.DownloadExpire).
		SetIsCustom(config.IsCustom).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return po, nil
}

// Update updates an existing tenant storage config.
func (r *tenantStorageConfigRepo) Update(ctx context.Context, config *ent.TenantStorageConfig) (*ent.TenantStorageConfig, error) {
	po, err := r.data.db.TenantStorageConfig.UpdateOneID(config.ID).
		SetEndpoint(config.Endpoint).
		SetAccessKey(config.AccessKey).
		SetSecretKey(config.SecretKey).
		SetBucket(config.Bucket).
		SetRegion(config.Region).
		SetUseSsl(config.UseSsl).
		SetUploadExpire(config.UploadExpire).
		SetDownloadExpire(config.DownloadExpire).
		SetIsCustom(config.IsCustom).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return po, nil
}

// Delete deletes a tenant storage config by tenant ID.
func (r *tenantStorageConfigRepo) Delete(ctx context.Context, tenantID int64) error {
	_, err := r.data.db.TenantStorageConfig.Delete().
		Where(tenantstorageconfig.TenantID(tenantID)).
		Exec(ctx)
	return err
}