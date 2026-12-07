package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ScimToken SCIM 2.0 Server 独立认证凭证表。
type ScimToken struct {
	ent.Schema
}

func (ScimToken) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "scim_tokens"},
		schema.Comment("SCIM 2.0 认证令牌表"),
	}
}

func (ScimToken) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("SCIM Token ID"),
		field.Int64("tenant_id").Immutable().Comment("所属租户ID"),
		field.String("name").MaxLen(100).Comment("名称"),
		field.String("token_prefix").MaxLen(24).Comment("令牌前缀"),
		field.String("token_hash").MaxLen(64).Unique().Immutable().Comment("令牌SHA-256哈希"),
		field.Strings("scopes").Optional().Comment("权限范围"),
		field.Time("expires_at").Optional().Nillable().Comment("过期时间"),
		field.Time("last_used_at").Optional().Nillable().Comment("最后使用时间"),
		field.Int("status").Default(1).Comment("状态: 1启用 2已撤销"),
		field.Int64("created_by").Immutable().Comment("创建人ID"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

func (ScimToken) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("token_hash").Unique(),
	}
}
