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

// NodeExecution holds the schema definition for the NodeExecution entity.
type NodeExecution struct {
	ent.Schema
}

// Annotations of the NodeExecution.
func (NodeExecution) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "node_execution"},
	}
}

// Mixin of the NodeExecution.
func (NodeExecution) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the NodeExecution.
func (NodeExecution) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("节点执行ID"),
		field.Int64("execute_id").Comment("工作流执行ID"),
		field.String("node_id").Comment("节点Key"),
		field.String("node_name").Comment("节点名称"),
		field.String("node_type").Comment("节点类型"),
		field.Int32("status").Default(1).Comment("状态: 1=waiting 2=running 3=success 4=fail"),
		field.Int64("duration").Default(0).Comment("执行时长(毫秒)"),
		field.Text("input").Optional().Comment("实际输入"),
		field.Text("output").Optional().Comment("实际输出"),
		field.Text("raw_output").Optional().Comment("原始输出"),
		field.Text("error_info").Optional().Comment("错误信息"),
		field.String("error_level").Default("").Optional().Comment("错误级别"),
		field.Int64("input_tokens").Default(0).Comment("输入Token数"),
		field.Int64("output_tokens").Default(0).Comment("输出Token数"),
		field.Int64("composite_node_index").Default(0).Comment("循环或批处理索引"),
		field.Text("composite_node_items").Optional().Comment("循环或批处理的items"),
		field.String("parent_node_id").Default("").Optional().Comment("父节点ID"),
		field.Int64("sub_execute_id").Default(0).Comment("子工作流执行ID"),
		field.Text("extra").Optional().Comment("扩展信息(JSON)"),
	}
}

// Edges of the NodeExecution.
func (NodeExecution) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("execution", WorkflowExecution.Type).
			Ref("node_executions").
			Field("execute_id").
			Required().
			Unique(),
	}
}

// Indexes of the NodeExecution.
func (NodeExecution) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "execute_id"),
		index.Fields("node_id"),
		index.Fields("status"),
	}
}