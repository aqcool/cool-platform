package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// ResourceCopyTask holds the schema definition for the ResourceCopyTask entity.
type ResourceCopyTask struct {
	ent.Schema
}

// Annotations of the ResourceCopyTask.
func (ResourceCopyTask) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "resource_copy_task"},
	}
}

// Mixin of the ResourceCopyTask.
func (ResourceCopyTask) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the ResourceCopyTask.
func (ResourceCopyTask) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("任务ID"),
		field.Int64("source_id").Comment("源资源ID"),
		field.Int64("target_id").Comment("目标资源ID"),
		field.String("copy_type").Comment("复制类型"),
		field.Int("status").Default(1).Comment("状态: 1待执行 2执行中 3已完成 4失败"),
		field.Int("progress").Default(0).Comment("进度(百分比)"),
		field.String("error_message").Default("").Optional().Comment("错误信息"),
		field.Int64("created_by").Default(0).Comment("创建者ID"),
	}
}

// Indexes of the ResourceCopyTask.
func (ResourceCopyTask) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "source_id"),
		index.Fields("status"),
	}
}
