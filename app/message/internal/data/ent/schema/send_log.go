package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/message/internal/data/ent/schema/mixin"
)

// SendLog holds the schema definition for the SendLog entity.
type SendLog struct {
	ent.Schema
}

// Annotations of the SendLog.
func (SendLog) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "send_log"},
	}
}

// Mixin of the SendLog.
func (SendLog) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the SendLog.
func (SendLog) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable().
			Comment("发送记录ID"),
		field.Int("channel").
			Default(1).
			Comment("渠道: 1站内信 2邮件 3短信"),
		field.Int64("template_id").
			Optional().
			Nillable().
			Comment("模板ID"),
		field.String("template_code").
			Optional().
			Nillable().
			MaxLen(50).
			Comment("模板编码"),
		field.String("receiver").
			MaxLen(100).
			Comment("接收者(邮箱/手机/用户ID)"),
		field.String("subject").
			Optional().
			Nillable().
			MaxLen(200).
			Comment("主题"),
		field.String("content").
			MaxLen(5000).
			Comment("发送内容"),
		field.String("variables").
			Optional().
			Nillable().
			MaxLen(1000).
			Comment("变量值(JSON)"),
		field.String("provider").
			Optional().
			Nillable().
			MaxLen(50).
			Comment("服务商"),
		field.String("provider_message_id").
			Optional().
			Nillable().
			MaxLen(100).
			Comment("服务商消息ID"),
		field.Int("status").
			Default(1).
			Comment("状态: 1待发送 2发送中 3成功 4失败"),
		field.String("error_message").
			Optional().
			Nillable().
			MaxLen(500).
			Comment("错误信息"),
		field.Int("retry_count").
			Default(0).
			Comment("重试次数"),
		field.Time("sent_at").
			Optional().
			Nillable().
			Comment("发送时间"),
		field.Time("delivered_at").
			Optional().
			Nillable().
			Comment("送达时间"),
	}
}

// Indexes of the SendLog.
func (SendLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "channel"),
		index.Fields("tenant_id", "template_id"),
		index.Fields("receiver"),
		index.Fields("status"),
		index.Fields("created_at"),
	}
}
