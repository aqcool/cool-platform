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

type AgentDatabase struct {
	ent.Schema
}

func (AgentDatabase) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "agent_database"},
		schema.Comment("Agent数据库绑定"),
	}
}

func (AgentDatabase) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("绑定ID"),
		field.Int64("agent_id").Comment("Agent ID"),
		field.Int64("source_id").Optional().Nillable().Comment("数据源ID"),
		field.Int64("table_id").Optional().Nillable().Comment("表ID"),
		field.String("access_mode").Default("read").Comment("访问模式: read/write"),
		field.Bool("enabled").Default(true).Comment("是否启用"),
		field.Text("config_json").Default("").Optional().Comment("绑定配置"),
	}
}

func (AgentDatabase) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).Ref("database_bindings").Field("agent_id").Required().Unique(),
	}
}

func (AgentDatabase) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "agent_id"), index.Fields("tenant_id", "table_id")}
}

func (AgentDatabase) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}, mixin.SoftDeleteMixin{}}
}
