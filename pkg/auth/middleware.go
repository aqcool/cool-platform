package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	httpm "github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc/metadata"
)

// writeJSONError writes a Kratos-compatible JSON error response.
func writeJSONError(w http.ResponseWriter, err *errors.Error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(int(err.Code))
	json.NewEncoder(w).Encode(err)
}

var (
	// jwtKeyPath is the path to the RSA public key file for JWT verification.
	jwtKeyPath = keyPathFromEnv("KRATOS_JWT_KEY_PATH")
	// cookieName is the name of the cookie that stores the authorization token.
	cookieName = cookieNameFromEnv("KRATOS_AUTH_COOKIE")
	// ErrUnauthorized indicates that the token is invalid.
	ErrUnauthorized = errors.Unauthorized("UNAUTHORIZED", "Token is invalid")
	// ErrForbidden indicates that access is denied.
	ErrForbidden = errors.Forbidden("FORBIDDEN", "Access denied")
	// ErrTokenRevoked indicates that the token has been revoked.
	ErrTokenRevoked = errors.Unauthorized("TOKEN_REVOKED", "Token has been revoked")
)

// JWTKeyPath returns the JWT key path.
func JWTKeyPath() string {
	return jwtKeyPath
}

// Middleware is an authentication middleware for HTTP servers.
// Uses the default jwtKeyPath from environment variable.
func Middleware() httpm.FilterFunc {
	return MiddlewareWithKeyPath(jwtKeyPath)
}

// MiddlewareWithKeyPath is an authentication middleware for HTTP servers.
// Uses the provided key path for JWT token verification.
func MiddlewareWithKeyPath(keyPath string) httpm.FilterFunc {
	filter, err := NewMiddlewareWithPublicKeyPath(keyPath)
	if err == nil {
		return filter
	}
	// Keep the legacy constructor non-failing for tests and older callers.
	if strings.TrimSpace(keyPath) == "" {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if IsCORSPreflight(r) || IsPublicPath(r.URL.Path) {
					next.ServeHTTP(w, r)
					return
				}
				writeJSONError(w, ErrUnauthorized)
			})
		}
	}
	keyManager := NewRSAKeyManager()
	if err := keyManager.LoadPublicKeyFromFile(keyPath); err != nil {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if IsCORSPreflight(r) || IsPublicPath(r.URL.Path) {
					next.ServeHTTP(w, r)
					return
				}
				writeJSONError(w, ErrUnauthorized)
			})
		}
	}
	manager := NewJWTManager(keyManager, 0, 0, nil)
	return MiddlewareWithJWTManager(manager)
}

// NewMiddlewareWithPublicKeyPath creates an HTTP auth filter and returns key
// loading errors to the application startup path.
func NewMiddlewareWithPublicKeyPath(keyPath string) (httpm.FilterFunc, error) {
	if strings.TrimSpace(keyPath) == "" {
		return nil, fmt.Errorf("jwt public key path is empty")
	}
	keyManager := NewRSAKeyManager()
	if err := keyManager.LoadPublicKeyFromFile(keyPath); err != nil {
		return nil, fmt.Errorf("load jwt public key %q: %w", keyPath, err)
	}
	manager := NewJWTManager(keyManager, 0, 0, nil)
	return MiddlewareWithJWTManager(manager), nil
}

// MiddlewareWithSecret is deprecated, use MiddlewareWithKeyPath instead.
// Deprecated: Use MiddlewareWithKeyPath for RSA-based JWT verification.
func MiddlewareWithSecret(secret string) httpm.FilterFunc {
	// 不再支持对称密钥，返回未授权
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeJSONError(w, ErrUnauthorized)
		})
	}
}

// MiddlewareWithJWTManager is an authentication middleware for HTTP servers.
// It validates access tokens with the shared JWT manager and stores Auth in context.
func MiddlewareWithJWTManager(manager *JWTManager) httpm.FilterFunc {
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
			auth, err := parseAccessAuth(manager, tokenStr)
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

// GRPCMiddleware is an authentication middleware for gRPC servers.
func GRPCMiddleware() middleware.Middleware {
	return GRPCMiddlewareWithKeyPath(jwtKeyPath)
}

// GRPCMiddlewareWithKeyPath is an authentication middleware for gRPC servers.
func GRPCMiddlewareWithKeyPath(keyPath string) middleware.Middleware {
	mw, err := NewGRPCMiddlewareWithPublicKeyPath(keyPath)
	if err == nil {
		return mw
	}
	if strings.TrimSpace(keyPath) == "" {
		return func(handler middleware.Handler) middleware.Handler {
			return func(ctx context.Context, req interface{}) (interface{}, error) {
				return nil, ErrUnauthorized
			}
		}
	}
	keyManager := NewRSAKeyManager()
	if err := keyManager.LoadPublicKeyFromFile(keyPath); err != nil {
		return func(handler middleware.Handler) middleware.Handler {
			return func(ctx context.Context, req interface{}) (interface{}, error) {
				return nil, ErrUnauthorized
			}
		}
	}
	manager := NewJWTManager(keyManager, 0, 0, nil)
	return GRPCMiddlewareWithJWTManager(manager)
}

// NewGRPCMiddlewareWithPublicKeyPath creates a gRPC auth middleware and returns
// key loading errors to the application startup path.
func NewGRPCMiddlewareWithPublicKeyPath(keyPath string) (middleware.Middleware, error) {
	if strings.TrimSpace(keyPath) == "" {
		return nil, fmt.Errorf("jwt public key path is empty")
	}
	keyManager := NewRSAKeyManager()
	if err := keyManager.LoadPublicKeyFromFile(keyPath); err != nil {
		return nil, fmt.Errorf("load jwt public key %q: %w", keyPath, err)
	}
	manager := NewJWTManager(keyManager, 0, 0, nil)
	return GRPCMiddlewareWithJWTManager(manager), nil
}

// GRPCMiddlewareWithSecret is deprecated, use GRPCMiddlewareWithKeyPath instead.
// Deprecated: Use GRPCMiddlewareWithKeyPath for RSA-based JWT verification.
func GRPCMiddlewareWithSecret(secret string) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			return nil, ErrUnauthorized
		}
	}
}

// GRPCMiddlewareWithJWTManager is an authentication middleware for gRPC servers.
func GRPCMiddlewareWithJWTManager(manager *JWTManager) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return nil, errors.InternalServer("TRANSPORT", "failed to get transport")
			}

			if IsPublicPath(operationToPath(tr.Operation())) {
				return handler(ctx, req)
			}

			md, ok := metadata.FromIncomingContext(ctx)
			if !ok {
				return nil, ErrUnauthorized
			}

			tokens := md.Get("authorization")
			if len(tokens) == 0 {
				return nil, ErrUnauthorized
			}

			auth, err := parseAccessAuth(manager, strings.TrimPrefix(tokens[0], "Bearer "))
			if err != nil {
				ec := errors.FromError(err)
				return nil, ec
			}

			ctx = NewContext(ctx, auth)
			return handler(ctx, req)
		}
	}
}

func operationToPath(operation string) string {
	switch operation {
	case "/core.v1.AuthService/Login":
		return "/v1/auth/login"
	case "/core.v1.AuthService/CheckIdentity":
		return "/v1/auth/check-identity"
	case "/core.v1.AuthService/RefreshToken":
		return "/v1/auth/refresh"
	case "/core.v1.AuthService/Register":
		return "/v1/auth/register"
	case "/core.v1.AuthService/SendRegisterCode":
		return "/v1/auth/send-register-code"
	case "/core.v1.AuthService/ResetPassword":
		return "/v1/auth/reset-password"
	case "/core.v1.AuthService/SendResetCode":
		return "/v1/auth/send-reset-code"
	case "/core.v1.OAuthService/ListProviders":
		return "/v1/oauth/providers"
	case "/core.v1.OAuthService/GetAuthURL":
		return "/v1/oauth/auth-url/"
	case "/core.v1.OAuthService/OAuthLogin":
		return "/v1/oauth/login"
	case "/core.v1.CaptchaService/GenerateCaptcha":
		return "/v1/captcha/generate"
	case "/core.v1.CaptchaService/VerifyCaptcha":
		return "/v1/captcha/verify"
	default:
		return ""
	}
}

func parseAccessAuth(manager *JWTManager, tokenStr string) (*Auth, error) {
	if manager == nil || strings.TrimSpace(tokenStr) == "" {
		return nil, ErrUnauthorized
	}
	claims, err := manager.ParseAccessToken(tokenStr)
	if err != nil {
		return nil, err
	}
	return claims.Auth(), nil
}

// JWTManagerHolder holds a JWTManager for cookie generation.
var jwtManagerHolder *JWTManager

// SetJWTManager sets the global JWTManager for cookie generation.
func SetJWTManager(manager *JWTManager) {
	jwtManagerHolder = manager
}

// SetCookie sets the login cookie in the HTTP response.
func SetCookie(ctx context.Context, userID, tenantID int64, access Access, expiresAt time.Time) error {
	if jwtManagerHolder == nil {
		return fmt.Errorf("JWTManager not initialized")
	}
	tokenPair, err := jwtManagerHolder.GenerateTokenPair(userID, tenantID, access)
	if err != nil {
		return err
	}
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return fmt.Errorf("failed to get transport from context")
	}
	cookie := &http.Cookie{
		Name:     cookieName,
		Value:    tokenPair.AccessToken,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
	tr.ReplyHeader().Add("Set-Cookie", cookie.String())
	return nil
}

// DeleteCookie clears the login cookie in the HTTP response.
func DeleteCookie(ctx context.Context) error {
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return fmt.Errorf("failed to get transport from context")
	}
	expires := time.Now().AddDate(0, 0, -1)
	cookie := &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
	tr.ReplyHeader().Add("Set-Cookie", cookie.String())
	return nil
}
