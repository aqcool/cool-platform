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

// AppStaticConversationOnline holds the schema definition for the AppStaticConversationOnline entity.
type AppStaticConversationOnline struct {
	ent.Schema
}

// Annotations of the AppStaticConversationOnline.
func (AppStaticConversationOnline) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "app_static_conversation_online"},
	}
}

// Mixin of the AppStaticConversationOnline.
func (AppStaticConversationOnline) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the AppStaticConversationOnline.
func (AppStaticConversationOnline) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("在线配置ID"),
		field.Int64("app_id").Comment("应用ID"),
		field.Int64("draft_id").Comment("草稿ID"),
		field.Text("conversation_config_json").Default("").Optional().Comment("对话配置(JSON)"),
		field.Time("published_at").Default(time.Now).Immutable().Comment("发布时间"),
	}
}

// Edges of the AppStaticConversationOnline.
func (AppStaticConversationOnline) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("app", App.Type).
			Ref("static_conversation_online").
			Field("app_id").
			Required().
			Unique(),
	}
}

// Indexes of the AppStaticConversationOnline.
func (AppStaticConversationOnline) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "app_id"),
		index.Fields("draft_id"),
	}
}