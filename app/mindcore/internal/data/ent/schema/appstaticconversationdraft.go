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

// AppStaticConversationDraft holds the schema definition for the AppStaticConversationDraft entity.
type AppStaticConversationDraft struct {
	ent.Schema
}

// Annotations of the AppStaticConversationDraft.
func (AppStaticConversationDraft) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "app_static_conversation_draft"},
	}
}

// Mixin of the AppStaticConversationDraft.
func (AppStaticConversationDraft) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the AppStaticConversationDraft.
func (AppStaticConversationDraft) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("草稿ID"),
		field.Int64("app_id").Comment("应用ID"),
		field.Text("conversation_config_json").Default("").Optional().Comment("对话配置(JSON)"),
		field.Int("status").Default(1).Comment("状态: 1草稿"),
	}
}

// Edges of the AppStaticConversationDraft.
func (AppStaticConversationDraft) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("app", App.Type).
			Ref("static_conversation_drafts").
			Field("app_id").
			Required().
			Unique(),
	}
}

// Indexes of the AppStaticConversationDraft.
func (AppStaticConversationDraft) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "app_id"),
	}
}