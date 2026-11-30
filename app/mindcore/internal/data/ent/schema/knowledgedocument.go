package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// KnowledgeDocument holds the schema definition for the KnowledgeDocument entity.
type KnowledgeDocument struct {
	ent.Schema
}

// Annotations of the KnowledgeDocument.
func (KnowledgeDocument) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "knowledge_document"},
	}
}

// Mixin of the KnowledgeDocument.
func (KnowledgeDocument) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the KnowledgeDocument.
func (KnowledgeDocument) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("文档ID"),
		field.Int64("knowledge_id").Comment("知识库ID"),
		field.String("name").Comment("文档名称"),
		field.String("file_extension").Default("").Optional().Comment("文件扩展名: txt/pdf/csv等"),
		field.Int32("document_type").Default(0).Comment("文档类型: 0Text 1Table 2Image"),
		field.String("uri").Default("").Optional().Comment("文档URI"),
		field.Int64("size").Default(0).Comment("文档大小"),
		field.Int64("slice_count").Default(0).Comment("切片数量"),
		field.Int64("char_count").Default(0).Comment("字符数量"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.String("source_uri").Default("").Optional().Comment("文档来源URI"),
		field.String("mime_type").Default("").Optional().Comment("MIME类型"),
		field.Int32("status").Default(0).Comment("状态"),
		field.Int32("parse_status").Default(0).Comment("解析状态: 0待解析 1解析中 2已完成 3失败"),
		field.Int32("source_type").Default(0).Comment("来源类型: 0本地文件上传 2自定义文本 103飞书 104Lark"),
		field.String("fail_reason").Default("").Optional().Comment("失败原因"),
		field.Text("parse_rule").Default("").Optional().Comment("解析规则(JSON)"),
		field.Text("table_info").Default("").Optional().Comment("表格信息(JSON)"),
		field.Int("chunk_count").Default(0).Comment("切片数量"),
	}
}

// Indexes of the KnowledgeDocument.
func (KnowledgeDocument) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "knowledge_id"),
		index.Fields("tenant_id", "status"),
	}
}
