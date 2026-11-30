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

type DatabaseSource struct {
	ent.Schema
}

func (DatabaseSource) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "database_source"},
		schema.Comment("数据库来源"),
	}
}

func (DatabaseSource) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("数据源ID"),
		field.String("name").MaxLen(255).Comment("数据源名称"),
		field.Enum("source_type").Values("managed", "external").Comment("来源类型"),
		field.String("driver").MaxLen(64).Default("").Optional().Comment("外部数据库驱动"),
		field.String("database").MaxLen(128).Default("").Optional().Comment("数据库名"),
		field.Text("config_json").Default("").Optional().Comment("非敏感连接配置"),
		field.Text("secret_json").Default("").Optional().Comment("敏感连接配置"),
		field.Int("status").Default(1).Comment("状态: 1正常 2异常 3禁用"),
		field.Int("last_test_status").Default(0).Comment("最近连接测试: 0未测试 1成功 2失败"),
		field.String("last_test_message").Default("").Optional().Comment("最近连接测试消息"),
	}
}

func (DatabaseSource) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("tables", DatabaseTable.Type),
	}
}

func (DatabaseSource) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "name"),
		index.Fields("tenant_id", "source_type"),
	}
}

func (DatabaseSource) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}, mixin.SoftDeleteMixin{}}
}
