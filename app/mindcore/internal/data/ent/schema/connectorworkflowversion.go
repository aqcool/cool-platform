package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// ConnectorWorkflowVersion holds the schema definition for the ConnectorWorkflowVersion entity.
type ConnectorWorkflowVersion struct {
	ent.Schema
}

// Annotations of the ConnectorWorkflowVersion.
func (ConnectorWorkflowVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "connector_workflow_version"},
	}
}

// Mixin of the ConnectorWorkflowVersion.
func (ConnectorWorkflowVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the ConnectorWorkflowVersion.
func (ConnectorWorkflowVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("ID"),
		field.Int64("app_id").Comment("应用ID"),
		field.Int64("connector_id").Comment("发布渠道ID"),
		field.Int64("workflow_id").Comment("工作流ID"),
		field.String("version").Comment("版本号"),
	}
}

// Indexes of the ConnectorWorkflowVersion.
func (ConnectorWorkflowVersion) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("connector_id", "workflow_id"),
	}
}
