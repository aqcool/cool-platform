package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// Chunk holds the schema definition for the Chunk entity.
type Chunk struct {
	ent.Schema
}

// Annotations of the Chunk.
func (Chunk) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "chunk"},
	}
}

// Mixin of the Chunk.
func (Chunk) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the Chunk.
func (Chunk) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("切片ID"),
		field.Int64("knowledge_id").Comment("知识库ID"),
		field.Int64("document_id").Comment("文档ID"),
		field.Float("sequence").Default(0).Comment("切片序号"),
		field.Text("content").Comment("切片内容"),
		field.Text("metadata_json").Default("").Optional().Comment("元数据(JSON)"),
		field.Int32("embedding_status").Default(0).Comment("向量状态: 0待处理 1处理中 2已完成 3失败"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.Int32("status").Default(0).Comment("状态"),
		field.String("fail_reason").Default("").Optional().Comment("失败原因"),
		field.Int64("hit").Default(0).Comment("命中次数"),
	}
}

// Indexes of the Chunk.
func (Chunk) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "document_id"),
		index.Fields("tenant_id", "embedding_status"),
	}
}
