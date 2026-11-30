// Package cors implements Gateway's startup-level CORS boundary.
package cors

import (
	"bufio"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/gateway/config"
)

const (
	headerAllowOrigin         = "Access-Control-Allow-Origin"
	headerExposeHeaders       = "Access-Control-Expose-Headers"
	headerMaxAge              = "Access-Control-Max-Age"
	headerAllowMethods        = "Access-Control-Allow-Methods"
	headerAllowHeaders        = "Access-Control-Allow-Headers"
	headerAllowCredentials    = "Access-Control-Allow-Credentials"
	headerAllowPrivateNetwork = "Access-Control-Allow-Private-Network"
	headerRequestMethod       = "Access-Control-Request-Method"
	headerRequestHeaders      = "Access-Control-Request-Headers"
	headerRequestPrivateNet   = "Access-Control-Request-Private-Network"
	headerOrigin              = "Origin"
	headerVary                = "Vary"
)

func Server(input *config.CorsConfig) func(http.Handler) http.Handler {
	options := normalizeConfig(input)
	preflightHeaders := generatePreflightHeaders(options)
	normalHeaders := generateNormalHeaders(options)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			origin := req.Header.Get(headerOrigin)
			if origin == "" {
				next.ServeHTTP(w, req)
				return
			}
			allowed, wildcard := matchOrigin(origin, options.AllowOrigins)
			if !allowed {
				writeForbidden(w)
				return
			}
			allowOrigin := origin
			if wildcard && !options.AllowCredentials {
				allowOrigin = "*"
			}

			if req.Method == http.MethodOptions {
				copyHeaders(w.Header(), preflightHeaders)
				if options.AllowPrivateNetwork && req.Header.Get(headerRequestPrivateNet) == "true" {
					w.Header().Set(headerAllowPrivateNetwork, "true")
				}
				w.Header().Set(headerAllowOrigin, allowOrigin)
				w.WriteHeader(http.StatusOK)
				return
			}

			// CORS 在认证之外，所以认证失败响应也必须带有浏览器可见的跨域头。
			// 延迟到 WriteHeader 前写入，防止后端响应头覆盖 Gateway 的 CORS 决策。
			next.ServeHTTP(&responseWriter{ResponseWriter: w, headers: normalHeaders, origin: allowOrigin}, req)
		})
	}
}

type responseWriter struct {
	http.ResponseWriter
	headers http.Header
	origin  string
	wrote   bool
}

func (w *responseWriter) writeHeaders() {
	if w.wrote {
		return
	}
	copyHeaders(w.Header(), w.headers)
	w.Header().Set(headerAllowOrigin, w.origin)
	w.wrote = true
}

func (w *responseWriter) WriteHeader(statusCode int) {
	w.writeHeaders()
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *responseWriter) Write(body []byte) (int, error) {
	w.writeHeaders()
	return w.ResponseWriter.Write(body)
}

func (w *responseWriter) Flush() {
	w.writeHeaders()
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, http.ErrNotSupported
	}
	return hijacker.Hijack()
}

func (w *responseWriter) Push(target string, options *http.PushOptions) error {
	pusher, ok := w.ResponseWriter.(http.Pusher)
	if !ok {
		return http.ErrNotSupported
	}
	return pusher.Push(target, options)
}

func (w *responseWriter) ReadFrom(reader io.Reader) (int64, error) {
	w.writeHeaders()
	if readerFrom, ok := w.ResponseWriter.(io.ReaderFrom); ok {
		return readerFrom.ReadFrom(reader)
	}
	return io.Copy(struct{ io.Writer }{w.ResponseWriter}, reader)
}

func (w *responseWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func normalizeConfig(input *config.CorsConfig) *config.CorsConfig {
	options := &config.CorsConfig{
		AllowCredentials: true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization", "X-API-Key", "X-API-Secret"},
		MaxAge:           config.Duration(10 * time.Minute),
	}
	if input == nil {
		return options
	}
	*options = *input
	options.AllowOrigins = append([]string(nil), input.AllowOrigins...)
	options.AllowMethods = append([]string(nil), input.AllowMethods...)
	options.AllowHeaders = append([]string(nil), input.AllowHeaders...)
	options.ExposeHeaders = append([]string(nil), input.ExposeHeaders...)
	// 当 allow_credentials 为 true 时，严禁配合通配符 "*" 反射任意 Origin，
	// 否则任意恶意站点均可携带用户凭据跨域读取响应。此处剔除 "*"，仅放行显式配置的源。
	if options.AllowCredentials {
		filtered := make([]string, 0, len(options.AllowOrigins))
		strippedWildcard := false
		for _, allowed := range options.AllowOrigins {
			if strings.TrimSpace(allowed) == "*" {
				strippedWildcard = true
				continue
			}
			filtered = append(filtered, allowed)
		}
		if strippedWildcard {
			slog.Warn("cors allow_origins contains '*' with allow_credentials=true; ignoring '*' to prevent arbitrary origin reflection")
			options.AllowOrigins = filtered
		}
	}
	return options
}

func matchOrigin(origin string, allowlist []string) (allowed bool, wildcard bool) {
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return false, false
	}
	hostname := strings.ToLower(parsed.Hostname())
	hasWildcard := false
	for _, entry := range allowlist {
		entry = strings.TrimSpace(entry)
		if entry == "*" {
			hasWildcard = true
			continue
		}
		if strings.Contains(entry, "://") {
			if strings.EqualFold(strings.TrimSuffix(origin, "/"), strings.TrimSuffix(entry, "/")) {
				return true, false
			}
			continue
		}
		entry = strings.ToLower(entry)
		if strings.HasPrefix(entry, "*.") {
			if strings.HasSuffix(hostname, "."+strings.TrimPrefix(entry, "*.")) {
				return true, false
			}
			continue
		}
		if hostname == entry {
			return true, false
		}
	}
	if hasWildcard {
		return true, true
	}
	return false, false
}

func generateNormalHeaders(options *config.CorsConfig) http.Header {
	headers := make(http.Header)
	if options.AllowCredentials {
		headers.Set(headerAllowCredentials, "true")
	}
	if len(options.AllowMethods) > 0 {
		headers.Set(headerAllowMethods, strings.Join(convert(normalize(options.AllowMethods), strings.ToUpper), ","))
	}
	if len(options.ExposeHeaders) > 0 {
		headers.Set(headerExposeHeaders, strings.Join(convert(normalize(options.ExposeHeaders), http.CanonicalHeaderKey), ","))
	}
	headers.Add(headerVary, headerOrigin)
	return headers
}

func generatePreflightHeaders(options *config.CorsConfig) http.Header {
	headers := generateNormalHeaders(options)
	if len(options.AllowHeaders) > 0 {
		headers.Set(headerAllowHeaders, strings.Join(convert(normalize(options.AllowHeaders), http.CanonicalHeaderKey), ","))
	}
	if options.MaxAge > 0 {
		headers.Set(headerMaxAge, strconv.FormatInt(int64(options.MaxAge.AsDuration()/time.Second), 10))
	}
	headers.Add(headerVary, headerRequestMethod)
	headers.Add(headerVary, headerRequestHeaders)
	return headers
}

func copyHeaders(destination, source http.Header) {
	for key, values := range source {
		if key == headerVary {
			for _, value := range values {
				if !headerContains(destination.Values(key), value) {
					destination.Add(key, value)
				}
			}
			continue
		}
		destination[key] = append([]string(nil), values...)
	}
}

func headerContains(values []string, expected string) bool {
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(part), expected) {
				return true
			}
		}
	}
	return false
}

func normalize(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}
	return normalized
}

func convert(values []string, conversion func(string) string) []string {
	converted := make([]string, 0, len(values))
	for _, value := range values {
		converted = append(converted, conversion(value))
	}
	return converted
}

func writeForbidden(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusForbidden)
	_ = json.NewEncoder(w).Encode(struct {
		Code     int               `json:"code"`
		Reason   string            `json:"reason"`
		Message  string            `json:"message"`
		Metadata map[string]string `json:"metadata"`
	}{http.StatusForbidden, "CORS_ORIGIN_NOT_ALLOWED", "origin is not allowed", map[string]string{}})
}
