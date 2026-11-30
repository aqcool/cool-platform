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

// App holds the schema definition for the App entity.
type App struct {
	ent.Schema
}

// Annotations of the App.
func (App) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "app"},
	}
}

// Mixin of the App.
func (App) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the App.
func (App) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("应用ID"),
		field.Int64("folder_id").Optional().Nillable().Comment("所属项目ID"),
		field.String("name").Comment("应用名称"),
		field.String("description").Default("").Optional().Comment("应用描述"),
		field.String("icon_uri").Default("").Optional().Comment("应用图标URI"),
		field.Int64("owner_id").Default(0).Comment("所有者ID"),
		field.Int("status").Default(1).Comment("状态: 1草稿 2已发布 3已下线 4已删除"),
		field.Int64("default_workflow_id").Optional().Nillable().Comment("默认工作流ID"),
		field.Int("published_version").Default(0).Comment("已发布版本号"),
	}
}

// Indexes of the App.
func (App) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "owner_id"),
		index.Fields("tenant_id", "status"),
	}
}

// Edges of the App.
func (App) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("release_records", AppReleaseRecord.Type),
		edge.To("conversation_template_drafts", AppConversationTemplateDraft.Type),
		edge.To("conversation_template_online", AppConversationTemplateOnline.Type),
		edge.To("dynamic_conversation_drafts", AppDynamicConversationDraft.Type),
		edge.To("dynamic_conversation_online", AppDynamicConversationOnline.Type),
		edge.To("static_conversation_drafts", AppStaticConversationDraft.Type),
		edge.To("static_conversation_online", AppStaticConversationOnline.Type),
	}
}
