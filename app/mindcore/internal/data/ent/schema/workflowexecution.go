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

// WorkflowExecution holds the schema definition for the WorkflowExecution entity.
type WorkflowExecution struct {
	ent.Schema
}

// Annotations of the WorkflowExecution.
func (WorkflowExecution) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "workflow_execution"},
	}
}

// Mixin of the WorkflowExecution.
func (WorkflowExecution) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the WorkflowExecution.
func (WorkflowExecution) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("执行ID"),
		field.Int64("workflow_id").Comment("工作流ID"),
		field.String("version").Default("").Optional().Comment("工作流版本，空表示草稿"),
		field.Int32("mode").Default(1).Comment("执行模式: 1=debug run 2=release run 3=node debug"),
		field.Int64("operator_id").Comment("运行用户ID"),
		field.Int64("connector_id").Optional().Nillable().Comment("发布渠道ID"),
		field.String("connector_uid").Default("").Optional().Comment("渠道用户ID"),
		field.String("log_id").Default("").Optional().Comment("日志ID"),
		field.Int32("status").Default(1).Comment("状态: 1=running 2=success 3=fail 4=interrupted"),
		field.Int64("duration").Default(0).Comment("执行时长(毫秒)"),
		field.Text("input").Optional().Comment("实际输入"),
		field.Text("output").Optional().Comment("实际输出"),
		field.String("error_code").Default("").Optional().Comment("错误码"),
		field.Text("fail_reason").Optional().Comment("失败原因"),
		field.Int64("input_tokens").Default(0).Comment("输入Token数"),
		field.Int64("output_tokens").Default(0).Comment("输出Token数"),
		field.Int64("root_execution_id").Optional().Nillable().Comment("根执行ID"),
		field.String("parent_node_id").Default("").Optional().Comment("父节点ID"),
		field.Int64("app_id").Optional().Nillable().Comment("应用ID"),
		field.Int32("node_count").Default(0).Comment("节点总数"),
		field.Int64("resume_event_id").Optional().Nillable().Comment("恢复事件ID"),
		field.Int64("agent_id").Optional().Nillable().Comment("Agent ID"),
		field.Int32("sync_pattern").Default(1).Comment("同步模式: 1=sync 2=async 3=stream"),
		field.String("commit_id").Default("").Optional().Comment("Draft commit ID"),
	}
}

// Edges of the WorkflowExecution.
func (WorkflowExecution) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("workflow", Workflow.Type).
			Ref("executions").
			Field("workflow_id").
			Required().
			Unique(),
		edge.To("node_executions", NodeExecution.Type),
		edge.To("events", WorkflowRunEvent.Type),
	}
}

// Indexes of the WorkflowExecution.
func (WorkflowExecution) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "workflow_id"),
		index.Fields("tenant_id", "operator_id"),
		index.Fields("status"),
		index.Fields("root_execution_id"),
	}
}