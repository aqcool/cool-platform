package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	httpm "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/golang-jwt/jwt/v5"
)

// DBKeyVerifier 数据库密钥验证器接口
type DBKeyVerifier interface {
	// GetPublicKeyByKid 根据 kid 获取公钥
	GetPublicKeyByKid(ctx context.Context, kid string) (interface{}, error)
}

// MiddlewareWithDBKeyVerifier 创建使用数据库密钥的验证 middleware
func MiddlewareWithDBKeyVerifier(verifier DBKeyVerifier) httpm.FilterFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if IsCORSPreflight(r) || IsPublicPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			var tokenStr string
			authHeader := r.Header.Get("Authorization")
			if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
				tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
			} else {
				cookie, err := r.Cookie(cookieName)
				if err != nil {
					writeJSONError(w, ErrUnauthorized)
					return
				}
				tokenStr = cookie.Value
			}

			auth, err := parseTokenWithDBKey(r.Context(), verifier, tokenStr)
			if err != nil {
				ec := errors.FromError(err)
				writeJSONError(w, ec)
				return
			}

			ctx := NewContext(r.Context(), auth)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// parseTokenWithDBKey 使用数据库密钥解析 token
func parseTokenWithDBKey(ctx context.Context, verifier DBKeyVerifier, tokenStr string) (*Auth, error) {
	if verifier == nil || strings.TrimSpace(tokenStr) == "" {
		return nil, ErrUnauthorized
	}

	// 先解析获取 kid
	unverifiedToken, _, err := jwt.NewParser().ParseUnverified(tokenStr, &TokenClaims{})
	if err != nil {
		return nil, ErrUnauthorized
	}

	kid, ok := unverifiedToken.Header["kid"].(string)
	if !ok {
		return nil, ErrUnauthorized
	}

	// 从数据库获取公钥
	publicKey, err := verifier.GetPublicKeyByKid(ctx, kid)
	if err != nil {
		return nil, ErrUnauthorized
	}

	// 验证签名
	token, err := jwt.ParseWithClaims(tokenStr, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, errors.Unauthorized("INVALID_SIGNING_METHOD", "unexpected signing method")
		}
		return publicKey, nil
	})
	if err != nil {
		return nil, ErrUnauthorized
	}

	if !token.Valid {
		return nil, ErrUnauthorized
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok {
		return nil, ErrUnauthorized
	}

	// 检查是否为 access token
	if claims.Type != TokenTypeAccess {
		return nil, ErrUnauthorized
	}

	return claims.Auth(), nil
}

// GRPCMiddlewareWithDBKeyVerifier 创建使用数据库密钥的 gRPC middleware
func GRPCMiddlewareWithDBKeyVerifier(verifier DBKeyVerifier) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return nil, errors.InternalServer("TRANSPORT", "failed to get transport")
			}

			if IsPublicPath(operationToPath(tr.Operation())) {
				return handler(ctx, req)
			}

			header := tr.RequestHeader()
			authHeader := header.Get("Authorization")
			if authHeader == "" {
				return nil, ErrUnauthorized
			}

			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			auth, err := parseTokenWithDBKey(ctx, verifier, tokenStr)
			if err != nil {
				return nil, err
			}

			ctx = NewContext(ctx, auth)
			return handler(ctx, req)
		}
	}
}

// DBTokenValidator 数据库 token 验证器（用于服务内部验证）
type DBTokenValidator struct {
	verifier DBKeyVerifier
}

// NewDBTokenValidator 创建数据库 token 验证器
func NewDBTokenValidator(verifier DBKeyVerifier) *DBTokenValidator {
	return &DBTokenValidator{verifier: verifier}
}

// ValidateToken 验证 token
func (v *DBTokenValidator) ValidateToken(ctx context.Context, tokenStr string) (*Auth, error) {
	return parseTokenWithDBKey(ctx, v.verifier, tokenStr)
}

// ValidateAccessToken 验证 access token
func (v *DBTokenValidator) ValidateAccessToken(ctx context.Context, tokenStr string) (*Auth, error) {
	auth, err := v.ValidateToken(ctx, tokenStr)
	if err != nil {
		return nil, err
	}
	if auth.Type != TokenTypeAccess {
		return nil, ErrUnauthorized
	}
	return auth, nil
}

