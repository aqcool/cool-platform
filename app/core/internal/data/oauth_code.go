package data

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/infra/oauth"
	"github.com/redis/go-redis/v9"
)

// AuthorizationCodeStore 授权码存储（Redis 实现）
type AuthorizationCodeStore struct {
	redis *redis.Client
}

// NewAuthorizationCodeStore 创建授权码存储
func NewAuthorizationCodeStore(redis *redis.Client) oauth.AuthorizationCodeStore {
	return &AuthorizationCodeStore{
		redis: redis,
	}
}

// Create 创建授权码
func (s *AuthorizationCodeStore) Create(ctx context.Context, code *oauth.AuthorizationCode) error {
	// 序列化授权码
	data, err := json.Marshal(code)
	if err != nil {
		return err
	}

	// 存储到 Redis，设置过期时间
	key := s.getCodeKey(code.Code)
	ttl := time.Until(code.ExpiresAt)
	if ttl <= 0 {
		ttl = 10 * time.Minute // 默认 10 分钟
	}

	return s.redis.Set(ctx, key, data, ttl).Err()
}

// FindByCode 根据授权码查询
func (s *AuthorizationCodeStore) FindByCode(ctx context.Context, code string) (*oauth.AuthorizationCode, error) {
	key := s.getCodeKey(code)

	// 从 Redis 获取
	data, err := s.redis.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, oauth.NewOAuthError(oauth.ErrInvalidGrant, "authorization code not found or expired")
		}
		return nil, err
	}

	// 反序列化
	var authCode oauth.AuthorizationCode
	if err := json.Unmarshal(data, &authCode); err != nil {
		return nil, err
	}

	return &authCode, nil
}

// Delete 删除授权码
func (s *AuthorizationCodeStore) Delete(ctx context.Context, code string) error {
	key := s.getCodeKey(code)
	return s.redis.Del(ctx, key).Err()
}

// getCodeKey 获取 Redis key
func (s *AuthorizationCodeStore) getCodeKey(code string) string {
	return fmt.Sprintf("oauth:code:%s", code)
}