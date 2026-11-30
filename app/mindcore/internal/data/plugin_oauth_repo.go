package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/pluginoauthauth"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/httpclient"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/security"
	"github.com/redis/go-redis/v9"
	"github.com/yitter/idgenerator-go/idgen"
)

const (
	oauthStateRedisKeyPrefix   = "mindcore:plugin:oauth:state:"
	oauthConfirmRedisKeyPrefix = "mindcore:plugin:oauth:confirm:"
)

type oauthStateMemEntry struct {
	Payload  pluginbiz.OAuthStatePayload
	ExpireAt time.Time
}

type oauthConfirmMemEntry struct {
	Pending  pluginbiz.OAuthConfirmPending
	ExpireAt time.Time
}

type pluginOAuthRepo struct {
	data       *Data
	redis      *redis.Client
	stateMem   sync.Map
	confirmMem sync.Map
}

func NewPluginOAuthRepo(data *Data) pluginbiz.PluginOAuthRepo {
	return &pluginOAuthRepo{data: data}
}

// NewPluginOAuthRepoWithRedis 创建支持 Redis 共享状态存储的 OAuth 仓储（多副本部署使用）。
func NewPluginOAuthRepoWithRedis(data *Data, rdb *redis.Client) pluginbiz.PluginOAuthRepo {
	return &pluginOAuthRepo{data: data, redis: rdb}
}

func (r *pluginOAuthRepo) GetAccessToken(ctx context.Context, plugin *ent.Plugin) (string, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return "", fmt.Errorf("authentication required")
	}
	uid := claims.UserID
	userID := fmt.Sprintf("%d", uid)
	return loadPluginOAuthAuth(ctx, r.data.db, r.data.encryptionKey, plugin, userID)
}

func (r *pluginOAuthRepo) HasAuthorization(ctx context.Context, pluginID int64) (bool, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return false, nil
	}
	uid := claims.UserID
	conditions := []predicate.PluginOAuthAuth{
		pluginoauthauth.PluginIDEQ(pluginID),
		pluginoauthauth.UserIDEQ(fmt.Sprintf("%d", uid)),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, pluginoauthauth.TenantIDEQ(tenantID))
	}
	n, err := r.data.db.PluginOAuthAuth.Query().
		Where(conditions...).
		Count(ctx)
	return n > 0, err
}

func (r *pluginOAuthRepo) SaveManualTokens(ctx context.Context, pluginID int64, access, refresh string, expiresInSec int64) error {
	claims, ok := authn.FromContext(ctx)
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
	uid := claims.UserID
	userID := fmt.Sprintf("%d", uid)
	conditions := []predicate.PluginOAuthAuth{
		pluginoauthauth.PluginIDEQ(pluginID),
		pluginoauthauth.UserIDEQ(userID),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, pluginoauthauth.TenantIDEQ(tenantID))
	}
	row, err := r.data.db.PluginOAuthAuth.Query().
		Where(conditions...).
		First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return err
	}
	encAccess, err := encryptSecretValue(access, r.data.encryptionKey)
	if err != nil {
		return fmt.Errorf("encrypt oauth access_token: %w", err)
	}
	encRefresh := ""
	if strings.TrimSpace(refresh) != "" {
		encRefresh, err = encryptSecretValue(strings.TrimSpace(refresh), r.data.encryptionKey)
		if err != nil {
			return fmt.Errorf("encrypt oauth refresh_token: %w", err)
		}
	}
	if row != nil {
		upd := r.data.db.PluginOAuthAuth.UpdateOneID(row.ID).
			Where(pluginoauthauth.IDEQ(row.ID)).
			SetAccessToken(encAccess).
			SetLastActiveAt(nowMs)
		if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			upd.Where(pluginoauthauth.TenantIDEQ(tenantID))
		}
		if encRefresh != "" {
			upd = upd.SetRefreshToken(encRefresh)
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
		SetAccessToken(encAccess).
		SetLastActiveAt(nowMs)
	if encRefresh != "" {
		builder.SetRefreshToken(encRefresh)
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
	allowPrivate := security.DefaultAllowPrivateOutbound()
	if err := security.ValidateOutboundURL(reqCtx, tokenURL, allowPrivate); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := security.NewOutboundHTTPClientWithOptions(security.OutboundOptions{
		AllowPrivate: allowPrivate,
		Timeout:      30 * time.Second,
	})
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := security.ReadBodyWithLimit(resp.Body, security.DefaultMaxOutboundBodyBytes)
	if err != nil {
		return err
	}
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
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return fmt.Errorf("authentication required")
	}
	uid := claims.UserID
	conditions := []predicate.PluginOAuthAuth{
		pluginoauthauth.PluginIDEQ(pluginID),
		pluginoauthauth.UserIDEQ(fmt.Sprintf("%d", uid)),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, pluginoauthauth.TenantIDEQ(tenantID))
	}
	_, err := r.data.db.PluginOAuthAuth.Delete().
		Where(conditions...).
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

func (r *pluginOAuthRepo) SaveOAuthState(ctx context.Context, state string, payload pluginbiz.OAuthStatePayload, ttl time.Duration) error {
	state = strings.TrimSpace(state)
	if state == "" || payload.UserID <= 0 || payload.TenantID <= 0 || payload.PluginID <= 0 {
		return fmt.Errorf("OAuth state 载荷无效")
	}
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	if r.redis != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		return r.redis.Set(ctx, oauthStateRedisKeyPrefix+state, raw, ttl).Err()
	}
	now := time.Now()
	r.stateMem.Range(func(key, value any) bool {
		entry, ok := value.(*oauthStateMemEntry)
		if !ok || entry == nil || now.After(entry.ExpireAt) {
			r.stateMem.Delete(key)
		}
		return true
	})
	r.stateMem.Store(state, &oauthStateMemEntry{
		Payload:  payload,
		ExpireAt: now.Add(ttl),
	})
	return nil
}

func (r *pluginOAuthRepo) TakeOAuthState(ctx context.Context, state string) (pluginbiz.OAuthStatePayload, error) {
	var out pluginbiz.OAuthStatePayload
	state = strings.TrimSpace(state)
	if state == "" {
		return out, fmt.Errorf("OAuth state 为空")
	}
	if r.redis != nil {
		raw, err := r.redis.GetDel(ctx, oauthStateRedisKeyPrefix+state).Bytes()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				return out, fmt.Errorf("OAuth state 无效或已使用")
			}
			return out, err
		}
		if err := json.Unmarshal(raw, &out); err != nil {
			return out, fmt.Errorf("OAuth state 数据损坏")
		}
		return out, nil
	}
	value, ok := r.stateMem.LoadAndDelete(state)
	if !ok {
		return out, fmt.Errorf("OAuth state 无效或已使用")
	}
	entry, ok := value.(*oauthStateMemEntry)
	if !ok || entry == nil || time.Now().After(entry.ExpireAt) {
		return out, fmt.Errorf("OAuth state 已过期")
	}
	return entry.Payload, nil
}

func (r *pluginOAuthRepo) SaveOAuthConfirm(ctx context.Context, code string, pending pluginbiz.OAuthConfirmPending, ttl time.Duration) error {
	code = strings.TrimSpace(code)
	if code == "" {
		return fmt.Errorf("OAuth confirm code is required")
	}
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	if r.redis != nil {
		raw, err := json.Marshal(pending)
		if err != nil {
			return err
		}
		return r.redis.Set(ctx, oauthConfirmRedisKeyPrefix+code, raw, ttl).Err()
	}
	r.confirmMem.Store(code, &oauthConfirmMemEntry{
		Pending:  pending,
		ExpireAt: time.Now().Add(ttl),
	})
	return nil
}

func (r *pluginOAuthRepo) PeekOAuthConfirm(ctx context.Context, code string) (*pluginbiz.OAuthConfirmPending, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, fmt.Errorf("OAuth confirm code is empty")
	}
	if r.redis != nil {
		raw, err := r.redis.Get(ctx, oauthConfirmRedisKeyPrefix+code).Bytes()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				return nil, fmt.Errorf("OAuth confirm code expired or invalid")
			}
			return nil, err
		}
		var pending pluginbiz.OAuthConfirmPending
		if err := json.Unmarshal(raw, &pending); err != nil {
			return nil, err
		}
		return &pending, nil
	}
	v, ok := r.confirmMem.Load(code)
	if !ok {
		return nil, fmt.Errorf("OAuth confirm code expired or invalid")
	}
	entry, ok := v.(*oauthConfirmMemEntry)
	if !ok || entry == nil || time.Now().After(entry.ExpireAt) {
		r.confirmMem.Delete(code)
		return nil, fmt.Errorf("OAuth confirm code expired or invalid")
	}
	cp := entry.Pending
	return &cp, nil
}

func (r *pluginOAuthRepo) TakeOAuthConfirm(ctx context.Context, code string) (*pluginbiz.OAuthConfirmPending, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, fmt.Errorf("OAuth confirm code is empty")
	}
	if r.redis != nil {
		raw, err := r.redis.GetDel(ctx, oauthConfirmRedisKeyPrefix+code).Bytes()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				return nil, fmt.Errorf("OAuth confirm code expired or invalid")
			}
			return nil, err
		}
		var pending pluginbiz.OAuthConfirmPending
		if err := json.Unmarshal(raw, &pending); err != nil {
			return nil, err
		}
		return &pending, nil
	}
	v, ok := r.confirmMem.LoadAndDelete(code)
	if !ok {
		return nil, fmt.Errorf("OAuth confirm code expired or invalid")
	}
	entry, ok := v.(*oauthConfirmMemEntry)
	if !ok || entry == nil || time.Now().After(entry.ExpireAt) {
		return nil, fmt.Errorf("OAuth confirm code expired or invalid")
	}
	cp := entry.Pending
	return &cp, nil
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

func ensurePluginOAuthAccessToken(ctx context.Context, db *ent.Client, encryptionKey []byte, plugin *ent.Plugin, row *ent.PluginOAuthAuth) (string, error) {
	token, err := decryptSecretValue(strings.TrimSpace(row.AccessToken), encryptionKey)
	if err != nil {
		return "", fmt.Errorf("decrypt oauth access_token for plugin %d: %w", plugin.ID, err)
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", fmt.Errorf("OAuth access_token empty for plugin %d", plugin.ID)
	}
	nowMs := time.Now().UnixMilli()
	exp := row.TokenExpiredAt
	if exp == 0 || nowMs+oauthRefreshSkewMs < exp {
		return token, nil
	}
	refreshToken, err := decryptSecretValue(strings.TrimSpace(row.RefreshToken), encryptionKey)
	if err != nil {
		return "", fmt.Errorf("decrypt oauth refresh_token for plugin %d: %w", plugin.ID, err)
	}
	if strings.TrimSpace(refreshToken) == "" {
		return "", fmt.Errorf("OAuth token expired for plugin %d; re-authorize in plugin settings", plugin.ID)
	}
	cfg, err := resolveOAuthClientConfig(plugin.OauthInfo, row.OauthConfig)
	if err != nil {
		return "", err
	}
	if cfg.TokenURL == "" {
		return "", fmt.Errorf("OAuth token endpoint missing for plugin %d", plugin.ID)
	}
	newAccess, newRefresh, expiresIn, err := refreshOAuthToken(ctx, cfg, refreshToken)
	if err != nil {
		return "", err
	}
	encNewAccess, err := encryptSecretValue(newAccess, encryptionKey)
	if err != nil {
		return "", fmt.Errorf("encrypt refreshed oauth access_token: %w", err)
	}
	upd := db.PluginOAuthAuth.UpdateOneID(row.ID).
		Where(pluginoauthauth.IDEQ(row.ID)).
		SetAccessToken(encNewAccess).
		SetLastActiveAt(nowMs)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		upd.Where(pluginoauthauth.TenantIDEQ(tenantID))
	}
	if strings.TrimSpace(newRefresh) != "" {
		encNewRefresh, err := encryptSecretValue(strings.TrimSpace(newRefresh), encryptionKey)
		if err != nil {
			return "", fmt.Errorf("encrypt refreshed oauth refresh_token: %w", err)
		}
		upd = upd.SetRefreshToken(encNewRefresh)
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
	allowPrivate := security.DefaultAllowPrivateOutbound()
	if err := security.ValidateOutboundURL(reqCtx, cfg.TokenURL, allowPrivate); err != nil {
		return "", "", 0, err
	}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", "", 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := security.NewOutboundHTTPClientWithOptions(security.OutboundOptions{
		AllowPrivate: allowPrivate,
		Timeout:      30 * time.Second,
	})
	resp, err := client.Do(req)
	if err != nil {
		return "", "", 0, err
	}
	defer resp.Body.Close()
	body, err := security.ReadBodyWithLimit(resp.Body, httpclient.MaxBody)
	if err != nil {
		return "", "", 0, err
	}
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
func loadPluginOAuthAuth(ctx context.Context, db *ent.Client, encryptionKey []byte, plugin *ent.Plugin, userID string) (string, error) {
	conditions := []predicate.PluginOAuthAuth{
		pluginoauthauth.PluginIDEQ(plugin.ID),
		pluginoauthauth.UserIDEQ(userID),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, pluginoauthauth.TenantIDEQ(tenantID))
	}
	row, err := db.PluginOAuthAuth.Query().
		Where(conditions...).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", fmt.Errorf("no OAuth token for plugin %d; complete authorization in plugin settings", plugin.ID)
		}
		return "", err
	}
	return ensurePluginOAuthAccessToken(ctx, db, encryptionKey, plugin, row)
}
