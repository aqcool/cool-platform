package rewrite

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"strings"

	"github.com/aqcool/cool-platform/app/gateway/config"
	"github.com/aqcool/cool-platform/app/gateway/middleware"
	pkgAuthn "github.com/aqcool/cool-platform/pkg/authn"
)

const headerClientIP = "X-Client-IP"

var protectedRequestHeaders = [...]string{
	pkgAuthn.HeaderUserID,
	pkgAuthn.HeaderTenantID,
	pkgAuthn.HeaderUserIsSuper,
	pkgAuthn.HeaderSubjectType,
	pkgAuthn.HeaderSubjectID,
	pkgAuthn.HeaderSubjectScopes,
	pkgAuthn.HeaderTokenJTI,
	pkgAuthn.HeaderTokenExpiresAt,
	headerClientIP,
}

func init() {
	middleware.Register("rewrite", Middleware)
}

func stripPrefix(origin string, prefix string) string {
	out := strings.TrimPrefix(origin, prefix)
	if out == "" {
		return "/"
	}
	if out[0] != '/' {
		return path.Join("/", out)
	}
	return out
}

func Middleware(c *config.Middleware) (middleware.Middleware, error) {
	options := &config.RewriteConfig{}
	if c.Options != nil {
		if err := json.Unmarshal(c.Options, options); err != nil {
			return nil, err
		}
	}
	requestHeadersRewrite := options.RequestHeadersRewrite
	if err := validateRequestHeadersRewrite(requestHeadersRewrite); err != nil {
		return nil, err
	}
	responseHeadersRewrite := options.ResponseHeadersRewrite
	return func(next http.RoundTripper) http.RoundTripper {
		return middleware.RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
			if options.PathRewrite != "" {
				req.URL.Path = options.PathRewrite
			}
			if options.HostRewrite != "" {
				req.Host = options.HostRewrite
			}
			if options.StripPrefix != "" {
				req.URL.Path = stripPrefix(req.URL.Path, options.StripPrefix)
			}
			if requestHeadersRewrite != nil {
				for key, value := range requestHeadersRewrite.Set {
					req.Header.Set(key, value)
				}
				for key, value := range requestHeadersRewrite.Add {
					req.Header.Add(key, value)
				}
				for _, value := range requestHeadersRewrite.Remove {
					req.Header.Del(value)
				}
			}
			resp, err := next.RoundTrip(req)
			if err != nil {
				return nil, err
			}
			if responseHeadersRewrite != nil {
				for key, value := range responseHeadersRewrite.Set {
					resp.Header.Set(key, value)
				}
				for key, value := range responseHeadersRewrite.Add {
					resp.Header.Add(key, value)
				}
				for _, value := range responseHeadersRewrite.Remove {
					resp.Header.Del(value)
				}
			}
			return resp, nil
		})
	}, nil
}

func validateRequestHeadersRewrite(policy *config.HeadersPolicy) error {
	if policy == nil {
		return nil
	}
	for name := range policy.Set {
		if isProtectedRequestHeader(name) {
			return fmt.Errorf("rewrite cannot set protected request header %q", name)
		}
	}
	for name := range policy.Add {
		if isProtectedRequestHeader(name) {
			return fmt.Errorf("rewrite cannot add protected request header %q", name)
		}
	}
	for _, name := range policy.Remove {
		if isProtectedRequestHeader(name) {
			return fmt.Errorf("rewrite cannot remove protected request header %q", name)
		}
	}
	return nil
}

func isProtectedRequestHeader(name string) bool {
	name = strings.TrimSpace(name)
	for _, protected := range protectedRequestHeaders {
		if strings.EqualFold(name, protected) {
			return true
		}
	}
	return false
}
