package auth

import "fmt"

const (
	// UserObjectType 用户对象类型
	UserObjectType = "user"
	// MenuObjectType 菜单对象类型
	MenuObjectType = "menu"
	// TenantObjectType 租户对象类型
	TenantObjectType = "tenant"
	// RoleObjectType 角色对象类型
	RoleObjectType = "role"
	// DocumentObjectType 文档对象类型
	DocumentObjectType = "document"
)

// UserObject 构建用户对象标识
func UserObject(userID int64) string {
	return fmt.Sprintf("%s:%d", UserObjectType, userID)
}

// MenuObject 构建菜单对象标识
func MenuObject(menuKey string) string {
	return fmt.Sprintf("%s:%s", MenuObjectType, menuKey)
}

// TenantObject 构建租户对象标识
func TenantObject(tenantID int64) string {
	return fmt.Sprintf("%s:%d", TenantObjectType, tenantID)
}

// RoleObject 构建角色对象标识
func RoleObject(roleID int64) string {
	return fmt.Sprintf("%s:%d", RoleObjectType, roleID)
}

// DocumentObject 构建文档对象标识
func DocumentObject(documentID int64) string {
	return fmt.Sprintf("%s:%d", DocumentObjectType, documentID)
}