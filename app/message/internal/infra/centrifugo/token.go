
package centrifugo

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenClaims represents the JWT claims for Centrifugo.
type TokenClaims struct {
	Sub        string                 `json:"sub"`         // User ID
	Exp        int64                  `json:"exp"`         // Expiration time
	Channels   []string               `json:"channels,omitempty"` // Channels to subscribe
	Meta       map[string]interface{} `json:"meta,omitempty"` // Custom metadata
	jwt.RegisteredClaims
}

// ChannelTokenClaims represents the JWT claims for a channel subscription token.
type ChannelTokenClaims struct {
	Channel string `json:"channel"`
	Client  string `json:"client"`
	Exp     int64  `json:"exp"`
	jwt.RegisteredClaims
}

// TokenGenerator generates JWT tokens for Centrifugo.
type TokenGenerator struct {
	secret     []byte
	expiration time.Duration
}

// NewTokenGenerator creates a new TokenGenerator.
func NewTokenGenerator(secret string, expiration time.Duration) *TokenGenerator {
	if expiration == 0 {
		expiration = 24 * time.Hour
	}
	return &TokenGenerator{
		secret:     []byte(secret),
		expiration: expiration,
	}
}

// GenerateUserToken generates a JWT token for a user.
func (g *TokenGenerator) GenerateUserToken(userID string, channels []string, meta map[string]interface{}) (string, error) {
	now := time.Now()
	exp := now.Add(g.expiration)

	claims := TokenClaims{
		Sub:      userID,
		Exp:      exp.Unix(),
		Channels: channels,
		Meta:     meta,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(g.secret)
}

// GenerateUserTokenWithExpiration generates a JWT token for a user with custom expiration.
func (g *TokenGenerator) GenerateUserTokenWithExpiration(userID string, channels []string, meta map[string]interface{}, exp time.Time) (string, error) {
	claims := TokenClaims{
		Sub:      userID,
		Exp:      exp.Unix(),
		Channels: channels,
		Meta:     meta,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(g.secret)
}

// GenerateChannelToken generates a JWT token for channel subscription.
func (g *TokenGenerator) GenerateChannelToken(channel, clientID string) (string, error) {
	now := time.Now()
	exp := now.Add(g.expiration)

	claims := ChannelTokenClaims{
		Channel: channel,
		Client:  clientID,
		Exp:     exp.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(g.secret)
}

// GenerateChannelTokenWithExpiration generates a JWT token for channel subscription with custom expiration.
func (g *TokenGenerator) GenerateChannelTokenWithExpiration(channel, clientID string, exp time.Time) (string, error) {
	claims := ChannelTokenClaims{
		Channel: channel,
		Client:  clientID,
		Exp:     exp.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(g.secret)
}

// VerifyToken verifies a JWT token and returns the claims.
func (g *TokenGenerator) VerifyToken(tokenString string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return g.secret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*TokenClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// VerifyChannelToken verifies a channel token and returns the claims.
func (g *TokenGenerator) VerifyChannelToken(tokenString string) (*ChannelTokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &ChannelTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return g.secret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*ChannelTokenClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}