package security

import (
	"context"
	"fmt"
	"time"

	"log/slog"

	"github.com/redis/go-redis/v9"
)

// TarpitConfig Tarpit 延迟配置
type TarpitConfig struct {
	MinFailedAttempts uint64        // 开始延迟的最小失败次数
	StepDuration      time.Duration // 每步增加的延迟
	MaxDuration       time.Duration // 最大延迟
}

// DefaultTarpitConfig 默认 Tarpit 配置
func DefaultTarpitConfig() TarpitConfig {
	return TarpitConfig{
		MinFailedAttempts: 3,
		StepDuration:      500 * time.Millisecond,
		MaxDuration:       5 * time.Second,
	}
}

// Tarpit 登录延迟机制，防止暴力破解
type Tarpit struct {
	rdb    *redis.Client
	config TarpitConfig
	logger *slog.Logger
}

// NewTarpit 创建 Tarpit 实例
func NewTarpit(rdb *redis.Client, cfg TarpitConfig, logger *slog.Logger) *Tarpit {
	if cfg.MinFailedAttempts == 0 {
		cfg.MinFailedAttempts = 3
	}
	if cfg.StepDuration == 0 {
		cfg.StepDuration = 500 * time.Millisecond
	}
	if cfg.MaxDuration == 0 {
		cfg.MaxDuration = 5 * time.Second
	}
	return &Tarpit{
		rdb:    rdb,
		config: cfg,
		logger: logger,
	}
}

// Delay 根据失败次数执行延迟
func (t *Tarpit) Delay(failedCount uint64) {
	duration := t.calculateDuration(failedCount)
	if duration > 0 {
		t.logger.Debug(fmt.Sprintf("tarpit: delay=%v for failedCount=%d", duration, failedCount))
		time.Sleep(duration)
	}
}

// DelayWithContext 根据失败次数执行延迟（支持 context 取消）
func (t *Tarpit) DelayWithContext(ctx context.Context, failedCount uint64) {
	duration := t.calculateDuration(failedCount)
	if duration == 0 {
		return
	}

	select {
	case <-time.After(duration):
		t.logger.Debug(fmt.Sprintf("tarpit: delay=%v completed for failedCount=%d", duration, failedCount))
	case <-ctx.Done():
		t.logger.Debug(fmt.Sprintf("tarpit: delay cancelled for failedCount=%d", failedCount))
	}
}

func (t *Tarpit) calculateDuration(failedCount uint64) time.Duration {
	if failedCount < t.config.MinFailedAttempts {
		return 0
	}
	step := (failedCount - t.config.MinFailedAttempts)
	duration := time.Duration(step) * t.config.StepDuration
	if duration > t.config.MaxDuration {
		return t.config.MaxDuration
	}
	return duration
}

// IncrementFailedCount 增加失败计数并返回新值
func (t *Tarpit) IncrementFailedCount(ctx context.Context, key string) uint64 {
	if t.rdb == nil {
		return 0
	}
	fullKey := fmt.Sprintf("tarpit:attempts:%s", key)
	val, err := t.rdb.Incr(ctx, fullKey).Result()
	if err != nil {
		t.logger.Warn(fmt.Sprintf("tarpit: failed to increment count for key=%s: %v", key, err))
		return 0
	}
	t.rdb.Expire(ctx, fullKey, 15*time.Minute)
	return uint64(val)
}

// GetFailedCount 获取当前失败计数
func (t *Tarpit) GetFailedCount(ctx context.Context, key string) uint64 {
	if t.rdb == nil {
		return 0
	}
	fullKey := fmt.Sprintf("tarpit:attempts:%s", key)
	val, err := t.rdb.Get(ctx, fullKey).Int64()
	if err != nil {
		return 0
	}
	return uint64(val)
}

// ResetFailedCount 验证成功时重置计数
func (t *Tarpit) ResetFailedCount(ctx context.Context, key string) {
	if t.rdb == nil {
		return
	}
	fullKey := fmt.Sprintf("tarpit:attempts:%s", key)
	t.rdb.Del(ctx, fullKey)
}

// CheckCodeRateLimit 检查验证码发送频率限制
// 返回 remaining 剩余可发送次数，cooldownRemaining 冷却剩余秒数，error 错误
func (t *Tarpit) CheckCodeRateLimit(ctx context.Context, accountKey string, cooldown time.Duration, maxPerHour int) (remaining int, cooldownRemaining time.Duration, err error) {
	if t.rdb == nil {
		return maxPerHour, 0, nil
	}

	// 1. 检查冷却时间
	cooldownKey := fmt.Sprintf("tarpit:code_cooldown:%s", accountKey)
	ttl, err := t.rdb.TTL(ctx, cooldownKey).Result()
	if err == nil && ttl > 0 {
		return 0, ttl, fmt.Errorf("请等待 %d 秒后重试", int(ttl.Seconds()+1))
	}

	// 2. 检查每小时发送次数
	hourlyKey := fmt.Sprintf("tarpit:code_hourly:%s", accountKey)
	count, err := t.rdb.Get(ctx, hourlyKey).Int64()
	if err != nil && err != redis.Nil {
		return maxPerHour, 0, nil
	}
	remaining = maxPerHour - int(count)
	if remaining <= 0 {
		return 0, 0, fmt.Errorf("发送次数过多，请稍后再试")
	}

	return remaining, 0, nil
}

// RecordCodeSent 记录验证码已发送
func (t *Tarpit) RecordCodeSent(ctx context.Context, accountKey string, cooldown time.Duration) {
	if t.rdb == nil {
		return
	}

	// 设置冷却期
	cooldownKey := fmt.Sprintf("tarpit:code_cooldown:%s", accountKey)
	t.rdb.Set(ctx, cooldownKey, "1", cooldown)

	// 增加每小时计数
	hourlyKey := fmt.Sprintf("tarpit:code_hourly:%s", accountKey)
	t.rdb.Incr(ctx, hourlyKey)
	t.rdb.Expire(ctx, hourlyKey, time.Hour)
}
