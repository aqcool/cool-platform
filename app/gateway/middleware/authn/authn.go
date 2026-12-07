// Package authn implements the public authentication boundary of Gateway.
package authn

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/aqcool/cool-platform/app/gateway/config"
	"github.com/aqcool/cool-platform/app/gateway/middleware"
	pkgAuthn "github.com/aqcool/cool-platform/pkg/authn"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
)

const (
	headerAuthorization = "Authorization"
	headerAPIKey        = "X-API-Key"
	headerAPISecret     = "X-API-Secret"
	headerClientIP      = "X-Client-IP"
	headerForwardedFor  = "X-Forwarded-For"
	headerRealIP        = "X-Real-IP"
)

var authenticationTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
	Namespace: "go",
	Subsystem: "gateway",
	Name:      "authentication_total",
	Help:      "Gateway authentication results by credential and reason.",
}, []string{"credential", "result", "reason"})

func init() {
	prometheus.MustRegister(authenticationTotal)
}

type authError struct {
	status  int
	reason  string
	message string
	cause   error
}

func (e *authError) Error() string { return e.reason }
func (e *authError) Unwrap() error { return e.cause }

func unauthorized(reason string) *authError {
	return &authError{status: http.StatusUnauthorized, reason: reason, message: "invalid credentials"}
}

func forbidden(reason string) *authError {
	return &authError{status: http.StatusForbidden, reason: reason, message: "credentials are not allowed for this request"}
}

func tooManyRequests(reason string) *authError {
	return &authError{status: http.StatusTooManyRequests, reason: reason, message: "API key rate limit exceeded"}
}

func unavailable(reason string, cause error) *authError {
	return &authError{status: http.StatusServiceUnavailable, reason: reason, message: "authentication service unavailable", cause: cause}
}

// Authenticator owns the immutable authentication configuration and runtime dependencies.
type Authenticator struct {
	jwt    *jwtVerifier
	apiKey *apiKeyVerifier
	logger *slog.Logger
}

// New validates all security dependencies and fetches a usable JWKS before Gateway starts.
func New(cfg *config.AuthConfig, redisClient *redis.Client, logger *slog.Logger) (*Authenticator, error) {
	if cfg == nil || cfg.JWT == nil {
		return nil, errors.New("auth.jwt is required")
	}
	if redisClient == nil {
		return nil, errors.New("auth.redis is required")
	}
	if logger == nil {
		logger = slog.Default()
	}
	jwtVerifier, err := newJWTVerifier(cfg.JWT, redisClient, logger)
	if err != nil {
		return nil, err
	}
	return &Authenticator{
		jwt:    jwtVerifier,
		apiKey: newAPIKeyVerifier(redisClient),
		logger: logger,
	}, nil
}

// Server authenticates once before routing, retries and streaming proxy logic.
func Server(authenticator *Authenticator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.Header == nil {
				req.Header = make(http.Header)
			}
			// 公网输入永远不可信。即使随后匿名放行，也不能让客户端自报身份到达服务端。
			pkgAuthn.ClearIdentityHeaders(req.Header)
			// 当前部署尚未配置可信前置代理，只能以与 Gateway 建立连接的 RemoteAddr
			// 为权威来源；覆盖所有客户端自报 IP，避免绕过服务侧的访问策略。
			req.Header.Del(headerClientIP)
			req.Header.Del(headerForwardedFor)
			req.Header.Del(headerRealIP)
			if clientIP := remoteIP(req.RemoteAddr); clientIP != "" {
				req.Header.Set(headerClientIP, clientIP)
			}

			credential := "anonymous"
			var (
				claims pkgAuthn.Claims
				err    *authError
			)
			apiKey, apiKeyPresent, apiKeyAmbiguous := singleHeaderValue(req.Header, headerAPIKey)
			_, apiSecretPresent, apiSecretAmbiguous := singleHeaderValue(req.Header, headerAPISecret)
			switch {
			case apiKeyAmbiguous || apiSecretAmbiguous:
				credential = "apikey"
				err = unauthorized("ambiguous_api_key_headers")
			case apiKeyPresent || apiSecretPresent:
				credential = "apikey"
				if apiKey == "" {
					err = unauthorized("missing_api_key")
				} else {
					claims, err = authenticator.apiKey.verify(req)
				}
			default:
				// SCIM 2.0 端点使用独立的不透明 Bearer Token（scim_...），由 Polaris SCIM 中间件自行校验。
				if strings.HasPrefix(req.URL.Path, "/scim/v2/") {
					break
				}
				authorization, authorizationPresent, authorizationAmbiguous := singleHeaderValue(req.Header, headerAuthorization)
				token, present, malformed := extractBearer(authorization)
				if authorizationAmbiguous || (authorizationPresent && strings.TrimSpace(authorization) == "") || malformed {
					credential = "jwt"
					err = unauthorized("malformed_bearer")
				} else if present {
					credential = "jwt"
					claims, err = authenticator.jwt.verify(req.Context(), token)
				}
			}

			if err != nil {
				authenticationTotal.WithLabelValues(credential, "failure", err.reason).Inc()
				if err.cause != nil {
					errType, errMessage := middleware.SafeErrorForLog(err.cause)
					authenticator.logger.Warn("gateway authentication rejected", "credential", credential, "reason", err.reason, "path", req.URL.Path, "error_type", errType, "error", errMessage)
				} else {
					authenticator.logger.Warn("gateway authentication rejected", "credential", credential, "reason", err.reason, "path", req.URL.Path)
				}
				writeError(w, err)
				return
			}
			if credential == "anonymous" {
				authenticationTotal.WithLabelValues(credential, "success", "no_platform_credential").Inc()
				next.ServeHTTP(w, req)
				return
			}
			// 验票成功后签发短生命周期内部 JWT 传递给下游，不再写入明文 X-User-* 身份头，
			// 防止内网流量伪造或越权透传身份。
			internalToken, signErr := pkgAuthn.DefaultInternalTokenCodec().Sign(claims)
			if signErr != nil {
				authenticationTotal.WithLabelValues(credential, "failure", "invalid_identity").Inc()
				authenticator.logger.Error("failed to sign internal identity token", "credential", credential, "path", req.URL.Path, "error", signErr)
				writeError(w, unavailable("invalid_identity", signErr))
				return
			}
			req.Header.Set(pkgAuthn.HeaderInternalToken, internalToken)
			// 凭据已在边界消费，下游只接收验证结果，避免密钥材料在服务和重试间继续扩散。
			switch credential {
			case "jwt":
				req.Header.Del(headerAuthorization)
			case "apikey":
				req.Header.Del(headerAPIKey)
				req.Header.Del(headerAPISecret)
				if platformAuthorizationPresent(req.Header) {
					req.Header.Del(headerAuthorization)
				}
			}
			authenticationTotal.WithLabelValues(credential, "success", "verified").Inc()
			next.ServeHTTP(w, req)
		})
	}
}

func singleHeaderValue(header http.Header, name string) (string, bool, bool) {
	found := false
	value := ""
	for key, values := range header {
		if !strings.EqualFold(key, name) {
			continue
		}
		if found || len(values) != 1 {
			return "", true, true
		}
		found = true
		value = values[0]
	}
	return value, found, false
}

func platformAuthorizationPresent(header http.Header) bool {
	for key, values := range header {
		if !strings.EqualFold(key, headerAuthorization) {
			continue
		}
		if len(values) != 1 {
			return true
		}
		_, present, _ := extractBearer(values[0])
		return present
	}
	return false
}

// extractBearer ignores non-platform schemes such as Basic so OAuth protocol
// endpoints can perform their own client authentication.
func extractBearer(value string) (token string, present, malformed bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", false, false
	}
	fields := strings.Fields(value)
	if !strings.EqualFold(fields[0], "Bearer") {
		return "", false, false
	}
	if len(fields) != 2 || fields[1] == "" {
		return "", true, true
	}
	return fields[1], true, false
}

func writeError(w http.ResponseWriter, authErr *authError) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(authErr.status)
	_ = json.NewEncoder(w).Encode(struct {
		Code     int               `json:"code"`
		Reason   string            `json:"reason"`
		Message  string            `json:"message"`
		Metadata map[string]string `json:"metadata"`
	}{
		Code:     authErr.status,
		Reason:   strings.ToUpper(authErr.reason),
		Message:  authErr.message,
		Metadata: map[string]string{},
	})
}
