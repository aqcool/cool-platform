package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/message/internal/data/ent/schema/mixin"
)

// ImMessage holds the schema definition for the ImMessage entity.
type ImMessage struct {
	ent.Schema
}

// Annotations of the ImMessage.
func (ImMessage) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "im_message"},
	}
}

// Mixin of the ImMessage.
func (ImMessage) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the ImMessage.
func (ImMessage) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable().
			Comment("消息ID"),
		field.Int64("conversation_id").
			Comment("会话ID"),
		field.Int64("sender_id").
			Comment("发送者ID"),
		field.Int("type").
			Default(1).
			Comment("消息类型: 1文本 2图片 3文件 4音频 5视频 6位置 7系统"),
		field.String("content").
			MaxLen(5000).
			Comment("消息内容"),
		field.String("extra").
			Optional().
			Nillable().
			MaxLen(2000).
			Comment("扩展信息(JSON)"),
		field.Int64("reply_to_id").
			Optional().
			Nillable().
			Comment("回复消息ID"),
		field.String("read_by").
			Optional().
			Nillable().
			MaxLen(2000).
			Comment("已读用户ID列表(JSON数组)"),
		field.Time("recalled_at").
			Optional().
			Nillable().
			Comment("撤回时间"),
		field.Time("edited_at").
			Optional().
			Nillable().
			Comment("编辑时间"),
		field.Int("status").
			Default(1).
			Comment("状态: 1正常 2撤回 3删除"),
		field.Bool("is_pinned").
			Default(false).
			Comment("是否固定"),
		field.Time("pinned_at").
			Optional().
			Nillable().
			Comment("固定时间"),
		field.Int64("pinned_by").
			Optional().
			Nillable().
			Comment("固定操作者ID"),
	}
}

// Indexes of the ImMessage.
func (ImMessage) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "conversation_id", "created_at"),
		index.Fields("tenant_id", "sender_id"),
		index.Fields("recalled_at"),
		index.Fields("tenant_id", "conversation_id", "is_pinned"),
	}
}
