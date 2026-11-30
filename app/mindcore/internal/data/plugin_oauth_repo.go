package data

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/httpclient"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/pluginoauthauth"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/yitter/idgenerator-go/idgen"
)

type pluginOAuthRepo struct {
	data *Data
}

func NewPluginOAuthRepo(data *Data) biz.PluginOAuthRepo {
	return &pluginOAuthRepo{data: data}
}

func (r *pluginOAuthRepo) GetAccessToken(ctx context.Context, plugin *ent.Plugin) (string, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return "", fmt.Errorf("authentication required")
	}
	userID := fmt.Sprintf("%d", actor.UserID)
	return loadPluginOAuthAuth(ctx, r.data.db, plugin, userID)
}

func (r *pluginOAuthRepo) HasAuthorization(ctx context.Context, pluginID int64) (bool, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return false, nil
	}
	n, err := r.data.db.PluginOAuthAuth.Query().
		Where(
			pluginoauthauth.PluginIDEQ(pluginID),
			pluginoauthauth.UserIDEQ(fmt.Sprintf("%d", actor.UserID)),
		).
		Count(ctx)
	return n > 0, err
}

func (r *pluginOAuthRepo) SaveManualTokens(ctx context.Context, pluginID int64, access, refresh string, expiresInSec int64) error {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return fmt.Errorf("authentication required")
	}
	access = strings.TrimSpace(access)
	if access == "" {
		return fmt.Errorf("access_token is required")
	}
	nowMs := time.Now().UnixMilli()
	var exp int64
	if expiresInSec > 0 {
		exp = nowMs + expiresInSec*1000
	}
	userID := fmt.Sprintf("%d", actor.UserID)
	row, err := r.data.db.PluginOAuthAuth.Query().
		Where(pluginoauthauth.PluginIDEQ(pluginID), pluginoauthauth.UserIDEQ(userID)).
		First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return err
	}
	if row != nil {
		upd := r.data.db.PluginOAuthAuth.UpdateOneID(row.ID).
			SetAccessToken(access).
			SetLastActiveAt(nowMs)
		if refresh != "" {
			upd = upd.SetRefreshToken(refresh)
		}
		if exp > 0 {
			upd = upd.SetTokenExpiredAt(exp)
		}
		_, err = upd.Save(ctx)
		return err
	}
	builder := r.data.db.PluginOAuthAuth.Create().
		SetID(idgen.NextId()).
		SetUserID(userID).
		SetPluginID(pluginID).
		SetIsDraft(true).
		SetAccessToken(access).
		SetLastActiveAt(nowMs)
	if refresh != "" {
		builder.SetRefreshToken(refresh)
	}
	if exp > 0 {
		builder.SetTokenExpiredAt(exp)
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	_, err = builder.Save(ctx)
	return err
}

func (r *pluginOAuthRepo) ExchangeAuthorizationCode(ctx context.Context, plugin *ent.Plugin, code, redirectURI string) error {
	code = strings.TrimSpace(code)
	if code == "" {
		return fmt.Errorf("authorization code is required")
	}
	cfg, err := resolveOAuthClientConfig(plugin.OauthInfo, nil)
	if err != nil {
		return err
	}
	authURL := firstStringFromJSON(plugin.OauthInfo, "authorization_url", "oauth_authorization_url")
	if authURL == "" {
		authURL = cfg.TokenURL
	}
	_ = authURL
	tokenURL := cfg.TokenURL
	if tokenURL == "" {
		return fmt.Errorf("OAuth token URL not configured on plugin")
	}
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("client_id", cfg.ClientID)
	if cfg.ClientSecret != "" {
		form.Set("client_secret", cfg.ClientSecret)
	}
	if redirectURI != "" {
		form.Set("redirect_uri", redirectURI)
	}
	reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		return fmt.Errorf("OAuth token exchange HTTP %d: %s", resp.StatusCode, httpclient.Truncate(string(body), 256))
	}
	var tok oauthTokenResponse
	if err := json.Unmarshal(body, &tok); err != nil {
		return err
	}
	if strings.TrimSpace(tok.AccessToken) == "" {
		return fmt.Errorf("OAuth token exchange returned empty access_token")
	}
	return r.SaveManualTokens(ctx, plugin.ID, tok.AccessToken, tok.RefreshToken, tok.ExpiresIn)
}

func (r *pluginOAuthRepo) Revoke(ctx context.Context, pluginID int64) error {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return fmt.Errorf("authentication required")
	}
	_, err := r.data.db.PluginOAuthAuth.Delete().
		Where(
			pluginoauthauth.PluginIDEQ(pluginID),
			pluginoauthauth.UserIDEQ(fmt.Sprintf("%d", actor.UserID)),
		).
		Exec(ctx)
	return err
}

func (r *pluginOAuthRepo) BuildAuthorizationURL(plugin *ent.Plugin, redirectURI, state string) (string, error) {
	authURL := firstStringFromJSON(plugin.OauthInfo, "authorization_url", "oauth_authorization_url")
	clientID := firstStringFromJSON(plugin.OauthInfo, "client_id", "oauth_client_id")
	if authURL == "" || clientID == "" {
		return "", fmt.Errorf("plugin OAuth authorization_url and client_id are required")
	}
	u, err := url.Parse(authURL)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", clientID)
	if redirectURI != "" {
		q.Set("redirect_uri", redirectURI)
	}
	if scope := firstStringFromJSON(plugin.OauthInfo, "scope", "oauth_scope"); scope != "" {
		q.Set("scope", scope)
	}
	if state != "" {
		q.Set("state", state)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func firstStringFromJSON(raw string, keys ...string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return ""
	}
	return firstString(m, keys...)
}

// --- merged from plugin_oauth_refresh.go ---

const oauthRefreshSkewMs = 60_000

type oauthClientConfig struct {
	TokenURL     string
	ClientID     string
	ClientSecret string
}

func ensurePluginOAuthAccessToken(ctx context.Context, db *ent.Client, plugin *ent.Plugin, row *ent.PluginOAuthAuth) (string, error) {
	token := strings.TrimSpace(row.AccessToken)
	if token == "" {
		return "", fmt.Errorf("OAuth access_token empty for plugin %d", plugin.ID)
	}
	nowMs := time.Now().UnixMilli()
	exp := row.TokenExpiredAt
	if exp == 0 || nowMs+oauthRefreshSkewMs < exp {
		return token, nil
	}
	if strings.TrimSpace(row.RefreshToken) == "" {
		return "", fmt.Errorf("OAuth token expired for plugin %d; re-authorize in plugin settings", plugin.ID)
	}
	cfg, err := resolveOAuthClientConfig(plugin.OauthInfo, row.OauthConfig)
	if err != nil {
		return "", err
	}
	if cfg.TokenURL == "" {
		return "", fmt.Errorf("OAuth token endpoint missing for plugin %d", plugin.ID)
	}
	newAccess, newRefresh, expiresIn, err := refreshOAuthToken(ctx, cfg, row.RefreshToken)
	if err != nil {
		return "", err
	}
	upd := db.PluginOAuthAuth.UpdateOneID(row.ID).
		SetAccessToken(newAccess).
		SetLastActiveAt(nowMs)
	if newRefresh != "" {
		upd = upd.SetRefreshToken(newRefresh)
	}
	if expiresIn > 0 {
		upd = upd.SetTokenExpiredAt(nowMs + expiresIn*1000)
	}
	if _, err := upd.Save(ctx); err != nil {
		return "", err
	}
	return newAccess, nil
}

func resolveOAuthClientConfig(oauthInfo string, oauthConfig map[string]interface{}) (oauthClientConfig, error) {
	var cfg oauthClientConfig
	merge := func(m map[string]interface{}) {
		if cfg.TokenURL == "" {
			cfg.TokenURL = firstString(m,
				"token_url", "token_endpoint", "oauth_client_url", "oauth_endpoint_url",
			)
		}
		if cfg.ClientID == "" {
			cfg.ClientID = firstString(m, "client_id", "oauth_client_id")
		}
		if cfg.ClientSecret == "" {
			cfg.ClientSecret = firstString(m, "client_secret", "oauth_client_secret")
		}
	}
	if oauthConfig != nil {
		merge(oauthConfig)
	}
	if strings.TrimSpace(oauthInfo) != "" {
		var info map[string]interface{}
		if err := json.Unmarshal([]byte(oauthInfo), &info); err == nil {
			merge(info)
		}
	}
	if cfg.TokenURL == "" || cfg.ClientID == "" {
		return cfg, fmt.Errorf("OAuth client_id or token URL not configured on plugin")
	}
	return cfg, nil
}

func firstString(m map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

type oauthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

func refreshOAuthToken(ctx context.Context, cfg oauthClientConfig, refreshToken string) (access, refresh string, expiresIn int64, err error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	form.Set("client_id", cfg.ClientID)
	if cfg.ClientSecret != "" {
		form.Set("client_secret", cfg.ClientSecret)
	}

	reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", "", 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", 0, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, httpclient.MaxBody))
	if resp.StatusCode >= 400 {
		return "", "", 0, fmt.Errorf("OAuth refresh HTTP %d: %s", resp.StatusCode, httpclient.Truncate(string(body), 256))
	}
	var tok oauthTokenResponse
	if err := json.Unmarshal(body, &tok); err != nil {
		return "", "", 0, fmt.Errorf("OAuth refresh response: %w", err)
	}
	if strings.TrimSpace(tok.AccessToken) == "" {
		return "", "", 0, fmt.Errorf("OAuth refresh returned empty access_token")
	}
	return tok.AccessToken, tok.RefreshToken, tok.ExpiresIn, nil
}

// loadPluginOAuthAuth loads auth row and returns a valid access token (refreshing when expired).
func loadPluginOAuthAuth(ctx context.Context, db *ent.Client, plugin *ent.Plugin, userID string) (string, error) {
	row, err := db.PluginOAuthAuth.Query().
		Where(
			pluginoauthauth.PluginIDEQ(plugin.ID),
			pluginoauthauth.UserIDEQ(userID),
		).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", fmt.Errorf("no OAuth token for plugin %d; complete authorization in plugin settings", plugin.ID)
		}
		return "", err
	}
	return ensurePluginOAuthAccessToken(ctx, db, plugin, row)
}
