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

// KnowledgeItem is the source asset stored in a knowledge base. Binary payloads
// live in object storage; this table only owns source identity and processing state.
type KnowledgeItem struct {
	ent.Schema
}

func (KnowledgeItem) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "knowledge_item"},
		schema.Comment("知识资产表"),
	}
}

func (KnowledgeItem) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

func (KnowledgeItem) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("知识资产ID"),
		field.Int64("knowledge_id").Comment("知识库ID"),
		field.Int64("parent_id").Optional().Nillable().Comment("Wiki父级资产ID"),
		field.Enum("kind").Values("document", "web", "manual", "faq", "wiki", "image", "audio", "video").Comment("资产类型"),
		field.String("title").Comment("资产标题"),
		field.Text("content").Default("").Optional().Comment("手工、FAQ或Wiki正文"),
		field.String("slug").Default("").Optional().Comment("Wiki路径标识"),
		field.Int("sort_order").Default(0).Comment("同级排序"),
		field.String("source_uri").Default("").Optional().Comment("原始来源URI"),
		field.String("object_key").Default("").Optional().Comment("对象存储Key"),
		field.String("mime_type").Default("").Optional().Comment("MIME类型"),
		field.Int64("size_bytes").Default(0).Comment("原始资产字节数"),
		field.String("content_hash").Default("").Optional().Comment("内容哈希"),
		field.JSON("media_info", map[string]any{}).Default(map[string]any{}).Comment("媒体时长、尺寸、页数等信息"),
		field.JSON("artifacts", []map[string]any{}).Default([]map[string]any{}).Comment("解析、转写、关键帧等衍生产物"),
		field.JSON("custom_metadata", map[string]any{}).Default(map[string]any{}).Comment("按知识库Schema填写的元数据"),
		field.JSON("source_refs", []map[string]any{}).Default([]map[string]any{}).Comment("来源和引用定位"),
		field.Enum("status").Values("pending", "processing", "ready", "failed", "disabled").Default("pending").Comment("处理状态"),
		field.String("hatchet_run_id").Default("").Optional().Comment("Hatchet运行ID"),
		field.String("fail_reason").Default("").Optional().Comment("处理失败原因"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
	}
}

func (KnowledgeItem) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "knowledge_id", "status"),
		index.Fields("tenant_id", "knowledge_id", "kind"),
		index.Fields("tenant_id", "knowledge_id", "parent_id"),
		index.Fields("tenant_id", "knowledge_id", "content_hash"),
		index.Fields("tenant_id", "knowledge_id", "slug"),
	}
}

func (KnowledgeItem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("knowledge", Knowledge.Type).Ref("items").Field("knowledge_id").Required().Unique(),
		edge.From("parent", KnowledgeItem.Type).Ref("children").Field("parent_id").Unique(),
		edge.To("children", KnowledgeItem.Type),
		edge.To("chunks", Chunk.Type),
	}
}
