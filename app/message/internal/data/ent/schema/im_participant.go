package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/message/internal/data/ent/schema/mixin"
)

// ImParticipant holds the schema definition for the ImParticipant entity.
type ImParticipant struct {
	ent.Schema
}

// Annotations of the ImParticipant.
func (ImParticipant) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "im_participant"},
	}
}

// Mixin of the ImParticipant.
func (ImParticipant) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TenantMixin{},
	}
}

// Fields of the ImParticipant.
func (ImParticipant) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable().
			Comment("参与者ID"),
		field.Int64("conversation_id").
			Comment("会话ID"),
		field.Int64("user_id").
			Comment("用户ID"),
		field.Int("role").
			Default(1).
			Comment("角色: 1普通成员 2管理员 3创建者"),
		field.Int64("last_read_message_id").
			Optional().
			Nillable().
			Comment("最后阅读消息ID"),
		field.Time("last_read_at").
			Optional().
			Nillable().
			Comment("最后阅读时间"),
		field.Bool("muted").
			Default(false).
			Comment("是否静音"),
		field.Time("joined_at").
			Default(time.Now).
			Immutable().
			Comment("加入时间"),
		field.Time("left_at").
			Optional().
			Nillable().
			Comment("离开时间"),
		field.Int("status").
			Default(1).
			Comment("状态: 1正常 2已离开 3被移除"),
	}
}

// Indexes of the ImParticipant.
func (ImParticipant) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "conversation_id", "user_id").Unique(),
		index.Fields("tenant_id", "user_id"),
	}
}
