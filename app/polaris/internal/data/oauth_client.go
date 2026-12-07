package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/oauthclient"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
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
		SetNillableTenantID(client.TenantID).
		SetIsBuiltin(client.IsBuiltin).
		SetClientID(client.ClientID).
		SetClientSecret(client.ClientSecret).
		SetName(client.Name).
		SetRedirectUris(client.RedirectUris).
		SetGrantTypes(client.GrantTypes).
		SetScopes(client.Scopes).
		SetIsConfidential(client.IsConfidential).
		SetIsThirdParty(client.IsThirdParty).
		SetTokenLifetime(client.TokenLifetime).
		SetRefreshTokenLifetime(client.RefreshTokenLifetime).
		SetRequirePkce(client.RequirePkce).
		SetCorsOrigins(client.CorsOrigins).
		SetIDTokenLifetime(client.IDTokenLifetime).
		SetRequireMfa(client.RequireMfa).
		SetAllowedAudiences(client.AllowedAudiences).
		SetPostLogoutRedirectUris(client.PostLogoutRedirectUris).
		SetBackchannelLogoutURI(client.BackchannelLogoutURI).
		SetBackchannelLogoutSessionRequired(client.BackchannelLogoutSessionRequired).
		SetCustomData(client.CustomData).
		SetAccessPolicy(client.AccessPolicy).
		SetClaimsMapping(client.ClaimsMapping).
		SetLoginOverride(client.LoginOverride).
		SetRequireDpop(client.RequireDpop).
		SetRequirePar(client.RequirePar).
		SetAllowTokenExchange(client.AllowTokenExchange).
		SetAllowedExchangeTargets(client.AllowedExchangeTargets).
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
	update.SetRedirectUris(client.RedirectUris)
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
	if client.IDTokenLifetime > 0 {
		update.SetIDTokenLifetime(client.IDTokenLifetime)
	}
	update.
		SetRequirePkce(client.RequirePkce).
		SetCorsOrigins(client.CorsOrigins).
		SetRequireMfa(client.RequireMfa).
		SetAllowedAudiences(client.AllowedAudiences).
		SetPostLogoutRedirectUris(client.PostLogoutRedirectUris).
		SetBackchannelLogoutURI(client.BackchannelLogoutURI).
		SetBackchannelLogoutSessionRequired(client.BackchannelLogoutSessionRequired).
		SetCustomData(client.CustomData).
		SetAccessPolicy(client.AccessPolicy).
		SetClaimsMapping(client.ClaimsMapping).
		SetLoginOverride(client.LoginOverride).
		SetRequireDpop(client.RequireDpop).
		SetRequirePar(client.RequirePar).
		SetAllowTokenExchange(client.AllowTokenExchange).
		SetAllowedExchangeTargets(client.AllowedExchangeTargets).
		SetDescription(client.Description).
		SetHomepageURL(client.HomepageURL)
	if client.LogoURL != "" {
		update.SetLogoURL(client.LogoURL)
	}
	if client.Status > 0 {
		update.SetStatus(client.Status)
	}

	if client.TenantID == nil {
		ctx = middleware.SkipTenantScope(ctx)
	}
	po, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}

	return po, nil
}

// Delete 删除 OAuth 客户端
func (r *oAuthClientRepo) Delete(ctx context.Context, id int64) error {
	if claims, ok := authn.FromContext(ctx); ok && !claims.IsSuper && claims.TenantID > 0 {
		affected, err := r.data.db.OAuthClient.Delete().
			Where(oauthclient.IDEQ(id), oauthclient.TenantIDEQ(claims.TenantID)).
			Exec(ctx)
		if err != nil {
			return err
		}
		if affected == 0 {
			return errors.NotFound("OAUTH_CLIENT_NOT_FOUND", "OAuth 客户端不存在")
		}
		return nil
	}
	return r.data.db.OAuthClient.DeleteOneID(id).Exec(ctx)
}

// FindByID 根据 ID 查询客户端
func (r *oAuthClientRepo) FindByID(ctx context.Context, id int64) (*ent.OAuthClient, error) {
	queryCtx := ctx
	claims, hasClaims := authn.FromContext(ctx)
	if hasClaims && claims.IsSuper {
		queryCtx = middleware.SkipTenantScope(ctx)
	}
	po, err := r.data.db.OAuthClient.Get(queryCtx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("OAUTH_CLIENT_NOT_FOUND", "OAuth 客户端不存在")
		}
		return nil, err
	}
	if hasClaims && !claims.IsSuper && claims.TenantID > 0 && (po.TenantID == nil || *po.TenantID != claims.TenantID) {
		return nil, pkgAuthz.ErrForbidden
	}
	return po, nil
}

// FindByClientID 根据 ClientID 查询客户端
func (r *oAuthClientRepo) FindByClientID(ctx context.Context, clientID string) (*ent.OAuthClient, error) {
	query := r.data.db.OAuthClient.Query().Where(oauthclient.ClientIDEQ(clientID))
	if biz.IsFirstPartyClientID(clientID) {
		// 只有平台预置的第一方客户端能被各租户共用；按内置标记与平台域同时限定查询。
		ctx = middleware.SkipTenantScope(ctx)
		query.Where(oauthclient.IsBuiltinEQ(true), oauthclient.TenantIDIsNil())
	}
	po, err := query.Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("OAUTH_CLIENT_NOT_FOUND", "OAuth 客户端不存在")
		}
		return nil, err
	}

	return po, nil
}

// List 列出客户端
func (r *oAuthClientRepo) List(ctx context.Context, tenantID int64, opts ...biz.ListOption) ([]*ent.OAuthClient, int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}

	scope := oauthclient.TenantIDEQ(tenantID)
	if claims, ok := authn.FromContext(ctx); ok && claims.IsSuper {
		ctx = middleware.SkipTenantScope(ctx)
		scope = oauthclient.Or(scope, oauthclient.And(oauthclient.IsBuiltinEQ(true), oauthclient.TenantIDIsNil()))
	}
	query := r.data.db.OAuthClient.Query().Where(scope)
	if isThirdParty, ok := o.BoolFilters["is_third_party"]; ok {
		query = query.Where(oauthclient.IsThirdPartyEQ(isThirdParty))
	}

	// 获取总数
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	pos, err := query.
		Offset(o.Offset).
		Limit(o.Limit).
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
	update := r.data.db.OAuthClient.UpdateOneID(id).
		SetClientSecret(hashedSecret)
	if claims, ok := authn.FromContext(ctx); ok && !claims.IsSuper && claims.TenantID > 0 {
		update = update.Where(oauthclient.TenantIDEQ(claims.TenantID))
	}
	_, err := update.Save(ctx)
	if ent.IsNotFound(err) {
		return errors.NotFound("OAUTH_CLIENT_NOT_FOUND", "OAuth 客户端不存在")
	}
	return err
}
