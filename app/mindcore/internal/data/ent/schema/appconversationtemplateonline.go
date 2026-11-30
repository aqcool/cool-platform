package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// AppConversationTemplateOnline holds the schema definition for the AppConversationTemplateOnline entity.
type AppConversationTemplateOnline struct {
	ent.Schema
}

// Annotations of the AppConversationTemplateOnline.
func (AppConversationTemplateOnline) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "app_conversation_template_online"},
	}
}

// Mixin of the AppConversationTemplateOnline.
func (AppConversationTemplateOnline) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the AppConversationTemplateOnline.
func (AppConversationTemplateOnline) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("在线模板ID"),
		field.Int64("app_id").Comment("应用ID"),
		field.Int64("template_id").Comment("模板ID"),
		field.String("template_name").Comment("模板名称"),
		field.Text("template_json").Default("").Optional().Comment("模板定义(JSON)"),
		field.Time("published_at").Default(time.Now).Immutable().Comment("发布时间"),
	}
}

// Edges of the AppConversationTemplateOnline.
func (AppConversationTemplateOnline) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("app", App.Type).
			Ref("conversation_template_online").
			Field("app_id").
			Required().
			Unique(),
	}
}

// Indexes of the AppConversationTemplateOnline.
func (AppConversationTemplateOnline) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "app_id"),
		index.Fields("template_id"),
	}
}