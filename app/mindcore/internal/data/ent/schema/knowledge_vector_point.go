package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/pkg/mixin"
)

// KnowledgeVectorPoint holds the schema definition for the KnowledgeVectorPoint entity.
type KnowledgeVectorPoint struct {
	ent.Schema
}

// Annotations of the KnowledgeVectorPoint.
func (KnowledgeVectorPoint) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "knowledge_vector_point"},
		schema.Comment("知识库向量点表"),
	}
}

// Mixin of the KnowledgeVectorPoint.
func (KnowledgeVectorPoint) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the KnowledgeVectorPoint.
func (KnowledgeVectorPoint) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("knowledge_id").Comment("知识库ID"),
		field.Int64("capability_id").Comment("向量模型能力ID"),
		field.String("namespace").NotEmpty().Comment("向量命名空间(chunk/entity/relation/media)"),
		field.String("point_key").NotEmpty().Comment("向量点唯一键"),
		field.Int64("chunk_id").Default(0).Comment("关联切片ID"),
		field.Int64("item_id").Default(0).Comment("关联知识条目ID"),
		field.Int("token_count").Default(0).Comment("Token数量"),
		field.JSON("metadata_json", map[string]any{}).Default(map[string]any{}).Optional().Comment("扩展元数据"),
		field.JSON("embedding", []float32{}).Comment("向量数据"),
	}
}

// Indexes of the KnowledgeVectorPoint.
func (KnowledgeVectorPoint) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "knowledge_id", "capability_id", "namespace", "point_key").Unique(),
		index.Fields("tenant_id", "knowledge_id", "capability_id", "namespace"),
		index.Fields("tenant_id", "knowledge_id", "item_id", "chunk_id"),
	}
}
