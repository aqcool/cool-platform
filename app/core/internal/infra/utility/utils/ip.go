package utils

import (
	"net/http"
	"strings"
)

// ClientIPFromRequest 按网关既有优先级提取客户端 IP。
// 调用方必须确保入口代理会覆盖外部请求携带的转发头，否则客户端可以伪造该值。
func ClientIPFromRequest(req *http.Request) string {
	if forwarded := req.Header.Get("X-Forwarded-For"); forwarded != "" {
		if index := strings.IndexByte(forwarded, ','); index >= 0 {
			forwarded = forwarded[:index]
		}
		return strings.TrimSpace(forwarded)
	}
	if realIP := req.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}
	return req.RemoteAddr
}
