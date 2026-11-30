package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"math/big"
	"strconv"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/data"
	pkgkey "github.com/aqcool/cool-platform/app/core/internal/infra/key"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/golang-jwt/jwt/v5"
)

// AccountInfo 账号信息
type AccountInfo struct {
	UserID         int64
	TenantID       int64
	Username       string
	RealName       string
	Email          string
	EmailVerified  bool
	Mobile         string
	MobileVerified bool
	Avatar         string
	Gender         int
}

// AccountInfoRepo 账号信息仓库接口
type AccountInfoRepo interface {
	FindByID(ctx context.Context, id int64) (*AccountInfo, error)
}

// OIDCService OIDC HTTP 服务（使用数据库密钥）
type OIDCService struct {
	keyManager  *pkgkey.KeyManager
	jwtManager  *auth.JWTManager
	accountRepo AccountInfoRepo
	issuer      string
	logger      *log.Helper
}

// NewOIDCService 创建 OIDC 服务
func NewOIDCService(
	keyManager *pkgkey.KeyManager,
	jwtManager *auth.JWTManager,
	accountRepo AccountInfoRepo,
	authConf *data.AuthConfig,
	logger log.Logger,
) *OIDCService {
	return &OIDCService{
		keyManager:  keyManager,
		jwtManager:  jwtManager,
		accountRepo: accountRepo,
		issuer:      authConf.OidcIssuer,
		logger:      log.NewHelper(logger),
	}
}

// DiscoveryHandler 处理 Discovery 请求
func (s *OIDCService) DiscoveryHandler(ctx http.Context) error {
	if s.issuer == "" {
		return ctx.JSON(500, map[string]string{"error": "issuer not configured"})
	}

	discovery := map[string]interface{}{
		"issuer":                                s.issuer,
		"authorization_endpoint":                s.issuer + "/v1/oauth/authorize",
		"token_endpoint":                        s.issuer + "/v1/oauth/token",
		"userinfo_endpoint":                     s.issuer + "/oauth/userinfo",
		"jwks_uri":                              s.issuer + "/.well-known/jwks.json",
		"response_types_supported":              []string{"code", "token", "id_token"},
		"subject_types_supported":               []string{"public"},
		"id_token_signing_alg_values_supported": []string{"RS256"},
		"scopes_supported":                      []string{"openid", "profile", "email", "phone"},
		"token_endpoint_auth_methods_supported": []string{"client_secret_basic", "client_secret_post"},
		"claims_supported":                      []string{"sub", "iss", "aud", "exp", "iat", "name", "email", "preferred_username"},
	}

	return ctx.JSON(200, discovery)
}

// JWKSHandler 处理 JWKS 请求（使用数据库密钥）
func (s *OIDCService) JWKSHandler(ctx http.Context) error {
	jwks, err := s.keyManager.GetJWKS(ctx.Request().Context(), 0, pkgkey.KeyTypeJWT)
	if err != nil {
		s.logger.Warnf("Failed to get JWKS: %v", err)
		return ctx.JSON(500, map[string]string{"error": "failed to get JWKS"})
	}

	ctx.Response().Header().Set("Content-Type", "application/json")
	ctx.Response().Header().Set("Cache-Control", "public, max-age=3600")
	ctx.Response().Header().Set("Access-Control-Allow-Origin", "*")

	return ctx.JSON(200, jwks)
}

// UserInfoHandler 处理 UserInfo 请求
func (s *OIDCService) UserInfoHandler(ctx http.Context) error {
	authHeader := ctx.Request().Header.Get("Authorization")
	if authHeader == "" {
		return ctx.JSON(401, map[string]string{"error": "missing authorization header"})
	}

	tokenString := ""
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		tokenString = authHeader[7:]
	}
	if tokenString == "" {
		return ctx.JSON(401, map[string]string{"error": "invalid authorization header"})
	}

	claims, err := s.jwtManager.ParseAccessToken(tokenString)
	if err != nil {
		return ctx.JSON(401, map[string]string{"error": "invalid token"})
	}

	account, err := s.accountRepo.FindByID(ctx.Request().Context(), claims.UserID)
	if err != nil {
		return ctx.JSON(500, map[string]string{"error": "failed to get user info"})
	}

	userInfo := map[string]interface{}{
		"sub":                strconv.FormatInt(account.UserID, 10),
		"name":               account.RealName,
		"preferred_username": account.Username,
	}

	if account.Email != "" {
		userInfo["email"] = account.Email
		userInfo["email_verified"] = account.EmailVerified
	}

	if account.Mobile != "" {
		userInfo["phone_number"] = account.Mobile
		userInfo["phone_number_verified"] = account.MobileVerified
	}

	if account.Avatar != "" {
		userInfo["picture"] = account.Avatar
	}

	return ctx.JSON(200, userInfo)
}

// GenerateIDToken 生成 ID Token（使用数据库密钥）
func (s *OIDCService) GenerateIDToken(
	ctx context.Context,
	tenantID int64,
	clientID string,
	userID int64,
	scopes []string,
	nonce string,
	authTime time.Time,
) (string, string, error) {
	key, err := s.keyManager.GetOrCreateActiveKey(ctx, tenantID, pkgkey.KeyTypeOIDC)
	if err != nil {
		return "", "", fmt.Errorf("failed to get signing key: %w", err)
	}

	rsaKey, ok := key.PrivateKey.(*rsa.PrivateKey)
	if !ok {
		return "", "", fmt.Errorf("signing key is not RSA")
	}

	account, err := s.accountRepo.FindByID(ctx, userID)
	if err != nil {
		return "", "", fmt.Errorf("failed to get user info: %w", err)
	}

	now := time.Now()
	expiresAt := now.Add(1 * time.Hour)

	claims := IDTokenClaims{
		TenantID:           strconv.FormatInt(tenantID, 10),
		AuthTime:          authTime.Unix(),
		Nonce:             nonce,
		PreferredUsername: account.Username,
		Name:              account.RealName,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        fmt.Sprintf("%d", now.UnixNano()),
			Issuer:    s.issuer,
			Subject:   strconv.FormatInt(userID, 10),
			Audience:  []string{clientID},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	if containsScope(scopes, "profile") {
		claims.Picture = account.Avatar
	}
	if containsScope(scopes, "email") {
		claims.Email = account.Email
		claims.EmailVerified = account.EmailVerified
	}
	if containsScope(scopes, "phone") {
		claims.PhoneNumber = account.Mobile
		claims.PhoneNumberVerified = account.MobileVerified
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = key.KeyID

	tokenString, err := token.SignedString(rsaKey)
	if err != nil {
		return "", "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, key.KeyID, nil
}

// IDTokenClaims ID Token Claims
type IDTokenClaims struct {
	TenantID            string `json:"tid,omitempty"`
	Name                string `json:"name,omitempty"`
	PreferredUsername   string `json:"preferred_username,omitempty"`
	Picture             string `json:"picture,omitempty"`
	Email               string `json:"email,omitempty"`
	EmailVerified       bool   `json:"email_verified,omitempty"`
	PhoneNumber         string `json:"phone_number,omitempty"`
	PhoneNumberVerified bool   `json:"phone_number_verified,omitempty"`
	AuthTime            int64  `json:"auth_time,omitempty"`
	Nonce               string `json:"nonce,omitempty"`
	jwt.RegisteredClaims
}

func containsScope(scopes []string, target string) bool {
	for _, scope := range scopes {
		if scope == target {
			return true
		}
	}
	return false
}

// EndSessionHandler 处理 RP-Initiated Logout 请求
func (s *OIDCService) EndSessionHandler(ctx http.Context) error {
	// 1. 获取参数
	idTokenHint := ctx.Query().Get("id_token_hint")
	postLogoutRedirectURI := ctx.Query().Get("post_logout_redirect_uri")
	state := ctx.Query().Get("state")

	// 2. 如果提供了 id_token_hint，验证并获取用户信息
	var userID int64
	if idTokenHint != "" {
		// 解析 ID Token（不验证签名，只获取 claims）
		parser := jwt.NewParser(jwt.WithoutClaimsValidation())
		claims := &IDTokenClaims{}
		_, _, err := parser.ParseUnverified(idTokenHint, claims)
		if err == nil {
			// 从 subject 获取用户 ID
			if uid, err := strconv.ParseInt(claims.Subject, 10, 64); err == nil {
				userID = uid
			}
		}
	}

	// 3. 如果用户已登录且能获取到 session，撤销相关会话
	// (实际实现中应该从 session 管理器中获取并撤销)

	// 4. 清理本地会话 cookie
	// (Kratos HTTP 框架会在登出时清理)

	// 5. 如果提供了 post_logout_redirect_uri，执行重定向
	if postLogoutRedirectURI != "" {
		redirectURL := postLogoutRedirectURI
		if state != "" {
			redirectURL = redirectURL + "?state=" + state
		}
		ctx.Response().Header().Set("Location", redirectURL)
		ctx.Response().Header().Set("Cache-Control", "no-store")
		return ctx.JSON(302, map[string]string{"message": "redirecting"})
	}

	// 6. 否则返回成功响应
	return ctx.JSON(200, map[string]string{
		"status":  "logged_out",
		"user_id": strconv.FormatInt(userID, 10),
	})
}

// DeviceAuthorizationHandler 处理设备授权请求 (RFC 8628)
func (s *OIDCService) DeviceAuthorizationHandler(ctx http.Context) error {
	clientID := ctx.Request().FormValue("client_id")
	_ = ctx.Request().FormValue("scope") // scope 暂未使用

	if clientID == "" {
		return ctx.JSON(400, map[string]string{"error": "invalid_request", "error_description": "client_id is required"})
	}

	// 生成 device_code 和 user_code
	deviceCode := generateDeviceCode()
	userCode := generateUserCode() // 8位字母数字组合

	// 构建 verification_uri
	verificationURI := s.issuer + "/device"

	// 响应 (RFC 8628 Section 3.2)
	response := map[string]interface{}{
		"device_code":                deviceCode,
		"user_code":                  userCode,
		"verification_uri":           verificationURI,
		"verification_uri_complete":  verificationURI + "?user_code=" + userCode,
		"expires_in":                 300,           // 5分钟
		"interval":                   5,             // 轮询间隔5秒
	}

	// 实际实现中应该存储到数据库，这里先返回响应
	// TODO: 存储到 oauth_authorization_codes 或新表 device_authorizations

	return ctx.JSON(200, response)
}

// generateDeviceCode 生成设备码
func generateDeviceCode() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return fmt.Sprintf("%x", bytes)
}

// generateUserCode 生成用户码 (8位大写字母数字)
func generateUserCode() string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567" // Base32字符集
	result := make([]byte, 8)
	for i := range result {
		idx, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		result[i] = chars[idx.Int64()]
	}
	// 格式化为 XXXX-XXXX
	return string(result[:4]) + "-" + string(result[4:])
}