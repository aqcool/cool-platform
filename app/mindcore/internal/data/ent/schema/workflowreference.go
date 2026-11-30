package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// WorkflowReference holds the schema definition for the WorkflowReference entity.
type WorkflowReference struct {
	ent.Schema
}

// Annotations of the WorkflowReference.
func (WorkflowReference) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "workflow_reference"},
	}
}

// Mixin of the WorkflowReference.
func (WorkflowReference) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the WorkflowReference.
func (WorkflowReference) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("引用ID"),
		field.Int64("referred_id").Comment("被引用资源ID"),
		field.Int64("referring_id").Comment("引用资源ID"),
		field.Int32("refer_type").Comment("引用类型: 1subworkflow 2tool"),
		field.Int32("referring_biz_type").Comment("业务类型: 1workflow 2agent"),
		field.Int32("status").Default(1).Comment("状态: 0禁用 1启用"),
	}
}

// Indexes of the WorkflowReference.
func (WorkflowReference) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "referred_id"),
		index.Fields("referring_id"),
	}
}
