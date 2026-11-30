package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// WorkflowVersion holds the schema definition for the WorkflowVersion entity.
type WorkflowVersion struct {
	ent.Schema
}

// Annotations of the WorkflowVersion.
func (WorkflowVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "workflow_version"},
	}
}

// Mixin of the WorkflowVersion.
func (WorkflowVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the WorkflowVersion.
func (WorkflowVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("版本ID"),
		field.Int64("workflow_id").Comment("工作流ID"),
		field.String("version").Comment("版本号"),
		field.String("version_description").Default("").Optional().Comment("版本描述"),
		field.Text("canvas").Default("").Optional().Comment("画布定义(JSON)"),
		field.Text("input_params").Default("").Optional().Comment("输入参数(JSON)"),
		field.Text("output_params").Default("").Optional().Comment("输出参数(JSON)"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.String("commit_id").Default("").Optional().Comment("提交ID"),
	}
}

// Indexes of the WorkflowVersion.
func (WorkflowVersion) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workflow_id", "version").Unique(),
		index.Fields("workflow_id"),
	}
}
