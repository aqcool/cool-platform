package data

import (
	"context"
	"log/slog"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/oauthtoken"
)

type oauthTokenRepoAdapter struct {
	db  *ent.Client
	log *slog.Logger
}

// NewOAuthTokenRepoAdapter creates a new OAuth token repository adapter
func NewOAuthTokenRepoAdapter(data *Data, logger *slog.Logger) biz.OAuthTokenRepo {
	return &oauthTokenRepoAdapter{
		db:  data.db,
		log: logger,
	}
}

// Create persists an OAuth token record
func (a *oauthTokenRepoAdapter) Create(ctx context.Context, token *biz.OAuthToken) error {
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
func (a *oauthTokenRepoAdapter) GetByAccessJTI(ctx context.Context, jti string) (*biz.OAuthToken, error) {
	token, err := a.db.OAuthToken.Query().
		Where(oauthtoken.AccessTokenJti(jti)).
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return convertEntOAuthToken(token), nil
}

// GetByRefreshJTI finds a token by refresh token JTI
func (a *oauthTokenRepoAdapter) GetByRefreshJTI(ctx context.Context, jti string) (*biz.OAuthToken, error) {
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

// RevokeByFamily 沿 previous_refresh_token_jti 只撤销同一轮换链，避免一个设备重放导致该客户端全部会话退出。
func (a *oauthTokenRepoAdapter) RevokeByFamily(ctx context.Context, familyID string, reason string) error {
	tx, err := a.db.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now()
	queue := []string{familyID}
	seen := make(map[string]struct{})
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if _, ok := seen[current]; ok {
			continue
		}
		seen[current] = struct{}{}

		if err := tx.OAuthToken.Update().
			Where(oauthtoken.RefreshTokenJti(current)).
			SetStatus("revoked").
			SetRevokedAt(now).
			SetRevokeReason(reason).
			Exec(ctx); err != nil {
			return err
		}
		children, err := tx.OAuthToken.Query().
			Where(oauthtoken.PreviousRefreshTokenJti(current)).
			All(ctx)
		if err != nil {
			return err
		}
		for _, child := range children {
			if child.RefreshTokenJti != nil && *child.RefreshTokenJti != "" {
				queue = append(queue, *child.RefreshTokenJti)
			}
		}
	}
	return tx.Commit()
}

// UpdateRotation updates rotation info between old and new refresh tokens
func (a *oauthTokenRepoAdapter) UpdateRotation(ctx context.Context, oldRefreshJTI, newRefreshJTI string) error {
	tx, err := a.db.Tx(ctx)
	if err != nil {
		return err
	}
	if err = tx.OAuthToken.Update().
		Where(oauthtoken.RefreshTokenJti(oldRefreshJTI)).
		SetStatus("revoked").
		SetRevokedAt(time.Now()).
		SetRevokeReason("refresh_rotation").
		Exec(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err = tx.OAuthToken.Update().
		Where(oauthtoken.RefreshTokenJti(newRefreshJTI)).
		SetPreviousRefreshTokenJti(oldRefreshJTI).
		Exec(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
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

// ListActiveClientIDsByUser 查询指定用户当前拥有活跃令牌的所有 OAuth 客户端 ID（去重）。
func (a *oauthTokenRepoAdapter) ListActiveClientIDsByUser(ctx context.Context, userID int64) ([]string, error) {
	pos, err := a.db.OAuthToken.Query().
		Where(
			oauthtoken.UserIDEQ(userID),
			oauthtoken.StatusEQ("active"),
		).
		Select(oauthtoken.FieldClientID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(pos))
	ids := make([]string, 0, len(pos))
	for _, po := range pos {
		if po.ClientID == "" {
			continue
		}
		if _, ok := seen[po.ClientID]; ok {
			continue
		}
		seen[po.ClientID] = struct{}{}
		ids = append(ids, po.ClientID)
	}
	return ids, nil
}

// ListActiveByUserAndClient 查询指定用户在指定客户端下的全部活跃 OAuth 令牌。
func (a *oauthTokenRepoAdapter) ListActiveByUserAndClient(ctx context.Context, userID int64, clientID string) ([]*biz.OAuthToken, error) {
	pos, err := a.db.OAuthToken.Query().
		Where(
			oauthtoken.UserIDEQ(userID),
			oauthtoken.ClientIDEQ(clientID),
			oauthtoken.StatusEQ("active"),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}
	res := make([]*biz.OAuthToken, 0, len(pos))
	for _, po := range pos {
		res = append(res, convertEntOAuthToken(po))
	}
	return res, nil
}

// RevokeByUserAndClient 吊销指定用户在指定客户端下的全部活跃 OAuth 令牌。
func (a *oauthTokenRepoAdapter) RevokeByUserAndClient(ctx context.Context, userID int64, clientID, reason string) error {
	now := time.Now()
	return a.db.OAuthToken.Update().
		Where(
			oauthtoken.UserIDEQ(userID),
			oauthtoken.ClientIDEQ(clientID),
			oauthtoken.StatusEQ("active"),
		).
		SetStatus("revoked").
		SetRevokedAt(now).
		SetRevokeReason(reason).
		Exec(ctx)
}

// convertEntOAuthToken converts ent.OAuthToken to oauth.OAuthToken
func convertEntOAuthToken(token *ent.OAuthToken) *biz.OAuthToken {
	return &biz.OAuthToken{
		ID:                   token.ID,
		TenantID:             token.TenantID,
		ClientID:             token.ClientID,
		UserID:               token.UserID,
		AccessTokenJTI:       token.AccessTokenJti,
		AccessTokenHash:      token.AccessTokenHash,
		RefreshTokenJTI:      token.RefreshTokenJti,
		RefreshTokenHash:     token.RefreshTokenHash,
		PreviousRefreshJTI:   token.PreviousRefreshTokenJti,
		TokenType:            token.TokenType,
		Scope:                token.Scope,
		Audience:             token.Audience,
		Nonce:                token.Nonce,
		AuthMethods:          token.AuthMethods,
		AuthTime:             token.AuthTime,
		SessionID:            token.SessionID,
		AccessExpiresAt:      token.AccessExpiresAt,
		RefreshExpiresAt:     token.RefreshExpiresAt,
		RefreshIdleExpiresAt: token.RefreshIdleExpiresAt,
		LastUsedAt:           token.LastUsedAt,
		Status:               token.Status,
		RevokedAt:            token.RevokedAt,
		RevokeReason:         token.RevokeReason,
		CreatedAt:            token.CreatedAt,
		UpdatedAt:            token.UpdatedAt,
	}
}
