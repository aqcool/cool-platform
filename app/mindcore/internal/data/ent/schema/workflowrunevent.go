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

// WorkflowRunEvent holds the schema definition for the WorkflowRunEvent entity.
type WorkflowRunEvent struct {
	ent.Schema
}

// Annotations of the WorkflowRunEvent.
func (WorkflowRunEvent) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "workflow_run_event"},
	}
}

// Mixin of the WorkflowRunEvent.
func (WorkflowRunEvent) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the WorkflowRunEvent.
func (WorkflowRunEvent) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("事件ID"),
		field.Int64("run_id").Comment("运行ID"),
		field.String("event_type").Comment("事件类型"),
		field.String("node_id").Default("").Optional().Comment("节点ID"),
		field.String("node_type").Default("").Optional().Comment("节点类型"),
		field.Text("data_json").Default("").Optional().Comment("事件数据(JSON)"),
		field.Int64("sequence_number").Comment("序列号"),
		field.Text("interrupt_data_json").Default("").Optional().Comment("中断数据(JSON)"),
	}
}

// Edges of the WorkflowRunEvent.
func (WorkflowRunEvent) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("execution", WorkflowExecution.Type).
			Ref("events").
			Field("run_id").
			Required().
			Unique(),
	}
}

// Indexes of the WorkflowRunEvent.
func (WorkflowRunEvent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "run_id"),
		index.Fields("run_id", "sequence_number"),
	}
}
