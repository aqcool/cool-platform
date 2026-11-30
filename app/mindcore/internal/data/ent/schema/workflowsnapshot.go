package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// WorkflowSnapshot holds the schema definition for the WorkflowSnapshot entity.
type WorkflowSnapshot struct {
	ent.Schema
}

// Annotations of the WorkflowSnapshot.
func (WorkflowSnapshot) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "workflow_snapshot"},
	}
}

// Mixin of the WorkflowSnapshot.
func (WorkflowSnapshot) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the WorkflowSnapshot.
func (WorkflowSnapshot) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("快照ID"),
		field.Int64("workflow_id").Comment("工作流ID"),
		field.Int64("run_id").Comment("运行ID"),
		field.String("commit_id").Default("").Optional().Comment("提交ID"),
		field.Text("canvas").Default("").Optional().Comment("画布定义(JSON)"),
		field.Text("input_params").Default("").Optional().Comment("输入参数(JSON)"),
		field.Text("output_params").Default("").Optional().Comment("输出参数(JSON)"),
	}
}

// Indexes of the WorkflowSnapshot.
func (WorkflowSnapshot) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "run_id"),
		index.Fields("run_id"),
	}
}
