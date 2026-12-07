package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// SamlApplication SAML 2.0 IdP 接入的 SP 应用配置表。
type SamlApplication struct {
	ent.Schema
}

func (SamlApplication) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "saml_applications"},
		schema.Comment("SAML 2.0 应用配置表"),
	}
}

func (SamlApplication) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("SAML应用ID"),
		field.Int64("tenant_id").Immutable().Comment("所属租户ID"),
		field.String("name").MaxLen(100).Comment("应用名称"),
		field.String("entity_id").MaxLen(255).Comment("SP EntityID (Audience)"),
		field.String("acs_url").MaxLen(512).Comment("Assertion Consumer Service URL"),
		field.String("slo_url").Default("").MaxLen(512).Comment("Single Logout URL"),
		field.String("name_id_format").Default("urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress").MaxLen(255).Comment("NameID格式"),
		field.Text("sp_certificate").Default("").Comment("SP X.509 公钥证书(PEM)"),
		field.Bool("sign_assertion").Default(true).Comment("是否对 Assertion 签名"),
		field.Bool("sign_response").Default(true).Comment("是否对 Response 签名"),
		field.JSON("attribute_mapping", map[string]string{}).Optional().Comment("SAML 属性映射"),
		field.Int("status").Default(1).Comment("状态: 1启用 2禁用"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

func (SamlApplication) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("tenant_id", "entity_id").Unique(),
	}
}
