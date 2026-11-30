package casbin

import (
	"strconv"

	"github.com/aqcool/cool-platform/pkg/authn"
)

func TenantDomain(tenantID int64) (string, bool) {
	if tenantID <= 0 {
		return "", false
	}
	return strconv.FormatInt(tenantID, 10), true
}

func UserSubject(userID int64) string {
	return strconv.FormatInt(userID, 10)
}

func RoleSubject(roleID int64) string {
	return strconv.FormatInt(roleID, 10)
}

// ClaimsSubject 将认证层的类型化主体映射为 Casbin 使用的主体名称。
// 用户和角色在 Casbin 中统一使用裸业务 ID；其他主体继续保留认证层命名，避免改变其既有契约。
func ClaimsSubject(claims authn.Claims) string {
	subject := claims.Subject()
	if subject == "" || claims.SubjectType != authn.SubjectUser {
		return subject
	}
	if claims.UserID <= 0 {
		return ""
	}
	return UserSubject(claims.UserID)
}

func ActionResource(code string) string {
	return code
}
