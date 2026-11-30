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

// Chunk holds the schema definition for the Chunk entity.
type Chunk struct {
	ent.Schema
}

// Annotations of the Chunk.
func (Chunk) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "chunk"},
		schema.Comment("知识块表"),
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
		field.Int64("item_id").Comment("知识资产ID"),
		field.Int64("parent_id").Optional().Nillable().Comment("父切片ID"),
		field.Enum("kind").Values("text", "parent", "table", "image", "image_region", "audio_segment", "video_scene", "keyframe", "faq_canonical", "faq_similar", "faq_negative", "wiki").Default("text").Comment("切片类型"),
		field.Int("sequence").Default(0).Comment("切片序号"),
		field.Text("content").Comment("切片内容"),
		field.Text("embedding_content").Default("").Optional().Comment("送入向量模型的归一化内容"),
		field.Int("token_count").Default(0).Comment("Token数量"),
		field.String("content_hash").Default("").Optional().Comment("内容哈希"),
		field.JSON("locator", map[string]any{}).Default(map[string]any{}).Comment("页码、时间轴、区域等定位"),
		field.Int64("timeline_start_ms").Optional().Nillable().Comment("媒体时间范围开始毫秒，可索引 locator 投影"),
		field.Int64("timeline_end_ms").Optional().Nillable().Comment("媒体时间范围结束毫秒，可索引 locator 投影"),
		field.JSON("metadata", map[string]any{}).Default(map[string]any{}).Comment("切片元数据"),
		field.JSON("artifacts", []map[string]any{}).Default([]map[string]any{}).Comment("切片关联产物"),
		field.Bool("enabled").Default(true).Comment("是否参与索引"),
		field.Enum("status").Values("pending", "ready", "failed").Default("pending").Comment("处理状态"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.String("fail_reason").Default("").Optional().Comment("失败原因"),
		field.Int64("hit_count").Default(0).Comment("命中次数"),
	}
}

// Indexes of the Chunk.
func (Chunk) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "knowledge_id", "status"),
		index.Fields("tenant_id", "item_id", "sequence"),
		index.Fields("tenant_id", "knowledge_id", "item_id", "status", "enabled", "timeline_start_ms", "timeline_end_ms"),
		index.Fields("tenant_id", "item_id", "parent_id"),
		index.Fields("tenant_id", "knowledge_id", "content_hash"),
	}
}

func (Chunk) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("knowledge", Knowledge.Type).Ref("chunks").Field("knowledge_id").Required().Unique(),
		edge.From("item", KnowledgeItem.Type).Ref("chunks").Field("item_id").Required().Unique(),
		edge.From("parent", Chunk.Type).Ref("children").Field("parent_id").Unique(),
		edge.To("children", Chunk.Type),
	}
}
