package oauth

import (
	"strings"
)

// OpenID Connect 标准 Scope
const (
	ScopeOpenID   = "openid"
	ScopeProfile  = "profile"
	ScopeEmail    = "email"
	ScopePhone    = "phone"
	ScopeAddress  = "address"
	ScopeOfflineAccess = "offline_access"
)

// 业务 Scope 定义
const (
	// 用户管理
	ScopeUserRead   = "user:read"
	ScopeUserWrite  = "user:write"

	// 角色权限
	ScopeRoleRead   = "role:read"
	ScopeRoleWrite  = "role:write"

	// 文档管理
	ScopeDocumentRead  = "document:read"
	ScopeDocumentWrite = "document:write"

	// 管理权限
	ScopeAdminRead  = "admin:read"
	ScopeAdminWrite = "admin:write"
)

// ScopeDefinition Scope 定义
type ScopeDefinition struct {
	Name        string
	Description string
	IsDefault   bool // 是否默认授予
}

// 预定义的 Scope 列表
var predefinedScopes = map[string]ScopeDefinition{
	// OpenID Connect
	ScopeOpenID: {
		Name:        ScopeOpenID,
		Description: "访问用户基本信息",
		IsDefault:   true,
	},
	ScopeProfile: {
		Name:        ScopeProfile,
		Description: "访问用户资料",
		IsDefault:   false,
	},
	ScopeEmail: {
		Name:        ScopeEmail,
		Description: "访问邮箱地址",
		IsDefault:   false,
	},
	ScopePhone: {
		Name:        ScopePhone,
		Description: "访问手机号码",
		IsDefault:   false,
	},
	ScopeAddress: {
		Name:        ScopeAddress,
		Description: "访问地址信息",
		IsDefault:   false,
	},
	ScopeOfflineAccess: {
		Name:        ScopeOfflineAccess,
		Description: "获取 refresh token",
		IsDefault:   false,
	},

	// 业务权限
	ScopeUserRead: {
		Name:        ScopeUserRead,
		Description: "读取用户信息",
		IsDefault:   false,
	},
	ScopeUserWrite: {
		Name:        ScopeUserWrite,
		Description: "修改用户信息",
		IsDefault:   false,
	},
	ScopeRoleRead: {
		Name:        ScopeRoleRead,
		Description: "读取角色信息",
		IsDefault:   false,
	},
	ScopeRoleWrite: {
		Name:        ScopeRoleWrite,
		Description: "修改角色信息",
		IsDefault:   false,
	},
	ScopeDocumentRead: {
		Name:        ScopeDocumentRead,
		Description: "读取文档",
		IsDefault:   false,
	},
	ScopeDocumentWrite: {
		Name:        ScopeDocumentWrite,
		Description: "创建/修改文档",
		IsDefault:   false,
	},
	ScopeAdminRead: {
		Name:        ScopeAdminRead,
		Description: "管理员只读权限",
		IsDefault:   false,
	},
	ScopeAdminWrite: {
		Name:        ScopeAdminWrite,
		Description: "管理员读写权限",
		IsDefault:   false,
	},
}

// ParseScopes 解析 Scope 字符串为列表
func ParseScopes(scopeStr string) []string {
	if scopeStr == "" {
		return []string{}
	}

	scopes := strings.Split(scopeStr, " ")
	result := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		scope = strings.TrimSpace(scope)
		if scope != "" {
			result = append(result, scope)
		}
	}
	return result
}

// JoinScopes 将 Scope 列表合并为字符串
func JoinScopes(scopes []string) string {
	return strings.Join(scopes, " ")
}

// ValidateScopes 验证 Scope 是否有效
func ValidateScopes(scopes []string) error {
	for _, scope := range scopes {
		if _, exists := predefinedScopes[scope]; !exists {
			return NewOAuthError(ErrInvalidScope, "unknown scope: "+scope)
		}
	}
	return nil
}

// FilterScopes 过滤出有效的 Scope
func FilterScopes(requestedScopes, allowedScopes []string) []string {
	allowedSet := make(map[string]bool)
	for _, scope := range allowedScopes {
		allowedSet[scope] = true
	}

	result := make([]string, 0)
	for _, scope := range requestedScopes {
		if allowedSet[scope] {
			result = append(result, scope)
		}
	}
	return result
}

// GetDefaultScopes 获取默认 Scope
func GetDefaultScopes() []string {
	scopes := make([]string, 0)
	for _, def := range predefinedScopes {
		if def.IsDefault {
			scopes = append(scopes, def.Name)
		}
	}
	return scopes
}

// GetScopeDescription 获取 Scope 描述
func GetScopeDescription(scope string) string {
	if def, exists := predefinedScopes[scope]; exists {
		return def.Description
	}
	return ""
}

// ContainsScope 检查 Scope 列表是否包含指定 Scope
func ContainsScope(scopes []string, target string) bool {
	for _, scope := range scopes {
		if scope == target {
			return true
		}
	}
	return false
}

// HasOfflineAccess 检查是否请求了离线访问
func HasOfflineAccess(scopes []string) bool {
	return ContainsScope(scopes, ScopeOfflineAccess)
}

// IsOIDCRequest 检查是否是 OIDC 请求
func IsOIDCRequest(scopes []string) bool {
	return ContainsScope(scopes, ScopeOpenID)
}