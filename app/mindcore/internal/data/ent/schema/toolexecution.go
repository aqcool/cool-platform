package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/pkg/mixin"
)

type ToolExecution struct {
	ent.Schema
}

func (ToolExecution) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tool_execution"},
		schema.Comment("工具调用记录"),
	}
}

func (ToolExecution) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("调用ID"),
		field.Int64("tool_id").Default(0).Comment("工具ID"),
		field.Int64("plugin_id").Default(0).Comment("插件ID"),
		field.Int64("agent_id").Optional().Nillable().Comment("Agent ID"),
		field.Int64("workflow_id").Optional().Nillable().Comment("Workflow ID"),
		field.Int64("execution_id").Optional().Nillable().Comment("执行ID"),
		field.String("execution_key").Default("").MaxLen(512).Comment("工具调用幂等键"),
		field.String("tool_call_id").Default("").Optional().MaxLen(255).Comment("上游工具调用ID"),
		field.String("tool_name").Default("").Optional().Comment("工具名称"),
		field.Text("request_json").Default("").Optional().Comment("脱敏请求"),
		field.Text("response_json").Default("").Optional().Comment("脱敏响应"),
		field.Int("status").Default(1).Comment("状态: 1成功 2失败"),
		field.String("error_code").Default("").Optional().Comment("错误码"),
		field.Text("error_message").Default("").Optional().Comment("错误信息"),
		field.Int64("duration_ms").Default(0).Comment("耗时毫秒"),
	}
}

func (ToolExecution) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "tool_id"),
		index.Fields("tenant_id", "execution_id"),
		index.Fields("tenant_id", "execution_key").
			Unique().
			Annotations(entsql.IndexWhere("execution_key <> ''")),
		index.Fields("status"),
	}
}

func (ToolExecution) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}}
}
