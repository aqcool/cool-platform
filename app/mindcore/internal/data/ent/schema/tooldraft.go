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

// ToolDraft holds the schema definition for the ToolDraft entity.
type ToolDraft struct {
	ent.Schema
}

// Annotations of the ToolDraft.
func (ToolDraft) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tool_draft"},
	}
}

// Mixin of the ToolDraft.
func (ToolDraft) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the ToolDraft.
func (ToolDraft) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("草稿ID"),
		field.Int64("plugin_id").Comment("插件ID"),
		field.Int64("tool_id").Comment("工具ID"),
		field.String("sub_url").Comment("子URL路径"),
		field.String("method").Comment("HTTP请求方法"),
		field.JSON("operation", map[string]any{}).Optional().Comment("OpenAPI Operation Schema"),
		field.Int32("debug_status").Default(0).Comment("调试状态: 0-未通过, 1-通过"),
		field.Int32("activated_status").Default(0).Comment("激活状态: 0-已激活, 1-已停用"),
		field.Text("config_json").Default("").Optional().Comment("配置(JSON)"),
		field.Int("status").Default(1).Comment("状态: 1草稿 2已提交"),
	}
}

// Edges of the ToolDraft.
func (ToolDraft) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tool", Tool.Type).
			Ref("drafts").
			Field("tool_id").
			Required().
			Unique(),
	}
}

// Indexes of the ToolDraft.
func (ToolDraft) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "tool_id"),
		index.Fields("tool_id").Unique(),
	}
}
