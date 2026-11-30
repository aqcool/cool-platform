package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/pkg/mixin"
)

// KnowledgeGraphEntity holds the schema definition for the KnowledgeGraphEntity entity.
type KnowledgeGraphEntity struct {
	ent.Schema
}

// Annotations of the KnowledgeGraphEntity.
func (KnowledgeGraphEntity) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "knowledge_graph_entity"},
		schema.Comment("知识图谱实体表"),
	}
}

// Mixin of the KnowledgeGraphEntity.
func (KnowledgeGraphEntity) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the KnowledgeGraphEntity.
func (KnowledgeGraphEntity) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("knowledge_id").Comment("知识库ID"),
		field.String("key").NotEmpty().Comment("实体唯一键"),
		field.String("name").NotEmpty().Comment("实体名称"),
		field.String("entity_type").NotEmpty().Comment("实体类型"),
		field.Text("description").Default("").Optional().Comment("实体描述"),
		field.Int("token_count").Default(0).Comment("Token数量"),
		field.JSON("properties_json", map[string]any{}).Default(map[string]any{}).Comment("实体扩展属性"),
	}
}

// Indexes of the KnowledgeGraphEntity.
func (KnowledgeGraphEntity) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "knowledge_id", "key").Unique(),
	}
}
