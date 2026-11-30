package authz

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/pkg/utility/utils"
	"github.com/redis/go-redis/v9"
)

const (
	// redisKeyPrefix is the Redis key prefix for role access policies.
	redisKeyPrefix = "role:policy:"
	// redisPubSubChannel is the Redis channel for policy update notifications.
	redisPubSubChannel = "role:policy:update"
	// defaultCacheTTL 限制本地策略的最长陈旧时间；即使 Pub/Sub 通知丢失，实例也会最终回源刷新。
	defaultCacheTTL = 5 * time.Minute
)

// PolicyChecker 使用本地缓存和 Redis 管理角色访问策略。
// Casbin matcher 位于请求热路径，本地 O(1) 查询避免每次授权都访问 Redis。
type PolicyChecker struct {
	cache    sync.Map // roleID int64 → *cacheEntry；entry.policy 为 nil 表示该角色无附加限制。
	cacheTTL time.Duration
	rdb      *redis.Client
	geoip    *utils.GeoIPService
	log      *slog.Logger
}

// cacheEntry wraps a cached policy with its expiration time.
type cacheEntry struct {
	policy    *AccessPolicy
	expiresAt time.Time
}

// NewPolicyChecker creates a new PolicyChecker.
// Redis is required when a policy is not already cached. GeoIP is only required
// when the resolved role policy contains a region restriction.
func NewPolicyChecker(rdb *redis.Client, geoip *utils.GeoIPService, logger *slog.Logger) *PolicyChecker {
	if logger == nil {
		logger = slog.Default()
	}
	return &PolicyChecker{
		cacheTTL: defaultCacheTTL,
		rdb:      rdb,
		geoip:    geoip,
		log:      logger.With("module", "authz.policy"),
	}
}

// IsTimeValid checks if the role's time policy allows access at the current moment.
func (pc *PolicyChecker) IsTimeValid(roleID int64) (bool, error) {
	policy, err := pc.getPolicy(roleID)
	if err != nil {
		return false, err
	}
	if policy == nil {
		return true, nil
	}
	return policy.Time.CheckTime(time.Now()), nil
}

// IsIPAllowed checks if the role's IP policy allows the given IP address.
func (pc *PolicyChecker) IsIPAllowed(roleID int64, ip string) (bool, error) {
	policy, err := pc.getPolicy(roleID)
	if err != nil {
		return false, err
	}
	if policy == nil {
		return true, nil
	}
	return policy.IP.CheckIP(ip), nil
}

// IsRegionAllowed checks if the role's region policy allows the given IP's country.
// Uses GeoIP to resolve the IP to a country code.
func (pc *PolicyChecker) IsRegionAllowed(roleID int64, ip string) (bool, error) {
	policy, err := pc.getPolicy(roleID)
	if err != nil {
		return false, err
	}
	if policy == nil || policy.Region.IsEmpty() {
		return true, nil
	}

	if ip == "" {
		return false, fmt.Errorf("region policy for role %d requires a client IP", roleID)
	}

	if pc.geoip == nil {
		return false, fmt.Errorf("region policy for role %d requires GeoIP", roleID)
	}

	loc, err := pc.geoip.Lookup(ip)
	if err != nil {
		return false, fmt.Errorf("lookup region for role %d: %w", roleID, err)
	}
	if loc == nil || loc.CountryCode == "" {
		return false, fmt.Errorf("lookup region for role %d returned no country", roleID)
	}

	return policy.Region.CheckRegion(loc.CountryCode), nil
}

// getPolicy retrieves the access policy from local cache, falling back to Redis.
func (pc *PolicyChecker) getPolicy(roleID int64) (*AccessPolicy, error) {
	// Check local cache first
	if cached, ok := pc.cache.Load(roleID); ok {
		entry := cached.(*cacheEntry)
		if time.Now().Before(entry.expiresAt) {
			return entry.policy, nil
		}
		// Expired: fall through to refresh from Redis
		pc.cache.Delete(roleID)
	}

	if pc.rdb == nil {
		return nil, fmt.Errorf("load policy for role %d: redis is not configured", roleID)
	}

	policy, err := pc.loadFromRedis(context.Background(), roleID)
	if err != nil {
		// 回源结果不可判断时不能把 nil 写入缓存；否则一次 Redis 故障会在整个 TTL 内被解释成“无限制”。
		return nil, fmt.Errorf("load policy for role %d: %w", roleID, err)
	}
	pc.cache.Store(roleID, &cacheEntry{policy: policy, expiresAt: time.Now().Add(pc.cacheTTL)})
	return policy, nil
}

// loadFromRedis loads a single role's policy from Redis.
func (pc *PolicyChecker) loadFromRedis(ctx context.Context, roleID int64) (*AccessPolicy, error) {
	key := redisKey(roleID)
	data, err := pc.rdb.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("redis get %s: %w", key, err)
	}

	var policy AccessPolicy
	if err := json.Unmarshal(data, &policy); err != nil {
		return nil, fmt.Errorf("unmarshal policy: %w", err)
	}
	if err := policy.Validate(); err != nil {
		return nil, fmt.Errorf("validate policy: %w", err)
	}

	if policy.IsEmpty() {
		return nil, nil
	}
	return &policy, nil
}

// UpdatePolicy updates the policy for a role in both local cache and Redis.
// It also publishes a notification so other instances refresh their cache.
func (pc *PolicyChecker) UpdatePolicy(ctx context.Context, roleID int64, policy *AccessPolicy) error {
	if pc.rdb == nil {
		return fmt.Errorf("update access policy: redis is not configured")
	}
	if err := policy.Validate(); err != nil {
		return fmt.Errorf("validate access policy for role %d: %w", roleID, err)
	}

	key := redisKey(roleID)
	var data []byte
	if policy == nil || policy.IsEmpty() {
	} else {
		var err error
		data, err = json.Marshal(policy)
		if err != nil {
			return fmt.Errorf("marshal access policy for role %d: %w", roleID, err)
		}
	}
	_, err := pc.rdb.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		if len(data) == 0 {
			pipe.Del(ctx, key)
		} else {
			// Redis 保存权威策略，不设置 TTL；本地缓存 TTL 只用于控制读取一致性。
			pipe.Set(ctx, key, data, 0)
		}
		pipe.Publish(ctx, redisPubSubChannel, strconv.FormatInt(roleID, 10))
		return nil
	})
	if err != nil {
		return fmt.Errorf("persist access policy for role %d: %w", roleID, err)
	}

	entry := &cacheEntry{policy: policy, expiresAt: time.Now().Add(pc.cacheTTL)}
	if policy == nil || policy.IsEmpty() {
		entry.policy = nil
	}
	pc.cache.Store(roleID, entry)
	return nil
}

// DeletePolicy removes a role's policy from cache and Redis.
func (pc *PolicyChecker) DeletePolicy(ctx context.Context, roleID int64) error {
	if pc.rdb == nil {
		return fmt.Errorf("delete access policy: redis is not configured")
	}
	_, err := pc.rdb.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.Del(ctx, redisKey(roleID))
		pipe.Publish(ctx, redisPubSubChannel, strconv.FormatInt(roleID, 10))
		return nil
	})
	if err != nil {
		return fmt.Errorf("delete access policy for role %d: %w", roleID, err)
	}
	pc.cache.Delete(roleID)
	return nil
}

// LoadAll preloads policies for multiple roles into the local cache.
// This is typically called at service startup.
func (pc *PolicyChecker) LoadAll(policies map[int64]*AccessPolicy) error {
	for roleID, policy := range policies {
		if err := policy.Validate(); err != nil {
			return fmt.Errorf("validate access policy for role %d: %w", roleID, err)
		}
		var p *AccessPolicy
		if policy != nil && !policy.IsEmpty() {
			p = policy
		}
		pc.cache.Store(roleID, &cacheEntry{policy: p, expiresAt: time.Now().Add(pc.cacheTTL)})
	}
	pc.log.Info(fmt.Sprintf("preloaded %d role policies", len(policies)))
	return nil
}

// LoadAllFromRedis loads all policies from Redis into local cache.
// Requires keyPattern matching roleID as suffix.
func (pc *PolicyChecker) LoadAllFromRedis(ctx context.Context) error {
	if pc.rdb == nil {
		return fmt.Errorf("load all policies: redis is not configured")
	}

	iter := pc.rdb.Scan(ctx, 0, redisKeyPrefix+"*", 100).Iterator()
	loaded := make(map[int64]*AccessPolicy)

	for iter.Next(ctx) {
		key := iter.Val()
		data, err := pc.rdb.Get(ctx, key).Bytes()
		if err == redis.Nil {
			// The key can be deleted between SCAN and GET.
			continue
		}
		if err != nil {
			return fmt.Errorf("redis get %s: %w", key, err)
		}

		roleID, err := parseRoleIDFromKey(key)
		if err != nil {
			return err
		}

		var policy AccessPolicy
		if err := json.Unmarshal(data, &policy); err != nil {
			return fmt.Errorf("unmarshal policy %s: %w", key, err)
		}
		if err := policy.Validate(); err != nil {
			return fmt.Errorf("validate policy %s: %w", key, err)
		}

		if policy.IsEmpty() {
			loaded[roleID] = nil
		} else {
			policyCopy := policy
			loaded[roleID] = &policyCopy
		}
	}

	if err := iter.Err(); err != nil {
		return fmt.Errorf("redis scan: %w", err)
	}

	return pc.LoadAll(loaded)
}

// SubscribeRefresh 订阅策略变更通知并刷新指定角色缓存。
// Pub/Sub 只加速跨实例生效，不承担可靠消息职责；通知丢失时由本地 TTL 保证最终回源。
// 本方法会阻塞，应由受生命周期管理的 goroutine 调用。
func (pc *PolicyChecker) SubscribeRefresh(ctx context.Context) {
	if pc.rdb == nil {
		return
	}

	sub := pc.rdb.Subscribe(ctx, redisPubSubChannel)
	defer sub.Close()

	ch := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			roleID, err := strconv.ParseInt(msg.Payload, 10, 64)
			if err != nil {
				continue
			}
			// 收到变更后先使旧值失效。若随后 Redis 回源失败，请求会继续回源并传播错误，
			// 不能继续使用可能为 nil 的旧缓存把新限制解释成“无限制”。
			pc.cache.Delete(roleID)
			policy, err := pc.loadFromRedis(ctx, roleID)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				pc.log.Warn(fmt.Sprintf("failed to refresh policy from redis for role %d: %v", roleID, err))
				continue
			}
			pc.cache.Store(roleID, &cacheEntry{policy: policy, expiresAt: time.Now().Add(pc.cacheTTL)})
		}
	}
}

// redisKey constructs the Redis key for a role's policy.
func redisKey(roleID int64) string {
	return fmt.Sprintf("%s%d", redisKeyPrefix, roleID)
}

// parseRoleIDFromKey extracts the role ID from a Redis key like "role:policy:123".
func parseRoleIDFromKey(key string) (int64, error) {
	prefix := redisKeyPrefix
	if len(key) <= len(prefix) {
		return 0, fmt.Errorf("invalid key format: %s", key)
	}
	return strconv.ParseInt(key[len(prefix):], 10, 64)
}
