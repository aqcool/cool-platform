package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/pkg/mixin"
)

// KnowledgeGraphEvidence holds the schema definition for the KnowledgeGraphEvidence entity.
type KnowledgeGraphEvidence struct {
	ent.Schema
}

// Annotations of the KnowledgeGraphEvidence.
func (KnowledgeGraphEvidence) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "knowledge_graph_evidence"},
		schema.Comment("知识图谱证据表"),
	}
}

// Mixin of the KnowledgeGraphEvidence.
func (KnowledgeGraphEvidence) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TenantMixin{},
	}
}

// Fields of the KnowledgeGraphEvidence.
func (KnowledgeGraphEvidence) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("knowledge_id").Comment("知识库ID"),
		field.Int64("item_id").Comment("知识资产ID"),
		field.Int64("chunk_id").Comment("切片ID"),
		field.String("relation_key").NotEmpty().Comment("关联关系键"),
		field.String("contribution_id").NotEmpty().Comment("贡献唯一ID"),
		field.Float("confidence").Default(0).Comment("证据置信度"),
		field.Float("strength").Default(0).Comment("证据强度"),
		field.Float("prior_weight").Default(1).Comment("先验权重"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
	}
}

// Indexes of the KnowledgeGraphEvidence.
func (KnowledgeGraphEvidence) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "knowledge_id", "relation_key"),
		index.Fields("tenant_id", "knowledge_id", "item_id", "chunk_id"),
	}
}
