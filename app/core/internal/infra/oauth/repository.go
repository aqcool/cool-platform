package oauth

import (
	"context"
	"time"
)

// OAuthToken OAuth 令牌记录
type OAuthToken struct {
	ID                   int64
	TenantID             int64
	ClientID             string
	UserID               *int64
	AccessTokenJTI       string
	AccessTokenHash      string
	RefreshTokenJTI      *string
	RefreshTokenHash     *string
	PreviousRefreshJTI   *string
	TokenType            string
	Scope                string
	Audience             []string
	Nonce                string
	AuthMethods          []string
	AuthTime             *time.Time
	SessionID            *int64
	AccessExpiresAt      time.Time
	RefreshExpiresAt     *time.Time
	RefreshIdleExpiresAt *time.Time // 空闲过期时间（必须在指定时间内使用）
	LastUsedAt           *time.Time // 最后使用时间
	Status               string     // active/revoked/expired
	RevokedAt            *time.Time
	RevokeReason         string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// OAuthTokenRepository OAuth 令牌仓库接口
// 用于持久化和管理 OAuth 令牌的生命周期
type OAuthTokenRepository interface {
	// Create 创建令牌记录
	Create(ctx context.Context, token *OAuthToken) error

	// GetByAccessJTI 根据 Access Token JTI 获取令牌
	GetByAccessJTI(ctx context.Context, jti string) (*OAuthToken, error)

	// GetByRefreshJTI 根据 Refresh Token JTI 获取令牌
	GetByRefreshJTI(ctx context.Context, jti string) (*OAuthToken, error)

	// Revoke 撤销令牌
	Revoke(ctx context.Context, jti string, reason string) error

	// RevokeByFamily 撤销整个令牌家族（基于 user_id + client_id）
	RevokeByFamily(ctx context.Context, userID int64, clientID string, reason string) error

	// UpdateRotation 更新轮换信息（标记旧 token，关联新 token）
	UpdateRotation(ctx context.Context, oldRefreshJTI, newRefreshJTI string) error

	// DeleteExpired 清理过期令牌
	DeleteExpired(ctx context.Context) (int, error)
}