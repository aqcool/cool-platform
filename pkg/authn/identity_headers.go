package authn

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	// These headers are trusted only after the public edge has removed client
	// supplied values and written the result of authentication.
	HeaderUserID         = "X-User-ID"
	HeaderTenantID       = "X-Tenant-ID"
	HeaderUserIsSuper    = "X-User-Is-Super"
	HeaderSubjectType    = "X-Subject-Type"
	HeaderSubjectID      = "X-Subject-ID"
	HeaderSubjectScopes  = "X-Subject-Scopes"
	HeaderTokenJTI       = "X-Token-JTI"
	HeaderTokenExpiresAt = "X-Token-Expires-At"
)

var identityHeaderNames = [...]string{
	HeaderUserID,
	HeaderTenantID,
	HeaderUserIsSuper,
	HeaderSubjectType,
	HeaderSubjectID,
	HeaderSubjectScopes,
	HeaderTokenJTI,
	HeaderTokenExpiresAt,
}

var requiredIdentityHeaderNames = [...]string{
	HeaderUserID,
	HeaderTenantID,
	HeaderUserIsSuper,
	HeaderSubjectType,
	HeaderSubjectID,
	HeaderSubjectScopes,
}

type HeaderGetter interface{ Get(string) string }
type HeaderSetter interface{ Set(string, string) }
type HeaderDeleter interface{ Del(string) }

// ClaimsFromHeaders restores claims from headers written by a trusted gateway.
// It validates the complete principal instead of accepting a partially coherent
// user identity assembled from independent headers.
func ClaimsFromHeaders(header HeaderGetter) (Claims, bool, error) {
	if header == nil {
		return Claims{}, false, nil
	}
	values := make(map[string]string, len(identityHeaderNames))
	present := make(map[string]bool, len(identityHeaderNames))
	anyPresent := false
	for _, name := range identityHeaderNames {
		value, exists, err := identityHeaderValue(header, name)
		if err != nil {
			return Claims{}, true, err
		}
		values[name] = value
		present[name] = exists
		anyPresent = anyPresent || exists
	}
	if !anyPresent {
		return Claims{}, false, nil
	}
	for _, name := range requiredIdentityHeaderNames {
		if !present[name] {
			return Claims{}, true, fmt.Errorf("incomplete identity headers: missing %s", name)
		}
	}
	for _, name := range [...]string{HeaderUserID, HeaderTenantID, HeaderUserIsSuper, HeaderSubjectType, HeaderSubjectID} {
		if values[name] == "" {
			return Claims{}, true, fmt.Errorf("invalid identity header %s: value is empty", name)
		}
	}
	for _, name := range [...]string{HeaderTokenJTI, HeaderTokenExpiresAt} {
		if present[name] && values[name] == "" {
			return Claims{}, true, fmt.Errorf("invalid identity header %s: value is empty", name)
		}
	}
	subjectType := SubjectType(values[HeaderSubjectType])
	if subjectType == SubjectUser || subjectType == SubjectOAuthClient {
		// Gateway 中这两类主体只能来自 JWT，而平台 JWT 强制携带 jti/exp。
		// 任一头在代理链路中丢失都属于不完整身份，不能降级为可用 Claims。
		for _, name := range [...]string{HeaderTokenJTI, HeaderTokenExpiresAt} {
			if !present[name] || values[name] == "" {
				return Claims{}, true, fmt.Errorf("incomplete token identity headers: missing %s", name)
			}
		}
	}

	userID, err := parseOptionalInt64(values[HeaderUserID])
	if err != nil {
		return Claims{}, true, fmt.Errorf("invalid identity user ID: %w", err)
	}
	tenantID, err := parseOptionalInt64(values[HeaderTenantID])
	if err != nil {
		return Claims{}, true, fmt.Errorf("invalid identity tenant ID: %w", err)
	}
	isSuper, err := parseOptionalBool(values[HeaderUserIsSuper])
	if err != nil {
		return Claims{}, true, fmt.Errorf("invalid identity super flag: %w", err)
	}
	claims := Claims{
		SubjectType: subjectType,
		SubjectID:   values[HeaderSubjectID],
		UserID:      userID,
		TenantID:    tenantID,
		IsSuper:     isSuper,
		Scopes:      strings.Fields(values[HeaderSubjectScopes]),
		TokenID:     values[HeaderTokenJTI],
	}
	if expiresAt := values[HeaderTokenExpiresAt]; expiresAt != "" {
		unix, err := strconv.ParseInt(expiresAt, 10, 64)
		if err != nil || unix <= 0 {
			return Claims{}, true, fmt.Errorf("invalid identity expiration")
		}
		claims.ExpiresAt = time.Unix(unix, 0)
	}
	if err := claims.Validate(); err != nil {
		return Claims{}, true, fmt.Errorf("invalid identity claims: %w", err)
	}
	return claims.clone(), true, nil
}

func identityHeaderValue(header HeaderGetter, name string) (string, bool, error) {
	if valuesHeader, ok := header.(interface{ Values(string) []string }); ok {
		values := valuesHeader.Values(name)
		if len(values) > 1 {
			return "", true, fmt.Errorf("invalid identity header %s: multiple values", name)
		}
		if len(values) == 1 {
			return values[0], true, nil
		}
	}
	if keysHeader, ok := header.(interface{ Keys() []string }); ok {
		for _, key := range keysHeader.Keys() {
			if strings.EqualFold(key, name) {
				return header.Get(name), true, nil
			}
		}
	}
	value := header.Get(name)
	return value, value != "", nil
}

// SetClaimsHeaders writes a validated identity to trusted internal headers.
// Existing values are cleared first so optional fields cannot leak from a reused
// request or a caller-controlled header set.
func SetClaimsHeaders(header interface {
	HeaderSetter
	HeaderDeleter
}, claims Claims) error {
	if header == nil {
		return fmt.Errorf("identity header is nil")
	}
	ClearIdentityHeaders(header)
	if err := claims.Validate(); err != nil {
		return err
	}
	header.Set(HeaderSubjectType, string(claims.SubjectType))
	header.Set(HeaderSubjectID, claims.SubjectID)
	header.Set(HeaderUserID, strconv.FormatInt(claims.UserID, 10))
	header.Set(HeaderTenantID, strconv.FormatInt(claims.TenantID, 10))
	header.Set(HeaderUserIsSuper, strconv.FormatBool(claims.IsSuper))
	header.Set(HeaderSubjectScopes, strings.Join(append([]string(nil), claims.Scopes...), " "))
	if claims.TokenID != "" {
		header.Set(HeaderTokenJTI, claims.TokenID)
	}
	if !claims.ExpiresAt.IsZero() {
		header.Set(HeaderTokenExpiresAt, strconv.FormatInt(claims.ExpiresAt.Unix(), 10))
	}
	return nil
}

// ClearIdentityHeaders removes all identity headers and internal tokens before the trust boundary.
func ClearIdentityHeaders(header HeaderDeleter) {
	if header == nil {
		return
	}
	header.Del(HeaderInternalToken)
	for _, name := range identityHeaderNames {
		header.Del(name)
	}
}

// HasLegacyIdentityHeaders reports whether any untrusted plaintext identity header is present.
func HasLegacyIdentityHeaders(header HeaderGetter) bool {
	if header == nil {
		return false
	}
	for _, name := range identityHeaderNames {
		if header.Get(name) != "" {
			return true
		}
	}
	return false
}

func parseOptionalInt64(value string) (int64, error) {
	if value == "" {
		return 0, nil
	}
	return strconv.ParseInt(value, 10, 64)
}

func parseOptionalBool(value string) (bool, error) {
	switch value {
	case "", "0", "false":
		return false, nil
	case "1", "true":
		return true, nil
	default:
		return false, fmt.Errorf("expected 0, 1, true, or false")
	}
}
