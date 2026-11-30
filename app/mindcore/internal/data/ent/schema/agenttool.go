package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/pkg/mixin"
)

type AgentTool struct {
	ent.Schema
}

func (AgentTool) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "agent_tool"},
		schema.Comment("Agent工具绑定"),
	}
}

func (AgentTool) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("绑定ID"),
		field.Int64("agent_id").Comment("Agent ID"),
		field.Int64("tool_id").Comment("Tool ID"),
		field.Bool("enabled").Default(true).Comment("是否启用"),
		field.Text("config_json").Default("").Optional().Comment("绑定配置"),
	}
}

func (AgentTool) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).Ref("tool_bindings").Field("agent_id").Required().Unique(),
		edge.From("tool", Tool.Type).Ref("agent_bindings").Field("tool_id").Required().Unique(),
	}
}

func (AgentTool) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "agent_id"), index.Fields("tenant_id", "agent_id", "tool_id").Unique()}
}

func (AgentTool) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}, mixin.SoftDeleteMixin{}}
}
