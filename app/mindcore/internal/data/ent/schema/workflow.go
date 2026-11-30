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

// Workflow holds the schema definition for the Workflow entity.
type Workflow struct {
	ent.Schema
}

// Annotations of the Workflow.
func (Workflow) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "workflow"},
		schema.Comment("工作流表"),
	}
}

// Mixin of the Workflow.
func (Workflow) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the Workflow.
func (Workflow) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("工作流ID"),
		field.String("name").Comment("工作流名称"),
		field.String("description").Default("").Optional().Comment("工作流描述"),
		field.Int64("owner_id").Default(0).Comment("所有者ID"),
		field.Text("canvas").Default("").Optional().Comment("VueFlow DAG 定义(JSON)"),
		field.Text("input_params").Default("").Optional().Comment("输入参数(JSON)"),
		field.Text("output_params").Default("").Optional().Comment("输出参数(JSON)"),
		field.Int32("status").Default(1).Comment("状态: 1正常 2禁用 3删除"),
		field.String("schema_type").Default("").Optional().Comment("Schema类型"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.String("icon_uri").Default("").Optional().Comment("图标URI"),
		field.Int64("updater_id").Default(0).Optional().Comment("更新者ID"),
	}
}

// Indexes of the Workflow.
func (Workflow) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "owner_id"),
		index.Fields("tenant_id", "status"),
	}
}

// Edges of the Workflow.
func (Workflow) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("executions", WorkflowExecution.Type),
		edge.To("agent_bindings", AgentWorkflow.Type),
	}
}
