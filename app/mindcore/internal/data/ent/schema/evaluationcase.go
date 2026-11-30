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

type EvaluationCase struct {
	ent.Schema
}

func (EvaluationCase) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "evaluation_case"},
		schema.Comment("Evaluation case with expected output and rubrics"),
	}
}

func (EvaluationCase) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("Evaluation case ID"),
		field.Int64("eval_set_id").Comment("Evaluation set ID"),
		field.String("name").MaxLen(255).Comment("Name"),
		field.Text("input_json").Default("").Optional().Comment("Input runtime case JSON"),
		field.Text("expected_json").Default("").Optional().Comment("Expected output JSON"),
		field.Text("rubrics_json").Default("").Optional().Comment("Metric/rubric JSON"),
		field.Text("tool_fixture_json").Default("").Optional().Comment("Tool fixture JSON"),
		field.Text("metadata_json").Default("").Optional().Comment("Metadata JSON"),
		field.Int("status").Default(1).Comment("1 active 2 disabled"),
	}
}

func (EvaluationCase) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("eval_set", EvaluationSet.Type).
			Ref("cases").
			Field("eval_set_id").
			Required().
			Unique(),
	}
}

func (EvaluationCase) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "eval_set_id"),
		index.Fields("tenant_id", "status"),
	}
}

func (EvaluationCase) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}}
}
