package auth

import (
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	// ErrTokenExpired 表示 Token 已过期
	ErrTokenExpired = errors.Unauthorized("TOKEN_EXPIRED", "Token has expired")
)

// parseJWTError 将 JWT 解析错误转换为 Kratos 错误
func parseJWTError(err error) *errors.Error {
	if err == nil {
		return nil
	}
	// 检查是否是 JWT 过期错误
	if errors.Is(err, jwt.ErrTokenExpired) {
		return ErrTokenExpired
	}
	// 检查其他 JWT 错误类型
	if errors.Is(err, jwt.ErrTokenMalformed) {
		return ErrUnauthorized
	}
	if errors.Is(err, jwt.ErrTokenNotValidYet) {
		return ErrUnauthorized
	}
	if errors.Is(err, jwt.ErrTokenSignatureInvalid) {
		return ErrUnauthorized
	}
	// 尝试从错误中提取 Kratos 错误
	if e := errors.FromError(err); e != nil && e.Code != 0 {
		return e
	}
	// 默认返回未授权错误
	return ErrUnauthorized
}

// GenerateToken generates a JWT token for the given username.
func GenerateToken(userID, tenantID int64, access Access, secret string, expiresAt time.Time) (string, error) {
	now := time.Now()
	claims := Auth{
		UserID:   userID,
		TenantID: tenantID,
		Access:   access,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Issuer:    "kratos",
			Subject:   "user",
			Audience:  []string{"admin"},
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// ParseToken parses the JWT token string and returns the Auth claims.
func ParseToken(tokenStr, secret string) (*Auth, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Auth{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, parseJWTError(err)
	}
	if !token.Valid {
		return nil, ErrUnauthorized
	}
	auth, ok := token.Claims.(*Auth)
	if !ok {
		return nil, ErrUnauthorized
	}
	return auth, nil
}
