package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// TenantDomain 企业邮箱域名验证与 HRD（Home Realm Discovery）路由表。
type TenantDomain struct {
	ent.Schema
}

func (TenantDomain) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tenant_domains"},
		schema.Comment("租户域名验证与HRD路由表"),
	}
}

func (TenantDomain) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("域名ID"),
		field.Int64("tenant_id").Immutable().Comment("所属租户ID"),
		field.String("domain").MaxLen(255).Unique().Comment("企业邮箱域名(小写)"),
		field.String("verification_token").MaxLen(128).Comment("DNS TXT 验证令牌"),
		field.Bool("verified").Default(false).Comment("是否已通过所有权验证"),
		field.Time("verified_at").Optional().Nillable().Comment("验证通过时间"),
		field.Int64("provider_id").Default(0).Comment("绑定的企业外部身份源ID（0表示未绑定）"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

func (TenantDomain) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("domain").Unique(),
	}
}
