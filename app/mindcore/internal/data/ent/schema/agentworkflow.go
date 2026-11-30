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

type AgentWorkflow struct {
	ent.Schema
}

func (AgentWorkflow) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "agent_workflow"},
		schema.Comment("Agent工作流绑定"),
	}
}

func (AgentWorkflow) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("绑定ID"),
		field.Int64("agent_id").Comment("Agent ID"),
		field.Int64("workflow_id").Comment("工作流ID"),
		field.String("role").Comment("绑定角色: entry/tool"),
		field.Bool("enabled").Default(true).Comment("是否启用"),
		field.Text("config_json").Default("").Optional().Comment("绑定配置"),
	}
}

func (AgentWorkflow) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).Ref("workflow_bindings").Field("agent_id").Required().Unique(),
		edge.From("workflow", Workflow.Type).Ref("agent_bindings").Field("workflow_id").Required().Unique(),
	}
}

func (AgentWorkflow) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "agent_id"), index.Fields("tenant_id", "agent_id", "workflow_id").Unique()}
}

func (AgentWorkflow) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}, mixin.SoftDeleteMixin{}}
}
