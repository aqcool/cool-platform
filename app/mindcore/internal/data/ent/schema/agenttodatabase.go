package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// AgentToDatabase holds the schema definition for the AgentToDatabase entity.
type AgentToDatabase struct {
	ent.Schema
}

// Annotations of the AgentToDatabase.
func (AgentToDatabase) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "agent_to_database"},
	}
}

// Mixin of the AgentToDatabase.
func (AgentToDatabase) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the AgentToDatabase.
func (AgentToDatabase) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("关联ID"),
		field.Int64("agent_id").Comment("Agent ID"),
		field.Int64("database_id").Comment("数据库ID"),
		field.Bool("is_draft").Default(false).Comment("是否为草稿"),
		field.String("access_mode").Default("read").Comment("访问模式: read/write"),
		field.Text("config_json").Default("").Optional().Comment("配置(JSON)"),
		field.Bool("prompt_disable").Default(false).Comment("是否禁用提示调用: true-不支持, false-支持"),
	}
}

// Edges of the AgentToDatabase.
func (AgentToDatabase) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).
			Ref("databases").
			Field("agent_id").
			Required().
			Unique(),
		edge.From("database", Database.Type).
			Ref("agents").
			Field("database_id").
			Required().
			Unique(),
	}
}

// Indexes of the AgentToDatabase.
func (AgentToDatabase) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "agent_id"),
		index.Fields("agent_id", "database_id").Unique(),
	}
}
