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

type DatabaseField struct {
	ent.Schema
}

func (DatabaseField) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "database_field"},
		schema.Comment("数据库字段定义"),
	}
}

func (DatabaseField) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("字段ID"),
		field.Int64("table_id").Comment("表ID"),
		field.String("name").MaxLen(128).Comment("字段名"),
		field.String("type").MaxLen(64).Comment("字段类型"),
		field.String("description").Default("").Optional().Comment("字段描述"),
		field.Bool("required").Default(false).Comment("是否必填"),
		field.Bool("writable").Default(true).Comment("是否可写"),
		field.Bool("indexed").Default(false).Comment("是否索引字段"),
		field.Text("default_value").Default("").Optional().Comment("默认值"),
		field.Text("options_json").Default("").Optional().Comment("枚举或扩展选项"),
		field.Int("sort").Default(0).Comment("排序"),
	}
}

func (DatabaseField) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("table", DatabaseTable.Type).Ref("fields").Field("table_id").Required().Unique(),
	}
}

func (DatabaseField) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "table_id"),
		index.Fields("tenant_id", "table_id", "name").Unique(),
	}
}

func (DatabaseField) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}, mixin.SoftDeleteMixin{}}
}
