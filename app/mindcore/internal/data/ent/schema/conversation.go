package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// Conversation holds the schema definition for the Conversation entity.
type Conversation struct {
	ent.Schema
}

// Annotations of the Conversation.
func (Conversation) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "conversation"},
	}
}

// Mixin of the Conversation.
func (Conversation) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the Conversation.
func (Conversation) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("会话ID"),
		field.Int64("connector_id").Default(0).Optional().Nillable().Comment("发布渠道ID"),
		field.Int64("app_id").Default(0).Optional().Comment("应用ID"),
		field.Int64("agent_id").Default(0).Comment("Agent ID"),
		field.Int64("workflow_id").Default(0).Optional().Comment("直接关联的工作流ID(对话流)"),
		field.Int("scene").Default(0).Comment("会话场景"),
		field.Int64("section_id").Default(0).Comment("Section ID"),
		field.String("user_id").Default("").Comment("用户ID"),
		field.Int64("creator_id").Default(0).Optional().Comment("创建者ID"),
		field.String("title").Default("").Comment("会话标题(name)"),
		field.Text("ext").Default("").Optional().Comment("扩展信息"),
		field.Int("status").Default(1).Comment("状态: 1正常 2已删除"),
		field.Text("context_json").Default("").Optional().Comment("会话上下文(JSON)"),
	}
}

// Indexes of the Conversation.
func (Conversation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "user_id"),
		index.Fields("tenant_id", "app_id"),
		index.Fields("tenant_id", "agent_id"),
		index.Fields("tenant_id", "workflow_id"),
		index.Fields("tenant_id", "connector_id"),
		index.Fields("tenant_id", "section_id"),
		index.Fields("tenant_id", "status"),
	}
}

