package openfga

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	ConditionTimeWindow = "time_window"
	EpochZero           = "1970-01-01T00:00:00Z"
)

// UserObject 构造 OpenFGA 用户主体标识（user:<userID>）。
func UserObject(userID int64) string {
	return fmt.Sprintf("user:%d", userID)
}

// ParseUserObject 从 user:<id> 解析用户 ID。
func ParseUserObject(user string) (int64, bool) {
	raw, ok := strings.CutPrefix(user, "user:")
	if !ok {
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil && id > 0
}

// TenantObject 构造租户对象标识（tenant:<tenantID>）。
func TenantObject(tenantID int64) string {
	return fmt.Sprintf("tenant:%d", tenantID)
}

// TenantUserset 构造租户关系集合标识（如 tenant:1#member）。
func TenantUserset(tenantID int64, relation string) string {
	return fmt.Sprintf("tenant:%d#%s", tenantID, relation)
}

// GroupObject 构造租户隔离的用户组对象标识（group:t<tenantID>_<groupID>）。
func GroupObject(tenantID, groupID int64) string {
	return fmt.Sprintf("group:t%d_%d", tenantID, groupID)
}

// GroupUserset 构造用户组关系集合标识（如 group:t<tenantID>_<groupID>#member_or_sub）。
func GroupUserset(tenantID, groupID int64, relation string) string {
	return fmt.Sprintf("group:t%d_%d#%s", tenantID, groupID, relation)
}

// ParseGroupUserset 从 group:t<tenantID>_<groupID>#member_or_sub（或兼容旧 #member）解析出指定租户的用户组 ID。
func ParseGroupUserset(tenantID int64, user string) (int64, bool) {
	prefix := fmt.Sprintf("group:t%d_", tenantID)
	raw, ok := strings.CutPrefix(user, prefix)
	if !ok {
		return 0, false
	}
	if trimmed, matched := strings.CutSuffix(raw, "#member_or_sub"); matched {
		raw = trimmed
	} else if trimmed, matched := strings.CutSuffix(raw, "#member"); matched {
		raw = trimmed
	} else {
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil && id > 0
}

// AppObject 构造租户隔离的应用对象标识（application:t<tenantID>_<appID>）。
func AppObject(tenantID, appID int64) string {
	return fmt.Sprintf("application:t%d_%d", tenantID, appID)
}

// RoleObject 构造租户隔离的角色对象标识（role:t<tenantID>_<roleID>）。
func RoleObject(tenantID, roleID int64) string {
	return fmt.Sprintf("role:t%d_%d", tenantID, roleID)
}

// RoleUserset 构造角色成员关系集合（role:t<tenantID>_<roleID>#assignee）。
func RoleUserset(tenantID, roleID int64) string {
	return fmt.Sprintf("role:t%d_%d#assignee", tenantID, roleID)
}

// ParseRoleObject 从 role:t<tenantID>_<roleID> 解析出指定租户的角色 ID。
func ParseRoleObject(tenantID int64, obj string) (int64, bool) {
	prefix := fmt.Sprintf("role:t%d_", tenantID)
	raw, ok := strings.CutPrefix(obj, prefix)
	if !ok {
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil && id > 0
}

// encodePermissionCode 将权限编码中的 OpenFGA 保留字符做可逆转义，避免触发对象 ID 格式约束（^[^:#\s]+$）。
func encodePermissionCode(code string) string {
	replacer := strings.NewReplacer(
		"~", "~7E",
		":", "~3A",
		"#", "~23",
		" ", "~20",
	)
	return replacer.Replace(strings.TrimSpace(code))
}

// decodePermissionCode 还原转义后的权限编码。
func decodePermissionCode(encoded string) string {
	replacer := strings.NewReplacer(
		"~3A", ":",
		"~23", "#",
		"~20", " ",
		"~7E", "~",
	)
	return replacer.Replace(encoded)
}

// PermissionObject 构造租户隔离的权限对象标识（permission:t<tenantID>_<encodedCode>）。
func PermissionObject(tenantID int64, code string) string {
	return fmt.Sprintf("permission:t%d_%s", tenantID, encodePermissionCode(code))
}

// ParsePermissionObject 从 permission:t<tenantID>_<encodedCode> 解析出属于该租户的原始权限编码。
func ParsePermissionObject(tenantID int64, obj string) (string, bool) {
	prefix := fmt.Sprintf("permission:t%d_", tenantID)
	encoded, ok := strings.CutPrefix(obj, prefix)
	if !ok || encoded == "" {
		return "", false
	}
	return decodePermissionCode(encoded), true
}
