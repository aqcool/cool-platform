package authn

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	pkgAuthn "github.com/aqcool/cool-platform/pkg/authn"
	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

// startFakeRedis 使用内存 net.Pipe 提供最小 RESP2 服务端，无需任何网络端口即可运行单测。
func startFakeRedis(t *testing.T, kv map[string]string) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{
		Addr:     "in-memory-redis",
		Protocol: 2,
		Dialer: func(ctx context.Context, network, addr string) (net.Conn, error) {
			clientConn, serverConn := net.Pipe()
			go serveFakeRedisConn(serverConn, kv)
			return clientConn, nil
		},
	})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func serveFakeRedisConn(conn net.Conn, kv map[string]string) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		args, err := readRESPCommand(reader)
		if err != nil {
			return
		}
		if len(args) == 0 {
			continue
		}
		cmd := strings.ToUpper(args[0])
		switch cmd {
		case "PING":
			_, _ = conn.Write([]byte("+PONG\r\n"))
		case "CLIENT", "SELECT":
			_, _ = conn.Write([]byte("+OK\r\n"))
		case "EXISTS":
			count := 0
			for _, key := range args[1:] {
				if _, ok := kv[key]; ok {
					count++
				}
			}
			_, _ = fmt.Fprintf(conn, ":%d\r\n", count)
		case "GET":
			if len(args) < 2 {
				_, _ = conn.Write([]byte("$-1\r\n"))
				continue
			}
			val, ok := kv[args[1]]
			if !ok {
				_, _ = conn.Write([]byte("$-1\r\n"))
				continue
			}
			_, _ = fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(val), val)
		default:
			_, _ = conn.Write([]byte("-ERR unsupported command\r\n"))
		}
	}
}

func readRESPCommand(r *bufio.Reader) ([]string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimRight(line, "\r\n")
	if !strings.HasPrefix(line, "*") {
		return strings.Fields(line), nil
	}
	n, err := strconv.Atoi(line[1:])
	if err != nil {
		return nil, err
	}
	args := make([]string, 0, n)
	for i := 0; i < n; i++ {
		lenLine, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		lenLine = strings.TrimRight(lenLine, "\r\n")
		if !strings.HasPrefix(lenLine, "$") {
			return nil, fmt.Errorf("unexpected RESP bulk prefix: %q", lenLine)
		}
		size, err := strconv.Atoi(lenLine[1:])
		if err != nil {
			return nil, err
		}
		buf := make([]byte, size+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		args = append(args, string(buf[:size]))
	}
	return args, nil
}

func newTestAuthenticator(t *testing.T, kv map[string]string) (*Authenticator, *rsa.PrivateKey, string) {
	t.Helper()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	const kid = "test-kid-1"
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	redisClient := startFakeRedis(t, kv)

	keys := &jwksCache{
		cacheTTL:    time.Hour,
		maxStale:    2 * time.Hour,
		logger:      logger,
		now:         time.Now,
		keys:        map[string]*rsa.PublicKey{kid: &privateKey.PublicKey},
		lastSuccess: time.Now(),
	}
	authenticator := &Authenticator{
		jwt: &jwtVerifier{
			issuer:     "kratos",
			audience:   "kratos-api",
			clockSkew:  30 * time.Second,
			keys:       keys,
			revocation: &revocationReader{redis: redisClient},
		},
		apiKey: newAPIKeyVerifier(redisClient),
		logger: logger,
	}
	return authenticator, privateKey, kid
}

func signTestUserJWT(t *testing.T, key *rsa.PrivateKey, kid string) string {
	t.Helper()
	now := time.Now()
	claims := platformTokenClaims{
		UserID:   42,
		TenantID: 7,
		IsSuper:  true,
		Type:     tokenTypeAccess,
		Scope:    "read write",
		Family:   "none",
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        "jti-42",
			Issuer:    "kratos",
			Audience:  jwt.ClaimStrings{"kratos-api"},
			Subject:   "user",
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now.Add(-time.Second)),
			ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = kid
	raw, err := tok.SignedString(key)
	if err != nil {
		t.Fatalf("sign test JWT: %v", err)
	}
	return raw
}

func TestServerSignsInternalJWTAndClearsSpoofedHeaders(t *testing.T) {
	t.Setenv(pkgAuthn.InternalSecretEnv, "test-internal-secret-12345678")
	authenticator, privateKey, kid := newTestAuthenticator(t, map[string]string{})
	rawJWT := signTestUserJWT(t, privateKey, kid)

	var downstreamHeaders http.Header
	handler := Server(authenticator)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		downstreamHeaders = r.Header.Clone()
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/v1/users/me", nil)
	req.RemoteAddr = "10.0.0.5:12345"
	req.Header.Set("Authorization", "Bearer "+rawJWT)
	// 客户端尝试伪造内部 JWT 和旧版明文身份头。
	req.Header.Set(pkgAuthn.HeaderInternalToken, "forged-internal-token")
	req.Header.Set(pkgAuthn.HeaderUserID, "99999")
	req.Header.Set(pkgAuthn.HeaderUserIsSuper, "true")
	req.Header.Set(pkgAuthn.HeaderSubjectType, "user")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if downstreamHeaders == nil {
		t.Fatal("downstream handler was not called")
	}
	if got := downstreamHeaders.Get("Authorization"); got != "" {
		t.Fatalf("expected Authorization header stripped, got %q", got)
	}
	if pkgAuthn.HasLegacyIdentityHeaders(downstreamHeaders) {
		t.Fatalf("expected no legacy plaintext identity headers downstream, got %v", downstreamHeaders)
	}

	internalToken := downstreamHeaders.Get(pkgAuthn.HeaderInternalToken)
	if internalToken == "" || internalToken == "forged-internal-token" {
		t.Fatalf("expected freshly signed %s, got %q", pkgAuthn.HeaderInternalToken, internalToken)
	}
	verified, err := pkgAuthn.DefaultInternalTokenCodec().Verify(internalToken)
	if err != nil {
		t.Fatalf("verify internal token failed: %v", err)
	}
	if verified.SubjectType != pkgAuthn.SubjectUser || verified.UserID != 42 || verified.TenantID != 7 || !verified.IsSuper {
		t.Fatalf("unexpected verified claims: %+v", verified)
	}
	if verified.TokenID != "jti-42" {
		t.Fatalf("expected token jti-42, got %q", verified.TokenID)
	}
}

func TestServerAnonymousClearsSpoofedIdentityHeaders(t *testing.T) {
	authenticator, _, _ := newTestAuthenticator(t, map[string]string{})

	var downstreamHeaders http.Header
	handler := Server(authenticator)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		downstreamHeaders = r.Header.Clone()
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil)
	req.RemoteAddr = "10.0.0.6:54321"
	req.Header.Set(pkgAuthn.HeaderInternalToken, "forged-internal-token")
	req.Header.Set(pkgAuthn.HeaderUserID, "1")
	req.Header.Set(pkgAuthn.HeaderTenantID, "1")
	req.Header.Set(pkgAuthn.HeaderUserIsSuper, "true")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for anonymous request, got %d", rec.Code)
	}
	if got := downstreamHeaders.Get(pkgAuthn.HeaderInternalToken); got != "" {
		t.Fatalf("expected spoofed %s cleared, got %q", pkgAuthn.HeaderInternalToken, got)
	}
	if pkgAuthn.HasLegacyIdentityHeaders(downstreamHeaders) {
		t.Fatalf("expected spoofed legacy identity headers cleared, got %v", downstreamHeaders)
	}
}
