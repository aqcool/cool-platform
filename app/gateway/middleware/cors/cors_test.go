package cors

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aqcool/cool-platform/app/gateway/config"
)

func TestWildcardWithCredentialsForbidden(t *testing.T) {
	handler := Server(&config.CorsConfig{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, method := range []string{http.MethodGet, http.MethodOptions} {
		req := httptest.NewRequest(method, "/core/v1/users", nil)
		req.Header.Set("Origin", "https://evil.example")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("method %s: expected 403 for wildcard+credentials, got %d", method, rec.Code)
		}
		if got := rec.Header().Get(headerAllowOrigin); got != "" {
			t.Fatalf("method %s: expected empty %s, got %q", method, headerAllowOrigin, got)
		}
		if got := rec.Header().Get(headerAllowCredentials); got != "" {
			t.Fatalf("method %s: expected empty %s, got %q", method, headerAllowCredentials, got)
		}
	}
}

func TestWildcardAndExplicitOriginWithCredentials(t *testing.T) {
	handler := Server(&config.CorsConfig{
		AllowOrigins:     []string{"*", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "OPTIONS"},
		AllowHeaders:     []string{"Authorization"},
		AllowCredentials: true,
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// 任意未显式配置的 Origin 必须被拒绝，不能借 "*" 反射。
	evilReq := httptest.NewRequest(http.MethodGet, "/core/v1/users", nil)
	evilReq.Header.Set("Origin", "https://evil.example")
	evilRec := httptest.NewRecorder()
	handler.ServeHTTP(evilRec, evilReq)
	if evilRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for unconfigured origin, got %d", evilRec.Code)
	}

	// 显式配置的 Origin 仍正常放行并允许凭据。
	okReq := httptest.NewRequest(http.MethodGet, "/core/v1/users", nil)
	okReq.Header.Set("Origin", "http://localhost:5173")
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for explicit origin, got %d", okRec.Code)
	}
	if got := okRec.Header().Get(headerAllowOrigin); got != "http://localhost:5173" {
		t.Fatalf("expected allow origin http://localhost:5173, got %q", got)
	}
	if got := okRec.Header().Get(headerAllowCredentials); got != "true" {
		t.Fatalf("expected allow credentials true, got %q", got)
	}
}

func TestWildcardWithoutCredentialsReturnsStar(t *testing.T) {
	handler := Server(&config.CorsConfig{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "OPTIONS"},
		AllowCredentials: false,
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/public/info", nil)
	req.Header.Set("Origin", "https://any.example")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if got := rec.Header().Get(headerAllowOrigin); got != "*" {
		t.Fatalf("expected allow origin '*', got %q", got)
	}
	if got := rec.Header().Get(headerAllowCredentials); got != "" {
		t.Fatalf("expected empty allow credentials, got %q", got)
	}
}
