package data

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/oauthprovider"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type externalOAuthClientFactory struct{}

func NewExternalOAuthClientFactory() biz.ExternalOAuthClientFactory {
	return &externalOAuthClientFactory{}
}

func (f *externalOAuthClientFactory) New(providerType, clientID, clientSecret, redirectURI string, extra map[string]string) (biz.ExternalOAuthClient, error) {
	switch providerType {
	case "dingtalk", "wecom", "feishu", "wechat", "qq":
		return &externalOAuthClient{providerType: providerType, clientID: clientID, clientSecret: clientSecret, redirectURI: redirectURI, agentID: extra["agent_id"], httpClient: http.DefaultClient}, nil
	default:
		return nil, fmt.Errorf("不支持的 OAuth 提供方类型：%s", providerType)
	}
}

type externalOAuthClient struct {
	providerType string
	clientID     string
	clientSecret string
	redirectURI  string
	agentID      string
	httpClient   *http.Client
}

func (c *externalOAuthClient) GetAuthURL(state string) string {
	params := url.Values{"state": {state}, "redirect_uri": {c.redirectURI}}
	var endpoint string
	switch c.providerType {
	case "dingtalk":
		endpoint = "https://login.dingtalk.com/oauth2/auth"
		params.Set("client_id", c.clientID)
		params.Set("response_type", "code")
		params.Set("scope", "openid")
		params.Set("prompt", "consent")
	case "wecom":
		endpoint = "https://open.weixin.qq.com/connect/oauth2/authorize"
		params.Set("appid", c.clientID)
		params.Set("response_type", "code")
		params.Set("scope", "snsapi_privateinfo")
		params.Set("agentid", c.agentID)
		return endpoint + "?" + params.Encode() + "#wechat_redirect"
	case "feishu":
		endpoint = "https://open.feishu.cn/open-apis/authen/v1/authorize"
		params.Set("app_id", c.clientID)
	case "wechat":
		endpoint = "https://open.weixin.qq.com/connect/qrconnect"
		params.Set("appid", c.clientID)
		params.Set("response_type", "code")
		params.Set("scope", "snsapi_login")
		return endpoint + "?" + params.Encode() + "#wechat_redirect"
	case "qq":
		endpoint = "https://graph.qq.com/oauth2.0/authorize"
		params.Set("client_id", c.clientID)
		params.Set("response_type", "code")
		params.Set("scope", "get_user_info")
	}
	return endpoint + "?" + params.Encode()
}

func (c *externalOAuthClient) ExchangeToken(ctx context.Context, code string) (*biz.ExternalOAuthToken, error) {
	switch c.providerType {
	case "dingtalk":
		values := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "client_id": {c.clientID}, "client_secret": {c.clientSecret}, "redirect_uri": {c.redirectURI}}
		var result biz.ExternalOAuthToken
		if err := c.request(ctx, http.MethodPost, "https://api.dingtalk.com/v1.0/oauth2/userAccessToken", strings.NewReader(values.Encode()), map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, &result); err != nil {
			return nil, err
		}
		return &result, nil
	case "wecom":
		endpoint := "https://qyapi.weixin.qq.com/cgi-bin/gettoken?" + url.Values{"corpid": {c.clientID}, "corpsecret": {c.clientSecret}}.Encode()
		var access struct {
			AccessToken string `json:"access_token"`
			ExpiresIn   int64  `json:"expires_in"`
			ErrCode     int    `json:"errcode"`
			ErrMsg      string `json:"errmsg"`
		}
		if err := c.request(ctx, http.MethodGet, endpoint, nil, nil, &access); err != nil {
			return nil, err
		}
		if access.ErrCode != 0 {
			return nil, fmt.Errorf("wecom token exchange failed: %s", access.ErrMsg)
		}
		var user struct {
			UserID  string `json:"userid"`
			UnionID string `json:"unionid"`
			ErrCode int    `json:"errcode"`
			ErrMsg  string `json:"errmsg"`
		}
		endpoint = "https://qyapi.weixin.qq.com/cgi-bin/auth/getuserinfo?" + url.Values{"access_token": {access.AccessToken}, "code": {code}}.Encode()
		if err := c.request(ctx, http.MethodGet, endpoint, nil, nil, &user); err != nil {
			return nil, err
		}
		if user.ErrCode != 0 {
			return nil, fmt.Errorf("wecom user info failed: %s", user.ErrMsg)
		}
		return &biz.ExternalOAuthToken{AccessToken: access.AccessToken, ExpiresIn: access.ExpiresIn, OpenID: user.UserID, UnionID: user.UnionID}, nil
	case "feishu":
		body := strings.NewReader(fmt.Sprintf(`{"grant_type":"authorization_code","code":%q}`, code))
		var result struct {
			Code    int                    `json:"code"`
			Message string                 `json:"msg"`
			Data    biz.ExternalOAuthToken `json:"data"`
		}
		if err := c.request(ctx, http.MethodPost, "https://open.feishu.cn/open-apis/authen/v1/oidc/access_token", body, map[string]string{"Content-Type": "application/json", "Authorization": "Bearer " + c.clientSecret}, &result); err != nil {
			return nil, err
		}
		if result.Code != 0 {
			return nil, fmt.Errorf("feishu token exchange failed: %s", result.Message)
		}
		return &result.Data, nil
	case "wechat":
		endpoint := "https://api.weixin.qq.com/sns/oauth2/access_token?" + url.Values{"appid": {c.clientID}, "secret": {c.clientSecret}, "code": {code}, "grant_type": {"authorization_code"}}.Encode()
		var result struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			ExpiresIn    int64  `json:"expires_in"`
			OpenID       string `json:"openid"`
			UnionID      string `json:"unionid"`
			Scope        string `json:"scope"`
			ErrCode      int    `json:"errcode"`
			ErrMsg       string `json:"errmsg"`
		}
		if err := c.request(ctx, http.MethodGet, endpoint, nil, nil, &result); err != nil {
			return nil, err
		}
		if result.ErrCode != 0 {
			return nil, fmt.Errorf("wechat token exchange failed: %s", result.ErrMsg)
		}
		return &biz.ExternalOAuthToken{AccessToken: result.AccessToken, RefreshToken: result.RefreshToken, ExpiresIn: result.ExpiresIn, OpenID: result.OpenID, UnionID: result.UnionID, Scope: result.Scope, TokenType: "Bearer"}, nil
	case "qq":
		endpoint := "https://graph.qq.com/oauth2.0/token?" + url.Values{"client_id": {c.clientID}, "client_secret": {c.clientSecret}, "code": {code}, "redirect_uri": {c.redirectURI}, "grant_type": {"authorization_code"}}.Encode()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		values, err := url.ParseQuery(string(body))
		if err != nil || values.Get("access_token") == "" {
			return nil, fmt.Errorf("qq token exchange failed")
		}
		openID, err := c.qqOpenID(ctx, values.Get("access_token"))
		if err != nil {
			return nil, err
		}
		expires, _ := time.ParseDuration(values.Get("expires_in") + "s")
		return &biz.ExternalOAuthToken{AccessToken: values.Get("access_token"), RefreshToken: values.Get("refresh_token"), ExpiresIn: int64(expires.Seconds()), OpenID: openID, TokenType: "Bearer"}, nil
	}
	return nil, fmt.Errorf("不支持的 OAuth 提供方类型")
}

func (c *externalOAuthClient) GetUserInfo(ctx context.Context, accessToken string) (*biz.ExternalOAuthUser, error) {
	var endpoint string
	var headers map[string]string
	switch c.providerType {
	case "dingtalk":
		endpoint = "https://api.dingtalk.com/v1.0/contact/users/me"
		headers = map[string]string{"x-acs-dingtalk-access-token": accessToken}
	case "feishu":
		endpoint = "https://open.feishu.cn/open-apis/authen/v1/user_info"
		headers = map[string]string{"Authorization": "Bearer " + accessToken}
	case "wechat":
		endpoint = "https://api.weixin.qq.com/sns/userinfo?" + url.Values{"access_token": {accessToken}}.Encode()
	case "qq":
		openID, err := c.qqOpenID(ctx, accessToken)
		if err != nil {
			return nil, err
		}
		endpoint = "https://graph.qq.com/user/get_user_info?" + url.Values{"access_token": {accessToken}, "oauth_consumer_key": {c.clientID}, "openid": {openID}}.Encode()
	case "wecom":
		return nil, fmt.Errorf("wecom user info is returned during token exchange")
	}
	var raw map[string]any
	if err := c.request(ctx, http.MethodGet, endpoint, nil, headers, &raw); err != nil {
		return nil, err
	}
	data := raw
	if nested, ok := raw["data"].(map[string]any); ok {
		data = nested
	}
	stringValue := func(keys ...string) string {
		for _, key := range keys {
			if value, ok := data[key].(string); ok {
				return value
			}
		}
		return ""
	}
	return &biz.ExternalOAuthUser{OpenID: stringValue("openId", "open_id", "openid"), UnionID: stringValue("unionId", "union_id", "unionid"), Nickname: stringValue("nick", "name", "nickname"), Avatar: stringValue("avatarUrl", "avatar_url", "headimgurl", "figureurl_qq_2"), Email: stringValue("email"), Mobile: stringValue("mobile")}, nil
}

func (c *externalOAuthClient) qqOpenID(ctx context.Context, accessToken string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://graph.qq.com/oauth2.0/me?access_token="+url.QueryEscape(accessToken), nil)
	if err != nil {
		return "", err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	matches := regexp.MustCompile(`callback\((.*)\);`).FindSubmatch(body)
	if len(matches) != 2 {
		return "", fmt.Errorf("invalid qq openid response")
	}
	var result struct {
		OpenID  string `json:"openid"`
		Error   int    `json:"error"`
		Message string `json:"error_description"`
	}
	if err := json.Unmarshal(matches[1], &result); err != nil {
		return "", err
	}
	if result.Error != 0 {
		return "", fmt.Errorf("get qq openid failed: %s", result.Message)
	}
	return result.OpenID, nil
}

func (c *externalOAuthClient) request(ctx context.Context, method, endpoint string, body io.Reader, headers map[string]string, target any) error {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return err
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("oauth provider returned status %d", resp.StatusCode)
	}
	return json.Unmarshal(payload, target)
}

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
			return nil, errors.BadRequest("OAUTH_PROVIDER_EXISTS", "OAuth 提供方已存在")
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
		SetExtraConfig(provider.ExtraConfig).
		SetStatus(provider.Status).
		SetUpdatedAt(time.Now())

	if provider.ClientSecret != "" {
		updateQuery = updateQuery.SetClientSecret(provider.ClientSecret)
	}

	po, err := updateQuery.Save(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("OAUTH_PROVIDER_NOT_FOUND", "OAuth 提供方不存在")
		}
		if ent.IsConstraintError(err) {
			return nil, errors.BadRequest("OAUTH_PROVIDER_EXISTS", "OAuth 提供方标识已存在")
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
			return errors.NotFound("OAUTH_PROVIDER_NOT_FOUND", "OAuth 提供方不存在")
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
			return nil, errors.NotFound("OAUTH_PROVIDER_NOT_FOUND", "OAuth 提供方不存在")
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
			return nil, errors.NotFound("OAUTH_PROVIDER_NOT_FOUND", "OAuth 提供方不存在")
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

// ListByTenant 列出指定租户下全部状态的 OAuth Provider（管理端使用）
func (r *OAuthProviderRepo) ListByTenant(ctx context.Context, tenantID int64) ([]*ent.OAuthProvider, error) {
	query := r.data.db.OAuthProvider.Query()
	if tenantID > 0 {
		query = query.Where(oauthprovider.TenantID(tenantID))
	}

	providers, err := query.Order(ent.Desc(oauthprovider.FieldCreatedAt), ent.Desc(oauthprovider.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}

	return providers, nil
}
