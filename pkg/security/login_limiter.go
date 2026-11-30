package security

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrRedisUnavailable Redis 不可用错误
var ErrRedisUnavailable = errors.New("redis unavailable: login limiter requires redis")

// LoginLimiter 登录失败限制器
type LoginLimiter struct {
	client          *redis.Client
	maxFails        int           // 最大失败次数
	lockDuration    time.Duration // 锁定时长
	captchaAfter    int           // 需要验证码的失败次数
	captchaDuration time.Duration // 验证码要求持续时间
}

// NewLoginLimiter 创建登录失败限制器
func NewLoginLimiter(client *redis.Client, maxFails int, lockDuration, captchaDuration time.Duration) *LoginLimiter {
	return &LoginLimiter{
		client:          client,
		maxFails:        maxFails,
		lockDuration:    lockDuration,
		captchaAfter:    maxFails / 2, // 失败次数达到最大值的一半时要求验证码
		captchaDuration: captchaDuration,
	}
}

// checkClient 检查 Redis client 是否可用
func (l *LoginLimiter) checkClient() error {
	if l.client == nil {
		return ErrRedisUnavailable
	}
	return nil
}

// RecordFail 记录登录失败
func (l *LoginLimiter) RecordFail(ctx context.Context, tenantID int64, username string) error {
	if err := l.checkClient(); err != nil {
		return err
	}
	key := l.getFailKey(tenantID, username)
	return l.client.Incr(ctx, key).Err()
}

// GetFailCount 获取登录失败次数
func (l *LoginLimiter) GetFailCount(ctx context.Context, tenantID int64, username string) (int, error) {
	if err := l.checkClient(); err != nil {
		return 0, err
	}
	key := l.getFailKey(tenantID, username)
	val, err := l.client.Get(ctx, key).Int()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return val, nil
}

// IsLocked 检查账户是否被锁定
func (l *LoginLimiter) IsLocked(ctx context.Context, tenantID int64, username string) (bool, error) {
	if err := l.checkClient(); err != nil {
		return false, err
	}
	key := l.getLockKey(tenantID, username)
	val, err := l.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}

// GetLockRemainingTime 获取锁定剩余时间
func (l *LoginLimiter) GetLockRemainingTime(ctx context.Context, tenantID int64, username string) (time.Duration, error) {
	if err := l.checkClient(); err != nil {
		return 0, err
	}
	key := l.getLockKey(tenantID, username)
	ttl, err := l.client.TTL(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if ttl < 0 {
		return 0, nil
	}
	return ttl, nil
}

// ClearFails 清除失败记录
func (l *LoginLimiter) ClearFails(ctx context.Context, tenantID int64, username string) error {
	if err := l.checkClient(); err != nil {
		return err
	}
	failKey := l.getFailKey(tenantID, username)
	lockKey := l.getLockKey(tenantID, username)
	captchaKey := l.getCaptchaKey(tenantID, username)

	pipe := l.client.Pipeline()
	pipe.Del(ctx, failKey)
	pipe.Del(ctx, lockKey)
	pipe.Del(ctx, captchaKey)
	_, err := pipe.Exec(ctx)
	return err
}

// NeedCaptcha 检查是否需要验证码
func (l *LoginLimiter) NeedCaptcha(ctx context.Context, tenantID int64, username string) (bool, error) {
	if err := l.checkClient(); err != nil {
		return false, err
	}
	// 检查是否在验证码要求期间
	captchaKey := l.getCaptchaKey(tenantID, username)
	val, err := l.client.Exists(ctx, captchaKey).Result()
	if err != nil {
		return false, err
	}
	if val > 0 {
		return true, nil
	}

	// 检查失败次数
	failCount, err := l.GetFailCount(ctx, tenantID, username)
	if err != nil {
		return false, err
	}

	return failCount >= l.captchaAfter, nil
}

// CheckAndLock 检查失败次数并锁定账户
// 如果失败次数达到阈值,则锁定账户
func (l *LoginLimiter) CheckAndLock(ctx context.Context, tenantID int64, username string) error {
	if err := l.checkClient(); err != nil {
		return err
	}
	failCount, err := l.GetFailCount(ctx, tenantID, username)
	if err != nil {
		return err
	}

	// 如果失败次数达到阈值,锁定账户
	if failCount >= l.maxFails {
		lockKey := l.getLockKey(tenantID, username)
		if err := l.client.Set(ctx, lockKey, "1", l.lockDuration).Err(); err != nil {
			return err
		}

		// 同时设置验证码要求
		captchaKey := l.getCaptchaKey(tenantID, username)
		if err := l.client.Set(ctx, captchaKey, "1", l.captchaDuration).Err(); err != nil {
			return err
		}
	}

	return nil
}

// getFailKey 获取失败次数的 Redis key
func (l *LoginLimiter) getFailKey(tenantID int64, username string) string {
	return fmt.Sprintf("login_fail:%d:%s", tenantID, username)
}

// getLockKey 获取锁定状态的 Redis key
func (l *LoginLimiter) getLockKey(tenantID int64, username string) string {
	return fmt.Sprintf("login_lock:%d:%s", tenantID, username)
}

// getCaptchaKey 获取验证码要求的 Redis key
func (l *LoginLimiter) getCaptchaKey(tenantID int64, username string) string {
	return fmt.Sprintf("login_captcha:%d:%s", tenantID, username)
}
