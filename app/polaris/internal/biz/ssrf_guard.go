package biz

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"time"
)

// isBlockedSSRFIP 判断目标 IP 是否属于回环、内网、链路本地（含云元数据 169.254.169.254）等高危地址。
func isBlockedSSRFIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	addr = addr.Unmap()
	return addr.IsLoopback() ||
		addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsMulticast() ||
		addr.IsUnspecified()
}

func allowPrivateOutboundWebhooks() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("POLARIS_ALLOW_PRIVATE_WEBHOOKS")), "true")
}

// newSafeHTTPClient 返回具备 DNS-Rebinding & SSRF 防护的出站 HTTP Client，禁止访问内网/云元数据 IP 及跨网段重定向。
func newSafeHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	baseDialer := &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			if allowPrivateOutboundWebhooks() {
				return baseDialer.DialContext(ctx, network, address)
			}
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, fmt.Errorf("invalid outbound address: %w", err)
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil || len(ips) == 0 {
				return nil, fmt.Errorf("resolve outbound host failed: %w", err)
			}
			for _, ipAddr := range ips {
				if isBlockedSSRFIP(ipAddr.IP) {
					return nil, fmt.Errorf("outbound request to private/loopback/metadata IP %s is blocked", ipAddr.IP.String())
				}
			}
			return baseDialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
		},
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
