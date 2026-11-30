package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OAuthToken holds the schema definition for the OAuthToken entity.
// OAuth 令牌表，用于完整的令牌生命周期管理，支持 Refresh Token 轮换。
type OAuthToken struct {
	ent.Schema
}

// Annotations of the OAuthToken.
func (OAuthToken) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "oauth_tokens"},
		schema.Comment("OAuth令牌表"),
	}
}

// Fields of the OAuthToken.
func (OAuthToken) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("令牌记录ID"),
		field.Int64("tenant_id").Comment("租户ID"),
		field.String("client_id").MaxLen(100).Comment("客户端ID"),
		field.Int64("user_id").Optional().Nillable().Comment("用户ID (client_credentials 时为空)"),

		// Access Token
		field.String("access_token_jti").Unique().MaxLen(100).Comment("Access Token JTI"),
		field.String("access_token_hash").Default("").MaxLen(255).Sensitive().Comment("Token hash (用于不透明令牌)"),

		// Refresh Token
		field.String("refresh_token_jti").Unique().Optional().Nillable().MaxLen(100).Comment("Refresh Token JTI"),
		field.String("refresh_token_hash").Default("").Optional().Nillable().MaxLen(255).Sensitive().Comment("Refresh Token hash"),
		field.String("previous_refresh_token_jti").Default("").Optional().Nillable().MaxLen(100).Comment("前一个 Refresh Token (轮换支持)"),

		// Token 元数据
		field.String("token_type").Default("Bearer").MaxLen(20).Comment("Bearer/JWT"),
		field.String("scope").Default("").MaxLen(1000).Comment("权限范围"),
		field.JSON("audience", []string{}).Optional().Comment("受众列表"),
		field.String("nonce").Default("").Optional().MaxLen(255).Comment("OIDC nonce"),

		// 认证信息
		field.JSON("auth_methods", []string{}).Optional().Comment("认证方式列表"),
		field.Time("auth_time").Optional().Nillable().Comment("认证时间"),

		// Session 关联
		field.Int64("session_id").Optional().Nillable().Comment("关联 login_session.id"),

		// 生命周期
		field.Time("access_expires_at").Comment("Access Token 过期时间"),
		field.Time("refresh_expires_at").Optional().Nillable().Comment("Refresh Token 绝对过期时间"),
		field.Time("refresh_idle_expires_at").Optional().Nillable().Comment("Refresh Token 空闲过期时间（必须在指定时间内使用）"),
		field.Time("last_used_at").Optional().Nillable().Comment("最后使用时间"),

		// 状态
		field.String("status").Default("active").MaxLen(20).Comment("active/revoked/expired"),
		field.Time("revoked_at").Optional().Nillable().Comment("撤销时间"),
		field.String("revoke_reason").Default("").Optional().MaxLen(100).Comment("撤销原因"),

		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the OAuthToken.
func (OAuthToken) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("access_token_jti").Unique(),
		index.Fields("refresh_token_jti").Unique(),
		index.Fields("client_id", "user_id"),
		index.Fields("session_id"),
		index.Fields("status", "access_expires_at"),
		index.Fields("refresh_token_jti", "status"),
	}
}
