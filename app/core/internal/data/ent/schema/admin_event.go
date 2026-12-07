package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AdminEvent 存储 IAM 领域管理变更审计事件（对齐 Keycloak AdminEvent + Okta 多目标靶点）。
type AdminEvent struct {
	ent.Schema
}

func (AdminEvent) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "admin_events"},
		schema.Comment("IAM 管理审计事件表"),
	}
}

func (AdminEvent) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("事件ID"),
		field.Int64("tenant_id").Default(0).Comment("租户ID"),
		field.String("event_type").MaxLen(64).Comment("领域事件编码，如 dept.member.added"),
		field.String("operation_type").MaxLen(16).Comment("操作类型: CREATE / UPDATE / DELETE / ACTION"),
		field.String("resource_type").MaxLen(32).Comment("主资源类型: DEPT / USER / ROLE / OAUTH_CLIENT 等"),
		field.Int64("actor_id").Default(0).Comment("操作人账号ID"),
		field.String("actor_type").MaxLen(24).Default("user").Comment("操作主体类型: user / apikey / service / system"),
		field.String("actor_name").MaxLen(128).Default("").Comment("操作人名称快照"),
		field.String("target_type").MaxLen(32).Default("").Comment("主目标类型"),
		field.String("target_id").MaxLen(64).Default("").Comment("主目标ID"),
		field.String("target_name").MaxLen(256).Default("").Comment("主目标名称快照"),
		field.JSON("targets", []map[string]string{}).Optional().Comment("多目标关联数组(Okta模式)"),
		field.Text("target_refs").Default("").Comment("管道分隔多目标检索索引，如 |dept:1|user:2|"),
		field.String("outcome").MaxLen(16).Default("success").Comment("执行结果: success / failure"),
		field.String("summary").MaxLen(512).Default("").Comment("人类可读变更摘要"),
		field.JSON("representation", map[string]any{}).Optional().Comment("脱敏变更快照详情"),
		field.String("ip_address").MaxLen(64).Default("").Comment("客户端IP"),
		field.String("user_agent").MaxLen(512).Default("").Comment("User-Agent"),
		field.String("trace_id").MaxLen(64).Default("").Comment("链路TraceID"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("事件时间"),
	}
}

func (AdminEvent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "created_at"),
		index.Fields("tenant_id", "resource_type", "created_at"),
		index.Fields("tenant_id", "target_type", "target_id", "created_at"),
		index.Fields("tenant_id", "actor_id", "created_at"),
		index.Fields("tenant_id", "event_type", "created_at"),
		index.Fields("trace_id"),
	}
}
