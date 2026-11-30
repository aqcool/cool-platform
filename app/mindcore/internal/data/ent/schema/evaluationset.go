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

type EvaluationSet struct {
	ent.Schema
}

func (EvaluationSet) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "evaluation_set"},
		schema.Comment("Evaluation set for Agent/Workflow regression"),
	}
}

func (EvaluationSet) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("Evaluation set ID"),
		field.String("name").MaxLen(255).Comment("Name"),
		field.String("description").Default("").Optional().Comment("Description"),
		field.String("target_type").Default("").Optional().Comment("agent/workflow/skill"),
		field.Int64("target_id").Default(0).Comment("Target asset ID"),
		field.Text("config_json").Default("").Optional().Comment("trpc-agent-go eval config JSON"),
		field.Int("status").Default(1).Comment("1 active 2 disabled"),
	}
}

func (EvaluationSet) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("cases", EvaluationCase.Type),
		edge.To("runs", EvaluationRun.Type),
	}
}

func (EvaluationSet) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "target_type", "target_id"),
		index.Fields("tenant_id", "status"),
	}
}

func (EvaluationSet) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}}
}
