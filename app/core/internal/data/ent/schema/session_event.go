package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// SessionEvent holds the schema definition for the SessionEvent entity.
// 会话事件表，用于记录会话全生命周期事件，支持审计追溯。
type SessionEvent struct {
	ent.Schema
}

// Annotations of the SessionEvent.
func (SessionEvent) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "session_events"},
		schema.Comment("会话事件表"),
	}
}

// Fields of the SessionEvent.
func (SessionEvent) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("事件ID"),
		field.Int64("session_id").Comment("关联 login_session.id"),
		field.String("event_type").MaxLen(50).Comment("事件类型"),
		field.Int64("user_id").Comment("用户ID"),
		field.Int64("tenant_id").Comment("租户ID"),
		field.String("identity").Default("").MaxLen(255).Comment("登录身份快照（用户名/邮箱/手机号）"),
		field.String("ip_address").Default("").MaxLen(50).Comment("IP地址"),
		field.Text("user_agent").Default("").Comment("User Agent"),
		field.String("device_fingerprint").Default("").MaxLen(255).Comment("设备指纹"),
		field.String("geo_city").Default("").MaxLen(100).Comment("城市"),
		field.String("geo_country").Default("").MaxLen(100).Comment("国家"),
		field.Float("geo_latitude").Default(0).Comment("纬度"),
		field.Float("geo_longitude").Default(0).Comment("经度"),
		field.String("auth_method").Default("").MaxLen(20).Comment("认证方式: password/totp/webauthn/oauth"),
		field.Int("risk_score").Default(0).Comment("风险分数 0-100"),
		field.String("risk_level").Default("").MaxLen(10).Comment("风险等级: low/medium/high"),
		field.String("trace_id").Default("").MaxLen(32).Comment("OpenTelemetry Trace ID"),
		field.JSON("metadata", map[string]interface{}{}).Optional().Comment("扩展元数据"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
	}
}

// Indexes of the SessionEvent.
func (SessionEvent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("session_id"),
		index.Fields("user_id"),
		index.Fields("tenant_id"),
		index.Fields("event_type"),
		index.Fields("created_at"),
		index.Fields("user_id", "created_at"),
		index.Fields("tenant_id", "event_type", "created_at"),
		index.Fields("trace_id"),
	}
}
