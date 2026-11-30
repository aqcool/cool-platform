package auth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/app/gateway/config"
	"github.com/aqcool/cool-platform/app/gateway/middleware"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang-jwt/jwt/v5"
)

func init() {
	middleware.Register("jwt", Middleware)
}

// JWTMiddleware JWT 认证中间件
type JWTMiddleware struct {
	jwksURL  string
	client   *http.Client
	keys     map[string]*rsa.PublicKey
	keysMu   sync.RWMutex
	lastSync time.Time
	cacheTTL time.Duration
	logger   *log.Helper
}

// JWK JSON Web Key 结构
type JWK struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// JWKSResponse JWKS 响应
type JWKSResponse struct {
	Keys []JWK `json:"keys"`
}

// TokenClaims JWT Claims
type TokenClaims struct {
	UserID   int64  `json:"uid"`
	TenantID int64  `json:"tid"`
	Access   string `json:"acc"`
	jwt.RegisteredClaims
}

// Middleware 创建 JWT 认证中间件
func Middleware(c *config.Middleware) (middleware.Middleware, error) {
	// 从环境变量获取 JWKS URL
	jwksURL := os.Getenv("JWT_JWKS_URL")
	if jwksURL == "" {
		jwksURL = "http://localhost:8300/.well-known/jwks.json" // 默认值
	}

	m := &JWTMiddleware{
		jwksURL:  jwksURL,
		client:   &http.Client{Timeout: 10 * time.Second},
		keys:     make(map[string]*rsa.PublicKey),
		cacheTTL: 55 * time.Minute,
		logger:   log.NewHelper(log.GetLogger()),
	}

	// 预加载密钥
	if err := m.syncKeys(context.Background()); err != nil {
		m.logger.Warnf("Failed to preload JWKS keys: %v", err)
	}

	return func(next http.RoundTripper) http.RoundTripper {
		return middleware.RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
			// 跳过公共路径
			if m.isPublicPath(req.URL.Path) {
				return next.RoundTrip(req)
			}

			// 提取 Token
			tokenStr := m.extractToken(req)
			if tokenStr == "" {
				return m.errorResponse(http.StatusUnauthorized, "missing token")
			}

			// 验证 Token
			claims, err := m.verifyToken(req.Context(), tokenStr)
			if err != nil {
				m.logger.Warnf("Token verification failed: %v", err)
				return m.errorResponse(http.StatusUnauthorized, "invalid token")
			}

			// 注入用户信息到请求 Header
			req.Header.Set("X-User-ID", fmt.Sprintf("%d", claims.UserID))
			req.Header.Set("X-Tenant-ID", fmt.Sprintf("%d", claims.TenantID))
			req.Header.Set("X-User-Access", claims.Access)
			m.logger.Infof("JWT verified: user_id=%d, tenant_id=%d, path=%s", claims.UserID, claims.TenantID, req.URL.Path)

			return next.RoundTrip(req)
		})
	}, nil
}

// syncKeys 从 JWKS 端点同步公钥
func (m *JWTMiddleware) syncKeys(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", m.jwksURL, nil)
	if err != nil {
		return err
	}

	resp, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks request failed: %d", resp.StatusCode)
	}

	var jwks JWKSResponse
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return err
	}

	newKeys := make(map[string]*rsa.PublicKey)
	for _, jwk := range jwks.Keys {
		if jwk.Kty != "RSA" {
			continue
		}
		pubKey, err := jwkToRSAPublicKey(&jwk)
		if err != nil {
			m.logger.Warnf("Failed to convert JWK %s: %v", jwk.Kid, err)
			continue
		}
		newKeys[jwk.Kid] = pubKey
	}

	m.keysMu.Lock()
	m.keys = newKeys
	m.lastSync = time.Now()
	m.keysMu.Unlock()

	m.logger.Infof("Synced %d JWKS keys from %s", len(newKeys), m.jwksURL)
	return nil
}

// verifyToken 验证 JWT Token
func (m *JWTMiddleware) verifyToken(ctx context.Context, tokenStr string) (*TokenClaims, error) {
	// 检查是否需要刷新密钥缓存
	m.keysMu.RLock()
	needRefresh := time.Since(m.lastSync) > m.cacheTTL
	m.keysMu.RUnlock()

	if needRefresh {
		if err := m.syncKeys(ctx); err != nil {
			m.logger.Warnf("Failed to refresh JWKS keys: %v", err)
		}
	}

	// 解析 Token（不验证签名，先获取 kid）
	unverifiedToken, _, err := jwt.NewParser().ParseUnverified(tokenStr, &TokenClaims{})
	if err != nil {
		return nil, err
	}

	kid, ok := unverifiedToken.Header["kid"].(string)
	if !ok {
		return nil, fmt.Errorf("missing kid in token header")
	}

	// 获取公钥
	m.keysMu.RLock()
	pubKey, ok := m.keys[kid]
	m.keysMu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("key not found for kid: %s", kid)
	}

	// 验证签名
	token, err := jwt.ParseWithClaims(tokenStr, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return pubKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

// extractToken 从请求中提取 Token
func (m *JWTMiddleware) extractToken(req *http.Request) string {
	authHeader := req.Header.Get("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}

	// 尝试从 Cookie 获取
	cookie, err := req.Cookie("token")
	if err == nil {
		return cookie.Value
	}

	return ""
}

// isPublicPath 检查是否为公共路径
func (m *JWTMiddleware) isPublicPath(path string) bool {
	publicPaths := []string{
		"/v1/auth/login",
		"/v1/auth/register",
		"/v1/auth/check-identity",
		"/v1/auth/refresh",
		"/v1/public/",
		"/v1/captcha/",
		"/v1/oauth/providers",
		"/.well-known/",
		"/health",
		"/saml/",
	}

	for _, p := range publicPaths {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// errorResponse 返回错误响应
func (m *JWTMiddleware) errorResponse(code int, message string) (*http.Response, error) {
	return &http.Response{
		StatusCode: code,
		Header: http.Header{
			"Content-Type": []string{"application/json"},
		},
		Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{"code":%d,"message":"%s"}`, code, message))),
	}, nil
}

// jwkToRSAPublicKey 将 JWK 转换为 RSA 公钥
func jwkToRSAPublicKey(jwk *JWK) (*rsa.PublicKey, error) {
	// Base64URL 解码 n (modulus)
	nBytes, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return nil, fmt.Errorf("decode n: %w", err)
	}

	// Base64URL 解码 e (exponent)
	eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return nil, fmt.Errorf("decode e: %w", err)
	}

	// 构建 RSA 公钥
	pubKey := &rsa.PublicKey{
		N: new(big.Int).SetBytes(nBytes),
		E: int(new(big.Int).SetBytes(eBytes).Int64()),
	}

	return pubKey, nil
}
