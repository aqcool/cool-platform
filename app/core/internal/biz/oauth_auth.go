package biz

import (
	"context"

	"github.com/aqcool/cool-platform/pkg/event"
	"github.com/aqcool/cool-platform/app/core/internal/infra/oauth"
	"github.com/go-kratos/kratos/v2/log"
)

// OAuthAuthUsecase OAuth 授权业务逻辑
type OAuthAuthUsecase struct {
	clientRepo     OAuthClientRepo
	oauthServer    *oauth.OAuthServer
	eventPublisher event.Publisher
	log            *log.Helper
}

// NewOAuthAuthUsecase 创建 OAuth 授权业务逻辑
func NewOAuthAuthUsecase(
	clientRepo OAuthClientRepo,
	oauthServer *oauth.OAuthServer,
	eventPublisher event.Publisher,
	logger log.Logger,
) *OAuthAuthUsecase {
	return &OAuthAuthUsecase{
		clientRepo:     clientRepo,
		oauthServer:     oauthServer,
		eventPublisher:  eventPublisher,
		log:             log.NewHelper(logger),
	}
}

// AuthorizeRequest 授权请求
type AuthorizeRequest struct {
	ClientID            string
	RedirectURI         string
	ResponseType        string
	Scope               string
	State               string
	CodeChallenge       string
	CodeChallengeMethod string
	UserID              int64
	TenantID            int64
}

// AuthorizeResponse 授权响应
type AuthorizeResponse struct {
	Code  string
	State string
}

// Authorize 处理授权请求
func (uc *OAuthAuthUsecase) Authorize(ctx context.Context, req *AuthorizeRequest) (*AuthorizeResponse, error) {
	// 1. 验证客户端
	client, err := uc.clientRepo.FindByClientID(ctx, req.ClientID)
	if err != nil {
		return nil, oauth.NewOAuthErrorWithState(oauth.ErrInvalidClient, "client not found", req.State)
	}

	// 2. 验证客户端状态
	if client.Status != 1 {
		return nil, oauth.NewOAuthErrorWithState(oauth.ErrUnauthorizedClient, "client is disabled", req.State)
	}

	// 3. 验证 response_type
	if req.ResponseType != "code" {
		return nil, oauth.NewOAuthErrorWithState(oauth.ErrUnsupportedResponseType, "unsupported response_type", req.State)
	}

	// 4. 验证 redirect_uri
	if !ValidateRedirectURI(req.RedirectURI, client.RedirectUris) {
		return nil, oauth.NewOAuthErrorWithState(oauth.ErrInvalidRequest, "invalid redirect_uri", req.State)
	}

	// 5. 验证 scope
	scopes := oauth.ParseScopes(req.Scope)
	if len(scopes) == 0 {
		scopes = oauth.GetDefaultScopes()
	}

	// 过滤出客户端允许的 scope
	allowedScopes := oauth.FilterScopes(scopes, client.Scopes)
	if len(allowedScopes) == 0 {
		return nil, oauth.NewOAuthErrorWithState(oauth.ErrInvalidScope, "no valid scope", req.State)
	}

	// 6. 验证 PKCE
	if req.CodeChallenge != "" {
		if !oauth.IsValidCodeChallengeMethod(req.CodeChallengeMethod) {
			return nil, oauth.NewOAuthErrorWithState(oauth.ErrInvalidCodeChallenge, "invalid code_challenge_method", req.State)
		}
	}

	// 7. 生成授权码
	code, err := uc.oauthServer.GenerateAuthorizationCode(
		ctx,
		req.ClientID,
		req.UserID,
		req.TenantID,
		req.RedirectURI,
		allowedScopes,
		req.CodeChallenge,
		req.CodeChallengeMethod,
	)

	if err != nil {
		uc.log.Errorf("failed to generate authorization code: %v", err)
		return nil, err
	}

	return &AuthorizeResponse{
		Code:  code,
		State: req.State,
	}, nil
}

// TokenRequest Token 请求
type TokenRequest struct {
	GrantType    string
	Code         string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	CodeVerifier string
	RefreshToken string
	Scope        string
}

// TokenResponse Token 响应
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
	IDToken      string `json:"id_token,omitempty"`
}

// Token 处理 Token 请求
func (uc *OAuthAuthUsecase) Token(ctx context.Context, req *TokenRequest) (*TokenResponse, error) {
	switch req.GrantType {
	case "authorization_code":
		return uc.handleAuthorizationCodeGrant(ctx, req)
	case "refresh_token":
		return uc.handleRefreshTokenGrant(ctx, req)
	case "client_credentials":
		return uc.handleClientCredentialsGrant(ctx, req)
	default:
		return nil, oauth.NewOAuthError(oauth.ErrUnsupportedGrantType, "unsupported grant_type")
	}
}

// handleAuthorizationCodeGrant 处理授权码授权
func (uc *OAuthAuthUsecase) handleAuthorizationCodeGrant(ctx context.Context, req *TokenRequest) (*TokenResponse, error) {
	// 使用授权码换取 Token
	tokenPair, err := uc.oauthServer.ExchangeAuthorizationCode(
		ctx,
		req.Code,
		req.ClientID,
		req.ClientSecret,
		req.RedirectURI,
		req.CodeVerifier,
	)

	if err != nil {
		uc.log.Errorf("failed to exchange authorization code: %v", err)
		return nil, err
	}

	return &TokenResponse{
		AccessToken:  tokenPair.AccessToken,
		TokenType:    tokenPair.TokenType,
		ExpiresIn:    tokenPair.ExpiresIn,
		RefreshToken: tokenPair.RefreshToken,
		Scope:        tokenPair.Scope,
		IDToken:      tokenPair.IDToken,
	}, nil
}

// handleRefreshTokenGrant 处理刷新 Token 授权（使用轮换机制防止重放攻击）
func (uc *OAuthAuthUsecase) handleRefreshTokenGrant(ctx context.Context, req *TokenRequest) (*TokenResponse, error) {
	// 解析 scope
	scopes := oauth.ParseScopes(req.Scope)

	// 使用 refresh_token 刷新 Token（增强的轮换机制）
	// 检测重放攻击，自动撤销整个 Token 家族
	tokenPair, err := uc.oauthServer.RefreshTokenWithRotation(
		ctx,
		req.RefreshToken,
		req.ClientID,
		req.ClientSecret,
		scopes,
	)

	if err != nil {
		uc.log.Errorf("failed to refresh token: %v", err)
		return nil, err
	}

	// 发布 Token 刷新成功事件
	if uc.eventPublisher != nil {
		// 从新 token 解析用户信息
		claims, parseErr := uc.oauthServer.IntrospectToken(ctx, tokenPair.AccessToken)
		if parseErr == nil {
			evt := event.NewSessionEvent(event.EventTokenRefreshed, 0, claims.UserID, claims.TenantID).
				WithMetadata("client_id", req.ClientID).
				WithMetadata("scope", tokenPair.Scope)
			_ = uc.eventPublisher.PublishAsync(ctx, evt)
		}
	}

	return &TokenResponse{
		AccessToken:  tokenPair.AccessToken,
		TokenType:    tokenPair.TokenType,
		ExpiresIn:    tokenPair.ExpiresIn,
		RefreshToken: tokenPair.RefreshToken,
		Scope:        tokenPair.Scope,
		IDToken:      tokenPair.IDToken,
	}, nil
}

// handleClientCredentialsGrant 处理客户端凭证授权
func (uc *OAuthAuthUsecase) handleClientCredentialsGrant(ctx context.Context, req *TokenRequest) (*TokenResponse, error) {
	// 解析 scope
	scopes := oauth.ParseScopes(req.Scope)

	// 生成 client_credentials Token
	tokenPair, err := uc.oauthServer.GenerateClientCredentialsToken(
		ctx,
		req.ClientID,
		req.ClientSecret,
		scopes,
	)

	if err != nil {
		uc.log.Errorf("failed to generate client credentials token: %v", err)
		return nil, err
	}

	return &TokenResponse{
		AccessToken: tokenPair.AccessToken,
		TokenType:   tokenPair.TokenType,
		ExpiresIn:   tokenPair.ExpiresIn,
		Scope:       tokenPair.Scope,
		IDToken:     tokenPair.IDToken,
	}, nil
}

// IntrospectRequest Token 内省请求
type IntrospectRequest struct {
	Token         string
	TokenTypeHint string // access_token/refresh_token
}

// IntrospectResponse Token 内省响应 (RFC 7662)
type IntrospectResponse struct {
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

// Introspect Token 内省 (RFC 7662)
func (uc *OAuthAuthUsecase) Introspect(ctx context.Context, req *IntrospectRequest) (*IntrospectResponse, error) {
	response, err := uc.oauthServer.IntrospectToken(ctx, req.Token)
	if err != nil {
		return nil, err
	}

	return &IntrospectResponse{
		Active:     response.Active,
		Scope:      response.Scope,
		ClientID:   response.ClientID,
		TokenType:  response.TokenType,
		ExpiresAt:  response.ExpiresAt,
		IssuedAt:   response.IssuedAt,
		NotBefore:  response.NotBefore,
		Subject:    response.Subject,
		Issuer:     response.Issuer,
		JTI:        response.JTI,
		UserID:     response.UserID,
		TenantID:   response.TenantID,
		Access:     response.Access,
		ACR:        response.ACR,
		AuthTime:   response.AuthTime,
	}, nil
}

// RevokeRequest Token 吊销请求 (RFC 7009)
type RevokeRequest struct {
	Token         string
	TokenTypeHint string // access_token/refresh_token
}

// Revoke Token 吊销 (RFC 7009)
func (uc *OAuthAuthUsecase) Revoke(ctx context.Context, req *RevokeRequest) error {
	return uc.oauthServer.RevokeToken(ctx, req.Token)
}

