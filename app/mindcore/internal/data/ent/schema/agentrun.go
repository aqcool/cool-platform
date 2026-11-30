package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/pkg/mixin"
)

type AgentRun struct {
	ent.Schema
}

func (AgentRun) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "agent_run"},
		schema.Comment("Agent执行记录"),
	}
}

func (AgentRun) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("执行ID"),
		field.Int64("agent_id").Comment("Agent ID"),
		field.String("session_id").Default("").Optional().Comment("trpc-agent-go Session ID"),
		field.Int64("workflow_execution_id").Optional().Nillable().Comment("工作流执行ID"),
		field.String("user_id").Default("").Optional().Comment("调用用户ID"),
		field.String("runtime_kind").Default("").MaxLen(64).Comment("运行模式: autonomous_agent/multi_agent/workflow"),
		field.Int("status").Default(1).Comment("状态: 1运行中 2成功 3失败 4中断"),
		field.Text("input_json").Default("").Optional().Comment("脱敏输入"),
		field.Text("output_json").Default("").Optional().Comment("脱敏输出"),
		field.String("error_code").Default("").Optional().Comment("错误码"),
		field.Text("error_message").Default("").Optional().Comment("错误信息"),
		field.Int64("duration_ms").Default(0).Comment("耗时毫秒"),
		field.Text("token_usage_json").Default("").Optional().Comment("Token使用量"),
		field.String("trace_id").Default("").Optional().MaxLen(64).Comment("OTel Trace ID"),
		field.String("span_id").Default("").Optional().MaxLen(32).Comment("OTel Span ID"),
	}
}

func (AgentRun) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "agent_id"),
		index.Fields("tenant_id", "session_id"),
		index.Fields("tenant_id", "workflow_execution_id"),
		index.Fields("tenant_id", "runtime_kind", "status"),
	}
}

func (AgentRun) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}}
}
