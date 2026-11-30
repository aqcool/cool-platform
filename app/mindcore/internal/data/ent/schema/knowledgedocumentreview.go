package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// KnowledgeDocumentReview holds the schema definition for the KnowledgeDocumentReview entity.
type KnowledgeDocumentReview struct {
	ent.Schema
}

// Annotations of the KnowledgeDocumentReview.
func (KnowledgeDocumentReview) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "knowledge_document_review"},
	}
}

// Mixin of the KnowledgeDocumentReview.
func (KnowledgeDocumentReview) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the KnowledgeDocumentReview.
func (KnowledgeDocumentReview) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("审阅ID"),
		field.Int64("knowledge_id").Comment("知识库ID"),
		field.Int64("document_id").Comment("文档ID"),
		field.String("name").Comment("名称"),
		field.String("type").Default("").Comment("文档类型"),
		field.String("uri").Default("").Optional().Comment("URI"),
		field.Int32("format_type").Default(0).Comment("格式类型: 0text 1table 2images"),
		field.Int32("status").Default(0).Comment("状态: 0Processing 1Completed 2Failed 3Expired"),
		field.String("chunk_resp_uri").Default("").Optional().Comment("预切片URI"),
		field.Int64("reviewer_id").Default(0).Comment("审阅者ID"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.Text("comments").Default("").Optional().Comment("审阅意见"),
	}
}

// Indexes of the KnowledgeDocumentReview.
func (KnowledgeDocumentReview) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "document_id"),
		index.Fields("reviewer_id"),
	}
}
