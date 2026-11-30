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

// AgentToolDraft holds the schema definition for the AgentToolDraft entity.
type AgentToolDraft struct {
	ent.Schema
}

// Annotations of the AgentToolDraft.
func (AgentToolDraft) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "agent_tool_draft"},
	}
}

// Mixin of the AgentToolDraft.
func (AgentToolDraft) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the AgentToolDraft.
func (AgentToolDraft) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("关联ID"),
		field.Int64("agent_id").Comment("Agent ID"),
		field.Int64("plugin_id").Comment("插件ID"),
		field.Int64("tool_id").Comment("工具ID"),
		field.String("sub_url").Comment("子URL路径"),
		field.String("method").Comment("HTTP请求方法"),
		field.String("tool_name").Comment("工具名称"),
		field.String("tool_version").Comment("工具版本, e.g. v1.0.0"),
		field.JSON("operation", map[string]any{}).Optional().Comment("OpenAPI Operation Schema"),
		field.Int32("source").Default(0).Comment("工具来源: 0-默认, 1-coze saas"),
		field.Text("config_json").Default("").Optional().Comment("配置(JSON)"),
		field.Int("sort").Default(0).Comment("排序"),
	}
}

// Edges of the AgentToolDraft.
func (AgentToolDraft) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).
			Ref("tool_drafts").
			Field("agent_id").
			Required().
			Unique(),
		edge.From("tool", Tool.Type).
			Ref("agent_drafts").
			Field("tool_id").
			Required().
			Unique(),
	}
}

// Indexes of the AgentToolDraft.
func (AgentToolDraft) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "agent_id"),
		index.Fields("agent_id", "tool_id").Unique(),
	}
}
