package authn

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	pkgAuthn "github.com/aqcool/cool-platform/pkg/authn"
	pkgAPIKey "github.com/aqcool/cool-platform/pkg/authn/apikey"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

const (
	defaultAPIKeyRateLimit = 100
	apiKeyRateLimitWindow  = time.Minute
	apiKeyRateLimitPrefix  = "apikey:ratelimit:"
)

var apiKeyRateLimitScript = redis.NewScript(`
local count = redis.call("INCR", KEYS[1])
if count == 1 then
    redis.call("EXPIRE", KEYS[1], ARGV[1])
end
return count
`)

type apiKeyVerifier struct {
	redis *redis.Client
	now   func() time.Time
}

func newAPIKeyVerifier(redisClient *redis.Client) *apiKeyVerifier {
	return &apiKeyVerifier{redis: redisClient, now: time.Now}
}

func (v *apiKeyVerifier) verify(req *http.Request) (pkgAuthn.Claims, *authError) {
	rawKey := req.Header.Get(headerAPIKey)
	secret := req.Header.Get(headerAPISecret)
	if secret == "" {
		return pkgAuthn.Claims{}, unauthorized("missing_api_secret")
	}

	redisKey := pkgAPIKey.SessionKeyPrefix + pkgAPIKey.SessionDigest(rawKey)
	payload, err := v.redis.Get(req.Context(), redisKey).Bytes()
	if errors.Is(err, redis.Nil) {
		return pkgAuthn.Claims{}, unauthorized("invalid_api_key")
	}
	if err != nil {
		return pkgAuthn.Claims{}, unavailable("api_key_store_unavailable", err)
	}
	var session pkgAPIKey.Session
	if err := json.Unmarshal(payload, &session); err != nil {
		return pkgAuthn.Claims{}, unavailable("api_key_session_invalid", err)
	}
	if session.KeyID <= 0 || session.TenantID <= 0 || session.SecretHash == "" {
		return pkgAuthn.Claims{}, unavailable("api_key_session_invalid", errors.New("incomplete API key session"))
	}
	if session.Status != 1 {
		return pkgAuthn.Claims{}, unauthorized("api_key_disabled")
	}
	if session.ExpiresAt != nil && !session.ExpiresAt.After(v.now()) {
		return pkgAuthn.Claims{}, unauthorized("api_key_expired")
	}
	if _, err := bcrypt.Cost([]byte(session.SecretHash)); err != nil {
		return pkgAuthn.Claims{}, unavailable("api_key_hash_invalid", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(session.SecretHash), []byte(secret)); err != nil {
		return pkgAuthn.Claims{}, unauthorized("invalid_api_secret")
	}

	clientIP := remoteIP(req.RemoteAddr)
	if !ipAllowed(clientIP, session.AllowedIPs) {
		return pkgAuthn.Claims{}, forbidden("api_key_ip_not_allowed")
	}
	if !originAllowed(req.Header.Get("Origin"), session.AllowedOrigins) {
		return pkgAuthn.Claims{}, forbidden("api_key_origin_not_allowed")
	}
	if rateErr := v.checkRateLimit(req, session.KeyID, session.RateLimit); rateErr != nil {
		return pkgAuthn.Claims{}, rateErr
	}

	identity := pkgAuthn.Claims{
		SubjectType: pkgAuthn.SubjectAPIKey,
		SubjectID:   strconv.FormatInt(session.KeyID, 10),
		TenantID:    session.TenantID,
		Scopes:      append([]string(nil), session.Scopes...),
	}
	if session.ExpiresAt != nil {
		identity.ExpiresAt = *session.ExpiresAt
	}
	return identity, nil
}

func (v *apiKeyVerifier) checkRateLimit(req *http.Request, keyID int64, limit int) *authError {
	if limit <= 0 {
		limit = defaultAPIKeyRateLimit
	}
	count, err := apiKeyRateLimitScript.Run(
		req.Context(),
		v.redis,
		[]string{apiKeyRateLimitPrefix + strconv.FormatInt(keyID, 10)},
		int(apiKeyRateLimitWindow/time.Second),
	).Int64()
	if err != nil {
		return unavailable("api_key_rate_limit_unavailable", err)
	}
	if count > int64(limit) {
		return tooManyRequests("api_key_rate_limited")
	}
	return nil
}

func remoteIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err == nil {
		return host
	}
	return remoteAddr
}

func ipAllowed(clientIP string, allowlist []string) bool {
	if len(allowlist) == 0 {
		return true
	}
	ip := net.ParseIP(clientIP)
	if ip == nil {
		return false
	}
	for _, allowed := range allowlist {
		allowed = strings.TrimSpace(allowed)
		if allowedIP := net.ParseIP(allowed); allowedIP != nil && allowedIP.Equal(ip) {
			return true
		}
		_, network, err := net.ParseCIDR(allowed)
		if err == nil && network.Contains(ip) {
			return true
		}
	}
	return false
}

func originAllowed(origin string, allowlist []string) bool {
	if len(allowlist) == 0 || origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return false
	}
	for _, allowed := range allowlist {
		allowed = strings.TrimSpace(allowed)
		if allowed == "*" || strings.EqualFold(strings.TrimSuffix(origin, "/"), strings.TrimSuffix(allowed, "/")) {
			return true
		}
		if strings.HasPrefix(allowed, "*.") {
			domain := strings.TrimPrefix(strings.ToLower(allowed), "*.")
			host := strings.ToLower(parsed.Hostname())
			if strings.HasSuffix(host, "."+domain) {
				return true
			}
		}
	}
	return false
}
