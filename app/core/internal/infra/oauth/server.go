package oauth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/google/uuid"
)

const (
	// 授权码有效期
	AuthorizationCodeLifetime = 10 * time.Minute

	// 默认 Token 有效期
	DefaultAccessTokenLifetime  = 2 * time.Hour
	DefaultRefreshTokenLifetime = 7 * 24 * time.Hour

	// 默认 Refresh Token 空闲过期时间（必须在指定时间内使用）
	DefaultRefreshIdleLifetime = 24 * time.Hour
)

// ErrOIDCNotImplemented OIDC 未实现错误
var ErrOIDCNotImplemented = errors.New("OIDC not implemented")

// OAuthClient OAuth 客户端信息
type OAuthClient struct {
	ID                   int64
	TenantID             int64
	ClientID             string
	ClientSecret         string
	Name                 string
	RedirectURIs         []string
	GrantTypes           []string
	Scopes               []string
	IsConfidential       bool
	TokenLifetime        int // 秒
	RefreshTokenLifetime int // 秒
	Status               int
}

// AuthorizationCode 授权码
type AuthorizationCode struct {
	Code                string
	ClientID            string
	UserID              int64
	TenantID            int64
	RedirectURI         string
	Scopes              []string
	CodeChallenge       string // PKCE
	CodeChallengeMethod string
	ExpiresAt           time.Time
	CreatedAt           time.Time
}

// TokenPair OAuth Token 对
type TokenPair struct {
	AccessToken  string
	RefreshToken string
	TokenType    string
	ExpiresIn    int64
	Scope        string
	IDToken      string // OIDC ID Token (可选)
}

// IntrospectionResponse Token 内省响应 (RFC 7662)
type IntrospectionResponse struct {
	Active     bool   `json:"active"`
	Scope      string `json:"scope,omitempty"`
	ClientID   string `json:"client_id,omitempty"`
	Username   string `json:"username,omitempty"`
	TokenType  string `json:"token_type,omitempty"`
	ExpiresAt  int64  `json:"exp,omitempty"`
	IssuedAt   int64  `json:"iat,omitempty"`
	NotBefore  int64  `json:"nbf,omitempty"`
	Subject    string `json:"sub,omitempty"`
	Audience   string `json:"aud,omitempty"`
	Issuer     string `json:"iss,omitempty"`
	JTI        string `json:"jti,omitempty"`
	UserID     int64  `json:"uid,omitempty"`
	TenantID   int64  `json:"tid,omitempty"`
	Access     string `json:"access,omitempty"`
	ACR        string `json:"acr,omitempty"`
	AuthTime   int64  `json:"auth_time,omitempty"`
}

// OAuthClientRepo OAuth 客户端仓库接口
type OAuthClientRepo interface {
	FindByClientID(ctx context.Context, clientID string) (*OAuthClient, error)
	FindByID(ctx context.Context, id int64) (*OAuthClient, error)
	ValidateClient(ctx context.Context, clientID, clientSecret string) (*OAuthClient, error)
}

// AuthorizationCodeStore 授权码存储接口
type AuthorizationCodeStore interface {
	Create(ctx context.Context, code *AuthorizationCode) error
	FindByCode(ctx context.Context, code string) (*AuthorizationCode, error)
	Delete(ctx context.Context, code string) error
}

// Logger 日志接口
type Logger interface {
	Infof(format string, args ...interface{})
	Warnf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
}

// OAuthServer OAuth 授权服务器
type OAuthServer struct {
	clientRepo OAuthClientRepo
	codeStore  AuthorizationCodeStore
	jwtManager *auth.JWTManager
	blacklist  *auth.Blacklist
	tokenRepo  OAuthTokenRepository // Token 持久化仓库
	issuer     string
	log        Logger
}

// NewOAuthServer 创建 OAuth 授权服务器
func NewOAuthServer(
	clientRepo OAuthClientRepo,
	codeStore AuthorizationCodeStore,
	jwtManager *auth.JWTManager,
	blacklist *auth.Blacklist,
	tokenRepo OAuthTokenRepository,
	issuer string,
	logger Logger,
) *OAuthServer {
	return &OAuthServer{
		clientRepo: clientRepo,
		codeStore:  codeStore,
		jwtManager: jwtManager,
		blacklist:  blacklist,
		tokenRepo:  tokenRepo,
		issuer:     issuer,
		log:        logger,
	}
}

// GenerateAuthorizationCode 生成授权码
func (s *OAuthServer) GenerateAuthorizationCode(
	ctx context.Context,
	clientID string,
	userID, tenantID int64,
	redirectURI string,
	scopes []string,
	codeChallenge, codeChallengeMethod string,
) (string, error) {
	// 验证客户端
	client, err := s.clientRepo.FindByClientID(ctx, clientID)
	if err != nil {
		return "", NewOAuthError(ErrInvalidClient, "client not found")
	}

	// 验证回调地址
	if !isValidRedirectURI(redirectURI, client.RedirectURIs) {
		return "", NewOAuthError(ErrInvalidRequest, "invalid redirect_uri")
	}

	// 检查是否请求了 OIDC scope
	if IsOIDCRequest(scopes) {
		return "", NewOAuthError(ErrUnsupportedResponseType, "OIDC not implemented")
	}

	// 生成授权码
	code := generateRandomString(32)

	// 创建授权码记录
	authCode := &AuthorizationCode{
		Code:                code,
		ClientID:            clientID,
		UserID:              userID,
		TenantID:            tenantID,
		RedirectURI:         redirectURI,
		Scopes:              scopes,
		CodeChallenge:       codeChallenge,
		CodeChallengeMethod: codeChallengeMethod,
		ExpiresAt:           time.Now().Add(AuthorizationCodeLifetime),
		CreatedAt:           time.Now(),
	}

	// 存储授权码
	if err := s.codeStore.Create(ctx, authCode); err != nil {
		return "", NewOAuthError(ErrServerError, "failed to store authorization code")
	}

	return code, nil
}

// ExchangeAuthorizationCode 用授权码换取 Token
func (s *OAuthServer) ExchangeAuthorizationCode(
	ctx context.Context,
	code, clientID, clientSecret, redirectURI, codeVerifier string,
) (*TokenPair, error) {
	// 验证客户端
	client, err := s.clientRepo.ValidateClient(ctx, clientID, clientSecret)
	if err != nil {
		return nil, NewOAuthError(ErrInvalidClient, "client authentication failed")
	}

	// 获取授权码
	authCode, err := s.codeStore.FindByCode(ctx, code)
	if err != nil {
		return nil, NewOAuthError(ErrInvalidGrant, "invalid authorization code")
	}

	// 检查授权码是否过期
	if time.Now().After(authCode.ExpiresAt) {
		_ = s.codeStore.Delete(ctx, code)
		return nil, NewOAuthError(ErrInvalidGrant, "authorization code expired")
	}

	// 验证 client_id 匹配
	if authCode.ClientID != clientID {
		return nil, NewOAuthError(ErrInvalidGrant, "client_id mismatch")
	}

	// 验证 redirect_uri 匹配
	if authCode.RedirectURI != redirectURI {
		return nil, NewOAuthError(ErrInvalidGrant, "redirect_uri mismatch")
	}

	// PKCE 验证
	if authCode.CodeChallenge != "" {
		if codeVerifier == "" {
			return nil, NewOAuthError(ErrMissingCodeVerifier, "code_verifier is required")
		}
		if err := VerifyCodeVerifier(authCode.CodeChallenge, codeVerifier, authCode.CodeChallengeMethod); err != nil {
			return nil, err
		}
	}

	// 删除已使用的授权码（防重放）
	_ = s.codeStore.Delete(ctx, code)

	// 生成 Token
	return s.GenerateTokenPair(ctx, client, authCode.UserID, authCode.TenantID, authCode.Scopes)
}

// GenerateTokenPair 生成 Token 对
func (s *OAuthServer) GenerateTokenPair(
	ctx context.Context,
	client *OAuthClient,
	userID, tenantID int64,
	scopes []string,
) (*TokenPair, error) {
	// 检查是否请求了 OIDC scope
	if IsOIDCRequest(scopes) {
		return nil, NewOAuthError(ErrUnsupportedResponseType, "OIDC not implemented")
	}

	// 确定 Token 有效期
	accessExpire := time.Duration(client.TokenLifetime) * time.Second
	if accessExpire == 0 {
		accessExpire = DefaultAccessTokenLifetime
	}

	refreshExpire := time.Duration(client.RefreshTokenLifetime) * time.Second
	if refreshExpire == 0 {
		refreshExpire = DefaultRefreshTokenLifetime
	}

	// 使用 OAuth 扩展方法生成 Token，传入客户端配置的有效期
	scope := JoinScopes(scopes)
	tokenPair, err := s.jwtManager.GenerateTokenPairWithOAuth(userID, tenantID, "user", scope, client.ClientID, accessExpire, refreshExpire)
	if err != nil {
		return nil, NewOAuthError(ErrServerError, "failed to generate token")
	}

	// 持久化 Token 到数据库
	if s.tokenRepo != nil {
		now := time.Now()
		refreshJTI := tokenPair.RefreshJTI
		oauthToken := &OAuthToken{
			TenantID:        tenantID,
			ClientID:       client.ClientID,
			UserID:         &userID,
			AccessTokenJTI:  tokenPair.AccessJTI,
			RefreshTokenJTI: &refreshJTI,
			TokenType:      "Bearer",
			Scope:          scope,
			AccessExpiresAt: now.Add(accessExpire),
			RefreshExpiresAt: func() *time.Time { t := now.Add(refreshExpire); return &t }(),
			Status:         "active",
			CreatedAt:      now,
			UpdatedAt:       now,
		}
		if err := s.tokenRepo.Create(ctx, oauthToken); err != nil {
			s.log.Warnf("failed to persist oauth token: %v", err)
			// 不中断流程，token 仍然有效，只是缺少持久化记录
		}
	}

	// 构建 OAuth Token 对
	oauthTokenPair := &TokenPair{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(accessExpire.Seconds()),
		Scope:        scope,
	}

	return oauthTokenPair, nil
}

// IntrospectToken Token 内省 (RFC 7662)
func (s *OAuthServer) IntrospectToken(ctx context.Context, token string) (*IntrospectionResponse, error) {
	// 解析 Token
	claims, err := s.jwtManager.ParseToken(token)
	if err != nil {
		return &IntrospectionResponse{Active: false}, nil
	}

	// 检查黑名单
	if s.blacklist != nil {
		isBlacklisted, err := s.blacklist.Exists(ctx, claims.JTI)
		if err == nil && isBlacklisted {
			return &IntrospectionResponse{Active: false}, nil
		}
	}

	// 构建响应
	response := &IntrospectionResponse{
		Active:    true,
		Scope:     claims.Scope,
		ClientID:  claims.ClientID,
		TokenType: "Bearer",
		ExpiresAt: claims.ExpiresAt.Unix(),
		IssuedAt:  claims.IssuedAt.Unix(),
		Subject:   strconv.FormatInt(claims.UserID, 10),
		Issuer:    s.issuer,
		JTI:       claims.JTI,
		UserID:    claims.UserID,
		TenantID:  claims.TenantID,
		Access:    string(claims.Access),
	}

	// 如果是 access token，添加认证方式信息
	if claims.Type == auth.TokenTypeAccess {
		response.ACR = "urn:ietf:params:acrf:rba" // 基于风险的身份认证
	}

	return response, nil
}

// RevokeToken 吊销 Token
func (s *OAuthServer) RevokeToken(ctx context.Context, token string) error {
	// 解析 Token
	claims, err := s.jwtManager.ParseToken(token)
	if err != nil {
		// Token 无效，视为已吊销
		return nil
	}

	// 添加到黑名单
	if s.blacklist != nil {
		if err := s.blacklist.Add(ctx, claims.JTI, claims.ExpiresAt.Time); err != nil {
			return NewOAuthError(ErrServerError, "failed to revoke token")
		}
	}

	return nil
}

// ValidateAccessToken 验证访问令牌
func (s *OAuthServer) ValidateAccessToken(ctx context.Context, token string) (*auth.Auth, error) {
	// 解析 Token
	claims, err := s.jwtManager.ParseToken(token)
	if err != nil {
		return nil, NewOAuthError(ErrInvalidGrant, "invalid access token")
	}

	// 检查黑名单
	if s.blacklist != nil {
		isBlacklisted, err := s.blacklist.Exists(ctx, claims.JTI)
		if err == nil && isBlacklisted {
			return nil, NewOAuthError(ErrInvalidGrant, "token has been revoked")
		}
	}

	// 转换为 Auth 结构
	return &auth.Auth{
		UserID:   claims.UserID,
		TenantID: claims.TenantID,
		Access:   claims.Access,
		JTI:      claims.JTI,
		Type:     claims.Type,
		Scope:    claims.Scope,
		ClientID: claims.ClientID,
	}, nil
}

// RefreshToken 使用 refresh_token 刷新 access_token
func (s *OAuthServer) RefreshToken(
	ctx context.Context,
	refreshToken string,
	clientID, clientSecret string,
	scopes []string,
) (*TokenPair, error) {
	// 1. 验证客户端
	client, err := s.clientRepo.ValidateClient(ctx, clientID, clientSecret)
	if err != nil {
		return nil, NewOAuthError(ErrInvalidClient, "client authentication failed")
	}

	// 2. 解析 refresh_token
	claims, err := s.jwtManager.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, NewOAuthError(ErrInvalidGrant, "invalid refresh token")
	}

	// 3. 检查黑名单
	if s.blacklist != nil {
		isBlacklisted, err := s.blacklist.Exists(ctx, claims.JTI)
		if err == nil && isBlacklisted {
			return nil, NewOAuthError(ErrInvalidGrant, "refresh token has been revoked")
		}
	}

	// 4. 验证 token 类型
	if claims.Type != auth.TokenTypeRefresh {
		return nil, NewOAuthError(ErrInvalidGrant, "not a refresh token")
	}

	// 5. 双重过期检测：检查数据库中存储的 token 记录
	if s.tokenRepo != nil {
		stored, err := s.tokenRepo.GetByRefreshJTI(ctx, claims.JTI)
		if err == nil && stored != nil {
			now := time.Now()

			// 绝对过期检查
			if stored.RefreshExpiresAt != nil && stored.RefreshExpiresAt.Before(now) {
				return nil, NewOAuthError(ErrInvalidGrant, "refresh token has expired")
			}

			// 空闲过期检查
			if stored.RefreshIdleExpiresAt != nil && stored.RefreshIdleExpiresAt.Before(now) {
				return nil, NewOAuthError(ErrInvalidGrant, "refresh token has been idle too long")
			}

			// 更新空闲过期时间和最后使用时间
			idleLifetime := DefaultRefreshIdleLifetime
			if stored.RefreshIdleExpiresAt != nil && stored.LastUsedAt != nil {
				// 根据存储的时间间隔计算空闲生命周期
				idleLifetime = stored.RefreshIdleExpiresAt.Sub(*stored.LastUsedAt)
			}
			idleExpiry := now.Add(idleLifetime)
			stored.RefreshIdleExpiresAt = &idleExpiry
			stored.LastUsedAt = &now
		}
	}

	// 检查是否请求了 OIDC scope
	if IsOIDCRequest(scopes) {
		return nil, NewOAuthError(ErrUnsupportedResponseType, "OIDC not implemented")
	}

	// 6. 生成新的 Token 对
	accessExpire := time.Duration(client.TokenLifetime) * time.Second
	if accessExpire == 0 {
		accessExpire = DefaultAccessTokenLifetime
	}

	scope := JoinScopes(scopes)
	refreshExpire := time.Duration(client.RefreshTokenLifetime) * time.Second
	if refreshExpire == 0 {
		refreshExpire = DefaultRefreshTokenLifetime
	}
	tokenPair, err := s.jwtManager.GenerateTokenPairWithOAuth(claims.UserID, claims.TenantID, claims.Access, scope, client.ClientID, accessExpire, refreshExpire)
	if err != nil {
		return nil, NewOAuthError(ErrServerError, "failed to generate token")
	}

	// 7. 将旧的 refresh_token 加入黑名单（Token 轮换）
	if s.blacklist != nil {
		_ = s.blacklist.Add(ctx, claims.JTI, claims.ExpiresAt.Time)
	}

	// 8. 构建 OAuth Token 对
	oauthTokenPair := &TokenPair{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(accessExpire.Seconds()),
		Scope:        scope,
	}

	return oauthTokenPair, nil
}

// GenerateClientCredentialsToken 生成 client_credentials 授权的 Token
func (s *OAuthServer) GenerateClientCredentialsToken(
	ctx context.Context,
	clientID, clientSecret string,
	scopes []string,
) (*TokenPair, error) {
	// 1. 验证客户端
	client, err := s.clientRepo.ValidateClient(ctx, clientID, clientSecret)
	if err != nil {
		return nil, NewOAuthError(ErrInvalidClient, "client authentication failed")
	}

	// 2. 验证客户端是否支持 client_credentials 授权类型
	if !containsGrantType(client.GrantTypes, "client_credentials") {
		return nil, NewOAuthError(ErrUnauthorizedClient, "client not authorized for client_credentials grant")
	}

	// 3. 验证 scope
	allowedScopes := FilterScopes(scopes, client.Scopes)
	if len(allowedScopes) == 0 {
		return nil, NewOAuthError(ErrInvalidScope, "no valid scope")
	}

	// 检查是否请求了 OIDC scope
	if IsOIDCRequest(allowedScopes) {
		return nil, NewOAuthError(ErrUnsupportedResponseType, "OIDC not implemented")
	}

	// 4. 生成 Access Token（无 Refresh Token）
	accessExpire := time.Duration(client.TokenLifetime) * time.Second
	if accessExpire == 0 {
		accessExpire = DefaultAccessTokenLifetime
	}

	// 使用客户端凭证专用方法生成 Token
	scope := JoinScopes(allowedScopes)
	tokenPair, err := s.jwtManager.GenerateClientToken(client.ClientID, client.TenantID, scope)
	if err != nil {
		return nil, NewOAuthError(ErrServerError, "failed to generate token")
	}

	// 5. 构建 OAuth Token 对（无 Refresh Token）
	oauthTokenPair := &TokenPair{
		AccessToken: tokenPair.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(accessExpire.Seconds()),
		Scope:       scope,
	}

	return oauthTokenPair, nil
}

// containsGrantType 检查是否支持指定授权类型
func containsGrantType(grantTypes []string, target string) bool {
	for _, gt := range grantTypes {
		if gt == target {
			return true
		}
	}
	return false
}

// generateRandomString 生成随机字符串
func generateRandomString(length int) string {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		// 回退到 UUID
		return uuid.NewString()
	}
	return hex.EncodeToString(bytes)
}

// isValidRedirectURI 验证回调地址是否在白名单中
func isValidRedirectURI(redirectURI string, allowedURIs []string) bool {
	for _, uri := range allowedURIs {
		if uri == redirectURI {
			return true
		}
	}
	return false
}
