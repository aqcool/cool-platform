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

// PluginVersion holds the schema definition for the PluginVersion entity.
type PluginVersion struct {
	ent.Schema
}

// Annotations of the PluginVersion.
func (PluginVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "plugin_version"},
	}
}

// Mixin of the PluginVersion.
func (PluginVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the PluginVersion.
func (PluginVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("版本ID"),
		field.Int64("plugin_id").Comment("插件ID"),
		field.Int64("developer_id").Comment("开发者ID"),
		field.Int64("app_id").Comment("应用ID"),
		field.String("icon_uri").Comment("图标URI"),
		field.String("server_url").Comment("服务器URL"),
		field.Int32("plugin_type").Default(1).Comment("插件类型: 1-http, 6-local"),
		field.String("version").Comment("版本号, e.g. v1.0.0"),
		field.String("version_desc").Optional().Comment("版本描述"),
		field.Text("manifest_json").Default("").Optional().Comment("清单(JSON)"),
		field.Text("openapi_json").Default("").Optional().Comment("OpenAPI定义(JSON)"),
		field.String("change_log").Default("").Optional().Comment("变更日志"),
		field.Int64("published_by").Default(0).Comment("发布者ID"),
		field.Time("published_at").Optional().Nillable().Comment("发布时间"),
	}
}

// Edges of the PluginVersion.
func (PluginVersion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("plugin", Plugin.Type).
			Ref("versions").
			Field("plugin_id").
			Required().
			Unique(),
	}
}

// Indexes of the PluginVersion.
func (PluginVersion) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "plugin_id"),
		index.Fields("plugin_id", "version").Unique(),
	}
}
