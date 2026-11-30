package auth

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
)

// Auth user auth.
type Auth struct {
	UserID   int64  `json:"uid"`
	TenantID int64  `json:"tid"`
	Access   Access `json:"acc"`
	JTI      string `json:"jti"` // Token 唯一标识
	Type     string `json:"typ"` // Token 类型: "access", "refresh" 或 "client"
	Scope    string `json:"scp,omitempty"`    // OAuth scope（可选）
	ClientID string `json:"cid,omitempty"`    // OAuth client_id（可选）
	jwt.RegisteredClaims
}

// HasAdminAccess 检查用户是否具有平台管理员权限。
func (a *Auth) HasAdminAccess() bool {
	return a.Access.IsPlatformAdmin()
}

// IsTenantAdmin 检查用户是否具有租户管理员权限（包含平台管理员）。
func (a *Auth) IsTenantAdmin() bool {
	return a.Access.IsTenantAdmin()
}

// IsTenantMember 检查用户是否属于指定租户。
func (a *Auth) IsTenantMember(tenantID int64) bool {
	return a.TenantID == tenantID
}

type authKey struct{}

// NewContext returns a new Context that carries value.
func NewContext(ctx context.Context, auth *Auth) context.Context {
	return context.WithValue(ctx, authKey{}, auth)
}

// FromContext returns the Auth value stored in ctx, if any.
func FromContext(ctx context.Context) (auth *Auth, ok bool) {
	auth, ok = ctx.Value(authKey{}).(*Auth)
	return
}

// GetTenantID 从上下文获取租户ID。
func GetTenantID(ctx context.Context) int64 {
	if auth, ok := FromContext(ctx); ok {
		return auth.TenantID
	}
	return 0
}

// GetUserID 从上下文获取用户ID。
func GetUserID(ctx context.Context) int64 {
	if auth, ok := FromContext(ctx); ok {
		return auth.UserID
	}
	return 0
}

// GetJTI 从上下文获取 Token 唯一标识。
func GetJTI(ctx context.Context) string {
	if auth, ok := FromContext(ctx); ok {
		return auth.JTI
	}
	return ""
}
