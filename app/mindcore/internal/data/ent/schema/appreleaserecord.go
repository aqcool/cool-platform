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

// AppReleaseRecord holds the schema definition for the AppReleaseRecord entity.
type AppReleaseRecord struct {
	ent.Schema
}

// Annotations of the AppReleaseRecord.
func (AppReleaseRecord) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "app_release_record"},
	}
}

// Mixin of the AppReleaseRecord.
func (AppReleaseRecord) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the AppReleaseRecord.
func (AppReleaseRecord) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("发布记录ID"),
		field.Int64("app_id").Comment("应用ID"),
		field.Int64("owner_id").Comment("所有者ID"),
		field.String("icon_uri").Comment("图标URI"),
		field.String("name").Comment("应用名称"),
		field.String("description").Optional().Comment("应用描述"),
		field.JSON("connector_ids", []int64{}).Optional().Comment("发布渠道ID列表"),
		field.JSON("extra_info", map[string]any{}).Optional().Comment("发布额外信息"),
		field.String("version").Comment("版本号"),
		field.String("version_desc").Optional().Comment("版本描述"),
		field.Int32("publish_status").Default(0).Comment("发布状态"),
		field.Int64("publish_at").Comment("发布时间(毫秒)"),
		field.Int64("workflow_id").Optional().Nillable().Comment("工作流ID"),
		field.Int("workflow_version").Default(0).Comment("工作流版本号"),
		field.Int64("published_by").Default(0).Comment("发布者ID"),
		field.String("change_log").Default("").Optional().Comment("变更日志"),
	}
}

// Edges of the AppReleaseRecord.
func (AppReleaseRecord) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("app", App.Type).
			Ref("release_records").
			Field("app_id").
			Required().
			Unique(),
		edge.From("workflow", Workflow.Type).
			Ref("release_records").
			Field("workflow_id").
			Unique(),
	}
}

// Indexes of the AppReleaseRecord.
func (AppReleaseRecord) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "app_id"),
		index.Fields("app_id", "version"),
	}
}
