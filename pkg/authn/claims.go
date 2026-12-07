package authn

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// SubjectType identifies the kind of authenticated principal.
type SubjectType string

const (
	SubjectUser        SubjectType = "user"
	SubjectAPIKey      SubjectType = "apikey"
	SubjectOAuthClient SubjectType = "oauth_client"
	SubjectService     SubjectType = "service"
)

// Claims is the transport-independent result of authentication.
// JWT protocol claims and credential-specific payloads remain private to their
// verifier; business code consumes only this established identity.
type Claims struct {
	SubjectType SubjectType
	ClientID    string // 用户令牌所属的 OAuth 客户端；平台登录凭据为空。
	SubjectID   string
	UserID      int64
	TenantID    int64
	IsSuper     bool
	Scopes      []string
	TokenID     string
	ExpiresAt   time.Time
}

// Subject returns the namespaced principal used outside OpenFGA's user/role graph.
func (c Claims) Subject() string {
	if c.SubjectType == "" || c.SubjectID == "" {
		return ""
	}
	return string(c.SubjectType) + ":" + c.SubjectID
}

// HasScope reports whether the authenticated principal carries a scope.
func (c Claims) HasScope(required string) bool {
	for _, scope := range c.Scopes {
		if scope == required {
			return true
		}
	}
	return false
}

// Validate checks the identity invariants established by an authenticator.
func (c Claims) Validate() error {
	if c.TenantID < 0 {
		return fmt.Errorf("tenant ID cannot be negative")
	}
	if err := ValidateScopes(c.Scopes); err != nil {
		return err
	}
	switch c.SubjectType {
	case SubjectUser:
		if c.UserID <= 0 {
			return fmt.Errorf("user subject requires a positive user ID")
		}
		if c.SubjectID != strconv.FormatInt(c.UserID, 10) {
			return fmt.Errorf("user subject ID does not match user ID")
		}
	case SubjectAPIKey, SubjectOAuthClient, SubjectService:
		if !validOpaqueSubjectID(c.SubjectID) {
			return fmt.Errorf("%s subject requires an ID", c.SubjectType)
		}
		if c.SubjectType == SubjectAPIKey {
			keyID, err := strconv.ParseInt(c.SubjectID, 10, 64)
			if err != nil || keyID <= 0 || strconv.FormatInt(keyID, 10) != c.SubjectID {
				return fmt.Errorf("API key subject requires a positive numeric ID")
			}
		}
		// API Key 与 OAuth Client 必须归属具体租户；服务间调用（SubjectService）
		// 在验证 API Key、拉取全局配置等场景下可不绑定租户（TenantID == 0）。
		if c.SubjectType != SubjectService && c.TenantID <= 0 {
			return fmt.Errorf("%s subject requires a positive tenant ID", c.SubjectType)
		}
		if c.UserID != 0 || c.IsSuper {
			return fmt.Errorf("%s subject cannot carry user privileges", c.SubjectType)
		}
	default:
		return fmt.Errorf("unsupported subject type %q", c.SubjectType)
	}
	return nil
}

// ValidateScopes guarantees that the slice can cross the space-delimited
// trusted-header/JWT boundary without changing the represented permissions.
func ValidateScopes(scopes []string) error {
	for _, scope := range scopes {
		if scope == "" || strings.IndexFunc(scope, func(r rune) bool {
			return unicode.IsSpace(r) || unicode.IsControl(r)
		}) >= 0 {
			return fmt.Errorf("scope must be a non-empty value without whitespace or control characters")
		}
	}
	return nil
}

func validOpaqueSubjectID(value string) bool {
	return value != "" && strings.TrimSpace(value) == value &&
		strings.IndexFunc(value, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) < 0
}

func (c Claims) clone() Claims {
	c.Scopes = append([]string(nil), c.Scopes...)
	return c
}
