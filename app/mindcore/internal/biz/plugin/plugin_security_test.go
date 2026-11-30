package plugin

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
)

type stubPluginRepo struct {
	plugin  *ent.Plugin
	updated *ent.Plugin
}

func (s *stubPluginRepo) Save(_ context.Context, p *ent.Plugin) (*ent.Plugin, error) {
	s.plugin = p
	return p, nil
}
func (s *stubPluginRepo) Update(_ context.Context, p *ent.Plugin) (*ent.Plugin, error) {
	cp := *p
	s.updated = &cp
	s.plugin = &cp
	return &cp, nil
}
func (s *stubPluginRepo) FindByID(_ context.Context, _ int64) (*ent.Plugin, error) {
	cp := *s.plugin
	return &cp, nil
}
func (s *stubPluginRepo) List(_ context.Context, _ ...querybiz.ListOption) ([]*ent.Plugin, int, error) {
	cp := *s.plugin
	return []*ent.Plugin{&cp}, 1, nil
}
func (s *stubPluginRepo) Delete(_ context.Context, _ int64) error { return nil }
func (s *stubPluginRepo) ListByDeveloperID(_ context.Context, _ int64, _ ...querybiz.ListOption) ([]*ent.Plugin, int, error) {
	cp := *s.plugin
	return []*ent.Plugin{&cp}, 1, nil
}
func (s *stubPluginRepo) SaveTool(_ context.Context, t *ent.Tool) (*ent.Tool, error) { return t, nil }
func (s *stubPluginRepo) FindToolByID(_ context.Context, _ int64) (*ent.Tool, error) { return nil, nil }
func (s *stubPluginRepo) UpdateTool(_ context.Context, t *ent.Tool) (*ent.Tool, error) {
	return t, nil
}
func (s *stubPluginRepo) DeleteTool(_ context.Context, _ int64) error { return nil }
func (s *stubPluginRepo) ListTools(_ context.Context, _ int64, _ ...querybiz.ListOption) ([]*ent.Tool, int, error) {
	return nil, 0, nil
}
func (s *stubPluginRepo) FindAgentBoundTool(_ context.Context, _, _ int64, _ string) (*ent.Tool, error) {
	return nil, nil
}
func (s *stubPluginRepo) ListOAuthPluginsByAgentID(_ context.Context, _ int64, _ ...querybiz.ListOption) ([]*ent.Plugin, error) {
	return nil, nil
}

type stubPluginOAuthRepo struct {
	states   map[string]OAuthStatePayload
	confirms map[string]OAuthConfirmPending
}

func newStubPluginOAuthRepo() *stubPluginOAuthRepo {
	return &stubPluginOAuthRepo{
		states:   map[string]OAuthStatePayload{},
		confirms: map[string]OAuthConfirmPending{},
	}
}

func (s *stubPluginOAuthRepo) GetAccessToken(_ context.Context, _ *ent.Plugin) (string, error) {
	return "", nil
}
func (s *stubPluginOAuthRepo) HasAuthorization(_ context.Context, _ int64) (bool, error) {
	return false, nil
}
func (s *stubPluginOAuthRepo) SaveManualTokens(_ context.Context, _ int64, _, _ string, _ int64) error {
	return nil
}
func (s *stubPluginOAuthRepo) ExchangeAuthorizationCode(_ context.Context, _ *ent.Plugin, _, _ string) error {
	return nil
}
func (s *stubPluginOAuthRepo) Revoke(_ context.Context, _ int64) error { return nil }
func (s *stubPluginOAuthRepo) BuildAuthorizationURL(_ *ent.Plugin, _, _ string) (string, error) {
	return "", nil
}
func (s *stubPluginOAuthRepo) SaveOAuthState(_ context.Context, state string, payload OAuthStatePayload, _ time.Duration) error {
	s.states[state] = payload
	return nil
}
func (s *stubPluginOAuthRepo) TakeOAuthState(_ context.Context, state string) (OAuthStatePayload, error) {
	st, ok := s.states[state]
	if !ok {
		return OAuthStatePayload{}, ErrPluginNotFound
	}
	delete(s.states, state)
	return st, nil
}
func (s *stubPluginOAuthRepo) SaveOAuthConfirm(_ context.Context, code string, pending OAuthConfirmPending, _ time.Duration) error {
	s.confirms[code] = pending
	return nil
}
func (s *stubPluginOAuthRepo) PeekOAuthConfirm(_ context.Context, code string) (*OAuthConfirmPending, error) {
	p, ok := s.confirms[code]
	if !ok {
		return nil, ErrPluginNotFound
	}
	return &p, nil
}
func (s *stubPluginOAuthRepo) TakeOAuthConfirm(_ context.Context, code string) (*OAuthConfirmPending, error) {
	p, ok := s.confirms[code]
	if !ok {
		return nil, ErrPluginNotFound
	}
	delete(s.confirms, code)
	return &p, nil
}

func TestPluginResponses_MaskSensitiveSecrets(t *testing.T) {
	repo := &stubPluginRepo{
		plugin: &ent.Plugin{
			ID:             11,
			TenantID:       2,
			DeveloperID:    5,
			Name:           "billing-api",
			AuthType:       int32(v1.AuthorizationType_AUTH_TYPE_OAUTH),
			AuthToken:      "svc-token-plain",
			OauthInfo:      `{"client_id":"cid","client_secret":"oauth-secret-plain"}`,
			AuthConfigJSON: `{"auth_type":"oauth","client_id":"cid","client_secret":"oauth-secret-plain","service_token":"svc-token-plain"}`,
		},
	}
	uc := NewPluginUsecase(repo, newStubPluginOAuthRepo(), nil, nil)
	ctx := authn.NewContext(context.Background(), authn.Claims{SubjectType: authn.SubjectUser, SubjectID: "5", UserID: 5, TenantID: 2})

	got, err := uc.GetPlugin(ctx, &v1.GetPluginRequest{Id: 11})
	if err != nil {
		t.Fatalf("GetPlugin failed: %v", err)
	}
	if strings.Contains(got.AuthConfigJson, "oauth-secret-plain") || strings.Contains(got.AuthConfigJson, "svc-token-plain") {
		t.Fatalf("GetPlugin leaked plaintext secret: %s", got.AuthConfigJson)
	}

	listed, err := uc.ListPlugins(ctx, &v1.ListPluginsRequest{Page: 1, PageSize: 10})
	if err != nil || len(listed.Items) != 1 {
		t.Fatalf("ListPlugins failed: err=%v len=%d", err, len(listed.Items))
	}
	if strings.Contains(listed.Items[0].AuthConfigJson, "oauth-secret-plain") {
		t.Fatalf("ListPlugins leaked plaintext secret: %s", listed.Items[0].AuthConfigJson)
	}

	info, err := uc.GetPluginInfo(ctx, &v1.GetPluginInfoRequest{PluginId: 11})
	if err != nil {
		t.Fatalf("GetPluginInfo failed: %v", err)
	}
	if info.MetaInfo.ServiceToken != pluginMaskedSecret {
		t.Fatalf("expected masked ServiceToken, got %q", info.MetaInfo.ServiceToken)
	}
	if strings.Contains(info.MetaInfo.OauthInfo, "oauth-secret-plain") {
		t.Fatalf("GetPluginInfo leaked plaintext oauth client_secret: %s", info.MetaInfo.OauthInfo)
	}
}

func TestUpdatePlugin_PreservesSecretsWhenBlankOrMasked(t *testing.T) {
	repo := &stubPluginRepo{
		plugin: &ent.Plugin{
			ID:             12,
			TenantID:       2,
			DeveloperID:    5,
			Name:           "weather-api",
			AuthType:       int32(v1.AuthorizationType_AUTH_TYPE_SERVICE),
			AuthKey:        "X-API-Key",
			AuthToken:      "real-service-token",
			AuthConfigJSON: `{"auth_type":"service","key":"X-API-Key","service_token":"real-service-token"}`,
		},
	}
	uc := NewPluginUsecase(repo, newStubPluginOAuthRepo(), nil, nil)
	ctx := authn.NewContext(context.Background(), authn.Claims{SubjectType: authn.SubjectUser, SubjectID: "5", UserID: 5, TenantID: 2})

	blankTokenCfg := `{"auth_type":"service","key":"X-New-Key","service_token":""}`
	if err := uc.UpdatePlugin(ctx, &v1.UpdatePluginRequest{Id: 12, AuthConfigJson: &blankTokenCfg}); err != nil {
		t.Fatalf("UpdatePlugin failed: %v", err)
	}
	if repo.updated.AuthToken != "real-service-token" {
		t.Fatalf("expected existing AuthToken preserved when blank, got %q", repo.updated.AuthToken)
	}
	var cfg map[string]string
	if err := json.Unmarshal([]byte(repo.updated.AuthConfigJSON), &cfg); err != nil {
		t.Fatalf("unmarshal updated auth_config_json: %v", err)
	}
	if cfg["service_token"] != "real-service-token" || cfg["key"] != "X-New-Key" {
		t.Fatalf("unexpected merged auth_config_json: %+v", cfg)
	}
}

func TestOAuthRedirectURIFromEnv(t *testing.T) {
	t.Setenv("MINDCORE_OAUTH_REDIRECT_URI", "https://platform.example.com/v1/oauth/callback")
	if got := oauthRedirectURIFromEnv(""); got != "https://platform.example.com/v1/oauth/callback" {
		t.Fatalf("expected env redirect URI, got %q", got)
	}
	if got := oauthRedirectURIFromEnv("https://custom.example.com/cb"); got != "https://custom.example.com/cb" {
		t.Fatalf("expected explicit fallback redirect URI to take precedence, got %q", got)
	}

	t.Setenv("MINDCORE_OAUTH_REDIRECT_URI", "")
	if got := oauthRedirectURIFromEnv(""); got != "http://127.0.0.1:8400/v1/oauth/callback" {
		t.Fatalf("expected default redirect URI when env unset, got %q", got)
	}
}
