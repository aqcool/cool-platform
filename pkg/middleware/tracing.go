package middleware

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// TracingFilter 返回 OTel HTTP 追踪过滤器
// 自动为每个 HTTP 请求创建 Span，包含 method/url/status 等属性
//
// 需在 OTel SDK 初始化后使用（endpoint 为空时 Span 会被 no-op 处理，不影响性能）
func TracingFilter(serviceName string) func(http.Handler) http.Handler {
	return otelhttp.NewMiddleware(serviceName)
}
