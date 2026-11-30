package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// SAMLProvider holds the schema definition for the SAMLProvider entity.
type SAMLProvider struct {
	ent.Schema
}

// Annotations of the SAMLProvider.
func (SAMLProvider) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "saml_provider"},
	}
}

// Fields of the SAMLProvider.
func (SAMLProvider) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("提供商ID"),
		field.Int64("tenant_id").Default(0).Comment("所属租户ID"),
		field.String("name").MaxLen(100).Comment("提供商名称"),
		field.String("entity_id").Unique().MaxLen(255).Comment("IdP Entity ID"),
		field.String("metadata_url").Optional().MaxLen(500).Comment("元数据URL"),
		field.Text("metadata_xml").Optional().Comment("元数据XML"),
		field.String("sso_url").MaxLen(500).Comment("SSO URL"),
		field.String("slo_url").Optional().MaxLen(500).Comment("SLO URL"),
		field.Text("certificate").Comment("IdP证书(PEM格式)"),
		field.Bool("want_signed_assertion").Default(true).Comment("是否要求签名断言"),
		field.Bool("want_signed_response").Default(true).Comment("是否要求签名响应"),
		field.String("name_id_format").Default("urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress").MaxLen(255).Comment("NameID格式"),
		field.Text("attribute_mapping").Optional().Comment("属性映射配置(JSON)"),
		field.Int("status").Default(1).Comment("状态: 1启用 2禁用"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the SAMLProvider.
func (SAMLProvider) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("entity_id").Unique(),
		index.Fields("status"),
	}
}