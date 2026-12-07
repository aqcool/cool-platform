package data

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/oauthprovider"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type externalOAuthClientFactory struct{}

func NewExternalOAuthClientFactory() biz.ExternalOAuthClientFactory {
	return &externalOAuthClientFactory{}
}

func (f *externalOAuthClientFactory) New(providerType, clientID, clientSecret, redirectURI string, extra map[string]string) (biz.ExternalOAuthClient, error) {
	switch providerType {
	case "dingtalk", "wecom", "feishu", "wechat", "qq",
		"github", "google", "gitee", "gitlab", "microsoft",
		"oauth2", "oidc":
		var extraCopy map[string]string
		if len(extra) > 0 {
			extraCopy = maps.Clone(extra)
		} else {
			extraCopy = make(map[string]string)
		}
		return &externalOAuthClient{
			providerType: providerType,
			clientID:     clientID,
			clientSecret: clientSecret,
			redirectURI:  redirectURI,
			agentID:      extraCopy["agent_id"],
			extra:        extraCopy,
			httpClient:   http.DefaultClient,
		}, nil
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
	extra        map[string]string
	httpClient   *http.Client
}

func (c *externalOAuthClient) gitlabBaseURL() string {
	base := strings.TrimSpace(c.extra["base_url"])
	if base == "" {
		return "https://gitlab.com"
	}
	return strings.TrimRight(base, "/")
}

func (c *externalOAuthClient) microsoftTenant() string {
	if tenant := strings.TrimSpace(c.extra["tenant"]); tenant != "" {
		return tenant
	}
	return "common"
}

func (c *externalOAuthClient) resolvedScope(defaultScope string) string {
	if scope := strings.TrimSpace(c.extra["scope"]); scope != "" {
		return scope
	}
	return defaultScope
}

func (c *externalOAuthClient) wechatLoginMode() string {
	if mode := strings.TrimSpace(c.extra["login_mode"]); mode != "" {
		return mode
	}
	return "pc_qr"
}

func buildURLWithQuery(rawEndpoint string, extraParams url.Values) string {
	parsed, err := url.Parse(strings.TrimSpace(rawEndpoint))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	query := parsed.Query()
	for key, vals := range extraParams {
		if len(vals) > 0 {
			query.Set(key, vals[0])
		}
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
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
		switch c.wechatLoginMode() {
		case "miniprogram":
			return ""
		case "mp_oauth":
			endpoint = "https://open.weixin.qq.com/connect/oauth2/authorize"
			params.Set("appid", c.clientID)
			params.Set("response_type", "code")
			params.Set("scope", c.resolvedScope("snsapi_userinfo"))
			return endpoint + "?" + params.Encode() + "#wechat_redirect"
		default:
			endpoint = "https://open.weixin.qq.com/connect/qrconnect"
			params.Set("appid", c.clientID)
			params.Set("response_type", "code")
			params.Set("scope", "snsapi_login")
			return endpoint + "?" + params.Encode() + "#wechat_redirect"
		}
	case "qq":
		endpoint = "https://graph.qq.com/oauth2.0/authorize"
		params.Set("client_id", c.clientID)
		params.Set("response_type", "code")
		params.Set("scope", "get_user_info")
	case "github":
		endpoint = "https://github.com/login/oauth/authorize"
		params.Set("client_id", c.clientID)
		params.Set("scope", c.resolvedScope("read:user user:email"))
	case "google":
		endpoint = "https://accounts.google.com/o/oauth2/v2/auth"
		params.Set("client_id", c.clientID)
		params.Set("response_type", "code")
		params.Set("scope", c.resolvedScope("openid profile email"))
	case "gitee":
		endpoint = "https://gitee.com/oauth/authorize"
		params.Set("client_id", c.clientID)
		params.Set("response_type", "code")
		params.Set("scope", c.resolvedScope("user_info emails"))
	case "gitlab":
		endpoint = c.gitlabBaseURL() + "/oauth/authorize"
		params.Set("client_id", c.clientID)
		params.Set("response_type", "code")
		params.Set("scope", c.resolvedScope("read_user"))
	case "microsoft":
		endpoint = fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/authorize", url.PathEscape(c.microsoftTenant()))
		params.Set("client_id", c.clientID)
		params.Set("response_type", "code")
		params.Set("scope", c.resolvedScope("openid profile email"))
	case "oauth2", "oidc":
		params.Set("client_id", c.clientID)
		params.Set("response_type", "code")
		defaultScope := ""
		if c.providerType == "oidc" {
			defaultScope = "openid profile email"
		}
		if scope := c.resolvedScope(defaultScope); scope != "" {
			params.Set("scope", scope)
		}
		return buildURLWithQuery(c.extra["auth_url"], params)
	}
	return endpoint + "?" + params.Encode()
}

func (c *externalOAuthClient) exchangeStandardOAuthToken(ctx context.Context, tokenURL, code string) (*biz.ExternalOAuthToken, error) {
	if strings.TrimSpace(tokenURL) == "" {
		return nil, fmt.Errorf("missing token endpoint url")
	}
	values := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {c.clientID},
		"client_secret": {c.clientSecret},
		"redirect_uri":  {c.redirectURI},
	}
	var result struct {
		AccessToken      string `json:"access_token"`
		RefreshToken     string `json:"refresh_token"`
		TokenType        string `json:"token_type"`
		ExpiresIn        int64  `json:"expires_in"`
		Scope            string `json:"scope"`
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
		"Accept":       "application/json",
		"User-Agent":   "cool-platform",
	}
	if err := c.request(ctx, http.MethodPost, tokenURL, strings.NewReader(values.Encode()), headers, &result); err != nil {
		return nil, err
	}
	if result.Error != "" {
		return nil, fmt.Errorf("oauth token exchange failed: %s %s", result.Error, result.ErrorDescription)
	}
	if result.AccessToken == "" {
		return nil, fmt.Errorf("oauth token exchange returned empty access_token")
	}
	tokenType := result.TokenType
	if tokenType == "" {
		tokenType = "Bearer"
	}
	return &biz.ExternalOAuthToken{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		TokenType:    tokenType,
		ExpiresIn:    result.ExpiresIn,
		Scope:        result.Scope,
	}, nil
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
		if c.wechatLoginMode() == "miniprogram" {
			endpoint := "https://api.weixin.qq.com/sns/jscode2session?" + url.Values{
				"appid":      {c.clientID},
				"secret":     {c.clientSecret},
				"js_code":    {code},
				"grant_type": {"authorization_code"},
			}.Encode()
			var result struct {
				OpenID     string `json:"openid"`
				SessionKey string `json:"session_key"`
				UnionID    string `json:"unionid"`
				ErrCode    int    `json:"errcode"`
				ErrMsg     string `json:"errmsg"`
			}
			if err := c.request(ctx, http.MethodGet, endpoint, nil, nil, &result); err != nil {
				return nil, err
			}
			if result.ErrCode != 0 || result.OpenID == "" {
				return nil, fmt.Errorf("wechat miniprogram code exchange failed: %s", result.ErrMsg)
			}
			return &biz.ExternalOAuthToken{
				AccessToken: result.SessionKey,
				OpenID:      result.OpenID,
				UnionID:     result.UnionID,
				TokenType:   "SessionKey",
			}, nil
		}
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
	case "github":
		return c.exchangeStandardOAuthToken(ctx, "https://github.com/login/oauth/access_token", code)
	case "google":
		return c.exchangeStandardOAuthToken(ctx, "https://oauth2.googleapis.com/token", code)
	case "gitee":
		return c.exchangeStandardOAuthToken(ctx, "https://gitee.com/oauth/token", code)
	case "gitlab":
		return c.exchangeStandardOAuthToken(ctx, c.gitlabBaseURL()+"/oauth/token", code)
	case "microsoft":
		tokenURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", url.PathEscape(c.microsoftTenant()))
		return c.exchangeStandardOAuthToken(ctx, tokenURL, code)
	case "oauth2", "oidc":
		return c.exchangeStandardOAuthToken(ctx, c.extra["token_url"], code)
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
		if c.wechatLoginMode() == "miniprogram" {
			return nil, fmt.Errorf("wechat miniprogram user info is returned via jscode2session")
		}
		endpoint = "https://api.weixin.qq.com/sns/userinfo?" + url.Values{"access_token": {accessToken}}.Encode()
	case "qq":
		openID, err := c.qqOpenID(ctx, accessToken)
		if err != nil {
			return nil, err
		}
		endpoint = "https://graph.qq.com/user/get_user_info?" + url.Values{"access_token": {accessToken}, "oauth_consumer_key": {c.clientID}, "openid": {openID}}.Encode()
	case "wecom":
		return nil, fmt.Errorf("wecom user info is returned during token exchange")
	case "github":
		endpoint = "https://api.github.com/user"
		headers = map[string]string{
			"Authorization": "Bearer " + accessToken,
			"Accept":        "application/vnd.github+json",
			"User-Agent":    "cool-platform",
		}
	case "google":
		endpoint = "https://openidconnect.googleapis.com/v1/userinfo"
		headers = map[string]string{"Authorization": "Bearer " + accessToken}
	case "gitee":
		endpoint = "https://gitee.com/api/v5/user?" + url.Values{"access_token": {accessToken}}.Encode()
	case "gitlab":
		endpoint = c.gitlabBaseURL() + "/api/v4/user"
		headers = map[string]string{"Authorization": "Bearer " + accessToken}
	case "microsoft":
		endpoint = "https://graph.microsoft.com/oidc/userinfo"
		headers = map[string]string{"Authorization": "Bearer " + accessToken}
	case "oauth2", "oidc":
		endpoint = strings.TrimSpace(c.extra["userinfo_url"])
		if endpoint == "" {
			return nil, fmt.Errorf("missing userinfo endpoint url")
		}
		headers = map[string]string{"Authorization": "Bearer " + accessToken}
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
			switch value := data[key].(type) {
			case string:
				if value != "" {
					return value
				}
			case float64:
				return strconv.FormatInt(int64(value), 10)
			}
		}
		return ""
	}
	return &biz.ExternalOAuthUser{
		OpenID:   stringValue("sub", "id", "openId", "open_id", "openid"),
		UnionID:  stringValue("unionId", "union_id", "unionid"),
		Nickname: stringValue("name", "nick", "nickname", "preferred_username", "login", "username"),
		Avatar:   stringValue("picture", "avatar_url", "avatarUrl", "headimgurl", "figureurl_qq_2"),
		Email:    stringValue("email"),
		Mobile:   stringValue("mobile", "phone_number"),
	}, nil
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
	data   *Data
	aesKey string
}

// NewOAuthProviderRepo 创建 OAuth Provider 仓库
func NewOAuthProviderRepo(data *Data, auth *conf.Auth) biz.OAuthProviderRepo {
	var aesKey string
	if auth != nil {
		aesKey = auth.AesKey
	}
	return &OAuthProviderRepo{
		data:   data,
		aesKey: aesKey,
	}
}

func (r *OAuthProviderRepo) decryptProvider(po *ent.OAuthProvider) *ent.OAuthProvider {
	if po == nil {
		return nil
	}
	if po.ClientSecret != "" {
		po.ClientSecret = decryptAtRest(po.ClientSecret, r.aesKey)
	}
	return po
}

// Create 创建 OAuth Provider
func (r *OAuthProviderRepo) Create(ctx context.Context, provider *ent.OAuthProvider) (*ent.OAuthProvider, error) {
	storedSecret, err := encryptAtRest(provider.ClientSecret, r.aesKey)
	if err != nil {
		return nil, err
	}
	po, err := r.data.db.OAuthProvider.Create().
		SetID(idgen.NextId()).
		SetTenantID(provider.TenantID).
		SetName(provider.Name).
		SetDisplayName(provider.DisplayName).
		SetProviderType(provider.ProviderType).
		SetClientID(provider.ClientID).
		SetClientSecret(storedSecret).
		SetNillableExtraConfig(&provider.ExtraConfig).
		SetStatus(provider.Status).
		Save(ctx)

	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, errors.BadRequest("OAUTH_PROVIDER_EXISTS", "OAuth 提供方已存在")
		}
		return nil, err
	}

	return r.decryptProvider(po), nil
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
		storedSecret, encErr := encryptAtRest(provider.ClientSecret, r.aesKey)
		if encErr != nil {
			return nil, encErr
		}
		updateQuery = updateQuery.SetClientSecret(storedSecret)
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

	return r.decryptProvider(po), nil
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

	return r.decryptProvider(po), nil
}

// FindByName 根据名称查询 OAuth Provider
func (r *OAuthProviderRepo) FindByName(ctx context.Context, name string) (*ent.OAuthProvider, error) {
	q := r.data.db.OAuthProvider.Query().Where(oauthprovider.Name(name))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(oauthprovider.TenantID(tenantID))
	}
	po, err := q.Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("OAUTH_PROVIDER_NOT_FOUND", "OAuth 提供方不存在")
		}
		return nil, err
	}

	return r.decryptProvider(po), nil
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

	for _, p := range providers {
		r.decryptProvider(p)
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

	for _, p := range providers {
		r.decryptProvider(p)
	}
	return providers, nil
}
