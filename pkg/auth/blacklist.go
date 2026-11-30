package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Blacklist Token 黑名单管理器
type Blacklist struct {
	client          *redis.Client
	refreshTokenTTL time.Duration
}

// NewBlacklist 创建黑名单管理器
// refreshTokenTTL: refresh token 的最大有效期，用于设置用户撤销记录的过期时间
func NewBlacklist(client *redis.Client, refreshTokenTTL time.Duration) *Blacklist {
	return &Blacklist{client: client, refreshTokenTTL: refreshTokenTTL}
}

// Add 将 Token 加入黑名单
// jti: Token 唯一标识
// expiresAt: Token 过期时间
func (b *Blacklist) Add(ctx context.Context, jti string, expiresAt time.Time) error {
	key := fmt.Sprintf("blacklist:token:%s", jti)
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		// 如果 Token 已过期,不需要加入黑名单
		return nil
	}
	return b.client.Set(ctx, key, "1", ttl).Err()
}

// Exists 检查 Token 是否在黑名单中
func (b *Blacklist) Exists(ctx context.Context, jti string) (bool, error) {
	key := fmt.Sprintf("blacklist:token:%s", jti)
	val, err := b.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}

// RevokeAllUserTokens 撤销用户所有 Token
// 通过在用户级别的黑名单中记录撤销时间,所有在此时间之前签发的 Token 都将失效
// 设置 TTL 为 refresh token 最大有效期，避免 Redis 内存无限增长
func (b *Blacklist) RevokeAllUserTokens(ctx context.Context, userID int64) error {
	key := fmt.Sprintf("blacklist:user:%d", userID)
	ttl := b.refreshTokenTTL
	if ttl <= 0 {
		// 默认 7 天
		ttl = 7 * 24 * time.Hour
	}
	return b.client.Set(ctx, key, time.Now().Unix(), ttl).Err()
}

// IsUserTokenRevoked 检查用户的 Token 是否被撤销
// issuedAt: Token 签发时间
func (b *Blacklist) IsUserTokenRevoked(ctx context.Context, userID int64, issuedAt time.Time) (bool, error) {
	key := fmt.Sprintf("blacklist:user:%d", userID)
	val, err := b.client.Get(ctx, key).Result()
	if err == redis.Nil {
		// 用户没有被撤销过任何 Token
		return false, nil
	}
	if err != nil {
		return false, err
	}

	// 解析撤销时间戳
	var revokeTimestamp int64
	if _, err := fmt.Sscanf(val, "%d", &revokeTimestamp); err != nil {
		return false, err
	}

	// 如果 Token 签发时间早于撤销时间,则 Token 已被撤销
	return issuedAt.Unix() < revokeTimestamp, nil
}

// AddMultiple 批量将 Token 加入黑名单
func (b *Blacklist) AddMultiple(ctx context.Context, tokens map[string]time.Time) error {
	if len(tokens) == 0 {
		return nil
	}

	pipe := b.client.Pipeline()
	for jti, expiresAt := range tokens {
		key := fmt.Sprintf("blacklist:token:%s", jti)
		ttl := time.Until(expiresAt)
		if ttl > 0 {
			pipe.Set(ctx, key, "1", ttl)
		}
	}
	_, err := pipe.Exec(ctx)
	return err
}

// ==================== Refresh Token 轮换支持 ====================

// MarkRotated 标记 Refresh Token 已被轮换
// familyID: Token 家族 ID（用于追踪轮换链）
// oldJTI: 旧的 Refresh Token JTI
// newJTI: 新的 Refresh Token JTI
// expiresAt: 旧 Token 的过期时间
func (b *Blacklist) MarkRotated(ctx context.Context, familyID, oldJTI, newJTI string, expiresAt time.Time) error {
	// 计算过期时间
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		ttl = b.refreshTokenTTL
		if ttl <= 0 {
			ttl = 7 * 24 * time.Hour
		}
	}

	pipe := b.client.Pipeline()

	// 1. 将旧 Token 加入黑名单（防止重放）
	oldKey := fmt.Sprintf("blacklist:token:%s", oldJTI)
	pipe.Set(ctx, oldKey, "1", ttl)

	// 2. 记录轮换关系（用于检测可疑活动）
	rotatedKey := fmt.Sprintf("rotated:%s", oldJTI)
	pipe.Set(ctx, rotatedKey, newJTI, ttl)

	// 3. 更新家族的最新 Token（用于快速查找）
	familyKey := fmt.Sprintf("family:%s:latest", familyID)
	pipe.Set(ctx, familyKey, newJTI, ttl)

	_, err := pipe.Exec(ctx)
	return err
}

// IsRotated 检查 Refresh Token 是否已被轮换
func (b *Blacklist) IsRotated(ctx context.Context, jti string) (bool, error) {
	key := fmt.Sprintf("blacklist:token:%s", jti)
	val, err := b.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}

// GetRotatedToken 获取轮换后的新 Token JTI
func (b *Blacklist) GetRotatedToken(ctx context.Context, oldJTI string) (string, error) {
	key := fmt.Sprintf("rotated:%s", oldJTI)
	val, err := b.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return val, nil
}

// RevokeFamily 撤销整个 Token 家族（检测到可疑活动时调用）
func (b *Blacklist) RevokeFamily(ctx context.Context, familyID string, expiresAt time.Time) error {
	key := fmt.Sprintf("blacklist:family:%s", familyID)
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		ttl = b.refreshTokenTTL
		if ttl <= 0 {
			ttl = 7 * 24 * time.Hour
		}
	}
	return b.client.Set(ctx, key, time.Now().Unix(), ttl).Err()
}

// IsFamilyRevoked 检查 Token 家族是否被撤销
func (b *Blacklist) IsFamilyRevoked(ctx context.Context, familyID string) (bool, error) {
	key := fmt.Sprintf("blacklist:family:%s", familyID)
	val, err := b.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}

// AcquireRefreshLock 获取刷新锁（防止并发刷新）
func (b *Blacklist) AcquireRefreshLock(ctx context.Context, jti string, ttl time.Duration) (bool, error) {
	key := fmt.Sprintf("lock:refresh:%s", jti)
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	return b.client.SetNX(ctx, key, "1", ttl).Result()
}

// ReleaseRefreshLock 释放刷新锁
func (b *Blacklist) ReleaseRefreshLock(ctx context.Context, jti string) error {
	key := fmt.Sprintf("lock:refresh:%s", jti)
	return b.client.Del(ctx, key).Err()
}
