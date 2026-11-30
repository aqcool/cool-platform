package security

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// AllowPrivateOutboundEnv 控制是否允许向政企内网私有网段发起出站请求（默认 false）。
	AllowPrivateOutboundEnv = "COOL_ALLOW_PRIVATE_OUTBOUND"

	// DefaultMaxOutboundBodyBytes 默认出站响应体大小上限（10MB），防止恶意大响应撑爆内存。
	DefaultMaxOutboundBodyBytes int64 = 10 << 20
)

// reservedOutboundCIDRs 补齐标准库 IsPrivate() 未覆盖的保留网段（如 RFC 6598 云内网 CGNAT）。
var reservedOutboundCIDRs = mustParseCIDRs(
	"100.64.0.0/10",  // CGNAT / 云厂商内网 / 容器网络
	"198.18.0.0/15",  // 基准测试网段
	"0.0.0.0/8",      // 本网段
	"169.254.0.0/16", // Link-Local / 云元数据服务
	"fc00::/7",       // IPv6 ULA
	"fe80::/10",      // IPv6 Link-Local
	"::ffff:0:0/96",  // IPv4-mapped IPv6（在判断前先转 To4）
)

// blockedInternalHosts 无论是否开启 allow_private_outbound，始终禁止出站访问平台自身核心服务与中间件。
var blockedInternalHosts = map[string]struct{}{
	"localhost":                {},
	"host.docker.internal":     {},
	"gateway":                  {},
	"core":                     {},
	"mindcore":                 {},
	"storage":                  {},
	"message":                  {},
	"postgres":                 {},
	"postgresql":               {},
	"redis":                    {},
	"qdrant":                   {},
	"neo4j":                    {},
	"loki":                     {},
	"etcd":                     {},
	"hatchet":                  {},
	"hatchet-engine":           {},
	"hatchet-api":              {},
	"rustfs":                   {},
	"minio":                    {},
	"grafana":                  {},
	"prometheus":               {},
	"otel-collector":           {},
	"metadata.google.internal": {},
	"metadata.goog":            {},
}

// OutboundOptions 控制出站 HTTP 客户端的安全边界与超时。
type OutboundOptions struct {
	AllowPrivate bool
	Timeout      time.Duration
}

// DefaultAllowPrivateOutbound 从环境变量读取默认出站私网开关（默认 false）。
func DefaultAllowPrivateOutbound() bool {
	raw := strings.TrimSpace(os.Getenv(AllowPrivateOutboundEnv))
	if raw == "" {
		return false
	}
	allowed, err := strconv.ParseBool(raw)
	return err == nil && allowed
}

// ValidateOutboundURL 在发请求前排除明确禁止的地址；域名解析结果由拨号阶段核对。
func ValidateOutboundURL(ctx context.Context, rawURL string, allowPrivate bool) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid base_url: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("base_url scheme must be http or https")
	}
	if parsed.User != nil {
		return fmt.Errorf("base_url must not contain user credentials")
	}
	host := strings.TrimSpace(strings.TrimSuffix(parsed.Hostname(), "."))
	if host == "" {
		return fmt.Errorf("base_url host is required")
	}
	if isAlwaysBlockedHost(host) {
		return fmt.Errorf("outbound host %q is not allowed", host)
	}
	if ip := net.ParseIP(host); ip != nil {
		if !isAllowedOutboundIP(ip, allowPrivate) {
			return fmt.Errorf("base_url resolves to a loopback, private, link-local, or otherwise non-public address")
		}
	}
	return nil
}

func isAlwaysBlockedHost(host string) bool {
	lower := strings.ToLower(host)
	if _, blocked := blockedInternalHosts[lower]; blocked {
		return true
	}
	if strings.HasSuffix(lower, ".localhost") || strings.HasSuffix(lower, ".internal") {
		return true
	}
	return false
}

// isAlwaysBlockedIP 在任何模式下（包括政企内网模式）都绝对禁止回环、未指定、多播与链路本地/云元数据地址。
func isAlwaysBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	return ip.IsLoopback() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() ||
		ip.IsMulticast()
}

func isPublicOutboundIP(ip net.IP) bool {
	if isAlwaysBlockedIP(ip) {
		return false
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	if ip.IsPrivate() {
		return false
	}
	for _, cidr := range reservedOutboundCIDRs {
		if cidr.Contains(ip) {
			return false
		}
	}
	return true
}

func isAllowedOutboundIP(ip net.IP, allowPrivate bool) bool {
	if isAlwaysBlockedIP(ip) {
		return false
	}
	if allowPrivate {
		return true
	}
	return isPublicOutboundIP(ip)
}

// NewOutboundHTTPClient 在拨号时校验并固定解析后的 IP，避免二次解析和环境代理绕过网络边界。
func NewOutboundHTTPClient(allowPrivate bool) *http.Client {
	return NewOutboundHTTPClientWithOptions(OutboundOptions{
		AllowPrivate: allowPrivate,
		Timeout:      10 * time.Second,
	})
}

// NewOutboundHTTPClientWithOptions 创建可配置超时与私网开关的安全出站 HTTP 客户端。
func NewOutboundHTTPClientWithOptions(opts OutboundOptions) *http.Client {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			cleanHost := strings.TrimSpace(strings.TrimSuffix(host, "."))
			if isAlwaysBlockedHost(cleanHost) {
				return nil, fmt.Errorf("outbound host %q is not allowed", host)
			}
			addresses, err := net.DefaultResolver.LookupIPAddr(ctx, cleanHost)
			if err != nil {
				return nil, err
			}
			var lastErr error
			for _, resolved := range addresses {
				if !isAllowedOutboundIP(resolved.IP, opts.AllowPrivate) {
					continue
				}
				conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(resolved.IP.String(), port))
				if dialErr == nil {
					return conn, nil
				}
				lastErr = dialErr
			}
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, fmt.Errorf("outbound address %q is not allowed", host)
		},
		ForceAttemptHTTP2: true,
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			return ValidateOutboundURL(req.Context(), req.URL.String(), opts.AllowPrivate)
		},
	}
}

// ReadBodyWithLimit 安全读取出站响应体，超过上限时直接截断报错以防 OOM。
func ReadBodyWithLimit(r io.Reader, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxOutboundBodyBytes
	}
	limited := io.LimitReader(r, maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("outbound response body exceeds limit of %d bytes", maxBytes)
	}
	return data, nil
}

func mustParseCIDRs(cidrs ...string) []*net.IPNet {
	out := make([]*net.IPNet, 0, len(cidrs))
	for _, raw := range cidrs {
		_, network, err := net.ParseCIDR(raw)
		if err != nil {
			panic(fmt.Sprintf("invalid CIDR %q: %v", raw, err))
		}
		out = append(out, network)
	}
	return out
}
