package auth

import (
	"net/http"
	"strings"
)

var publicPaths = map[string]struct{}{
	"/v1/auth/login":                 {},
	"/v1/auth/check-identity":        {},
	"/v1/auth/refresh":               {},
	"/v1/auth/register":              {},
	"/v1/auth/send-register-code":    {},
	"/v1/auth/reset-password":        {},
	"/v1/auth/send-reset-code":       {},
	"/v1/oauth/providers":            {},
	"/v1/oauth/login":                {},
	"/v1/public/configuration/login": {},
	"/v1/captcha/generate":           {},
	"/v1/captcha/verify":             {},
	"/saml/metadata":                 {},
	"/saml/sso":                      {},
	"/saml/acs":                      {},
	"/saml/sls":                      {},
	"/centrifugo/subscribe":          {},
	"/centrifugo/publish":            {},
	// OIDC 公共端点（供 Gateway 验证 JWT）
	"/.well-known/openid-configuration": {},
	"/.well-known/jwks.json":             {},
	"/oauth/jwks":                         {},
	"/oauth/userinfo":                     {},
	"/oauth/logout":                       {},
	"/oauth/device_authorization":         {},
}

var authzExemptPaths = map[string]struct{}{
	"/v1/auth/logout":                   {},
	"/v1/auth/logout-all":               {},
	"/v1/auth/sessions":                 {},
	"/v1/auth/sessions/delete":          {},
	"/v1/auth/send-sms-code":            {},
	"/v1/auth/send-email-code":          {},
	"/v1/auth/unlock-account":           {},
	"/v1/auth/trusted-devices":          {},
	"/v1/auth/trusted-devices/delete":   {},
	"/v1/auth/2fa/enable":               {},
	"/v1/auth/2fa/verify-and-enable":    {},
	"/v1/auth/2fa/verify":               {},
	"/v1/auth/2fa/disable":              {},
	"/v1/auth/2fa/backup-codes":         {},
	"/v1/account/profile":               {},
	"/v1/account/access":                {},
	"/v1/oauth/bind":                    {},
	"/v1/oauth/binding":                 {},
	"/.well-known/openid-configuration": {},
	"/oauth/jwks":                       {},
	"/oauth/userinfo":                   {},
	"/saml/slo":                         {},
}

// PublicPaths returns a copy of the unauthenticated HTTP path set.
func PublicPaths() map[string]struct{} {
	paths := make(map[string]struct{}, len(publicPaths))
	for path := range publicPaths {
		paths[path] = struct{}{}
	}
	return paths
}

func IsCORSPreflight(r *http.Request) bool {
	return r != nil && r.Method == http.MethodOptions
}

func IsPublicPath(path string) bool {
	if _, ok := publicPaths[path]; ok {
		return true
	}
	// 前缀匹配的公共路径
	publicPrefixes := []string{
		"/v1/oauth/auth-url/",
		"/.well-known/",
	}
	for _, prefix := range publicPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func IsAuthzExemptPath(path string) bool {
	if IsPublicPath(path) {
		return true
	}
	if _, ok := authzExemptPaths[path]; ok {
		return true
	}
	return false
}

func IsTenantExemptPath(path string) bool {
	return IsPublicPath(path) ||
		path == "/.well-known/openid-configuration" ||
		path == "/oauth/jwks" ||
		path == "/oauth/userinfo"
}
