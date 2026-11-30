package utils

import (
	"net"
	"net/url"
	"path"
	"strings"
)

// ValidateRedirectURI 验证回调地址是否在白名单中
// 使用 URL 规范化比较，处理端口、路径、编码等差异
func ValidateRedirectURI(redirectURI string, allowedURIs []string) bool {
	normalizedInput, err := normalizeURL(redirectURI)
	if err != nil {
		return false
	}

	for _, allowed := range allowedURIs {
		normalizedAllowed, err := normalizeURL(allowed)
		if err != nil {
			continue
		}
		if normalizedInput == normalizedAllowed {
			return true
		}
	}
	return false
}

// normalizeURL 规范化 URL
// 处理：默认端口、路径规范化、编码规范化、大小写规范化
func normalizeURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	// 规范化 scheme 和 host（小写）
	u.Scheme = strings.ToLower(u.Scheme)
	if u.Host != "" {
		u.Host = strings.ToLower(u.Host)
	}

	// 处理默认端口
	if u.Host != "" {
		host, port, err := net.SplitHostPort(u.Host)
		if err == nil {
			if (u.Scheme == "http" && port == "80") || (u.Scheme == "https" && port == "443") {
				u.Host = host
			}
		}
	}

	// 规范化路径
	if u.Path != "" {
		u.Path = path.Clean(u.Path)
		if u.Path != "" && !strings.HasPrefix(u.Path, "/") {
			u.Path = "/" + u.Path
		}
	}

	// 规范化查询参数（排序）
	if u.RawQuery != "" {
		query := u.Query()
		u.RawQuery = query.Encode()
	}

	// 规范化 Fragment
	if u.Fragment != "" {
		u.Fragment = url.PathEscape(u.Fragment)
	}

	return u.String(), nil
}
