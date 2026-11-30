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

// PluginDraft holds the schema definition for the PluginDraft entity.
type PluginDraft struct {
	ent.Schema
}

// Annotations of the PluginDraft.
func (PluginDraft) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "plugin_draft"},
	}
}

// Mixin of the PluginDraft.
func (PluginDraft) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the PluginDraft.
func (PluginDraft) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("草稿ID"),
		field.Int64("plugin_id").Comment("插件ID"),
		field.Int64("developer_id").Comment("开发者ID"),
		field.Int64("app_id").Comment("应用ID"),
		field.String("icon_uri").Comment("图标URI"),
		field.String("server_url").Comment("服务器URL"),
		field.Int32("plugin_type").Default(1).Comment("插件类型: 1-http, 6-local"),
		field.Text("manifest_json").Default("").Optional().Comment("清单(JSON)"),
		field.Text("openapi_json").Default("").Optional().Comment("OpenAPI定义(JSON)"),
		field.Int("status").Default(1).Comment("状态: 1草稿 2已提交"),
	}
}

// Edges of the PluginDraft.
func (PluginDraft) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("plugin", Plugin.Type).
			Ref("drafts").
			Field("plugin_id").
			Required().
			Unique(),
	}
}

// Indexes of the PluginDraft.
func (PluginDraft) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "plugin_id"),
		index.Fields("plugin_id").Unique(),
	}
}
