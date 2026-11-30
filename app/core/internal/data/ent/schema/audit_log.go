package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AuditLog 存储 HTTP 访问日志与服务告警/错误日志，作为未配置 Loki 时的默认持久化后端。
type AuditLog struct {
	ent.Schema
}

func (AuditLog) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "audit_logs"},
		schema.Comment("审计与服务日志表"),
	}
}

func (AuditLog) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("日志ID"),
		field.Int64("tenant_id").Default(0).Comment("租户ID"),
		field.Int64("user_id").Default(0).Comment("操作人ID"),
		field.String("username").MaxLen(128).Default("").Comment("操作人名称"),
		field.String("log_type").MaxLen(32).Comment("日志类型: access_log / serve_log"),
		field.String("level").MaxLen(16).Default("INFO").Comment("日志级别: INFO / WARN / ERROR"),
		field.String("service").MaxLen(64).Default("core").Comment("服务名"),
		field.String("method").MaxLen(16).Default("").Comment("HTTP方法"),
		field.String("url").MaxLen(512).Default("").Comment("请求路径"),
		field.String("ip").MaxLen(64).Default("").Comment("客户端IP"),
		field.Int("status_code").Default(0).Comment("HTTP状态码"),
		field.Int64("take_up_time").Default(0).Comment("耗时(毫秒)"),
		field.String("user_agent").MaxLen(512).Default("").Comment("User-Agent"),
		field.String("trace_id").MaxLen(64).Default("").Comment("链路ID"),
		field.Text("message").Default("").Comment("日志消息内容"),
		field.JSON("metadata", map[string]any{}).Optional().Comment("扩展元数据"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("记录时间"),
	}
}

func (AuditLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("log_type", "created_at"),
		index.Fields("tenant_id", "log_type", "created_at"),
		index.Fields("trace_id"),
	}
}
