package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// WebhookDelivery Webhook 投递记录表（支持重试与手动重放）。
type WebhookDelivery struct {
	ent.Schema
}

func (WebhookDelivery) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "webhook_deliveries"},
		schema.Comment("Webhook投递日志表"),
	}
}

func (WebhookDelivery) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("投递ID"),
		field.Int64("tenant_id").Immutable().Comment("所属租户ID"),
		field.Int64("webhook_id").Immutable().Comment("关联Webhook ID"),
		field.String("event_id").MaxLen(64).Comment("事件唯一ID"),
		field.String("event_type").MaxLen(100).Comment("事件类型"),
		field.Text("payload").Comment("投递JSON载荷"),
		field.String("status").Default("pending").MaxLen(32).Comment("状态: pending/success/failed/dead"),
		field.Int("http_status").Default(0).Comment("对端HTTP状态码"),
		field.Text("response_body").Default("").Comment("对端响应截断内容"),
		field.Int("attempt_count").Default(0).Comment("已尝试次数"),
		field.Time("next_retry_at").Optional().Nillable().Comment("下次重试时间"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

func (WebhookDelivery) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("webhook_id", "created_at"),
		index.Fields("status", "next_retry_at"),
	}
}
