package plugin

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/go-kratos/kratos/v3/errors"
)

// GetOAuthSchema returns IDE OAuth field schema.
func (uc *PluginUsecase) GetOAuthSchema(ctx context.Context, _ *v1.GetOAuthSchemaRequest) (*v1.GetOAuthSchemaResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	schema := map[string]any{
		"authorization_code": map[string]any{
			"client_id":         "",
			"client_secret":     "",
			"authorization_url": "",
			"token_url":         "",
			"scope":             "",
		},
	}
	b, _ := json.Marshal(schema)
	return &v1.GetOAuthSchemaResponse{
		OauthSchema: string(b),
		IdeConf:     `{"supported_auth_types":["none","service","oauth"]}`,
	}, nil
}

// GetOAuthStatus reports authorization state and optional authorize URL in content.
func (uc *PluginUsecase) GetOAuthStatus(ctx context.Context, req *v1.GetOAuthStatusRequest) (*v1.GetOAuthStatusResponse, error) {
	po, err := uc.ensurePlugin(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}
	isOAuth := po.AuthType == int32(v1.AuthorizationType_AUTH_TYPE_OAUTH)
	resp := &v1.GetOAuthStatusResponse{IsOauth: isOAuth}
	if !isOAuth {
		resp.Status = v1.OAuthStatus_OAUTH_STATUS_AUTHORIZED
		return resp, nil
	}
	if uc.oauth == nil {
		return nil, errors.BadRequest("OAUTH_NOT_CONFIGURED", "插件 OAuth 数据存储未配置")
	}
	ok, err := uc.oauth.HasAuthorization(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}
	if ok {
		if _, err := uc.oauth.GetAccessToken(ctx, po); err == nil {
			resp.Status = v1.OAuthStatus_OAUTH_STATUS_AUTHORIZED
			return resp, nil
		}
	}
	resp.Status = v1.OAuthStatus_OAUTH_STATUS_UNAUTHORIZED
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID
	tenantID := claims.TenantID
	info := parseOAuthInfoMap(po.OauthInfo)
	authURL := oauthField(info, "authorization_url", "oauth_authorization_url")
	clientID := oauthField(info, "client_id", "oauth_client_id")
	scope := oauthField(info, "scope", "oauth_scope")
	redirectURI := oauthRedirectURIFromEnv(oauthField(info, "redirect_uri", "oauth_redirect_uri"))
	state, err := newOAuthRandomHex(32)
	if err != nil {
		return nil, errors.InternalServer("OAUTH_STATE", "生成 OAuth state 失败")
	}
	if err := uc.oauth.SaveOAuthState(ctx, state, OAuthStatePayload{
		UserID:   userID,
		TenantID: tenantID,
		PluginID: po.ID,
	}, oauthStateTTL); err != nil {
		return nil, errors.InternalServer("OAUTH_STATE", "保存 OAuth state 失败")
	}
	if authURL != "" && clientID != "" {
		if u, err := buildOAuthAuthorizeURL(authURL, clientID, redirectURI, scope, state); err == nil {
			resp.Content = u
		}
	}
	if resp.Content == "" {
		if u, err := uc.oauth.BuildAuthorizationURL(po, redirectURI, state); err == nil {
			resp.Content = u
		}
	}
	return resp, nil
}

// RevokeAuthToken removes stored OAuth tokens for the current user.
func (uc *PluginUsecase) RevokeAuthToken(ctx context.Context, req *v1.RevokeAuthTokenRequest) error {
	if _, err := uc.ensurePlugin(ctx, req.PluginId); err != nil {
		return err
	}
	if uc.oauth == nil {
		return errors.BadRequest("OAUTH_NOT_CONFIGURED", "插件 OAuth 数据存储未配置")
	}
	return uc.oauth.Revoke(ctx, req.PluginId)
}

// SavePluginOAuthToken stores tokens obtained manually or from an external OAuth UI.
func (uc *PluginUsecase) SavePluginOAuthToken(ctx context.Context, req *v1.SavePluginOAuthTokenRequest) error {
	if _, err := uc.ensurePlugin(ctx, req.PluginId); err != nil {
		return err
	}
	if uc.oauth == nil {
		return errors.BadRequest("OAUTH_NOT_CONFIGURED", "插件 OAuth 数据存储未配置")
	}
	return uc.oauth.SaveManualTokens(ctx, req.PluginId, req.AccessToken, req.RefreshToken, req.ExpiresIn)
}

// ExchangePluginOAuthCode exchanges an authorization code for access tokens.
func (uc *PluginUsecase) ExchangePluginOAuthCode(ctx context.Context, req *v1.ExchangePluginOAuthCodeRequest) (*v1.GetOAuthStatusResponse, error) {
	po, err := uc.ensurePlugin(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}
	if uc.oauth == nil {
		return nil, errors.BadRequest("OAUTH_NOT_CONFIGURED", "插件 OAuth 数据存储未配置")
	}
	if err := uc.oauth.ExchangeAuthorizationCode(ctx, po, req.Code, req.RedirectUri); err != nil {
		return nil, err
	}
	return uc.GetOAuthStatus(ctx, &v1.GetOAuthStatusRequest{PluginId: req.PluginId})
}

const (
	oauthStateTTL   = 10 * time.Minute
	oauthConfirmTTL = 10 * time.Minute
)

func newOAuthRandomHex(size int) (string, error) {
	b := make([]byte, size)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func buildOAuthAuthorizeURL(authURL, clientID, redirectURI, scope, state string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(authURL))
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", clientID)
	if redirectURI != "" {
		q.Set("redirect_uri", redirectURI)
	}
	if scope != "" {
		q.Set("scope", scope)
	}
	if state != "" {
		q.Set("state", state)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func oauthRedirectURIFromEnv(fallback string) string {
	if v := strings.TrimSpace(fallback); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("MINDCORE_OAUTH_REDIRECT_URI")); v != "" {
		return v
	}
	return "http://127.0.0.1:8400/v1/oauth/callback"
}

func parseOAuthInfoMap(raw string) map[string]string {
	out := map[string]string{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return out
	}
	for k, v := range m {
		out[k] = strings.TrimSpace(fmt.Sprint(v))
	}
	return out
}

func oauthField(m map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := m[k]; v != "" {
			return v
		}
	}
	return ""
}

func parsePluginIDString(s string) (int64, error) {
	return strconv.ParseInt(strings.TrimSpace(s), 10, 64)
}

func newOAuthConfirmCode() (string, error) {
	code, err := newOAuthRandomHex(16)
	if err != nil {
		return "", fmt.Errorf("生成 OAuth 确认码失败：%w", err)
	}
	return code, nil
}

// StoreOAuthCallback saves provider code and state for the two-step OAuth confirm flow.
func (uc *PluginUsecase) StoreOAuthCallback(ctx context.Context, code, state string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return "", errors.BadRequest("OAuth", "授权码不能为空")
	}
	if uc.oauth == nil {
		return "", errors.BadRequest("OAUTH_NOT_CONFIGURED", "插件 OAuth 数据存储未配置")
	}
	st, err := uc.oauth.TakeOAuthState(ctx, state)
	if err != nil {
		return "", errors.BadRequest("OAuth", err.Error())
	}
	confirmCode, err := newOAuthConfirmCode()
	if err != nil {
		return "", err
	}
	if err := uc.oauth.SaveOAuthConfirm(ctx, confirmCode, OAuthConfirmPending{
		State:    st,
		AuthCode: code,
	}, oauthConfirmTTL); err != nil {
		return "", errors.InternalServer("OAUTH_CONFIRM", "保存 OAuth 确认状态失败")
	}
	return confirmCode, nil
}

// GetPluginOauthInfo returns pending OAuth plugin metadata for the confirm UI.
func (uc *PluginUsecase) GetPluginOauthInfo(ctx context.Context, req *v1.GetPluginOauthInfoRequest) (*v1.GetPluginOauthInfoResponse, error) {
	if uc.oauth == nil {
		return nil, errors.BadRequest("OAUTH_NOT_CONFIGURED", "插件 OAuth 数据存储未配置")
	}
	p, err := uc.oauth.PeekOAuthConfirm(ctx, strings.TrimSpace(req.ConfirmCode))
	if err != nil || p == nil {
		return nil, errors.NotFound("OAuth", "确认码已过期或无效")
	}
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	if claims.UserID != p.State.UserID || claims.TenantID != p.State.TenantID {
		return nil, authz.ErrForbidden
	}
	po, err := uc.repo.FindByID(ctx, p.State.PluginID)
	if err != nil {
		return nil, err
	}
	return &v1.GetPluginOauthInfoResponse{
		PluginId:   po.ID,
		PluginName: po.Name,
		PluginIcon: po.IconURL,
	}, nil
}

// ConfirmPluginOauth exchanges the stored authorization code after user confirmation.
func (uc *PluginUsecase) ConfirmPluginOauth(ctx context.Context, req *v1.ConfirmPluginOauthRequest) error {
	if uc.oauth == nil {
		return errors.BadRequest("OAUTH_NOT_CONFIGURED", "插件 OAuth 数据存储未配置")
	}
	code := strings.TrimSpace(req.ConfirmCode)
	p, err := uc.oauth.PeekOAuthConfirm(ctx, code)
	if err != nil || p == nil {
		return errors.NotFound("OAuth", "确认码已过期或无效")
	}
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}
	if claims.UserID != p.State.UserID || claims.TenantID != p.State.TenantID {
		return authz.ErrForbidden
	}
	p, err = uc.oauth.TakeOAuthConfirm(ctx, code)
	if err != nil || p == nil {
		return errors.NotFound("OAuth", "确认码已过期或无效")
	}
	po, err := uc.repo.FindByID(ctx, p.State.PluginID)
	if err != nil {
		return err
	}
	redirectURI := oauthRedirectURIFromEnv(oauthField(parseOAuthInfoMap(po.OauthInfo), "redirect_uri", "oauth_redirect_uri"))
	return uc.oauth.ExchangeAuthorizationCode(ctx, po, p.AuthCode, redirectURI)
}

// OAuthConfirmRedirectPath is the frontend route for the confirm UI.
const OAuthConfirmRedirectPath = "/mindcore/library/plugin/oauth/confirm"

// BuildOAuthConfirmRedirectURL builds a relative redirect after provider callback.
func BuildOAuthConfirmRedirectURL(confirmCode string) string {
	q := url.Values{}
	q.Set("confirm_code", confirmCode)
	return OAuthConfirmRedirectPath + "?" + q.Encode()
}

// OauthAuthorizationCode stores callback code for the OAuth confirm step.
func (uc *PluginUsecase) OauthAuthorizationCode(ctx context.Context, req *v1.OauthAuthorizationCodeRequest) (*v1.OauthAuthorizationCodeResponse, error) {
	confirmCode, err := uc.StoreOAuthCallback(ctx, req.Code, req.State)
	if err != nil {
		return nil, err
	}
	return &v1.OauthAuthorizationCodeResponse{ConfirmCode: confirmCode}, nil
}
