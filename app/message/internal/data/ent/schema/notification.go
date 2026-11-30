package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/message/internal/data/ent/schema/mixin"
)

// Notification holds the schema definition for the Notification entity.
type Notification struct {
	ent.Schema
}

// Annotations of the Notification.
func (Notification) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "notification"},
	}
}

// Mixin of the Notification.
func (Notification) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the Notification.
func (Notification) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable().
			Comment("通知ID"),
		field.Int64("receiver_id").
			Comment("接收者ID"),
		field.Int64("sender_id").
			Optional().
			Nillable().
			Comment("发送者ID"),
		field.Int("type").
			Default(1).
			Comment("通知类型: 1系统通知 2用户消息 3告警"),
		field.String("title").
			MaxLen(200).
			Comment("标题"),
		field.String("content").
			MaxLen(5000).
			Comment("内容"),
		field.String("data").
			Optional().
			Nillable().
			MaxLen(2000).
			Comment("扩展数据(JSON)"),
		field.Int("priority").
			Default(1).
			Comment("优先级: 1普通 2重要 3紧急"),
		field.Time("read_at").
			Optional().
			Nillable().
			Comment("阅读时间"),
		field.Int("status").
			Default(1).
			Comment("状态: 1未读 2已读 3删除"),
	}
}

// Indexes of the Notification.
func (Notification) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "receiver_id", "status"),
		index.Fields("tenant_id", "receiver_id", "read_at"),
		index.Fields("created_at"),
	}
}
