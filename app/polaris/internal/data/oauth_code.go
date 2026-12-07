package data

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/redis/go-redis/v9"
)

// AuthorizationCodeStore 授权码存储（Redis 实现）
type AuthorizationCodeStore struct {
	redis *redis.Client
}

// NewAuthorizationCodeStore 创建授权码存储
func NewAuthorizationCodeStore(redis *redis.Client) biz.AuthorizationCodeRepo {
	return &AuthorizationCodeStore{
		redis: redis,
	}
}

// Save 保存授权码。
func (s *AuthorizationCodeStore) Save(ctx context.Context, code *biz.AuthorizationCode) error {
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

// Consume 使用 Redis GETDEL 原子消费授权码，防止并发重复兑换。
func (s *AuthorizationCodeStore) Consume(ctx context.Context, code string) (*biz.AuthorizationCode, error) {
	key := s.getCodeKey(code)

	// 从 Redis 获取
	data, err := s.redis.GetDel(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, biz.NewOAuthError(biz.OAuthErrInvalidGrant, "授权码不存在或已过期")
		}
		return nil, err
	}

	// 反序列化
	var authCode biz.AuthorizationCode
	if err := json.Unmarshal(data, &authCode); err != nil {
		return nil, err
	}

	return &authCode, nil
}

// getCodeKey 获取 Redis key
func (s *AuthorizationCodeStore) getCodeKey(code string) string {
	return fmt.Sprintf("oauth:code:%s", code)
}

// SaveConsentRequest 保存短期一次性授权确认请求令牌（用于防止前端篡改授权参数）。
func (s *AuthorizationCodeStore) SaveConsentRequest(ctx context.Context, token string, payload *biz.ConsentRequestPayload, ttl time.Duration) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	return s.redis.Set(ctx, s.getConsentReqKey(token), data, ttl).Err()
}

// ConsumeConsentRequest 使用 GETDEL 原子消费授权确认请求令牌，防止重放提交。
func (s *AuthorizationCodeStore) ConsumeConsentRequest(ctx context.Context, token string) (*biz.ConsentRequestPayload, error) {
	data, err := s.redis.GetDel(ctx, s.getConsentReqKey(token)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, biz.NewOAuthError(biz.OAuthErrInvalidRequest, "授权请求已过期或无效，请重新发起授权")
		}
		return nil, err
	}
	var payload biz.ConsentRequestPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (s *AuthorizationCodeStore) getConsentReqKey(token string) string {
	return fmt.Sprintf("oauth:consent:req:%s", token)
}
