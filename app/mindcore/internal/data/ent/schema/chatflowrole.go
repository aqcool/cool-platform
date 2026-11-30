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

// ChatflowRole holds the schema definition for the ChatflowRole entity.
type ChatflowRole struct {
	ent.Schema
}

// Annotations of the ChatflowRole.
func (ChatflowRole) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "chatflow_role"},
	}
}

// Mixin of the ChatflowRole.
func (ChatflowRole) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the ChatflowRole.
func (ChatflowRole) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("角色ID"),
		field.Int64("workflow_id").Comment("工作流ID"),
		field.String("role_name").Comment("角色名称"),
		field.Text("role_config_json").Default("").Optional().Comment("角色配置(JSON)"),
	}
}

// Edges of the ChatflowRole.
func (ChatflowRole) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("workflow", Workflow.Type).
			Ref("chatflow_roles").
			Field("workflow_id").
			Required().
			Unique(),
	}
}

// Indexes of the ChatflowRole.
func (ChatflowRole) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "workflow_id"),
		index.Fields("role_name"),
	}
}