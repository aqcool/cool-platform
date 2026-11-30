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

// ToolVersion holds the schema definition for the ToolVersion entity.
type ToolVersion struct {
	ent.Schema
}

// Annotations of the ToolVersion.
func (ToolVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tool_version"},
	}
}

// Mixin of the ToolVersion.
func (ToolVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the ToolVersion.
func (ToolVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("版本ID"),
		field.Int64("tool_id").Comment("工具ID"),
		field.Int64("plugin_id").Comment("插件ID"),
		field.String("version").Comment("版本号, e.g. v1.0.0"),
		field.String("sub_url").Comment("子URL路径"),
		field.String("method").Comment("HTTP请求方法"),
		field.JSON("operation", map[string]any{}).Optional().Comment("OpenAPI Operation Schema"),
		field.Text("config_json").Default("").Optional().Comment("配置(JSON)"),
		field.String("change_log").Default("").Optional().Comment("变更日志"),
		field.Int64("published_by").Default(0).Comment("发布者ID"),
		field.Time("published_at").Optional().Nillable().Comment("发布时间"),
	}
}

// Edges of the ToolVersion.
func (ToolVersion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tool", Tool.Type).
			Ref("versions").
			Field("tool_id").
			Required().
			Unique(),
	}
}

// Indexes of the ToolVersion.
func (ToolVersion) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "tool_id"),
		index.Fields("tool_id", "version").Unique(),
	}
}
