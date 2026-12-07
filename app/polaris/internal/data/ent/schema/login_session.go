package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// LoginSession holds the schema definition for the LoginSession entity.
type LoginSession struct {
	ent.Schema
}

// Annotations of the LoginSession.
func (LoginSession) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "login_session"},
		schema.Comment("登录会话表"),
	}
}

// Fields of the LoginSession.
func (LoginSession) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("会话ID"),
		field.Int64("user_id").Comment("用户ID"),
		field.Int64("tenant_id").Comment("租户ID"),
		field.String("session_token").Unique().MaxLen(255).Comment("会话令牌"),
		field.String("device_info").Default("").MaxLen(500).Comment("设备信息"),
		field.String("ip_address").Default("").MaxLen(50).Comment("IP地址"),
		field.Text("user_agent").Default("").Comment("用户代理"),
		field.Time("last_active_at").Default(time.Now).Comment("最后活跃时间"),
		field.Time("expires_at").Comment("过期时间"),
		field.Int("status").Default(1).Comment("状态: 1活跃 2已登出 3已过期"),
		// 新增字段：设备指纹
		field.String("device_fingerprint").Default("").MaxLen(255).Comment("设备指纹"),
		// 新增字段：地理位置
		field.String("geo_city").Default("").MaxLen(100).Comment("城市"),
		field.String("geo_country").Default("").MaxLen(100).Comment("国家"),
		// 新增字段：认证信息
		field.JSON("auth_methods", []string{}).Optional().Comment("认证方式列表"),
		field.Time("auth_time").Optional().Nillable().Comment("认证时间"),
		// 新增字段：风险评估
		field.Int("risk_score").Default(0).Comment("风险分数 0-100"),
		field.String("risk_level").Default("").MaxLen(10).Comment("风险等级: low/medium/high"),
		// 新增字段：OIDC 关联
		field.Int64("oidc_session_id").Optional().Nillable().Comment("关联 OIDC Session"),
		// 时间戳
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the LoginSession.
func (LoginSession) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id"),
		index.Fields("tenant_id"),
		index.Fields("session_token").Unique(),
		index.Fields("status"),
		index.Fields("expires_at"),
	}
}
