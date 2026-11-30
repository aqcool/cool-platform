package auth

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestMiddlewareWithJWTManagerAcceptsAccessToken(t *testing.T) {
	// 创建 RSA 密钥管理器
	keyManager := NewRSAKeyManager()
	if err := keyManager.GenerateKeyPair(); err != nil {
		t.Fatalf("GenerateKeyPair() error = %v", err)
	}

	manager := NewJWTManager(keyManager, time.Hour, 24*time.Hour, []string{"kratos-api"})
	pair, err := manager.GenerateTokenPair(123, 456, AccessPlatformAdmin)
	if err != nil {
		t.Fatalf("GenerateTokenPair() error = %v", err)
	}

	filter := MiddlewareWithJWTManager(manager)
	handler := filter(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a, ok := FromContext(r.Context())
		if !ok {
			t.Fatal("auth context was not set")
		}
		if a.UserID != 123 || a.TenantID != 456 || a.Access != AccessPlatformAdmin || a.Type != TokenTypeAccess {
			t.Fatalf("unexpected auth context: %+v", a)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/v1/notification/unread-count", nil)
	req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNoContent, rec.Body.String())
	}
}

func TestMiddlewareWithJWTManagerRejectsRefreshToken(t *testing.T) {
	// 创建 RSA 密钥管理器
	keyManager := NewRSAKeyManager()
	if err := keyManager.GenerateKeyPair(); err != nil {
		t.Fatalf("GenerateKeyPair() error = %v", err)
	}

	manager := NewJWTManager(keyManager, time.Hour, 24*time.Hour, []string{"kratos-api"})
	pair, err := manager.GenerateTokenPair(123, 456, AccessPlatformAdmin)
	if err != nil {
		t.Fatalf("GenerateTokenPair() error = %v", err)
	}

	filter := MiddlewareWithJWTManager(manager)
	handler := filter(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called for refresh token")
	}))

	req := httptest.NewRequest(http.MethodGet, "/v1/notification/unread-count", nil)
	req.Header.Set("Authorization", "Bearer "+pair.RefreshToken)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}

func TestMiddlewareWithJWTManagerRejectsInvalidToken(t *testing.T) {
	// 创建 RSA 密钥管理器
	keyManager := NewRSAKeyManager()
	if err := keyManager.GenerateKeyPair(); err != nil {
		t.Fatalf("GenerateKeyPair() error = %v", err)
	}

	manager := NewJWTManager(keyManager, time.Hour, 24*time.Hour, []string{"kratos-api"})

	filter := MiddlewareWithJWTManager(manager)
	handler := filter(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called for invalid token")
	}))

	req := httptest.NewRequest(http.MethodGet, "/v1/notification/unread-count", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}

func TestMiddlewareWithJWTManagerAllowsNoAuthPaths(t *testing.T) {
	// 创建 RSA 密钥管理器
	keyManager := NewRSAKeyManager()
	if err := keyManager.GenerateKeyPair(); err != nil {
		t.Fatalf("GenerateKeyPair() error = %v", err)
	}

	manager := NewJWTManager(keyManager, time.Hour, 24*time.Hour, []string{"kratos-api"})

	filter := MiddlewareWithJWTManager(manager)
	handler := filter(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	// 测试不需要认证的路径
	for path := range PublicPaths() {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("path %s: status = %d, want %d", path, rec.Code, http.StatusNoContent)
		}
	}
}

func TestMiddlewareWithJWTManagerAllowsCORSPreflight(t *testing.T) {
	keyManager := NewRSAKeyManager()
	if err := keyManager.GenerateKeyPair(); err != nil {
		t.Fatalf("GenerateKeyPair() error = %v", err)
	}

	manager := NewJWTManager(keyManager, time.Hour, 24*time.Hour, []string{"kratos-api"})
	filter := MiddlewareWithJWTManager(manager)
	handler := filter(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodOptions, "/v1/account/profile", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNoContent, rec.Body.String())
	}
}

func TestMiddlewareWithPublicKeyPathAcceptsAccessToken(t *testing.T) {
	dir := t.TempDir()
	privateKeyPath := filepath.Join(dir, "jwt_private_key.pem")
	publicKeyPath := filepath.Join(dir, "jwt.pub")

	manager, err := NewJWTManagerWithKeyPaths(privateKeyPath, publicKeyPath, time.Hour, 24*time.Hour, []string{"kratos-api"})
	if err != nil {
		t.Fatalf("NewJWTManagerWithKeyPaths() error = %v", err)
	}
	pair, err := manager.GenerateTokenPair(123, 456, AccessPlatformAdmin)
	if err != nil {
		t.Fatalf("GenerateTokenPair() error = %v", err)
	}

	filter, err := NewMiddlewareWithPublicKeyPath(publicKeyPath)
	if err != nil {
		t.Fatalf("NewMiddlewareWithPublicKeyPath() error = %v", err)
	}
	handler := filter(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/v1/account/profile", nil)
	req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNoContent, rec.Body.String())
	}
}
