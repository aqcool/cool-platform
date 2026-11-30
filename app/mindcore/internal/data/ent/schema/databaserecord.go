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

type DatabaseRecord struct {
	ent.Schema
}

func (DatabaseRecord) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "database_record"},
		schema.Comment("托管数据库表记录"),
	}
}

func (DatabaseRecord) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("记录ID"),
		field.Int64("table_id").Comment("表ID"),
		field.JSON("data", map[string]any{}).Comment("行数据"),
		field.Int("status").Default(1).Comment("状态: 1正常 2删除"),
	}
}

func (DatabaseRecord) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("table", DatabaseTable.Type).Ref("records").Field("table_id").Required().Unique(),
	}
}

func (DatabaseRecord) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "table_id"),
	}
}

func (DatabaseRecord) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}, mixin.SoftDeleteMixin{}}
}
