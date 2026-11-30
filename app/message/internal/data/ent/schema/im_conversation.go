package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/message/internal/data/ent/schema/mixin"
)

// ImConversation holds the schema definition for the ImConversation entity.
type ImConversation struct {
	ent.Schema
}

// Annotations of the ImConversation.
func (ImConversation) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "im_conversation"},
	}
}

// Mixin of the ImConversation.
func (ImConversation) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the ImConversation.
func (ImConversation) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable().
			Comment("会话ID"),
		field.Int("type").
			Default(1).
			Comment("会话类型: 1单聊 2群聊 3广播"),
		field.String("name").
			Optional().
			Nillable().
			MaxLen(100).
			Comment("会话名称"),
		field.String("avatar").
			Optional().
			Nillable().
			MaxLen(500).
			Comment("会话头像"),
		field.Int64("owner_id").
			Comment("创建者ID"),
		field.Int64("last_message_id").
			Optional().
			Nillable().
			Comment("最后一条消息ID"),
		field.Time("last_message_at").
			Optional().
			Nillable().
			Comment("最后消息时间"),
		field.Int("unread_count").
			Default(0).
			Comment("未读消息数"),
		field.Int("status").
			Default(1).
			Comment("状态: 1正常 2禁用 3删除"),
	}
}

// Indexes of the ImConversation.
func (ImConversation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "owner_id"),
		index.Fields("last_message_at"),
	}
}
