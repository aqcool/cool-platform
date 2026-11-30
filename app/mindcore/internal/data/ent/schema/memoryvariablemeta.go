package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// MemoryVariableMeta holds the schema definition for the MemoryVariableMeta entity.
type MemoryVariableMeta struct {
	ent.Schema
}

// Annotations of the MemoryVariableMeta.
func (MemoryVariableMeta) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "variables_meta"},
	}
}

// Mixin of the MemoryVariableMeta.
func (MemoryVariableMeta) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the MemoryVariableMeta.
func (MemoryVariableMeta) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("变量元数据ID"),
		field.Int32("biz_type").Comment("业务类型: 1=agent 2=app"),
		field.String("biz_id").Comment("业务ID (agent_id 或 app_id 的字符串形式)"),
		field.String("version").Default("").Comment("版本号，空表示草稿"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.Text("variable_list").Default("").Optional().Comment("变量列表JSON: [{keyword, default_value, var_type, channel, description, enable, schema}]"),
	}
}

// Indexes of the MemoryVariableMeta.
func (MemoryVariableMeta) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "biz_type", "biz_id", "version").Unique(),
	}
}
