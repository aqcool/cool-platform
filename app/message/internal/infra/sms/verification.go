package sms

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	// ErrProviderNotFound is returned when the provider is not found.
	ErrProviderNotFound = errors.New("sms provider not found")
	// ErrNoRecipients is returned when no recipients are specified.
	ErrNoRecipients = errors.New("no recipients specified")
	// ErrSendFailed is returned when sending SMS fails.
	ErrSendFailed = errors.New("failed to send sms")
	// ErrInvalidConfig is returned when the configuration is invalid.
	ErrInvalidConfig = errors.New("invalid sms configuration")
	// ErrCodeExpired is returned when the verification code is expired.
	ErrCodeExpired = errors.New("verification code expired")
	// ErrCodeInvalid is returned when the verification code is invalid.
	ErrCodeInvalid = errors.New("verification code invalid")
	// ErrRateLimitExceeded is returned when rate limit is exceeded.
	ErrRateLimitExceeded = errors.New("rate limit exceeded")
)

// VerificationConfig is the verification code configuration.
type VerificationConfig struct {
	CodeLength      int
	ExpireMinutes   int
	MaxSendPerHour  int
	MaxVerifyPerDay int
}

// VerificationManager manages verification codes.
type VerificationManager struct {
	redis  *redis.Client
	config VerificationConfig
}

// NewVerificationManager creates a new VerificationManager.
func NewVerificationManager(redisClient *redis.Client, config VerificationConfig) *VerificationManager {
	if config.CodeLength <= 0 {
		config.CodeLength = 6
	}
	if config.ExpireMinutes <= 0 {
		config.ExpireMinutes = 5
	}
	if config.MaxSendPerHour <= 0 {
		config.MaxSendPerHour = 3
	}
	if config.MaxVerifyPerDay <= 0 {
		config.MaxVerifyPerDay = 10
	}

	return &VerificationManager{
		redis:  redisClient,
		config: config,
	}
}

// GenerateCode generates a verification code.
func (m *VerificationManager) GenerateCode() (string, error) {
	const digits = "0123456789"
	code := make([]byte, m.config.CodeLength)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		code[i] = digits[n.Int64()]
	}
	return string(code), nil
}

// Store stores a verification code.
func (m *VerificationManager) Store(ctx context.Context, target, purpose, code string) error {
	key := m.getCodeKey(target, purpose)
	expire := time.Duration(m.config.ExpireMinutes) * time.Minute
	return m.redis.Set(ctx, key, code, expire).Err()
}

// Verify verifies a verification code.
func (m *VerificationManager) Verify(ctx context.Context, target, purpose, code string) (bool, error) {
	key := m.getCodeKey(target, purpose)

	// Get the stored code
	storedCode, err := m.redis.Get(ctx, key).Result()
	if err == redis.Nil {
		return false, ErrCodeExpired
	}
	if err != nil {
		return false, err
	}

	// Compare codes using constant-time comparison to prevent timing attacks
	if subtle.ConstantTimeCompare([]byte(storedCode), []byte(code)) != 1 {
		return false, ErrCodeInvalid
	}

	// Delete the code after successful verification
	m.redis.Del(ctx, key)

	return true, nil
}

// CheckSendRate checks if the send rate limit is exceeded.
func (m *VerificationManager) CheckSendRate(ctx context.Context, target string) (bool, error) {
	key := m.getSendCountKey(target)

	count, err := m.redis.Get(ctx, key).Int()
	if err != nil && err != redis.Nil {
		return false, err
	}

	return count < m.config.MaxSendPerHour, nil
}

// IncrementSendCount increments the send count.
func (m *VerificationManager) IncrementSendCount(ctx context.Context, target string) error {
	key := m.getSendCountKey(target)

	// Increment the count
	if err := m.redis.Incr(ctx, key).Err(); err != nil {
		return err
	}

	// Set expiry if this is the first increment
	ttl, _ := m.redis.TTL(ctx, key).Result()
	if ttl == -1 { // No expiry set
		m.redis.Expire(ctx, key, time.Hour)
	}

	return nil
}

// CheckVerifyRate checks if the verify rate limit is exceeded.
func (m *VerificationManager) CheckVerifyRate(ctx context.Context, target string) (bool, error) {
	key := m.getVerifyCountKey(target)

	count, err := m.redis.Get(ctx, key).Int()
	if err != nil && err != redis.Nil {
		return false, err
	}

	return count < m.config.MaxVerifyPerDay, nil
}

// IncrementVerifyCount increments the verify count.
func (m *VerificationManager) IncrementVerifyCount(ctx context.Context, target string) error {
	key := m.getVerifyCountKey(target)

	// Increment the count
	if err := m.redis.Incr(ctx, key).Err(); err != nil {
		return err
	}

	// Set expiry if this is the first increment (24 hours)
	ttl, _ := m.redis.TTL(ctx, key).Result()
	if ttl == -1 { // No expiry set
		m.redis.Expire(ctx, key, 24*time.Hour)
	}

	return nil
}

// getCodeKey returns the Redis key for storing a verification code.
func (m *VerificationManager) getCodeKey(target, purpose string) string {
	return fmt.Sprintf("verification:code:%s:%s", target, purpose)
}

// getSendCountKey returns the Redis key for tracking send count.
func (m *VerificationManager) getSendCountKey(target string) string {
	return fmt.Sprintf("verification:send:%s", target)
}

// getVerifyCountKey returns the Redis key for tracking verify count.
func (m *VerificationManager) getVerifyCountKey(target string) string {
	return fmt.Sprintf("verification:verify:%s", target)
}
