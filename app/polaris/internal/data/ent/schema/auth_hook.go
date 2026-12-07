package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AuthHook 同步登录管道 HTTP Hook 配置表（pre_register / pre_login / pre_token_issue）。
type AuthHook struct {
	ent.Schema
}

func (AuthHook) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "auth_hooks"},
		schema.Comment("登录管道同步Hook配置表"),
	}
}

func (AuthHook) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("Hook ID"),
		field.Int64("tenant_id").Immutable().Comment("所属租户ID"),
		field.String("name").MaxLen(100).Comment("名称"),
		field.String("trigger").MaxLen(64).Comment("触发点: pre_register/pre_login/pre_token_issue"),
		field.String("url").MaxLen(512).Comment("同步HTTP回调地址"),
		field.String("secret").Sensitive().MaxLen(512).Comment("HMAC签名密钥(AES-GCM加密)"),
		field.Int("timeout_ms").Default(2000).Comment("超时(毫秒)"),
		field.String("fail_policy").Default("open").MaxLen(16).Comment("故障策略: open/closed"),
		field.Int("priority").Default(100).Comment("执行优先级（越小越先执行）"),
		field.Int("status").Default(1).Comment("状态: 1启用 2禁用"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

func (AuthHook) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("tenant_id", "trigger", "status"),
	}
}
