package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// OnlineDatabase holds the schema definition for the OnlineDatabase entity.
type OnlineDatabase struct {
	ent.Schema
}

// Annotations of the OnlineDatabase.
func (OnlineDatabase) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "online_databases"},
	}
}

// Mixin of the OnlineDatabase.
func (OnlineDatabase) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the OnlineDatabase.
func (OnlineDatabase) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("发布数据库ID"),
		field.Int64("database_id").Comment("数据库ID"),
		field.Text("config_json").Default("").Optional().Comment("配置(JSON)"),
		field.Text("table_fields_json").Default("").Optional().Comment("表字段定义(JSON)"),
		field.String("physical_table_name").Default("").Optional().Comment("物理表名"),
		field.Int("status").Default(1).Comment("状态: 1已发布 2已下线"),
		field.Time("published_at").Default(time.Now).Immutable().Comment("发布时间"),
	}
}

// Indexes of the OnlineDatabase.
func (OnlineDatabase) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "database_id"),
		index.Fields("database_id"),
	}
}