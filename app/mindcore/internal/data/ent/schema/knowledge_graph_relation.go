package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/pkg/mixin"
)

// KnowledgeGraphRelation holds the schema definition for the KnowledgeGraphRelation entity.
type KnowledgeGraphRelation struct {
	ent.Schema
}

// Annotations of the KnowledgeGraphRelation.
func (KnowledgeGraphRelation) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "knowledge_graph_relation"},
		schema.Comment("知识图谱关系表"),
	}
}

// Mixin of the KnowledgeGraphRelation.
func (KnowledgeGraphRelation) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the KnowledgeGraphRelation.
func (KnowledgeGraphRelation) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("knowledge_id").Comment("知识库ID"),
		field.String("key").NotEmpty().Comment("关系唯一键"),
		field.String("source_key").NotEmpty().Comment("源实体键"),
		field.String("target_key").NotEmpty().Comment("目标实体键"),
		field.String("relation_type").NotEmpty().Comment("关系类型"),
		field.Text("description").Default("").Optional().Comment("关系描述"),
		field.Int("token_count").Default(0).Comment("Token数量"),
		field.Float("confidence").Default(0).Comment("关系置信度"),
		field.Float("strength").Default(0).Comment("关系强度"),
		field.Float("prior_weight").Default(1).Comment("先验权重"),
		field.JSON("properties_json", map[string]any{}).Default(map[string]any{}).Comment("关系扩展属性"),
	}
}

// Indexes of the KnowledgeGraphRelation.
func (KnowledgeGraphRelation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "knowledge_id", "key").Unique(),
		index.Fields("tenant_id", "knowledge_id", "source_key"),
		index.Fields("tenant_id", "knowledge_id", "target_key"),
	}
}
