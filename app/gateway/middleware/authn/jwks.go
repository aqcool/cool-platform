package authn

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/app/gateway/middleware"
	"golang.org/x/sync/singleflight"
)

var (
	errUnknownKey      = errors.New("JWT signing key is unknown")
	errJWKSUnavailable = errors.New("JWKS is unavailable")
)

const unknownKeyRefreshInterval = 30 * time.Second

type jwk struct {
	KeyType   string `json:"kty"`
	KeyID     string `json:"kid"`
	Algorithm string `json:"alg"`
	Use       string `json:"use"`
	Modulus   string `json:"n"`
	Exponent  string `json:"e"`
}

type jwksDocument struct {
	Keys []jwk `json:"keys"`
}

type jwksCache struct {
	url          string
	client       *http.Client
	cacheTTL     time.Duration
	maxStale     time.Duration
	logger       *slog.Logger
	now          func() time.Time
	refreshGroup singleflight.Group

	mu                    sync.RWMutex
	keys                  map[string]*rsa.PublicKey
	lastSuccess           time.Time
	lastUnknownKeyRefresh time.Time
	lastUnknownKeyError   error
}

func newJWKSCache(url string, cacheTTL, maxStale time.Duration, logger *slog.Logger) (*jwksCache, error) {
	if url == "" {
		return nil, errors.New("auth.jwt.jwks_url is required")
	}
	if cacheTTL < 0 {
		return nil, errors.New("auth.jwt.cache_ttl cannot be negative")
	}
	if cacheTTL == 0 {
		cacheTTL = 55 * time.Minute
	}
	if maxStale < 0 {
		return nil, errors.New("auth.jwt.max_stale cannot be negative")
	}
	if maxStale == 0 {
		maxStale = 24 * time.Hour
	}
	if maxStale < cacheTTL {
		return nil, errors.New("auth.jwt.max_stale must not be shorter than cache_ttl")
	}
	if logger == nil {
		logger = slog.Default()
	}
	cache := &jwksCache{
		url:      url,
		client:   &http.Client{Timeout: 10 * time.Second},
		cacheTTL: cacheTTL,
		maxStale: maxStale,
		logger:   logger,
		now:      time.Now,
		keys:     make(map[string]*rsa.PublicKey),
	}
	// 启动时必须建立可用的验签根，避免 Gateway 以不可判定的安全状态对外服务。
	if err := cache.refresh(context.Background()); err != nil {
		return nil, fmt.Errorf("preload JWKS: %w", err)
	}
	return cache, nil
}

func (c *jwksCache) get(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	if kid == "" {
		return nil, errUnknownKey
	}
	now := c.now()
	key, found, age := c.snapshot(kid, now)
	if found && age <= c.cacheTTL {
		return key, nil
	}

	_, refreshErr, _ := c.refreshGroup.Do("jwks", func() (any, error) {
		if !found {
			return nil, c.refreshUnknownKey(ctx, now)
		}
		return nil, c.refresh(ctx)
	})

	refreshedKey, refreshedFound, refreshedAge := c.snapshot(kid, c.now())
	if refreshErr == nil {
		if refreshedFound {
			return refreshedKey, nil
		}
		// 成功刷新的完整 JWKS 仍无 kid，说明该令牌的签名密钥不被信任。
		return nil, errUnknownKey
	}
	if errors.Is(refreshErr, errUnknownKey) {
		// 未知 kid 刷新节流可能与一个已缓存 kid 的过期刷新合并；这种情况下
		// 仍可使用未超过最大陈旧时间的既有密钥，不能把合法 token 误报为未知 kid。
		if refreshedFound && refreshedAge <= c.maxStale {
			return refreshedKey, nil
		}
		return nil, errUnknownKey
	}
	if refreshedFound && refreshedAge <= c.maxStale {
		errType, errMessage := middleware.SafeErrorForLog(refreshErr)
		c.logger.Warn("using stale JWKS key after refresh failure", "age", refreshedAge, "error_type", errType, "error", errMessage)
		return refreshedKey, nil
	}
	return nil, fmt.Errorf("%w: %w", errJWKSUnavailable, refreshErr)
}

func (c *jwksCache) refreshUnknownKey(ctx context.Context, now time.Time) error {
	c.mu.Lock()
	if now.Sub(c.lastUnknownKeyRefresh) < unknownKeyRefreshInterval {
		lastErr := c.lastUnknownKeyError
		c.mu.Unlock()
		if lastErr != nil {
			return lastErr
		}
		return errUnknownKey
	}
	c.lastUnknownKeyRefresh = now
	c.mu.Unlock()

	err := c.refresh(ctx)
	c.mu.Lock()
	c.lastUnknownKeyError = err
	c.mu.Unlock()
	return err
}

func (c *jwksCache) snapshot(kid string, now time.Time) (*rsa.PublicKey, bool, time.Duration) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	key, found := c.keys[kid]
	if c.lastSuccess.IsZero() {
		return key, found, time.Duration(1<<63 - 1)
	}
	return key, found, now.Sub(c.lastSuccess)
}

func (c *jwksCache) refresh(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("JWKS endpoint returned status %d", resp.StatusCode)
	}

	var document jwksDocument
	decoder := json.NewDecoder(io.LimitReader(resp.Body, 1<<20))
	if err := decoder.Decode(&document); err != nil {
		return fmt.Errorf("decode JWKS: %w", err)
	}
	keys := make(map[string]*rsa.PublicKey)
	for _, item := range document.Keys {
		if item.KeyType != "RSA" || item.Use != "sig" || item.Algorithm != "RS256" ||
			item.KeyID == "" || item.Modulus == "" || item.Exponent == "" {
			continue
		}
		if _, duplicate := keys[item.KeyID]; duplicate {
			continue
		}
		publicKey, err := rsaPublicKey(item)
		if err != nil {
			c.logger.Warn("ignoring invalid JWK", "kid", item.KeyID, "error", err)
			continue
		}
		keys[item.KeyID] = publicKey
	}
	if len(keys) == 0 {
		return errors.New("JWKS contains no valid RS256 signing key")
	}

	c.mu.Lock()
	c.keys = keys
	c.lastSuccess = c.now()
	c.lastUnknownKeyError = nil
	c.mu.Unlock()
	c.logger.Info("JWKS refreshed", "key_count", len(keys))
	return nil
}

func rsaPublicKey(item jwk) (*rsa.PublicKey, error) {
	modulus, err := base64.RawURLEncoding.DecodeString(item.Modulus)
	if err != nil || len(modulus) == 0 {
		return nil, errors.New("invalid RSA modulus")
	}
	exponentBytes, err := base64.RawURLEncoding.DecodeString(item.Exponent)
	if err != nil || len(exponentBytes) == 0 {
		return nil, errors.New("invalid RSA exponent")
	}
	n := new(big.Int).SetBytes(modulus)
	eValue := new(big.Int).SetBytes(exponentBytes)
	if n.Sign() <= 0 || n.BitLen() < 2048 || !eValue.IsInt64() {
		return nil, errors.New("invalid RSA public key")
	}
	e := eValue.Int64()
	if e < 3 || e > int64(^uint(0)>>1) || e%2 == 0 {
		return nil, errors.New("invalid RSA exponent")
	}
	return &rsa.PublicKey{N: n, E: int(e)}, nil
}
