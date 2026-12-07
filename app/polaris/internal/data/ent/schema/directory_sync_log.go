package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// DirectorySyncLog 外部组织架构（企微/钉钉/飞书/SCIM）同步审计记录表。
type DirectorySyncLog struct {
	ent.Schema
}

func (DirectorySyncLog) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "directory_sync_logs"},
		schema.Comment("组织架构同步日志表"),
	}
}

func (DirectorySyncLog) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("日志ID"),
		field.Int64("tenant_id").Immutable().Comment("所属租户ID"),
		field.Int64("provider_id").Default(0).Comment("关联身份源ID"),
		field.String("trigger").Default("manual").MaxLen(32).Comment("触发方式: manual/scheduled/scim"),
		field.String("status").Default("success").MaxLen(32).Comment("状态: running/success/partial/failed"),
		field.Int("users_created").Default(0).Comment("新增用户数"),
		field.Int("users_updated").Default(0).Comment("更新用户数"),
		field.Int("users_disabled").Default(0).Comment("禁用用户数"),
		field.Int("groups_synced").Default(0).Comment("同步用户组数"),
		field.Text("error_summary").Default("").Comment("错误摘要"),
		field.Time("started_at").Default(time.Now).Immutable().Comment("开始时间"),
		field.Time("finished_at").Optional().Nillable().Comment("结束时间"),
	}
}

func (DirectorySyncLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("provider_id", "started_at"),
	}
}
