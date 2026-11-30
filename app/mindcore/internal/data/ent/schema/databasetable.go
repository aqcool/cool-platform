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

type DatabaseTable struct {
	ent.Schema
}

func (DatabaseTable) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "database_table"},
		schema.Comment("数据库表元信息"),
	}
}

func (DatabaseTable) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("表ID"),
		field.Int64("source_id").Comment("数据源ID"),
		field.String("name").MaxLen(255).Comment("逻辑表名"),
		field.String("physical_name").MaxLen(255).Default("").Optional().Comment("物理表名"),
		field.String("description").Default("").Optional().Comment("表描述"),
		field.Int("rw_mode").Default(1).Comment("读写模式: 1读写 2只读"),
		field.Bool("runtime_access_disabled").Default(false).Comment("是否禁用运行时访问"),
		field.Text("extra_json").Default("").Optional().Comment("扩展配置"),
		field.Int("status").Default(1).Comment("状态: 1正常 2禁用 3删除"),
	}
}

func (DatabaseTable) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("source", DatabaseSource.Type).Ref("tables").Field("source_id").Required().Unique(),
		edge.To("fields", DatabaseField.Type),
		edge.To("records", DatabaseRecord.Type),
	}
}

func (DatabaseTable) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "source_id"),
		index.Fields("tenant_id", "source_id", "name").Unique(),
	}
}

func (DatabaseTable) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}, mixin.SoftDeleteMixin{}}
}
