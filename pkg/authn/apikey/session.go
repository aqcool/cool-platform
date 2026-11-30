package apikey

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

const SessionKeyPrefix = "apikey:session:v1:"

// Session 是 Gateway 验证 API Key 所需的最小运行时快照。
type Session struct {
	KeyID          int64      `json:"id"`
	TenantID       int64      `json:"tenant_id"`
	SecretHash     string     `json:"secret_hash"`
	Scopes         []string   `json:"scopes"`
	RateLimit      int        `json:"rate_limit"`
	AllowedIPs     []string   `json:"allowed_ips"`
	AllowedOrigins []string   `json:"allowed_origins"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	Status         int        `json:"status"`
}

// SessionDigest 返回不会暴露原始 API Key 的稳定标识。
func SessionDigest(rawKey string) string {
	digest := sha256.Sum256([]byte(rawKey))
	return hex.EncodeToString(digest[:])
}
