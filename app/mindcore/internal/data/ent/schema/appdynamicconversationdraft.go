package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// AppDynamicConversationDraft holds the schema definition for the AppDynamicConversationDraft entity.
type AppDynamicConversationDraft struct {
	ent.Schema
}

// Annotations of the AppDynamicConversationDraft.
func (AppDynamicConversationDraft) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "app_dynamic_conversation_draft"},
	}
}

// Mixin of the AppDynamicConversationDraft.
func (AppDynamicConversationDraft) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the AppDynamicConversationDraft.
func (AppDynamicConversationDraft) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("草稿ID"),
		field.Int64("app_id").Comment("应用ID"),
		field.Int64("connector_id").Comment("发布渠道ID"),
		field.Text("conversation_config_json").Default("").Optional().Comment("对话配置(JSON)"),
		field.Int("status").Default(1).Comment("状态: 1草稿"),
	}
}

// Edges of the AppDynamicConversationDraft.
func (AppDynamicConversationDraft) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("app", App.Type).
			Ref("dynamic_conversation_drafts").
			Field("app_id").
			Required().
			Unique(),
	}
}

// Indexes of the AppDynamicConversationDraft.
func (AppDynamicConversationDraft) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "app_id"),
		index.Fields("connector_id"),
	}
}