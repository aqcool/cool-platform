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

type EvaluationRun struct {
	ent.Schema
}

func (EvaluationRun) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "evaluation_run"},
		schema.Comment("Evaluation run result and trajectory"),
	}
}

func (EvaluationRun) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("Evaluation run ID"),
		field.Int64("eval_set_id").Comment("Evaluation set ID"),
		field.Int64("case_id").Default(0).Comment("Evaluation case ID"),
		field.String("target_type").Default("").Optional().Comment("agent/workflow/skill"),
		field.Int64("target_id").Default(0).Comment("Target asset ID"),
		field.Int("status").Default(1).Comment("1 running 2 success 3 failed"),
		field.Text("metric_results_json").Default("").Optional().Comment("Metric result JSON"),
		field.Text("result_json").Default("").Optional().Comment("trpc-agent-go eval result JSON"),
		field.Text("tool_trajectory_json").Default("").Optional().Comment("Tool trajectory JSON"),
		field.String("trace_id").Default("").Optional().Comment("OTel trace ID"),
		field.String("span_id").Default("").Optional().Comment("OTel span ID"),
		field.Text("error_message").Default("").Optional().Comment("Error message"),
		field.Int64("duration_ms").Default(0).Comment("Duration in milliseconds"),
	}
}

func (EvaluationRun) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("eval_set", EvaluationSet.Type).
			Ref("runs").
			Field("eval_set_id").
			Required().
			Unique(),
	}
}

func (EvaluationRun) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "eval_set_id"),
		index.Fields("tenant_id", "eval_set_id", "case_id"),
		index.Fields("tenant_id", "target_type", "target_id"),
		index.Fields("status"),
	}
}

func (EvaluationRun) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TenantMixin{}, mixin.TimeMixin{}}
}
