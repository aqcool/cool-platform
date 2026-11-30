package middleware

import (
	"net"
	"net/http"
	"strings"
)

// IPValidator 验证客户端 IP 的工具
// 用于确保 X-Forwarded-For 只来自受信任的代理
type IPValidator struct {
	trustedProxies    []*net.IPNet
	trustedProxyNames []string
}

// NewIPValidator 创建 IP 验证器
// trustedCIDRs: 受信任的代理 IP 段，如 ["10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"]
func NewIPValidator(trustedCIDRs []string) (*IPValidator, error) {
	validator := &IPValidator{}

	for _, cidr := range trustedCIDRs {
		// 支持单 IP 和 CIDR 格式
		if !strings.Contains(cidr, "/") {
			// 单 IP，自动转换为 /32
			cidr = cidr + "/32"
		}

		_, ipNet, err := net.ParseCIDR(cidr)
		if err != nil {
			return nil, err
		}
		validator.trustedProxies = append(validator.trustedProxies, ipNet)
	}

	return validator, nil
}

// NewDefaultIPValidator 创建默认 IP 验证器
// 默认信任常见内网 IP 段和 localhost
func NewDefaultIPValidator() *IPValidator {
	defaultCIDRs := []string{
		"10.0.0.0/8",     // 私有网络 A 类
		"172.16.0.0/12",  // 私有网络 B 类
		"192.168.0.0/16", // 私有网络 C 类
		"127.0.0.1/8",    // 本地回环
		"::1/128",        // IPv6 本地回环
		"fc00::/7",       // IPv6 私有网络
		"fd00::/8",       // IPv6 私有网络
	}

	validator, _ := NewIPValidator(defaultCIDRs)
	return validator
}

// isTrustedProxy 检查 IP 是否来自受信任的代理
func (v *IPValidator) isTrustedProxy(ip net.IP) bool {
	// 也检查 IP 名称（用于特殊标记）
	if v.trustedProxyNames != nil {
		ipStr := ip.String()
		for _, name := range v.trustedProxyNames {
			if name == ipStr || name == "any" {
				return true
			}
		}
	}

	// 检查 IP 是否在受信任的网段中
	for _, ipNet := range v.trustedProxies {
		if ipNet.Contains(ip) {
			return true
		}
	}

	return false
}

// GetClientIP 从请求中提取真实的客户端 IP。
// Gateway 会先清理公网请求中的伪造 IP 头，再以自己看到的 RemoteAddr
// 写入 X-Client-IP。因此只有请求来自受信代理时才接受该头，避免 Core
// 把已经确定的客户端 IP 重新解释成 Gateway 容器地址。
func (v *IPValidator) GetClientIP(r *http.Request) net.IP {
	// 获取 RemoteAddr（格式：IP:Port）
	remoteIP, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		remoteIP = r.RemoteAddr
	}
	ip := net.ParseIP(remoteIP)
	if ip == nil {
		return nil
	}

	// 检查是否来自受信任的代理
	if v.isTrustedProxy(ip) {
		clientIPs := r.Header.Values("X-Client-IP")
		if len(clientIPs) == 1 {
			if clientIP := net.ParseIP(strings.TrimSpace(clientIPs[0])); clientIP != nil {
				return clientIP
			}
		}

		// 尝试从 X-Forwarded-For 获取第一个非私有 IP
		xff := r.Header.Get("X-Forwarded-For")
		if xff != "" {
			// X-Forwarded-For 格式：client1, proxy1, proxy2
			ips := strings.Split(xff, ",")
			for i := len(ips) - 1; i >= 0; i-- {
				proxyIP := strings.TrimSpace(ips[i])
				clientIP := net.ParseIP(proxyIP)
				if clientIP != nil && !v.isPrivateIP(clientIP) {
					return clientIP
				}
			}

			// 如果都是私有 IP，返回第一个
			firstIP := strings.TrimSpace(ips[0])
			if clientIP := net.ParseIP(firstIP); clientIP != nil {
				return clientIP
			}
		}

		// 尝试 X-Real-IP
		realIP := r.Header.Get("X-Real-IP")
		if realIP != "" {
			if clientIP := net.ParseIP(strings.TrimSpace(realIP)); clientIP != nil {
				return clientIP
			}
		}
	}

	// 不受信任，直接返回 RemoteAddr
	return ip
}

// isPrivateIP 检查是否为私有 IP
func (v *IPValidator) isPrivateIP(ip net.IP) bool {
	if ip == nil {
		return false
	}

	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}

	privateRanges := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"fc00::/7",
		"fd00::/8",
	}

	for _, cidr := range privateRanges {
		_, ipNet, err := net.ParseCIDR(cidr)
		if err == nil && ipNet.Contains(ip) {
			return true
		}
	}

	return false
}

// GetClientIPString 返回字符串形式的客户端 IP
func (v *IPValidator) GetClientIPString(r *http.Request) string {
	ip := v.GetClientIP(r)
	if ip == nil {
		return ""
	}
	return ip.String()
}

// Middleware 创建 HTTP 中间件，将客户端 IP 注入到请求头中
func (v *IPValidator) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientIP := v.GetClientIP(r)
		if clientIP != nil {
			// 设置标准头，供后续处理使用
			r.Header.Set("X-Client-IP", clientIP.String())
		}
		next.ServeHTTP(w, r)
	})
}
