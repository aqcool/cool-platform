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

// AppConversationTemplateDraft holds the schema definition for the AppConversationTemplateDraft entity.
type AppConversationTemplateDraft struct {
	ent.Schema
}

// Annotations of the AppConversationTemplateDraft.
func (AppConversationTemplateDraft) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "app_conversation_template_draft"},
	}
}

// Mixin of the AppConversationTemplateDraft.
func (AppConversationTemplateDraft) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the AppConversationTemplateDraft.
func (AppConversationTemplateDraft) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("草稿ID"),
		field.Int64("app_id").Comment("应用ID"),
		field.String("template_name").Comment("模板名称"),
		field.Text("template_json").Default("").Optional().Comment("模板定义(JSON)"),
		field.Int("status").Default(1).Comment("状态: 1草稿"),
	}
}

// Edges of the AppConversationTemplateDraft.
func (AppConversationTemplateDraft) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("app", App.Type).
			Ref("conversation_template_drafts").
			Field("app_id").
			Required().
			Unique(),
	}
}

// Indexes of the AppConversationTemplateDraft.
func (AppConversationTemplateDraft) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "app_id"),
	}
}