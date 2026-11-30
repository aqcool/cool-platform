package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// Knowledge holds the schema definition for the Knowledge entity.
type Knowledge struct {
	ent.Schema
}

// Annotations of the Knowledge.
func (Knowledge) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "knowledge"},
	}
}

// Mixin of the Knowledge.
func (Knowledge) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the Knowledge.
func (Knowledge) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("知识库ID"),
		field.String("name").Comment("知识库名称"),
		field.String("description").Default("").Optional().Comment("知识库描述"),
		field.Int64("owner_id").Default(0).Comment("所有者ID"),
		field.Int64("app_id").Default(0).Optional().Comment("应用ID"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.Int32("format_type").Default(0).Comment("格式类型: 0Text 1Table 2Images"),
		field.Int32("status").Default(1).Comment("状态: 0初始化 1有效 2无效"),
		field.String("icon_uri").Default("").Optional().Comment("图标URI"),
		field.String("embedding_model").Default("").Optional().Comment("Embedding模型ID"),
		field.String("summary_model").Default("").Optional().Comment("摘要模型ID"),
		field.Text("extra_config").Optional().Comment("额外配置(JSON)"),
	}
}

// Indexes of the Knowledge.
func (Knowledge) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "owner_id"),
		index.Fields("tenant_id", "status"),
	}
}
