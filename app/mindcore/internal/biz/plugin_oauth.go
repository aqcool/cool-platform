package biz

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
)

// GetOAuthSchema returns IDE OAuth field schema.
func (uc *PluginUsecase) GetOAuthSchema(ctx context.Context, _ *v1.GetOAuthSchemaRequest) (*v1.GetOAuthSchemaResponse, error) {
	if _, ok := auth.FromContext(ctx); !ok {
		return nil, auth.ErrUnauthorized
	}
	schema := map[string]any{
		"authorization_code": map[string]any{
			"client_id":     "",
			"client_secret": "",
			"authorization_url": "",
			"token_url":     "",
			"scope":         "",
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
	actor, _ := auth.FromContext(ctx)
	info := parseOAuthInfoMap(po.OauthInfo)
	authURL := oauthField(info, "authorization_url", "oauth_authorization_url")
	clientID := oauthField(info, "client_id", "oauth_client_id")
	scope := oauthField(info, "scope", "oauth_scope")
	redirectURI := oauthRedirectURIFromEnv(oauthField(info, "redirect_uri", "oauth_redirect_uri"))
	if authURL != "" && clientID != "" && actor.UserID > 0 {
		state, err := encodeOAuthState(actor.UserID, actor.TenantID, po.ID)
		if err == nil {
			if u, err := buildOAuthAuthorizeURL(authURL, clientID, redirectURI, scope, state); err == nil {
				resp.Content = u
			}
		}
	}
	if resp.Content == "" {
		if u, err := uc.oauth.BuildAuthorizationURL(po, redirectURI, fmt.Sprintf("plugin_%d", po.ID)); err == nil {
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
	return uc.oauth.Revoke(ctx, req.PluginId)
}

// SavePluginOAuthToken stores tokens obtained manually or from an external OAuth UI.
func (uc *PluginUsecase) SavePluginOAuthToken(ctx context.Context, req *v1.SavePluginOAuthTokenRequest) error {
	if _, err := uc.ensurePlugin(ctx, req.PluginId); err != nil {
		return err
	}
	return uc.oauth.SaveManualTokens(ctx, req.PluginId, req.AccessToken, req.RefreshToken, req.ExpiresIn)
}

// ExchangePluginOAuthCode exchanges an authorization code for access tokens.
func (uc *PluginUsecase) ExchangePluginOAuthCode(ctx context.Context, req *v1.ExchangePluginOAuthCodeRequest) (*v1.GetOAuthStatusResponse, error) {
	po, err := uc.ensurePlugin(ctx, req.PluginId)
	if err != nil {
		return nil, err
	}
	if err := uc.oauth.ExchangeAuthorizationCode(ctx, po, req.Code, req.RedirectUri); err != nil {
		return nil, err
	}
	return uc.GetOAuthStatus(ctx, &v1.GetOAuthStatusRequest{PluginId: req.PluginId})
}

// CheckAndLockPluginEdit grants edit lock for the current editor (single-editor semantics).
func (uc *PluginUsecase) CheckAndLockPluginEdit(ctx context.Context, req *v1.CheckAndLockPluginEditRequest) (*v1.CheckAndLockPluginEditResponse, error) {
	if _, err := uc.ensurePlugin(ctx, req.PluginId); err != nil {
		return nil, err
	}
	return &v1.CheckAndLockPluginEditResponse{Occupied: false, Seized: true}, nil
}

// UnlockPluginEdit releases the edit lock for the plugin.
func (uc *PluginUsecase) UnlockPluginEdit(ctx context.Context, req *v1.UnlockPluginEditRequest) (*v1.UnlockPluginEditResponse, error) {
	if _, err := uc.ensurePlugin(ctx, req.PluginId); err != nil {
		return nil, err
	}
	return &v1.UnlockPluginEditResponse{Released: true}, nil
}

// --- merged from plugin_oauth_state.go ---

type oauthStatePayload struct {
	UserID   int64 `json:"user_id"`
	TenantID int64 `json:"tenant_id"`
	PluginID int64 `json:"plugin_id"`
	IssuedAt int64 `json:"issued_at"`
}

func encodeOAuthState(userID, tenantID, pluginID int64) (string, error) {
	payload := oauthStatePayload{
		UserID:   userID,
		TenantID: tenantID,
		PluginID: pluginID,
		IssuedAt: time.Now().Unix(),
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func decodeOAuthState(state string) (oauthStatePayload, error) {
	var out oauthStatePayload
	state = strings.TrimSpace(state)
	if state == "" {
		return out, fmt.Errorf("oauth state is empty")
	}
	b, err := base64.RawURLEncoding.DecodeString(state)
	if err != nil {
		return out, fmt.Errorf("invalid oauth state")
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return out, err
	}
	if out.PluginID <= 0 || out.UserID <= 0 {
		return out, fmt.Errorf("invalid oauth state payload")
	}
	if out.IssuedAt > 0 && time.Now().Unix()-out.IssuedAt > 3600 {
		return out, fmt.Errorf("oauth state expired")
	}
	return out, nil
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

// --- merged from plugin_oauth_confirm_store.go ---

type oauthConfirmPending struct {
	State    oauthStatePayload
	AuthCode string
	ExpireAt time.Time
}

var oauthConfirmStore sync.Map // confirmCode -> *oauthConfirmPending

const oauthConfirmTTL = 10 * time.Minute

func putOAuthConfirmPending(code string, st oauthStatePayload, authCode string) {
	oauthConfirmStore.Store(code, &oauthConfirmPending{
		State:    st,
		AuthCode: authCode,
		ExpireAt: time.Now().Add(oauthConfirmTTL),
	})
}

func takeOAuthConfirmPending(code string) (*oauthConfirmPending, bool) {
	v, ok := oauthConfirmStore.LoadAndDelete(code)
	if !ok {
		return nil, false
	}
	p, ok := v.(*oauthConfirmPending)
	if !ok || p == nil {
		return nil, false
	}
	if time.Now().After(p.ExpireAt) {
		return nil, false
	}
	return p, true
}

func peekOAuthConfirmPending(code string) (*oauthConfirmPending, bool) {
	v, ok := oauthConfirmStore.Load(code)
	if !ok {
		return nil, false
	}
	p, ok := v.(*oauthConfirmPending)
	if !ok || p == nil || time.Now().After(p.ExpireAt) {
		oauthConfirmStore.Delete(code)
		return nil, false
	}
	return p, true
}

// --- merged from plugin_oauth_confirm.go ---

func newOAuthConfirmCode() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// StoreOAuthCallback saves provider code+state for two-step confirm (Coze PluginOauthCallback).
func (uc *PluginUsecase) StoreOAuthCallback(_ context.Context, code, state string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return "", errors.BadRequest("OAuth", "authorization code is empty")
	}
	st, err := decodeOAuthState(state)
	if err != nil {
		return "", errors.BadRequest("OAuth", err.Error())
	}
	confirmCode := newOAuthConfirmCode()
	putOAuthConfirmPending(confirmCode, st, code)
	return confirmCode, nil
}

// GetPluginOauthInfo returns pending OAuth plugin metadata (Coze GetPluginOauthInfo).
func (uc *PluginUsecase) GetPluginOauthInfo(ctx context.Context, req *v1.GetPluginOauthInfoRequest) (*v1.GetPluginOauthInfoResponse, error) {
	p, ok := peekOAuthConfirmPending(strings.TrimSpace(req.ConfirmCode))
	if !ok {
		return nil, errors.NotFound("OAuth", "confirm code expired or invalid")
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

// ConfirmPluginOauth exchanges the stored authorization code (Coze PluginOauthConfirm).
func (uc *PluginUsecase) ConfirmPluginOauth(ctx context.Context, req *v1.ConfirmPluginOauthRequest) error {
	p, ok := takeOAuthConfirmPending(strings.TrimSpace(req.ConfirmCode))
	if !ok {
		return errors.NotFound("OAuth", "confirm code expired or invalid")
	}
	po, err := uc.repo.FindByID(ctx, p.State.PluginID)
	if err != nil {
		return err
	}
	redirectURI := oauthRedirectURIFromEnv(oauthField(parseOAuthInfoMap(po.OauthInfo), "redirect_uri", "oauth_redirect_uri"))
	ctx = ctxWithOAuthActor(ctx, p.State.UserID, p.State.TenantID)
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

// --- merged from plugin_oauth_agent.go ---

func ctxWithOAuthActor(ctx context.Context, userID, tenantID int64) context.Context {
	return auth.NewContext(ctx, &auth.Auth{UserID: userID, TenantID: tenantID})
}

// GetQueriedOAuthPluginList returns OAuth authorization status for plugins bound to an agent (Coze GetQueriedOAuthPluginList).
func (uc *PluginUsecase) GetQueriedOAuthPluginList(ctx context.Context, req *v1.GetQueriedOAuthPluginListRequest) (*v1.GetQueriedOAuthPluginListResponse, error) {
	if _, ok := auth.FromContext(ctx); !ok {
		return nil, auth.ErrUnauthorized
	}
	agent, err := uc.agentRepo.FindByID(ctx, req.BotId)
	if err != nil {
		return nil, err
	}
	bindings := parsePluginToolBindings(agent.PluginConfig)
	seen := map[int64]struct{}{}
	resp := &v1.GetQueriedOAuthPluginListResponse{}
	for _, b := range bindings {
		if b.PluginID <= 0 {
			continue
		}
		if _, ok := seen[b.PluginID]; ok {
			continue
		}
		seen[b.PluginID] = struct{}{}
		po, err := uc.repo.FindByID(ctx, b.PluginID)
		if err != nil {
			continue
		}
		if po.AuthType != int32(v1.AuthorizationType_AUTH_TYPE_OAUTH) {
			continue
		}
		st, err := uc.GetOAuthStatus(ctx, &v1.GetOAuthStatusRequest{PluginId: po.ID})
		if err != nil {
			continue
		}
		resp.OauthPluginList = append(resp.OauthPluginList, &v1.OAuthPluginInfo{
			PluginId:   po.ID,
			Status:     st.Status,
			Name:       po.Name,
			PluginIcon: po.IconURL,
		})
	}
	return resp, nil
}

// OauthAuthorizationCode stores callback code for confirm step (Coze OauthAuthorizationCode).
func (uc *PluginUsecase) OauthAuthorizationCode(ctx context.Context, req *v1.OauthAuthorizationCodeRequest) (*v1.OauthAuthorizationCodeResponse, error) {
	confirmCode, err := uc.StoreOAuthCallback(ctx, req.Code, req.State)
	if err != nil {
		return nil, err
	}
	return &v1.OauthAuthorizationCodeResponse{ConfirmCode: confirmCode}, nil
}
