package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/oauthprovider"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

// OAuthProviderRepo OAuth Provider 仓库
type OAuthProviderRepo struct {
	data *Data
}

// NewOAuthProviderRepo 创建 OAuth Provider 仓库
func NewOAuthProviderRepo(data *Data) biz.OAuthProviderRepo {
	return &OAuthProviderRepo{data: data}
}

// Create 创建 OAuth Provider
func (r *OAuthProviderRepo) Create(ctx context.Context, provider *ent.OAuthProvider) (*ent.OAuthProvider, error) {
	po, err := r.data.db.OAuthProvider.Create().
		SetID(idgen.NextId()).
		SetTenantID(provider.TenantID).
		SetName(provider.Name).
		SetDisplayName(provider.DisplayName).
		SetProviderType(provider.ProviderType).
		SetClientID(provider.ClientID).
		SetClientSecret(provider.ClientSecret).
		SetNillableExtraConfig(&provider.ExtraConfig).
		SetStatus(provider.Status).
		Save(ctx)

	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, errors.BadRequest("OAUTH_PROVIDER_EXISTS", "OAuth provider already exists")
		}
		return nil, err
	}

	return po, nil
}

// Update 更新 OAuth Provider
func (r *OAuthProviderRepo) Update(ctx context.Context, provider *ent.OAuthProvider) (*ent.OAuthProvider, error) {
	updateQuery := r.data.db.OAuthProvider.UpdateOneID(provider.ID).
		SetName(provider.Name).
		SetDisplayName(provider.DisplayName).
		SetProviderType(provider.ProviderType).
		SetClientID(provider.ClientID).
		SetClientSecret(provider.ClientSecret).
		SetStatus(provider.Status).
		SetUpdatedAt(time.Now())

	if provider.ExtraConfig != "" {
		updateQuery = updateQuery.SetExtraConfig(provider.ExtraConfig)
	}

	po, err := updateQuery.Save(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("OAUTH_PROVIDER_NOT_FOUND", "OAuth provider not found")
		}
		return nil, err
	}

	return po, nil
}

// Delete 删除 OAuth Provider
func (r *OAuthProviderRepo) Delete(ctx context.Context, id int64) error {
	err := r.data.db.OAuthProvider.DeleteOneID(id).Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return errors.NotFound("OAUTH_PROVIDER_NOT_FOUND", "OAuth provider not found")
		}
		return err
	}
	return nil
}

// FindByID 根据 ID 查询 OAuth Provider
func (r *OAuthProviderRepo) FindByID(ctx context.Context, id int64) (*ent.OAuthProvider, error) {
	po, err := r.data.db.OAuthProvider.Query().
		Where(oauthprovider.ID(id)).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("OAUTH_PROVIDER_NOT_FOUND", "OAuth provider not found")
		}
		return nil, err
	}

	return po, nil
}

// FindByName 根据名称查询 OAuth Provider
func (r *OAuthProviderRepo) FindByName(ctx context.Context, name string) (*ent.OAuthProvider, error) {
	po, err := r.data.db.OAuthProvider.Query().
		Where(oauthprovider.Name(name)).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("OAUTH_PROVIDER_NOT_FOUND", "OAuth provider not found")
		}
		return nil, err
	}

	return po, nil
}

// ListAll 列出所有启用的 OAuth Provider
func (r *OAuthProviderRepo) ListAll(ctx context.Context, tenantID int64) ([]*ent.OAuthProvider, error) {
	query := r.data.db.OAuthProvider.Query().
		Where(oauthprovider.Status(1)) // 只查询启用的

	if tenantID > 0 {
		query = query.Where(oauthprovider.TenantID(tenantID))
	}

	providers, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return providers, nil
}
