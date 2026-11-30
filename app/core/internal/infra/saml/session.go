package saml

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	// SAML Session Key 前缀
	SAMLSessionKeyPrefix = "saml:session:"
	// SAML Response ID Key 前缀（防重放攻击）
	SAMLResponseIDKeyPrefix = "saml:response_id:"
	// Session 默认有效期
	DefaultSessionLifetime = 8 * time.Hour
	// Response ID 有效期（防重放攻击）
	ResponseIDLifetime = 5 * time.Minute
)

// SAMLSession SAML 会话信息
type SAMLSession struct {
	ID            string    `json:"id"`             // Session ID
	UserID        int64     `json:"user_id"`        // 本地用户 ID
	TenantID      int64     `json:"tenant_id"`      // 租户 ID
	ProviderID    int64     `json:"provider_id"`    // SAML Provider ID
	NameID        string    `json:"name_id"`        // SAML NameID
	SessionIndex  string    `json:"session_index"`  // SAML SessionIndex
	CreatedAt     time.Time `json:"created_at"`     // 创建时间
	ExpiresAt     time.Time `json:"expires_at"`     // 过期时间
	Attributes    string    `json:"attributes"`     // SAML 属性（JSON）
}

// SessionStore Session 存储接口
type SessionStore interface {
	// Create 创建 Session
	Create(ctx context.Context, session *SAMLSession) error
	// Get 获取 Session
	Get(ctx context.Context, sessionID string) (*SAMLSession, error)
	// Delete 删除 Session
	Delete(ctx context.Context, sessionID string) error
	// DeleteByUserID 删除用户所有 Session
	DeleteByUserID(ctx context.Context, userID int64) error
	// DeleteBySessionIndex 根据 SessionIndex 删除 Session
	DeleteBySessionIndex(ctx context.Context, sessionIndex string) error
}

// RedisSessionStore 基于 Redis 的 Session 存储
type RedisSessionStore struct {
	client *redis.Client
	lifetime time.Duration
}

// NewRedisSessionStore 创建 Redis Session 存储
func NewRedisSessionStore(client *redis.Client, lifetime time.Duration) *RedisSessionStore {
	return &RedisSessionStore{
		client:   client,
		lifetime: lifetime,
	}
}

// Create 创建 Session
func (s *RedisSessionStore) Create(ctx context.Context, session *SAMLSession) error {
	if session.ID == "" {
		session.ID = uuid.New().String()
	}

	if session.ExpiresAt.IsZero() {
		session.ExpiresAt = time.Now().Add(s.lifetime)
	}

	session.CreatedAt = time.Now()

	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("marshal session failed: %w", err)
	}

	key := SAMLSessionKeyPrefix + session.ID
	return s.client.Set(ctx, key, data, s.lifetime).Err()
}

// Get 获取 Session
func (s *RedisSessionStore) Get(ctx context.Context, sessionID string) (*SAMLSession, error) {
	key := SAMLSessionKeyPrefix + sessionID
	data, err := s.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, ErrSAMLSessionNotFound
		}
		return nil, fmt.Errorf("get session failed: %w", err)
	}

	session := &SAMLSession{}
	if err := json.Unmarshal(data, session); err != nil {
		return nil, fmt.Errorf("unmarshal session failed: %w", err)
	}

	return session, nil
}

// Delete 删除 Session
func (s *RedisSessionStore) Delete(ctx context.Context, sessionID string) error {
	key := SAMLSessionKeyPrefix + sessionID
	return s.client.Del(ctx, key).Err()
}

// DeleteByUserID 删除用户所有 Session
func (s *RedisSessionStore) DeleteByUserID(ctx context.Context, userID int64) error {
	// 扫描所有匹配的 Session Key
	pattern := SAMLSessionKeyPrefix + "*"
	iter := s.client.Scan(ctx, 0, pattern, 0).Iterator()

	for iter.Next(ctx) {
		key := iter.Val()
		data, err := s.client.Get(ctx, key).Bytes()
		if err != nil {
			continue
		}

		session := &SAMLSession{}
		if err := json.Unmarshal(data, session); err != nil {
			continue
		}

		if session.UserID == userID {
			s.client.Del(ctx, key)
		}
	}

	return iter.Err()
}

// DeleteBySessionIndex 根据 SessionIndex 删除 Session
func (s *RedisSessionStore) DeleteBySessionIndex(ctx context.Context, sessionIndex string) error {
	// 扫描所有匹配的 Session Key
	pattern := SAMLSessionKeyPrefix + "*"
	iter := s.client.Scan(ctx, 0, pattern, 0).Iterator()

	for iter.Next(ctx) {
		key := iter.Val()
		data, err := s.client.Get(ctx, key).Bytes()
		if err != nil {
			continue
		}

		session := &SAMLSession{}
		if err := json.Unmarshal(data, session); err != nil {
			continue
		}

		if session.SessionIndex == sessionIndex {
			s.client.Del(ctx, key)
		}
	}

	return iter.Err()
}

// ResponseIDStore Response ID 存储接口（防重放攻击）
type ResponseIDStore interface {
	// Record 记录 Response ID
	Record(ctx context.Context, responseID string) error
	// Exists 检查 Response ID 是否已使用
	Exists(ctx context.Context, responseID string) (bool, error)
}

// RedisResponseIDStore 基于 Redis 的 Response ID 存储
type RedisResponseIDStore struct {
	client *redis.Client
}

// NewRedisResponseIDStore 创建 Redis Response ID 存储
func NewRedisResponseIDStore(client *redis.Client) *RedisResponseIDStore {
	return &RedisResponseIDStore{
		client: client,
	}
}

// Record 记录 Response ID
func (s *RedisResponseIDStore) Record(ctx context.Context, responseID string) error {
	key := SAMLResponseIDKeyPrefix + responseID
	return s.client.Set(ctx, key, "1", ResponseIDLifetime).Err()
}

// Exists 检查 Response ID 是否已使用
func (s *RedisResponseIDStore) Exists(ctx context.Context, responseID string) (bool, error) {
	key := SAMLResponseIDKeyPrefix + responseID
	val, err := s.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}