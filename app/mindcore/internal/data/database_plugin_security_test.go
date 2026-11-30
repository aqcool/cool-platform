package data

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
)

var testAESKey = []byte("0123456789abcdef0123456789abcdef")

func TestDatabaseSecretEncryptionRoundTripAndLegacyCompat(t *testing.T) {
	entity := &biz.DatabaseEntity{
		Username: "dbadmin",
		Password: "top-secret-password",
	}

	secretJSON, err := databaseSecretJSON(entity, "", testAESKey)
	if err != nil {
		t.Fatalf("databaseSecretJSON failed: %v", err)
	}
	if strings.Contains(secretJSON, "top-secret-password") {
		t.Fatalf("persisted secret_json must not contain plaintext password: %s", secretJSON)
	}
	if !strings.Contains(secretJSON, encryptedSecretPrefix) {
		t.Fatalf("expected encrypted prefix in secret_json: %s", secretJSON)
	}

	// Decrypt back into entity.
	loaded := &biz.DatabaseEntity{}
	if err := applyDatabaseConfig(loaded, `{"host":"db.example.com","port":5432}`, secretJSON, `{}`, testAESKey); err != nil {
		t.Fatalf("applyDatabaseConfig failed: %v", err)
	}
	if loaded.Password != "top-secret-password" {
		t.Fatalf("expected decrypted password %q, got %q", "top-secret-password", loaded.Password)
	}

	// Updating with empty password must preserve existing encrypted password.
	updatedJSON, err := databaseSecretJSON(&biz.DatabaseEntity{Username: "dbadmin", Password: ""}, secretJSON, testAESKey)
	if err != nil {
		t.Fatalf("databaseSecretJSON with empty password failed: %v", err)
	}
	reloaded := &biz.DatabaseEntity{}
	if err := applyDatabaseConfig(reloaded, `{}`, updatedJSON, `{}`, testAESKey); err != nil {
		t.Fatalf("applyDatabaseConfig after empty-password update failed: %v", err)
	}
	if reloaded.Password != "top-secret-password" {
		t.Fatalf("expected preserved password %q, got %q", "top-secret-password", reloaded.Password)
	}

	// Legacy unencrypted plaintext must remain readable.
	legacyLoaded := &biz.DatabaseEntity{}
	if err := applyDatabaseConfig(legacyLoaded, `{}`, `{"username":"old","password":"legacy-plain-password"}`, `{}`, testAESKey); err != nil {
		t.Fatalf("applyDatabaseConfig for legacy plaintext failed: %v", err)
	}
	if legacyLoaded.Password != "legacy-plain-password" {
		t.Fatalf("expected legacy plaintext password, got %q", legacyLoaded.Password)
	}
}

func TestPluginJSONSecretEncryptionRoundTripAndLegacyCompat(t *testing.T) {
	rawOAuth := `{"client_id":"cid-1","client_secret":"s3cr3t-value","authorization_url":"https://auth.example.com"}`
	encOAuth, err := encryptJSONSecrets(rawOAuth, testAESKey)
	if err != nil {
		t.Fatalf("encryptJSONSecrets failed: %v", err)
	}
	if strings.Contains(encOAuth, "s3cr3t-value") {
		t.Fatalf("encrypted oauth_info must not contain plaintext client_secret: %s", encOAuth)
	}
	if !strings.Contains(encOAuth, `"client_id":"cid-1"`) {
		t.Fatalf("non-sensitive client_id should remain readable: %s", encOAuth)
	}

	decOAuth, err := decryptJSONSecrets(encOAuth, testAESKey)
	if err != nil {
		t.Fatalf("decryptJSONSecrets failed: %v", err)
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(decOAuth), &m); err != nil {
		t.Fatalf("unmarshal decrypted json failed: %v", err)
	}
	if m["client_secret"] != "s3cr3t-value" || m["client_id"] != "cid-1" {
		t.Fatalf("unexpected decrypted oauth map: %+v", m)
	}

	// Legacy plaintext JSON should decrypt cleanly without error.
	legacyDec, err := decryptJSONSecrets(rawOAuth, testAESKey)
	if err != nil {
		t.Fatalf("decryptJSONSecrets on legacy plaintext failed: %v", err)
	}
	var legacyMap map[string]string
	if err := json.Unmarshal([]byte(legacyDec), &legacyMap); err != nil {
		t.Fatalf("unmarshal legacy decrypted json failed: %v", err)
	}
	if legacyMap["client_secret"] != "s3cr3t-value" {
		t.Fatalf("expected legacy client_secret preserved, got %q", legacyMap["client_secret"])
	}
}

func TestPluginOAuthRepo_StateAndConfirmMemoryFallback(t *testing.T) {
	repo := NewPluginOAuthRepo(&Data{encryptionKey: testAESKey})
	ctx := context.Background()

	payload := pluginbiz.OAuthStatePayload{UserID: 7, TenantID: 3, PluginID: 99}
	if err := repo.SaveOAuthState(ctx, "state-abc", payload, time.Minute); err != nil {
		t.Fatalf("SaveOAuthState failed: %v", err)
	}
	got, err := repo.TakeOAuthState(ctx, "state-abc")
	if err != nil {
		t.Fatalf("TakeOAuthState failed: %v", err)
	}
	if got != payload {
		t.Fatalf("state payload mismatch: got %+v want %+v", got, payload)
	}
	if _, err := repo.TakeOAuthState(ctx, "state-abc"); err == nil {
		t.Fatal("expected second TakeOAuthState to fail (one-time use)")
	}

	pending := pluginbiz.OAuthConfirmPending{State: payload, AuthCode: "auth-code-123"}
	if err := repo.SaveOAuthConfirm(ctx, "confirm-xyz", pending, time.Minute); err != nil {
		t.Fatalf("SaveOAuthConfirm failed: %v", err)
	}
	peeked, err := repo.PeekOAuthConfirm(ctx, "confirm-xyz")
	if err != nil || peeked == nil || peeked.AuthCode != "auth-code-123" {
		t.Fatalf("PeekOAuthConfirm failed: pending=%+v err=%v", peeked, err)
	}
	taken, err := repo.TakeOAuthConfirm(ctx, "confirm-xyz")
	if err != nil || taken == nil || taken.AuthCode != "auth-code-123" {
		t.Fatalf("TakeOAuthConfirm failed: pending=%+v err=%v", taken, err)
	}
	if _, err := repo.TakeOAuthConfirm(ctx, "confirm-xyz"); err == nil {
		t.Fatal("expected second TakeOAuthConfirm to fail")
	}
}
