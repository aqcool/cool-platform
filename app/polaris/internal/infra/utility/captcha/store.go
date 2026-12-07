package captcha

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStore Redis 缓存实现
type RedisStore struct {
	client redis.Cmdable
	prefix string
	ttl    time.Duration
}

// NewRedisStore 创建 Redis 缓存实例
func NewRedisStore(client redis.Cmdable, prefix string, ttl time.Duration) *RedisStore {
	return &RedisStore{
		client: client,
		prefix: prefix,
		ttl:    ttl,
	}
}

func (r *RedisStore) Set(ctx context.Context, key string, value string) error {
	if r.client == nil {
		return fmt.Errorf("redis client is not initialized")
	}
	realKey := r.prefix + key
	return r.client.Set(ctx, realKey, value, r.ttl).Err()
}

func (r *RedisStore) Get(ctx context.Context, key string, clear bool) (string, error) {
	if r.client == nil {
		return "", fmt.Errorf("redis client is not initialized")
	}
	realKey := key
	if len(key) >= len(r.prefix) && key[:len(r.prefix)] == r.prefix {
		// Key already has prefix
		realKey = key
	} else {
		realKey = r.prefix + key
	}
	var (
		val string
		err error
	)
	if clear {
		val, err = r.client.GetDel(ctx, realKey).Result()
	} else {
		val, err = r.client.Get(ctx, realKey).Result()
	}
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get captcha: %w", err)
	}
	return val, nil
}
