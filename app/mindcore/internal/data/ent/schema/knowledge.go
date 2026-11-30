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

// Knowledge holds the schema definition for the Knowledge entity.
type Knowledge struct {
	ent.Schema
}

// Annotations of the Knowledge.
func (Knowledge) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "knowledge"},
		schema.Comment("知识库表"),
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
		field.Enum("type").Values("corpus", "faq", "wiki").Default("corpus").Comment("知识库类型"),
		field.Int64("owner_id").Default(0).Comment("所有者ID"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.Enum("status").Values("active", "disabled").Default("active").Comment("知识库状态"),
		field.String("icon_uri").Default("").Optional().Comment("图标URI"),
		field.JSON("processing_config", map[string]any{}).Default(map[string]any{}).Comment("摄取、解析和父子分块配置"),
		field.JSON("model_bindings", map[string]any{}).Default(map[string]any{}).Comment("Embedding、OCR、ASR、视觉和图谱抽取模型绑定"),
		field.JSON("metadata_schema", []map[string]any{}).Default([]map[string]any{}).Comment("自定义元数据字段定义"),
	}
}

// Indexes of the Knowledge.
func (Knowledge) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "owner_id"),
		index.Fields("tenant_id", "status"),
	}
}

func (Knowledge) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("items", KnowledgeItem.Type),
		edge.To("chunks", Chunk.Type),
	}
}
