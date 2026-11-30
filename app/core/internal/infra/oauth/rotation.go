package oauth

import (
	"context"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/pkg/auth"
)

// RefreshTokenWithRotation 使用 refresh_token 刷新 access_token（增强的轮换机制）
// 此方法提供更完善的重放攻击检测和防护
func (s *OAuthServer) RefreshTokenWithRotation(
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

	// 3. 验证 token 类型
	if claims.Type != auth.TokenTypeRefresh {
		return nil, NewOAuthError(ErrInvalidGrant, "not a refresh token")
	}

	// 4. 检查是否已被轮换（防止重放攻击）
	if s.blacklist != nil {
		// 检查 Token 是否在黑名单中（已被轮换或撤销）
		isRotated, err := s.blacklist.IsRotated(ctx, claims.JTI)
		if err != nil {
			s.log.Warnf("failed to check rotation status: %v", err)
		} else if isRotated {
			// Token 已被轮换，可能是重放攻击
			// 检查是否有轮换后的新 Token 记录
			newJTI, _ := s.blacklist.GetRotatedToken(ctx, claims.JTI)
			if newJTI != "" {
				// 存在轮换记录，说明这是重放攻击
				// 撤销整个 Token 家族（包括新 Token）
				familyID := buildFamilyID(claims.UserID, clientID)
				_ = s.blacklist.RevokeFamily(ctx, familyID, claims.ExpiresAt.Time)
				s.log.Warnf("detected refresh token replay, family revoked: user=%d, client=%s", claims.UserID, clientID)
			}
			return nil, NewOAuthError(ErrInvalidGrant, "refresh token has been used")
		}

		// 检查 Token 家族是否被撤销
		familyID := buildFamilyID(claims.UserID, clientID)
		isFamilyRevoked, _ := s.blacklist.IsFamilyRevoked(ctx, familyID)
		if isFamilyRevoked {
			return nil, NewOAuthError(ErrInvalidGrant, "token family has been revoked")
		}
	}

	// 5. 获取刷新锁（防止并发刷新）
	if s.blacklist != nil {
		acquired, err := s.blacklist.AcquireRefreshLock(ctx, claims.JTI, 30*time.Second)
		if err != nil {
			s.log.Warnf("failed to acquire refresh lock: %v", err)
		} else if !acquired {
			return nil, NewOAuthError(ErrInvalidRequest, "token refresh in progress")
		}
		defer func() {
			_ = s.blacklist.ReleaseRefreshLock(ctx, claims.JTI)
		}()
	}

	// 检查是否请求了 OIDC scope
	if IsOIDCRequest(scopes) {
		return nil, NewOAuthError(ErrUnsupportedResponseType, "OIDC not implemented")
	}

	// 6. 生成新的 Token 对
	accessExpire := time.Duration(client.TokenLifetime) * time.Second
	if accessExpire <= 0 {
		accessExpire = DefaultAccessTokenLifetime
	}

	refreshExpire := time.Duration(client.RefreshTokenLifetime) * time.Second
	if refreshExpire <= 0 {
		refreshExpire = DefaultRefreshTokenLifetime
	}

	scope := JoinScopes(scopes)
	tokenPair, err := s.jwtManager.GenerateTokenPairWithOAuth(claims.UserID, claims.TenantID, claims.Access, scope, client.ClientID, accessExpire, refreshExpire)
	if err != nil {
		return nil, NewOAuthError(ErrServerError, "failed to generate token")
	}

	// 7. 标记旧 Token 为已轮换
	if s.blacklist != nil {
		familyID := buildFamilyID(claims.UserID, clientID)
		if err := s.blacklist.MarkRotated(ctx, familyID, claims.JTI, tokenPair.RefreshJTI, claims.ExpiresAt.Time); err != nil {
			s.log.Warnf("failed to mark token as rotated: %v", err)
		}
	}

	// 8. 构建 OAuth Token 对
	return &TokenPair{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(accessExpire.Seconds()),
		Scope:        scope,
	}, nil
}

// buildFamilyID 构建 Token 家族 ID
func buildFamilyID(userID int64, clientID string) string {
	return fmt.Sprintf("%d:%s", userID, clientID)
}