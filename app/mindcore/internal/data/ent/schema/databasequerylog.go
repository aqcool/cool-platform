package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/pkg/mixin"
)

type DatabaseQueryLog struct {
	ent.Schema
}

func (DatabaseQueryLog) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "database_query_log"},
		schema.Comment("数据库查询审计日志"),
	}
}

func (DatabaseQueryLog) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("日志ID"),
		field.Int64("source_id").Default(0).Comment("数据源ID"),
		field.Int64("table_id").Default(0).Comment("表ID"),
		field.Int64("agent_id").Optional().Nillable().Comment("Agent ID"),
		field.Int64("workflow_id").Optional().Nillable().Comment("Workflow ID"),
		field.Int64("execution_id").Optional().Nillable().Comment("执行ID"),
		field.String("operation").MaxLen(64).Comment("操作类型"),
		field.Text("query").Default("").Optional().Comment("脱敏查询内容"),
		field.Text("input_json").Default("").Optional().Comment("脱敏输入"),
		field.Text("output_json").Default("").Optional().Comment("脱敏输出"),
		field.Int("status").Default(1).Comment("状态: 1成功 2失败"),
		field.String("error_code").Default("").Optional().Comment("错误码"),
		field.Text("error_message").Default("").Optional().Comment("错误信息"),
		field.Int64("duration_ms").Default(0).Comment("耗时毫秒"),
	}
}

func (DatabaseQueryLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "source_id"),
		index.Fields("tenant_id", "table_id"),
		index.Fields("tenant_id", "execution_id"),
	}
}

func (DatabaseQueryLog) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}}
}
