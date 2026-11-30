package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/aqcool/cool-platform/pkg/authn"
)

// statusRecorder 包装 http.ResponseWriter 以捕获状态码
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// AccessLogConfig HTTP 访问日志中间件配置
type AccessLogConfig struct {
	Logger *slog.Logger
}

// AccessLogFilter HTTP 访问日志过滤器
// 记录每个 HTTP 请求的 method/url/ip/status/耗时，标记 log_type=access_log
// 供前端「访问日志」页面查询
func AccessLogFilter(cfg AccessLogConfig) func(http.Handler) http.Handler {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// 包装 ResponseWriter 以捕获状态码
			recorder := &statusRecorder{ResponseWriter: w, status: 200}

			// 执行请求
			next.ServeHTTP(recorder, r)

			// 计算耗时
			duration := time.Since(start)
			takeUpTime := duration.Milliseconds()

			// 提取信息
			method := r.Method
			url := r.URL.Path
			ip := r.Header.Get("X-Client-IP")
			if ip == "" {
				ip = r.Header.Get("X-Real-IP")
			}
			if ip == "" {
				ip = r.RemoteAddr
			}

			// 从可信网关写入的内部头获取用户信息。
			memberID := r.Header.Get(authn.HeaderUserID)
			memberName := r.Header.Get("X-Username")

			// 构建访问日志（结构化，OTel handler 会自动注入 trace_id）
			logger.Log(r.Context(), slog.LevelInfo, "http_request",
				slog.String("log_type", "access_log"),
				slog.String("method", method),
				slog.String("url", url),
				slog.String("ip", ip),
				slog.Int("status_code", recorder.status),
				slog.Int64("take_up_time", takeUpTime),
				slog.String("member_id", memberID),
				slog.String("member_name", memberName),
				slog.String("user_agent", r.UserAgent()),
			)
		})
	}
}
