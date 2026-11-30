package conf

// Tenant Tenant configuration
type Tenant struct {
	DefaultTenantSlug string `json:"default_tenant_slug" yaml:"default_tenant_slug"` // 默认租户标识
	EnableHeaderMode  bool   `json:"enable_header_mode" yaml:"enable_header_mode"`   // 启用 Header 模式
	EnableDomainMode  bool   `json:"enable_domain_mode" yaml:"enable_domain_mode"`   // 启用域名模式
}
