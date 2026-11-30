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

// WorkflowExecution holds the schema definition for the WorkflowExecution entity.
type WorkflowExecution struct {
	ent.Schema
}

// Annotations of the WorkflowExecution.
func (WorkflowExecution) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "workflow_execution"},
		schema.Comment("工作流执行表"),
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
		field.Int32("mode").Default(1).Comment("执行模式: GraphAgent workflow run"),
		field.Int64("operator_id").Comment("运行用户ID"),
		field.String("log_id").Default("").Optional().Comment("日志ID"),
		field.Int32("status").Default(1).Comment("状态: 1=running 2=success 3=fail 4=cancel 5=interrupted"),
		field.Int64("duration").Default(0).Comment("执行时长(毫秒)"),
		field.Text("input").Optional().Comment("实际输入"),
		field.Text("output").Optional().Comment("实际输出"),
		field.String("error_code").Default("").Optional().Comment("错误码"),
		field.Text("fail_reason").Optional().Comment("失败原因"),
		field.Int64("input_tokens").Default(0).Comment("输入Token数"),
		field.Int64("output_tokens").Default(0).Comment("输出Token数"),
		field.Int64("root_execution_id").Optional().Nillable().Comment("根执行ID"),
		field.String("parent_node_id").Default("").Optional().Comment("父节点ID"),
		field.Int32("node_count").Default(0).Comment("节点总数"),
		field.Int64("resume_event_id").Optional().Nillable().Comment("恢复事件ID"),
		field.Int64("agent_id").Optional().Nillable().Comment("Agent ID"),
		field.Int32("sync_pattern").Default(1).Comment("同步模式: 1=sync 2=async 3=stream"),
		field.String("runtime_engine").Default("trpc_graph").Comment("运行引擎: trpc_graph"),
		field.String("definition_hash").Default("").Comment("本次运行的不可变定义哈希"),
		field.Text("definition_snapshot").Optional().Comment("本次运行的不可变定义快照"),
		field.Text("runtime_context").Optional().Comment("恢复运行所需上下文JSON"),
		field.String("checkpoint_lineage_id").Default("").Comment("trpc graph lineage"),
		field.String("checkpoint_namespace").Default("").Comment("trpc graph checkpoint namespace"),
		field.String("current_checkpoint_id").Default("").Comment("当前检查点ID"),
		field.String("control_action").Default("").Comment("待处理控制指令: 空/pause"),
		field.Time("control_requested_at").Optional().Nillable().Comment("控制指令请求时间"),
		field.String("runtime_owner").Default("").Comment("当前运行实例唯一标识"),
		field.String("runtime_lease_kind").Default("").Comment("运行租约类型: initial/resume"),
		field.Time("runtime_lease_expires_at").Optional().Nillable().Comment("运行租约过期时间"),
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
		index.Fields("status", "runtime_lease_expires_at"),
		index.Fields("root_execution_id"),
	}
}
