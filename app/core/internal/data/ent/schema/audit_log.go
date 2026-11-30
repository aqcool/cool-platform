package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AuditLog 审计日志
type AuditLog struct {
	ent.Schema
}

func (AuditLog) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "audit_logs"},
	}
}

func (AuditLog) Fields() []ent.Field {
	return []ent.Field{
		// 主键
		field.Int64("id").Unique().Immutable().Comment("日志ID"),

		// 租户关联
		field.Int64("tenant_id").Default(0).Immutable().Comment("租户ID"),

		// 用户关联
		field.Int64("user_id").Optional().Nillable().Immutable().Comment("用户ID"),

		// 操作类型：create/update/delete/login/logout/etc
		field.String("action").MaxLen(64).Immutable().Comment("操作类型"),

		// 资源类型：account/role/permission/etc
		field.String("resource_type").MaxLen(64).Immutable().Comment("资源类型"),

		// 资源ID
		field.Int64("resource_id").Optional().Nillable().Immutable().Comment("资源ID"),

		// 资源名称（用于显示）
		field.String("resource_name").MaxLen(256).Optional().Nillable().Immutable().Comment("资源名称"),

		// 操作详情（JSON格式）
		field.Text("details").Optional().Nillable().Immutable().Comment("操作详情(JSON)"),

		// 变更前数据（JSON格式，用于 update 操作）
		field.Text("old_values").Optional().Nillable().Immutable().Comment("变更前数据(JSON)"),

		// 变更后数据（JSON格式，用于 update 操作）
		field.Text("new_values").Optional().Nillable().Immutable().Comment("变更后数据(JSON)"),

		// IP地址
		field.String("ip_address").MaxLen(64).Optional().Nillable().Immutable().Comment("IP地址"),

		// User-Agent
		field.String("user_agent").MaxLen(512).Optional().Nillable().Immutable().Comment("User-Agent"),

		// 请求ID（用于追踪）
		field.String("request_id").MaxLen(64).Optional().Nillable().Immutable().Comment("请求ID"),

		// 操作状态：success/failure
		field.String("status").MaxLen(32).Default("success").Immutable().Comment("操作状态"),

		// 错误信息
		field.String("error_message").MaxLen(1024).Optional().Nillable().Immutable().Comment("错误信息"),

		// 创建时间
		field.Time("created_at").Immutable().Default(nil).Comment("创建时间"),
	}
}

func (AuditLog) Indexes() []ent.Index {
	return []ent.Index{
		// 租户索引
		index.Fields("tenant_id"),
		// 用户索引
		index.Fields("user_id"),
		// 操作类型索引
		index.Fields("action"),
		// 资源类型索引
		index.Fields("resource_type", "resource_id"),
		// 时间索引（用于清理和查询）
		index.Fields("created_at"),
		// 状态索引
		index.Fields("status", "created_at"),
	}
}
