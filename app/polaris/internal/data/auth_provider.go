package data

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/pkg/security"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

// AuthProviderSet 认证相关提供者
var AuthProviderSet = wire.NewSet(
	NewTokenRevocationRepo,
	NewLoginFlowStore,
	NewLoginLimiter,
	NewTarpit,
	NewOidcIssuer,
)

type tokenRevocationRepo struct {
	redis      *redis.Client
	refreshTTL time.Duration
}

const (
	accessRefreshKeyPrefix     = "token:access-refresh:"
	userTokenExpiryPrefix      = "token:user-max-expiry:"
	refreshFamilyKeyPrefix     = "refresh:family:"
	userRevocationMillisPrefix = "blacklist:user-ms:"
	sessionFamilyKeyPrefix     = "session:refresh-family:"
	familySessionKeyPrefix     = "refresh:family-session:"
)

var releaseRefreshLockScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
    return redis.call("DEL", KEYS[1])
end
return 0
`)

var registerTokenPairScript = redis.NewScript(`
local revoked_at_seconds_raw = redis.call("GET", KEYS[4])
local revoked_at_seconds = tonumber(revoked_at_seconds_raw)
if revoked_at_seconds_raw and not revoked_at_seconds then
    return redis.error_reply("invalid user revocation cutoff")
end
local revoked_at_ms_raw = redis.call("GET", KEYS[5])
local revoked_at_ms = tonumber(revoked_at_ms_raw)
if revoked_at_ms_raw and not revoked_at_ms then
    return redis.error_reply("invalid millisecond user revocation cutoff")
end
if not revoked_at_ms_raw and revoked_at_seconds then
    revoked_at_ms = revoked_at_seconds * 1000 + 999
end
if revoked_at_ms and tonumber(ARGV[3]) <= revoked_at_ms then
    return 0
end
if revoked_at_seconds and tonumber(ARGV[4]) <= revoked_at_seconds then
    return 0
end

local redis_time = redis.call("TIME")
local now_ms = tonumber(redis_time[1]) * 1000 + math.floor(tonumber(redis_time[2]) / 1000)
local pair_ttl = tonumber(ARGV[2]) - now_ms
if pair_ttl < 1 then
    return -1
end

local candidate = tonumber(ARGV[2])
local current_raw = redis.call("GET", KEYS[3])
local current = tonumber(current_raw)
if current_raw and not current then
    return redis.error_reply("invalid user token expiry")
end
local max_expiry = candidate
if current and current > max_expiry then
    max_expiry = current
end
local user_ttl = max_expiry - now_ms
if user_ttl < 1 then
    user_ttl = 1
end

-- Redis 脚本报错不会回滚已经执行的写操作。所有可失败的状态校验必须位于
-- 第一条 SET 之前，避免损坏 access-refresh / refresh-family 索引。
redis.call("SET", KEYS[1], ARGV[1], "PX", pair_ttl)
redis.call("SET", KEYS[2], ARGV[1], "PX", pair_ttl)
redis.call("SET", KEYS[3], tostring(max_expiry), "PX", user_ttl)

for i = 4, 5 do
    if redis.call("EXISTS", KEYS[i]) == 1 then
        local blacklist_ttl = redis.call("PTTL", KEYS[i])
        if blacklist_ttl >= 0 and blacklist_ttl < user_ttl then
            redis.call("PEXPIRE", KEYS[i], user_ttl)
        end
    end
end

if #KEYS >= 7 then
    redis.call("SET", KEYS[6], ARGV[1], "PX", pair_ttl)
    redis.call("SET", KEYS[7], KEYS[6], "PX", pair_ttl)
end
return 1
`)

var markRotatedScript = redis.NewScript(`
if redis.call("EXISTS", KEYS[1]) == 1 or redis.call("EXISTS", KEYS[6]) == 1 then
    return 0
end
local user_revoked_at_ms_raw = redis.call("GET", KEYS[8])
local user_revoked_at_ms = tonumber(user_revoked_at_ms_raw)
if user_revoked_at_ms_raw and not user_revoked_at_ms then
    return redis.error_reply("invalid millisecond user revocation cutoff")
end
if not user_revoked_at_ms_raw then
    local user_revoked_at_seconds_raw = redis.call("GET", KEYS[7])
    local user_revoked_at_seconds = tonumber(user_revoked_at_seconds_raw)
    if user_revoked_at_seconds_raw and not user_revoked_at_seconds then
        return redis.error_reply("invalid user revocation cutoff")
    end
    if user_revoked_at_seconds_raw then
        user_revoked_at_ms = user_revoked_at_seconds * 1000 + 999
    end
end
if user_revoked_at_ms and tonumber(ARGV[5]) <= user_revoked_at_ms then
    return 0
end

local redis_time = redis.call("TIME")
local now_ms = tonumber(redis_time[1]) * 1000 + math.floor(tonumber(redis_time[2]) / 1000)
local ttl = tonumber(ARGV[3]) - now_ms
local minimum_ttl = tonumber(ARGV[4])
if ttl < minimum_ttl then
    ttl = minimum_ttl
end
for i = 2, 5 do
    local current_ttl = redis.call("PTTL", KEYS[i])
    if current_ttl > ttl then
        ttl = current_ttl
    end
end

local session_key = redis.call("GET", KEYS[9])
if session_key then
    if string.sub(session_key, 1, string.len(ARGV[6])) ~= ARGV[6] then
        return redis.error_reply("invalid session family reverse mapping")
    end
    if redis.call("GET", session_key) ~= ARGV[1] then
        return redis.error_reply("inconsistent session family mapping")
    end
    local reverse_ttl = redis.call("PTTL", KEYS[9])
    if reverse_ttl > ttl then
        ttl = reverse_ttl
    end
    local session_ttl = redis.call("PTTL", session_key)
    if session_ttl > ttl then
        ttl = session_ttl
    end
end
if ttl < 1 then
    ttl = 1
end

redis.call("SET", KEYS[1], "1", "PX", ttl)
redis.call("SET", KEYS[2], ARGV[2], "PX", ttl)
redis.call("SET", KEYS[3], ARGV[2], "PX", ttl)
redis.call("SET", KEYS[4], ARGV[1], "PX", ttl)
redis.call("SET", KEYS[5], ARGV[1], "PX", ttl)
if session_key then
    redis.call("PEXPIRE", KEYS[9], ttl)
    redis.call("PEXPIRE", session_key, ttl)
end
return 1
`)

var trackUserTokenScript = redis.NewScript(`
local revoked_at_seconds_raw = redis.call("GET", KEYS[2])
local revoked_at_seconds = tonumber(revoked_at_seconds_raw)
if revoked_at_seconds_raw and not revoked_at_seconds then
    return redis.error_reply("invalid user revocation cutoff")
end
local revoked_at_ms_raw = redis.call("GET", KEYS[3])
local revoked_at_ms = tonumber(revoked_at_ms_raw)
if revoked_at_ms_raw and not revoked_at_ms then
    return redis.error_reply("invalid millisecond user revocation cutoff")
end
if not revoked_at_ms_raw and revoked_at_seconds then
    revoked_at_ms = revoked_at_seconds * 1000 + 999
end
if revoked_at_ms and tonumber(ARGV[2]) <= revoked_at_ms then
    return 0
end
if revoked_at_seconds and tonumber(ARGV[3]) <= revoked_at_seconds then
    return 0
end

local candidate = tonumber(ARGV[1])
local current_raw = redis.call("GET", KEYS[1])
local current = tonumber(current_raw)
if current_raw and not current then
    return redis.error_reply("invalid user token expiry")
end
local max_expiry = candidate
if current and current > max_expiry then
    max_expiry = current
end
local redis_time = redis.call("TIME")
local now_ms = tonumber(redis_time[1]) * 1000 + math.floor(tonumber(redis_time[2]) / 1000)
local ttl = max_expiry - now_ms
if ttl < 1 then
	return -1
end
redis.call("SET", KEYS[1], tostring(max_expiry), "PX", ttl)
for i = 2, 3 do
    if redis.call("EXISTS", KEYS[i]) == 1 then
        local blacklist_ttl = redis.call("PTTL", KEYS[i])
        if blacklist_ttl >= 0 and blacklist_ttl < ttl then
            redis.call("PEXPIRE", KEYS[i], ttl)
        end
    end
end
return 1
`)

var revokeUserScript = redis.NewScript(`
local redis_time = redis.call("TIME")
local now_seconds = tonumber(redis_time[1])
local now_ms = now_seconds * 1000 + math.floor(tonumber(redis_time[2]) / 1000)

local revoked_at_seconds = now_seconds
local current_seconds_raw = redis.call("GET", KEYS[2])
local current_seconds = tonumber(current_seconds_raw)
if current_seconds_raw and not current_seconds then
    return redis.error_reply("invalid user revocation cutoff")
end
if current_seconds and current_seconds > revoked_at_seconds then
    revoked_at_seconds = current_seconds
end

local current_ms_raw = redis.call("GET", KEYS[3])
local current_ms = tonumber(current_ms_raw)
if current_ms_raw and not current_ms then
    return redis.error_reply("invalid millisecond user revocation cutoff")
end
local revoked_at_ms = now_ms
if current_ms and current_ms > revoked_at_ms then
    revoked_at_ms = current_ms
elseif not current_ms and current_seconds then
    local legacy_cutoff_ms = current_seconds * 1000 + 999
    if legacy_cutoff_ms > revoked_at_ms then
        revoked_at_ms = legacy_cutoff_ms
    end
end
local seconds_floor_ms = revoked_at_seconds * 1000
if seconds_floor_ms > revoked_at_ms then
    revoked_at_ms = seconds_floor_ms
end

local ttl = tonumber(ARGV[1])
local max_expiry_raw = redis.call("GET", KEYS[1])
local max_expiry = tonumber(max_expiry_raw)
if max_expiry_raw and not max_expiry then
    return redis.error_reply("invalid user token expiry")
end
if max_expiry then
    local remaining = max_expiry - now_ms
    if remaining > ttl then
        ttl = remaining
    end
end
for i = 2, 3 do
    local current_ttl = redis.call("PTTL", KEYS[i])
    if current_ttl > ttl then
        ttl = current_ttl
    end
end
if ttl < 1 then
    ttl = 1
end
redis.call("SET", KEYS[2], tostring(revoked_at_seconds), "PX", ttl)
redis.call("SET", KEYS[3], tostring(revoked_at_ms), "PX", ttl)
return 1
`)

var revokeFamilyAndTokensScript = redis.NewScript(`
local redis_time = redis.call("TIME")
local now_ms = tonumber(redis_time[1]) * 1000 + math.floor(tonumber(redis_time[2]) / 1000)
local ttl = tonumber(ARGV[1]) - now_ms
local minimum_ttl = tonumber(ARGV[2])
if ttl < minimum_ttl then
    ttl = minimum_ttl
end
for i = 1, 3 do
    local current_ttl = redis.call("PTTL", KEYS[i])
    if current_ttl > ttl then
        ttl = current_ttl
    end
end
if ttl < 1 then
    ttl = 1
end
redis.call("SET", KEYS[1], "1", "PX", ttl)

local token_count = tonumber(ARGV[3])
for i = 1, token_count do
    local token_ttl = tonumber(ARGV[3 + i]) - now_ms
    local token_key = KEYS[3 + i]
    local current_ttl = redis.call("PTTL", token_key)
    if current_ttl > token_ttl then
        token_ttl = current_ttl
    end
    if token_ttl > 0 then
        redis.call("SET", token_key, "1", "PX", token_ttl)
    end
end
return 1
`)

func NewTokenRevocationRepo(redis *redis.Client, c *conf.Auth) biz.TokenRevocationRepo {
	refreshExpire := 7 * 24 * time.Hour
	if c.RefreshTokenExpire > 0 {
		refreshExpire = time.Duration(c.RefreshTokenExpire) * 24 * time.Hour
	}
	return &tokenRevocationRepo{redis: redis, refreshTTL: refreshExpire}
}

func (r *tokenRevocationRepo) Revoke(ctx context.Context, jti string, expiresAt time.Time) error {
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return nil
	}
	return r.redis.Set(ctx, "blacklist:token:"+jti, "1", ttl).Err()
}

func (r *tokenRevocationRepo) IsRevoked(ctx context.Context, jti string) (bool, error) {
	count, err := r.redis.Exists(ctx, "blacklist:token:"+jti).Result()
	return count > 0, err
}

func (r *tokenRevocationRepo) RevokeUser(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("user revocation requires a positive user ID")
	}
	ttlMilliseconds := r.refreshTTL.Milliseconds()
	if ttlMilliseconds < 1 {
		ttlMilliseconds = 1
	}
	user := strconv.FormatInt(userID, 10)
	return revokeUserScript.Run(ctx, r.redis, []string{
		userTokenExpiryPrefix + user,
		"blacklist:user:" + user,
		userRevocationMillisPrefix + user,
	}, ttlMilliseconds).Err()
}

func (r *tokenRevocationRepo) IsUserRevoked(ctx context.Context, userID int64, issuedAt time.Time) (bool, error) {
	millis, err := r.redis.Get(ctx, userRevocationMillisPrefix+strconv.FormatInt(userID, 10)).Int64()
	if err == nil {
		return issuedAt.UnixMilli() <= millis, nil
	}
	if err != redis.Nil {
		return false, err
	}
	value, err := r.redis.Get(ctx, fmt.Sprintf("blacklist:user:%d", userID)).Int64()
	if err == redis.Nil {
		return false, nil
	}
	return issuedAt.Unix() <= value, err
}

func (r *tokenRevocationRepo) FamilyForRefresh(ctx context.Context, refreshJTI string) (string, bool, error) {
	current := refreshJTI
	seen := make(map[string]struct{})
	for depth := 0; depth < 64; depth++ {
		if current == "" {
			return "", false, fmt.Errorf("refresh token rotation chain contains an empty JTI")
		}
		if _, exists := seen[current]; exists {
			return "", false, fmt.Errorf("refresh token rotation chain contains a cycle")
		}
		seen[current] = struct{}{}

		familyID, err := r.redis.Get(ctx, refreshFamilyKeyPrefix+current).Result()
		if err == nil {
			if familyID == "" {
				return "", false, fmt.Errorf("refresh token family mapping is empty")
			}
			return familyID, true, nil
		}
		if err != redis.Nil {
			return "", false, err
		}

		next, err := r.redis.Get(ctx, "rotated:"+current).Result()
		if err == redis.Nil {
			// 部署前签发的令牌没有新映射；调用方据此执行 legacy family 双读。
			return refreshJTI, false, nil
		}
		if err != nil {
			return "", false, err
		}
		current = next
	}
	return "", false, fmt.Errorf("refresh token rotation chain exceeds maximum depth")
}

func (r *tokenRevocationRepo) FamilyForSession(ctx context.Context, sessionID int64) (string, bool, error) {
	if sessionID <= 0 {
		return "", false, fmt.Errorf("session family lookup requires a positive session ID")
	}
	sessionKey := sessionFamilyKeyPrefix + strconv.FormatInt(sessionID, 10)
	familyID, err := r.redis.Get(ctx, sessionKey).Result()
	if err == redis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if familyID == "" {
		return "", false, nil
	}
	reverseSessionKey, err := r.redis.Get(ctx, familySessionKeyPrefix+familyID).Result()
	if err == redis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if reverseSessionKey != sessionKey {
		return "", false, nil
	}
	return familyID, true, nil
}

func (r *tokenRevocationRepo) SessionForFamily(ctx context.Context, familyID string) (int64, bool, error) {
	if familyID == "" {
		return 0, false, nil
	}
	sessionKey, err := r.redis.Get(ctx, familySessionKeyPrefix+familyID).Result()
	if err == redis.Nil {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	rawID, ok := strings.CutPrefix(sessionKey, sessionFamilyKeyPrefix)
	if !ok || rawID == "" {
		return 0, false, nil
	}
	sessionID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || sessionID <= 0 {
		return 0, false, nil
	}
	mappedFamily, err := r.redis.Get(ctx, sessionKey).Result()
	if err == redis.Nil {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	if mappedFamily != familyID {
		return 0, false, nil
	}
	return sessionID, true, nil
}

func (r *tokenRevocationRepo) MarkSessionActivityThrottled(ctx context.Context, sessionID int64, interval time.Duration) (bool, error) {
	if sessionID <= 0 {
		return false, nil
	}
	if interval <= 0 {
		interval = 2 * time.Minute
	}
	return r.redis.SetNX(ctx, "session:active-touch:"+strconv.FormatInt(sessionID, 10), "1", interval).Result()
}

func (r *tokenRevocationRepo) MarkRotated(ctx context.Context, familyID, oldJTI, newJTI string, userID int64, oldIssuedAt, accessExpiresAt, refreshExpiresAt time.Time) (bool, error) {
	if familyID == "" || oldJTI == "" || newJTI == "" || userID <= 0 || oldIssuedAt.IsZero() {
		return false, fmt.Errorf("refresh rotation requires family, JTIs, user and issue time")
	}
	maxExpiresAt := refreshExpiresAt
	if accessExpiresAt.After(maxExpiresAt) {
		maxExpiresAt = accessExpiresAt
	}
	minimumTTLMilliseconds := r.refreshTTL.Milliseconds()
	if minimumTTLMilliseconds < 1 {
		minimumTTLMilliseconds = 1
	}
	result, err := markRotatedScript.Run(ctx, r.redis, []string{
		"blacklist:token:" + oldJTI,
		"rotated:" + oldJTI,
		"family:" + familyID + ":latest",
		refreshFamilyKeyPrefix + oldJTI,
		refreshFamilyKeyPrefix + newJTI,
		"blacklist:family:" + familyID,
		"blacklist:user:" + strconv.FormatInt(userID, 10),
		userRevocationMillisPrefix + strconv.FormatInt(userID, 10),
		familySessionKeyPrefix + familyID,
	}, familyID, newJTI, maxExpiresAt.UnixMilli(), minimumTTLMilliseconds, oldIssuedAt.UnixMilli(), sessionFamilyKeyPrefix).Int()
	if err != nil {
		return false, err
	}
	return result == 1, nil
}

func (r *tokenRevocationRepo) RotatedTo(ctx context.Context, jti string) (string, error) {
	value, err := r.redis.Get(ctx, "rotated:"+jti).Result()
	if err == redis.Nil {
		return "", nil
	}
	return value, err
}

func (r *tokenRevocationRepo) RevokeFamily(ctx context.Context, familyID string, expiresAt time.Time) error {
	return r.RevokeFamilyAndTokens(ctx, familyID, expiresAt, nil)
}

func (r *tokenRevocationRepo) RevokeFamilyAndTokens(ctx context.Context, familyID string, expiresAt time.Time, tokens map[string]time.Time) error {
	if familyID == "" {
		return fmt.Errorf("family revocation requires a family ID")
	}
	minimumTTLMilliseconds := r.refreshTTL.Milliseconds()
	if minimumTTLMilliseconds < 1 {
		minimumTTLMilliseconds = 1
	}

	jtiList := make([]string, 0, len(tokens))
	for jti := range tokens {
		if jti != "" {
			jtiList = append(jtiList, jti)
		}
	}
	sort.Strings(jtiList)
	keys := []string{
		"blacklist:family:" + familyID,
		"family:" + familyID + ":latest",
		refreshFamilyKeyPrefix + familyID,
	}
	args := []any{expiresAt.UnixMilli(), minimumTTLMilliseconds, len(jtiList)}
	for _, jti := range jtiList {
		keys = append(keys, "blacklist:token:"+jti)
		args = append(args, tokens[jti].UnixMilli())
	}
	return revokeFamilyAndTokensScript.Run(ctx, r.redis, keys, args...).Err()
}

func (r *tokenRevocationRepo) IsFamilyRevoked(ctx context.Context, familyID string) (bool, error) {
	count, err := r.redis.Exists(ctx, "blacklist:family:"+familyID).Result()
	return count > 0, err
}

func (r *tokenRevocationRepo) AcquireRefreshLock(ctx context.Context, jti string, ttl time.Duration) (string, bool, error) {
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	ownerBytes := make([]byte, 16)
	if _, err := rand.Read(ownerBytes); err != nil {
		return "", false, fmt.Errorf("生成刷新锁 owner: %w", err)
	}
	owner := hex.EncodeToString(ownerBytes)
	locked, err := r.redis.SetNX(ctx, "lock:refresh:"+jti, owner, ttl).Result()
	return owner, locked, err
}

func (r *tokenRevocationRepo) ReleaseRefreshLock(ctx context.Context, jti, owner string) error {
	return releaseRefreshLockScript.Run(ctx, r.redis, []string{"lock:refresh:" + jti}, owner).Err()
}

func (r *tokenRevocationRepo) RegisterTokenPair(ctx context.Context, registration biz.TokenPairRegistration) (bool, error) {
	if registration.UserID <= 0 || registration.AccessJTI == "" || registration.RefreshJTI == "" || registration.GrantIssuedAt.IsZero() || registration.TokenIssuedAt.IsZero() {
		return false, fmt.Errorf("token pair registration requires user ID, both JTIs, grant time and token issue time")
	}
	if registration.SessionID < 0 {
		return false, fmt.Errorf("token pair registration has an invalid session ID")
	}
	maxExpiresAt := registration.RefreshExpiresAt
	if registration.AccessExpiresAt.After(maxExpiresAt) {
		maxExpiresAt = registration.AccessExpiresAt
	}
	if !maxExpiresAt.After(time.Now()) {
		return false, fmt.Errorf("token pair registration requires a future expiration")
	}
	user := strconv.FormatInt(registration.UserID, 10)
	keys := []string{
		accessRefreshKeyPrefix + registration.AccessJTI,
		refreshFamilyKeyPrefix + registration.RefreshJTI,
		userTokenExpiryPrefix + user,
		"blacklist:user:" + user,
		userRevocationMillisPrefix + user,
	}
	if registration.SessionID > 0 {
		sessionKey := sessionFamilyKeyPrefix + strconv.FormatInt(registration.SessionID, 10)
		keys = append(keys, sessionKey, familySessionKeyPrefix+registration.RefreshJTI)
	}
	result, err := registerTokenPairScript.Run(
		ctx,
		r.redis,
		keys,
		registration.RefreshJTI,
		maxExpiresAt.UnixMilli(),
		registration.GrantIssuedAt.UnixMilli(),
		registration.TokenIssuedAt.Unix(),
	).Int()
	if err != nil {
		return false, err
	}
	if result < 0 {
		return false, fmt.Errorf("token pair registration expiration has elapsed")
	}
	return result == 1, nil
}

func (r *tokenRevocationRepo) TrackUserToken(ctx context.Context, userID int64, expiresAt, grantIssuedAt, tokenIssuedAt time.Time) (bool, error) {
	if userID <= 0 || !expiresAt.After(time.Now()) || grantIssuedAt.IsZero() || tokenIssuedAt.IsZero() {
		return false, fmt.Errorf("user token tracking requires a user, grant time, token issue time and future expiration")
	}
	user := strconv.FormatInt(userID, 10)
	result, err := trackUserTokenScript.Run(ctx, r.redis, []string{
		userTokenExpiryPrefix + user,
		"blacklist:user:" + user,
		userRevocationMillisPrefix + user,
	}, expiresAt.UnixMilli(), grantIssuedAt.UnixMilli(), tokenIssuedAt.Unix()).Int()
	if err != nil {
		return false, err
	}
	if result < 0 {
		return false, fmt.Errorf("user token tracking expiration has elapsed")
	}
	return result == 1, nil
}

func (r *tokenRevocationRepo) RefreshForAccess(ctx context.Context, accessJTI string) (string, time.Time, error) {
	if accessJTI == "" {
		return "", time.Time{}, nil
	}
	key := accessRefreshKeyPrefix + accessJTI
	refreshJTI, err := r.redis.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", time.Time{}, nil
	}
	if err != nil {
		return "", time.Time{}, err
	}
	ttl, err := r.redis.PTTL(ctx, key).Result()
	if err != nil {
		return "", time.Time{}, err
	}
	if ttl <= 0 {
		ttl = r.refreshTTL
	}
	return refreshJTI, time.Now().Add(ttl), nil
}

// NewLoginLimiter 创建登录失败限制器
func NewLoginLimiter(redis *redis.Client, c *conf.Auth) *security.LoginLimiter {
	maxFails := 5
	lockDuration := 15 * time.Minute
	captchaDuration := 60 * time.Minute

	if c.MaxLoginFails > 0 {
		maxFails = int(c.MaxLoginFails)
	}
	if c.LockDuration > 0 {
		lockDuration = time.Duration(c.LockDuration) * time.Minute
	}
	if c.CaptchaDuration > 0 {
		captchaDuration = time.Duration(c.CaptchaDuration) * time.Minute
	}

	return security.NewLoginLimiter(redis, maxFails, lockDuration, captchaDuration)
}

// NewTarpit 创建 Tarpit 延迟机制
func NewTarpit(redis *redis.Client, logger *slog.Logger) *security.Tarpit {
	cfg := security.DefaultTarpitConfig()
	return security.NewTarpit(redis, cfg, logger)
}

// NewOidcIssuer 提供OIDC Issuer字符串
func NewOidcIssuer(c *conf.Auth) string {
	return c.OidcIssuer
}

// ==================== 登录流程存储 ====================

const (
	loginFlowStateKeyPrefix    = "login_flow:"
	passwordResetCodeKeyPrefix = "pwd_reset_code:"
	contactVerifyCodeKeyPrefix = "contact_verify_code:"
	registerCodeKeyPrefix      = "register_code:"
	registerHourlyKeyPrefix    = "register_hourly:"
	inviteTokenKeyPrefix       = "account_invite:"
)

type loginFlowStore struct {
	rdb *redis.Client
}

// NewLoginFlowStore 创建基于 Redis 的登录流程与频控存储
func NewLoginFlowStore(rdb *redis.Client) biz.LoginFlowStore {
	if rdb == nil {
		return nil
	}
	return &loginFlowStore{rdb: rdb}
}

func (s *loginFlowStore) GetFlowState(ctx context.Context, sessionToken string) ([]byte, bool, error) {
	data, err := s.rdb.Get(ctx, loginFlowStateKeyPrefix+sessionToken).Bytes()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func (s *loginFlowStore) SaveFlowState(ctx context.Context, sessionToken string, data []byte, ttl time.Duration) error {
	return s.rdb.Set(ctx, loginFlowStateKeyPrefix+sessionToken, data, ttl).Err()
}

func (s *loginFlowStore) DeleteFlowState(ctx context.Context, sessionToken string) error {
	return s.rdb.Del(ctx, loginFlowStateKeyPrefix+sessionToken).Err()
}

func (s *loginFlowStore) GetCodeHourlyCount(ctx context.Context, accountID int64, codeType string) (int64, error) {
	key := fmt.Sprintf("code_hourly:%d:%s", accountID, codeType)
	count, err := s.rdb.Get(ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	return count, err
}

func (s *loginFlowStore) IncrCodeHourlyCount(ctx context.Context, accountID int64, codeType string, ttl time.Duration) error {
	key := fmt.Sprintf("code_hourly:%d:%s", accountID, codeType)
	pipe := s.rdb.Pipeline()
	pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, ttl)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *loginFlowStore) GetResetCode(ctx context.Context, key string) ([]byte, bool, error) {
	data, err := s.rdb.Get(ctx, passwordResetCodeKeyPrefix+key).Bytes()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func (s *loginFlowStore) SaveResetCode(ctx context.Context, key string, data []byte, ttl time.Duration) error {
	return s.rdb.Set(ctx, passwordResetCodeKeyPrefix+key, data, ttl).Err()
}

func (s *loginFlowStore) DeleteResetCode(ctx context.Context, key string) error {
	return s.rdb.Del(ctx, passwordResetCodeKeyPrefix+key).Err()
}

func (s *loginFlowStore) GetContactVerifyCode(ctx context.Context, key string) ([]byte, bool, error) {
	data, err := s.rdb.Get(ctx, contactVerifyCodeKeyPrefix+key).Bytes()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func (s *loginFlowStore) SaveContactVerifyCode(ctx context.Context, key string, data []byte, ttl time.Duration) error {
	return s.rdb.Set(ctx, contactVerifyCodeKeyPrefix+key, data, ttl).Err()
}

func (s *loginFlowStore) DeleteContactVerifyCode(ctx context.Context, key string) error {
	return s.rdb.Del(ctx, contactVerifyCodeKeyPrefix+key).Err()
}

func (s *loginFlowStore) GetRegisterCode(ctx context.Context, key string) ([]byte, bool, error) {
	data, err := s.rdb.Get(ctx, registerCodeKeyPrefix+key).Bytes()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func (s *loginFlowStore) SaveRegisterCode(ctx context.Context, key string, data []byte, ttl time.Duration) error {
	return s.rdb.Set(ctx, registerCodeKeyPrefix+key, data, ttl).Err()
}

func (s *loginFlowStore) DeleteRegisterCode(ctx context.Context, key string) error {
	return s.rdb.Del(ctx, registerCodeKeyPrefix+key).Err()
}

func (s *loginFlowStore) GetRegisterHourlyCount(ctx context.Context, key string) (int64, error) {
	count, err := s.rdb.Get(ctx, registerHourlyKeyPrefix+key).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	return count, err
}

func (s *loginFlowStore) IncrRegisterHourlyCount(ctx context.Context, key string, ttl time.Duration) error {
	fullKey := registerHourlyKeyPrefix + key
	pipe := s.rdb.Pipeline()
	pipe.Incr(ctx, fullKey)
	pipe.Expire(ctx, fullKey, ttl)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *loginFlowStore) GetInviteToken(ctx context.Context, token string) ([]byte, bool, error) {
	data, err := s.rdb.Get(ctx, inviteTokenKeyPrefix+token).Bytes()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func (s *loginFlowStore) SaveInviteToken(ctx context.Context, token string, data []byte, ttl time.Duration) error {
	return s.rdb.Set(ctx, inviteTokenKeyPrefix+token, data, ttl).Err()
}

func (s *loginFlowStore) DeleteInviteToken(ctx context.Context, token string) error {
	return s.rdb.Del(ctx, inviteTokenKeyPrefix+token).Err()
}

// ==================== 风险评估状态存储 ====================

type riskStateStore struct {
	rdb *redis.Client
}

func newRiskStateStore(rdb *redis.Client) biz.RiskStateStore {
	return &riskStateStore{rdb: rdb}
}

func (s *riskStateStore) GetFailCount(ctx context.Context, userID int64) (int, error) {
	key := fmt.Sprintf("login_fail:%d", userID)
	count, err := s.rdb.Get(ctx, key).Int()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (s *riskStateStore) IncrementFailCount(ctx context.Context, userID int64, ttl time.Duration) error {
	key := fmt.Sprintf("login_fail:%d", userID)
	pipe := s.rdb.Pipeline()
	pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, ttl)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *riskStateStore) ClearFailCount(ctx context.Context, userID int64) error {
	key := fmt.Sprintf("login_fail:%d", userID)
	return s.rdb.Del(ctx, key).Err()
}

func (s *riskStateStore) HasKnownIP(ctx context.Context, userID int64, ip string) (bool, error) {
	key := fmt.Sprintf("user_ips:%d", userID)
	return s.rdb.SIsMember(ctx, key, ip).Result()
}

func (s *riskStateStore) AddKnownIP(ctx context.Context, userID int64, ip string, ttl time.Duration) error {
	key := fmt.Sprintf("user_ips:%d", userID)
	pipe := s.rdb.Pipeline()
	pipe.SAdd(ctx, key, ip)
	pipe.Expire(ctx, key, ttl)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *riskStateStore) GetLastGeo(ctx context.Context, userID int64) (string, bool, error) {
	key := fmt.Sprintf("user_last_geo:%d", userID)
	val, err := s.rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

func (s *riskStateStore) SetLastGeo(ctx context.Context, userID int64, geoData string, ttl time.Duration) error {
	key := fmt.Sprintf("user_last_geo:%d", userID)
	return s.rdb.Set(ctx, key, geoData, ttl).Err()
}
