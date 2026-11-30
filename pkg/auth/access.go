package auth

// Access 定义用户权限级别
type Access string

const (
	// AccessPlatformAdmin 平台超级管理员 - 跨租户，拥有所有权限
	AccessPlatformAdmin Access = "platform_admin"
	// AccessTenantAdmin 租户管理员 - 租户内管理权限
	AccessTenantAdmin Access = "tenant_admin"
	// AccessUser 普通用户 - 基础权限
	AccessUser Access = "user"
)

// IsPlatformAdmin 检查是否为平台管理员
func (a Access) IsPlatformAdmin() bool {
	return a == AccessPlatformAdmin
}

// IsTenantAdmin 检查是否为租户管理员（包含平台管理员）
func (a Access) IsTenantAdmin() bool {
	return a == AccessPlatformAdmin || a == AccessTenantAdmin
}

// String 返回字符串表示
func (a Access) String() string {
	return string(a)
}
