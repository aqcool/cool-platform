package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/oauthclient"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

// oAuthClientRepo OAuth 客户端仓库
type oAuthClientRepo struct {
	data *Data
}

// NewOAuthClientRepo 创建 OAuth 客户端仓库
func NewOAuthClientRepo(data *Data) biz.OAuthClientRepo {
	return &oAuthClientRepo{data: data}
}

// Create 创建 OAuth 客户端
func (r *oAuthClientRepo) Create(ctx context.Context, client *ent.OAuthClient) (*ent.OAuthClient, error) {
	// 创建客户端记录（client.ClientSecret 已经是哈希后的值）
	po, err := r.data.db.OAuthClient.Create().
		SetID(idgen.NextId()).
		SetTenantID(client.TenantID).
		SetClientID(client.ClientID).
		SetClientSecret(client.ClientSecret).
		SetName(client.Name).
		SetRedirectUris(client.RedirectUris).
		SetGrantTypes(client.GrantTypes).
		SetScopes(client.Scopes).
		SetIsConfidential(client.IsConfidential).
		SetTokenLifetime(client.TokenLifetime).
		SetRefreshTokenLifetime(client.RefreshTokenLifetime).
		SetDescription(client.Description).
		SetLogoURL(client.LogoURL).
		SetHomepageURL(client.HomepageURL).
		SetStatus(client.Status).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return po, nil
}

// Update 更新 OAuth 客户端
func (r *oAuthClientRepo) Update(ctx context.Context, client *ent.OAuthClient) (*ent.OAuthClient, error) {
	update := r.data.db.OAuthClient.UpdateOneID(client.ID)

	if client.Name != "" {
		update.SetName(client.Name)
	}
	if len(client.RedirectUris) > 0 {
		update.SetRedirectUris(client.RedirectUris)
	}
	if len(client.GrantTypes) > 0 {
		update.SetGrantTypes(client.GrantTypes)
	}
	if len(client.Scopes) > 0 {
		update.SetScopes(client.Scopes)
	}
	if client.TokenLifetime > 0 {
		update.SetTokenLifetime(client.TokenLifetime)
	}
	if client.RefreshTokenLifetime > 0 {
		update.SetRefreshTokenLifetime(client.RefreshTokenLifetime)
	}
	if client.Description != "" {
		update.SetDescription(client.Description)
	}
	if client.LogoURL != "" {
		update.SetLogoURL(client.LogoURL)
	}
	if client.HomepageURL != "" {
		update.SetHomepageURL(client.HomepageURL)
	}
	if client.Status > 0 {
		update.SetStatus(client.Status)
	}

	po, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}

	return po, nil
}

// Delete 删除 OAuth 客户端
func (r *oAuthClientRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.OAuthClient.DeleteOneID(id).Exec(ctx)
}

// FindByID 根据 ID 查询客户端
func (r *oAuthClientRepo) FindByID(ctx context.Context, id int64) (*ent.OAuthClient, error) {
	po, err := r.data.db.OAuthClient.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("OAUTH_CLIENT_NOT_FOUND", "oauth client not found")
		}
		return nil, err
	}
	return po, nil
}

// FindByClientID 根据 ClientID 查询客户端
func (r *oAuthClientRepo) FindByClientID(ctx context.Context, clientID string) (*ent.OAuthClient, error) {
	po, err := r.data.db.OAuthClient.Query().
		Where(oauthclient.ClientIDEQ(clientID)).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("OAUTH_CLIENT_NOT_FOUND", "oauth client not found")
		}
		return nil, err
	}

	return po, nil
}

// List 列出客户端
func (r *oAuthClientRepo) List(ctx context.Context, tenantID int64, page, pageSize int) ([]*ent.OAuthClient, int, error) {
	query := r.data.db.OAuthClient.Query().
		Where(oauthclient.TenantIDEQ(tenantID))

	// 获取总数
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	pos, err := query.
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Order(ent.Desc(oauthclient.FieldCreatedAt)).
		All(ctx)

	if err != nil {
		return nil, 0, err
	}

	clients := make([]*ent.OAuthClient, 0, len(pos))
	for _, po := range pos {
		clients = append(clients, po)
	}

	return clients, total, nil
}

// RegenerateSecret 重新生成客户端密钥
func (r *oAuthClientRepo) RegenerateSecret(ctx context.Context, id int64, hashedSecret string) error {
	// 更新密钥（hashedSecret 已经是哈希后的值）
	_, err := r.data.db.OAuthClient.UpdateOneID(id).
		SetClientSecret(hashedSecret).
		Save(ctx)

	return err
}