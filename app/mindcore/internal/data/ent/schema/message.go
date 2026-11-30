package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// Message holds the schema definition for the Message entity.
type Message struct {
	ent.Schema
}

// Annotations of the Message.
func (Message) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "message"},
	}
}

// Mixin of the Message.
func (Message) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the Message.
func (Message) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("消息ID"),
		field.Int64("run_id").Default(0).Comment("运行ID"),
		field.Int64("conversation_id").Comment("会话ID"),
		field.String("user_id").Default("").Comment("用户ID"),
		field.Int64("agent_id").Default(0).Comment("Agent ID"),
		field.String("role").Comment("角色: user/assistant/system"),
		field.String("content_type").Default("1").Comment("内容类型: 1文本"),
		field.Text("content").Default("").Optional().Comment("消息内容"),
		field.String("message_type").Default("").Comment("消息类型"),
		field.Text("display_content").Default("").Optional().Comment("显示内容"),
		field.Text("ext").Default("").Optional().Comment("消息扩展信息"),
		field.Int64("section_id").Default(0).Optional().Comment("Section ID"),
		field.Int("broken_position").Default(-1).Optional().Comment("断点位置"),
		field.Int("status").Default(1).Comment("消息状态: 1可用 2已删除 3已替换 4中断 5失败 6流式中 7待处理"),
		field.Text("model_content").Default("").Optional().Comment("模型内容"),
		field.Text("meta_info").Default("").Optional().Comment("文本标记信息，如引用和高亮"),
		field.Text("reasoning_content").Default("").Optional().Comment("推理内容"),
		field.Text("tool_call_json").Default("").Optional().Comment("工具调用(JSON)"),
		field.Text("token_usage_json").Default("").Optional().Comment("Token使用量(JSON)"),
	}
}

// Indexes of the Message.
func (Message) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "conversation_id", "created_at"),
		index.Fields("tenant_id", "conversation_id"),
		index.Fields("run_id"),
		index.Fields("agent_id"),
		index.Fields("section_id"),
		index.Fields("status"),
	}
}
