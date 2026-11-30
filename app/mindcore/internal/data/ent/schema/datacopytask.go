package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// DataCopyTask holds the schema definition for the DataCopyTask entity.
type DataCopyTask struct {
	ent.Schema
}

// Annotations of the DataCopyTask.
func (DataCopyTask) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "data_copy_task"},
	}
}

// Mixin of the DataCopyTask.
func (DataCopyTask) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the DataCopyTask.
func (DataCopyTask) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("任务ID"),
		field.String("master_task_id").Default("").Optional().Comment("主任务ID"),
		field.Int64("source_data_id").Default(0).Comment("源数据ID(origin_data_id)"),
		field.Int64("target_data_id").Default(0).Comment("目标数据ID"),
		field.Int64("source_space_id").Default(0).Comment("源空间ID(origin_space_id)"),
		field.Int64("target_space_id").Default(0).Comment("目标空间ID"),
		field.Int64("source_user_id").Default(0).Comment("源用户ID(origin_user_id)"),
		field.Int64("target_user_id").Default(0).Optional().Comment("目标用户ID"),
		field.Int64("source_app_id").Default(0).Comment("源应用ID(origin_app_id)"),
		field.Int64("target_app_id").Default(0).Comment("目标应用ID"),
		field.Int("data_type").Default(1).Comment("数据类型: 1-knowledge, 2-database"),
		field.Text("ext_info").Default("").Optional().Comment("扩展信息"),
		field.Int64("start_time").Default(0).Optional().Comment("任务开始时间(毫秒)"),
		field.Int64("finish_time").Default(0).Optional().Comment("任务完成时间(毫秒)"),
		field.Int("status").Default(1).Comment("状态: 1待执行 2执行中 3已完成 4失败"),
		field.String("error_message").Default("").Optional().Comment("错误信息(ext)"),
		field.Int64("created_by").Default(0).Comment("创建者ID"),
	}
}

// Indexes of the DataCopyTask.
func (DataCopyTask) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "source_space_id"),
		index.Fields("tenant_id", "target_space_id"),
		index.Fields("master_task_id"),
		index.Fields("source_data_id"),
		index.Fields("data_type"),
		index.Fields("status"),
	}
}
