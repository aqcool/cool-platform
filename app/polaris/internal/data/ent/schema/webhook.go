package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Webhook 外部事件 Webhook 订阅配置表。
type Webhook struct {
	ent.Schema
}

func (Webhook) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "webhooks"},
		schema.Comment("Webhook事件订阅表"),
	}
}

func (Webhook) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("Webhook ID"),
		field.Int64("tenant_id").Immutable().Comment("所属租户ID"),
		field.String("name").MaxLen(100).Comment("名称"),
		field.String("url").MaxLen(512).Comment("回调地址"),
		field.String("secret").Sensitive().MaxLen(512).Comment("签名密钥（AES-GCM加密）"),
		field.Strings("events").Optional().Comment("订阅事件列表"),
		field.JSON("headers", map[string]string{}).Optional().Comment("自定义请求头"),
		field.Int("status").Default(1).Comment("状态: 1启用 2禁用"),
		field.Int("retry_max").Default(3).Comment("最大重试次数"),
		field.Int("timeout_ms").Default(5000).Comment("单次请求超时(毫秒)"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

func (Webhook) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("tenant_id", "status"),
	}
}
