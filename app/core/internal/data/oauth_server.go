package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/conf"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	oauthtoken "github.com/aqcool/cool-platform/app/core/internal/data/ent/oauthtoken"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/aqcool/cool-platform/app/core/internal/infra/oauth"
	"golang.org/x/crypto/bcrypt"

	"github.com/go-kratos/kratos/v2/log"
)

// oauthClientRepoAdapter adapts biz.OAuthClientRepo to oauth.OAuthClientRepo
type oauthClientRepoAdapter struct {
	repo biz.OAuthClientRepo
}

// NewOAuthClientRepoAdapter creates a new adapter
func NewOAuthClientRepoAdapter(repo biz.OAuthClientRepo) oauth.OAuthClientRepo {
	return &oauthClientRepoAdapter{repo: repo}
}

// FindByClientID implements oauth.OAuthClientRepo
func (a *oauthClientRepoAdapter) FindByClientID(ctx context.Context, clientID string) (*oauth.OAuthClient, error) {
	client, err := a.repo.FindByClientID(ctx, clientID)
	if err != nil {
		return nil, err
	}
	return convertEntClientToOAuth(client), nil
}

// FindByID implements oauth.OAuthClientRepo
func (a *oauthClientRepoAdapter) FindByID(ctx context.Context, id int64) (*oauth.OAuthClient, error) {
	client, err := a.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return convertEntClientToOAuth(client), nil
}

// ValidateClient implements oauth.OAuthClientRepo
func (a *oauthClientRepoAdapter) ValidateClient(ctx context.Context, clientID, clientSecret string) (*oauth.OAuthClient, error) {
	client, err := a.repo.FindByClientID(ctx, clientID)
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(client.ClientSecret), []byte(clientSecret)); err != nil {
		return nil, oauth.ErrInvalidClientError
	}

	if client.Status != 1 {
		return nil, oauth.ErrInvalidClientError
	}

	return convertEntClientToOAuth(client), nil
}

// convertEntClientToOAuth converts ent.OAuthClient to oauth.OAuthClient
func convertEntClientToOAuth(client *ent.OAuthClient) *oauth.OAuthClient {
	return &oauth.OAuthClient{
		ID:                   client.ID,
		TenantID:             client.TenantID,
		ClientID:             client.ClientID,
		ClientSecret:         client.ClientSecret,
		Name:                 client.Name,
		RedirectURIs:         client.RedirectUris,
		GrantTypes:           client.GrantTypes,
		Scopes:               client.Scopes,
		IsConfidential:       client.IsConfidential,
		TokenLifetime:        client.TokenLifetime,
		RefreshTokenLifetime: client.RefreshTokenLifetime,
		Status:               client.Status,
	}
}

// loggerAdapter adapts log.Logger to oauth.Logger
type loggerAdapter struct {
	log *log.Helper
}

// NewLoggerAdapter creates a new logger adapter
func NewLoggerAdapter(logger log.Logger) oauth.Logger {
	return &loggerAdapter{log: log.NewHelper(logger)}
}

func (a *loggerAdapter) Infof(format string, args ...interface{})  { a.log.Infof(format, args...) }
func (a *loggerAdapter) Warnf(format string, args ...interface{})  { a.log.Warnf(format, args...) }
func (a *loggerAdapter) Errorf(format string, args ...interface{}) { a.log.Errorf(format, args...) }

// oauthTokenRepoAdapter implements oauth.OAuthTokenRepository
type oauthTokenRepoAdapter struct {
	db  *ent.Client
	log *log.Helper
}

// NewOAuthTokenRepoAdapter creates a new OAuth token repository adapter
func NewOAuthTokenRepoAdapter(data *Data, logger log.Logger) oauth.OAuthTokenRepository {
	return &oauthTokenRepoAdapter{
		db:  data.db,
		log: log.NewHelper(logger),
	}
}

// Create persists an OAuth token record
func (a *oauthTokenRepoAdapter) Create(ctx context.Context, token *oauth.OAuthToken) error {
	builder := a.db.OAuthToken.Create()
	builder.SetTenantID(token.TenantID).
		SetClientID(token.ClientID).
		SetAccessTokenJti(token.AccessTokenJTI).
		SetTokenType(token.TokenType).
		SetScope(token.Scope).
		SetAccessExpiresAt(token.AccessExpiresAt).
		SetStatus(token.Status).
		SetNillableUserID(token.UserID).
		SetNillableRefreshTokenJti(token.RefreshTokenJTI).
		SetNillableRefreshExpiresAt(token.RefreshExpiresAt).
		SetNillableRefreshIdleExpiresAt(token.RefreshIdleExpiresAt).
		SetNillableLastUsedAt(token.LastUsedAt)

	if token.Audience != nil {
		builder.SetAudience(token.Audience)
	}
	if token.AuthMethods != nil {
		builder.SetAuthMethods(token.AuthMethods)
	}

	_, err := builder.Save(ctx)
	return err
}

// GetByAccessJTI finds a token by access token JTI
func (a *oauthTokenRepoAdapter) GetByAccessJTI(ctx context.Context, jti string) (*oauth.OAuthToken, error) {
	token, err := a.db.OAuthToken.Query().
		Where(oauthtoken.AccessTokenJti(jti)).
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return convertEntOAuthToken(token), nil
}

// GetByRefreshJTI finds a token by refresh token JTI
func (a *oauthTokenRepoAdapter) GetByRefreshJTI(ctx context.Context, jti string) (*oauth.OAuthToken, error) {
	token, err := a.db.OAuthToken.Query().
		Where(oauthtoken.RefreshTokenJti(jti)).
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return convertEntOAuthToken(token), nil
}

// Revoke revokes a token by JTI
func (a *oauthTokenRepoAdapter) Revoke(ctx context.Context, jti string, reason string) error {
	now := time.Now()
	return a.db.OAuthToken.Update().
		Where(oauthtoken.Or(
			oauthtoken.AccessTokenJti(jti),
			oauthtoken.RefreshTokenJti(jti),
		)).
		SetStatus("revoked").
		SetRevokedAt(now).
		SetRevokeReason(reason).
		Exec(ctx)
}

// RevokeByFamily revokes all active tokens for a user+client pair
func (a *oauthTokenRepoAdapter) RevokeByFamily(ctx context.Context, userID int64, clientID string, reason string) error {
	now := time.Now()
	return a.db.OAuthToken.Update().
		Where(
			oauthtoken.UserID(userID),
			oauthtoken.ClientID(clientID),
			oauthtoken.StatusEQ("active"),
		).
		SetStatus("revoked").
		SetRevokedAt(now).
		SetRevokeReason(reason).
		Exec(ctx)
}

// UpdateRotation updates rotation info between old and new refresh tokens
func (a *oauthTokenRepoAdapter) UpdateRotation(ctx context.Context, oldRefreshJTI, newRefreshJTI string) error {
	return a.db.OAuthToken.Update().
		Where(oauthtoken.RefreshTokenJti(oldRefreshJTI)).
		SetPreviousRefreshTokenJti(oldRefreshJTI).
		SetRefreshTokenJti(newRefreshJTI).
		Exec(ctx)
}

// DeleteExpired removes expired token records
func (a *oauthTokenRepoAdapter) DeleteExpired(ctx context.Context) (int, error) {
	return a.db.OAuthToken.Delete().
		Where(
			oauthtoken.Or(
				oauthtoken.StatusEQ("expired"),
				oauthtoken.AccessExpiresAtLT(time.Now()),
			),
		).
		Exec(ctx)
}

// convertEntOAuthToken converts ent.OAuthToken to oauth.OAuthToken
func convertEntOAuthToken(token *ent.OAuthToken) *oauth.OAuthToken {
	return &oauth.OAuthToken{
		ID:                 token.ID,
		TenantID:           token.TenantID,
		ClientID:           token.ClientID,
		UserID:             token.UserID,
		AccessTokenJTI:      token.AccessTokenJti,
		AccessTokenHash:     token.AccessTokenHash,
		RefreshTokenJTI:    token.RefreshTokenJti,
		RefreshTokenHash:   token.RefreshTokenHash,
		PreviousRefreshJTI: token.PreviousRefreshTokenJti,
		TokenType:          token.TokenType,
		Scope:              token.Scope,
		Audience:           token.Audience,
		Nonce:              token.Nonce,
		AuthMethods:        token.AuthMethods,
		AuthTime:           token.AuthTime,
		SessionID:          token.SessionID,
		AccessExpiresAt:    token.AccessExpiresAt,
		RefreshExpiresAt:   token.RefreshExpiresAt,
		RefreshIdleExpiresAt: token.RefreshIdleExpiresAt,
		LastUsedAt:         token.LastUsedAt,
		Status:             token.Status,
		RevokedAt:          token.RevokedAt,
		RevokeReason:       token.RevokeReason,
		CreatedAt:          token.CreatedAt,
		UpdatedAt:          token.UpdatedAt,
	}
}

// NewOAuthServer creates a new OAuth server wrapper.
func NewOAuthServer(
	authConf *conf.Auth,
	clientRepo biz.OAuthClientRepo,
	codeStore oauth.AuthorizationCodeStore,
	jwtManager *auth.JWTManager,
	blacklist *auth.Blacklist,
	data *Data,
	logger log.Logger,
) *oauth.OAuthServer {
	issuer := authConf.OidcIssuer
	if issuer == "" {
		issuer = "https://cool-platform.io"
	}

	return oauth.NewOAuthServer(
		NewOAuthClientRepoAdapter(clientRepo),
		codeStore,
		jwtManager,
		blacklist,
		NewOAuthTokenRepoAdapter(data, logger),
		issuer,
		NewLoggerAdapter(logger),
	)
}
