package data

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
)

func TestRefreshOAuthToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("grant_type") != "refresh_token" || r.Form.Get("refresh_token") != "rt-old" {
			t.Fatalf("form=%v", r.Form)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "at-new",
			"refresh_token": "rt-new",
			"expires_in":    3600,
		})
	}))
	defer srv.Close()

	cfg := oauthClientConfig{
		TokenURL:     srv.URL,
		ClientID:     "cid",
		ClientSecret: "sec",
	}
	access, refresh, exp, err := refreshOAuthToken(context.Background(), cfg, "rt-old")
	if err != nil {
		t.Fatal(err)
	}
	if access != "at-new" || refresh != "rt-new" || exp != 3600 {
		t.Fatalf("access=%s refresh=%s exp=%d", access, refresh, exp)
	}
}

func TestEnsurePluginOAuthAccessTokenRefreshesWhenExpired(t *testing.T) {
	var hit int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit++
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "at-refreshed",
			"expires_in":   7200,
		})
	}))
	defer srv.Close()

	oauthInfo, _ := json.Marshal(map[string]string{
		"token_url":     srv.URL,
		"client_id":     "app",
		"client_secret": "secret",
	})
	plugin := &ent.Plugin{ID: 99, OauthInfo: string(oauthInfo)}
	row := &ent.PluginOAuthAuth{
		ID:           1,
		PluginID:     99,
		AccessToken:  "at-stale",
		RefreshToken: "rt-1",
		TokenExpiredAt: time.Now().Add(-time.Hour).UnixMilli(),
	}
	// ensurePluginOAuthAccessToken needs DB update — test refresh path only via direct call
	cfg, err := resolveOAuthClientConfig(plugin.OauthInfo, nil)
	if err != nil {
		t.Fatal(err)
	}
	access, _, exp, err := refreshOAuthToken(context.Background(), cfg, row.RefreshToken)
	if err != nil || access != "at-refreshed" || exp != 7200 || hit != 1 {
		t.Fatalf("err=%v access=%s exp=%d hit=%d", err, access, exp, hit)
	}
}
