package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// SAMLBinding holds the schema definition for the SAMLBinding entity.
type SAMLBinding struct {
	ent.Schema
}

// Annotations of the SAMLBinding.
func (SAMLBinding) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "saml_binding"},
	}
}

// Fields of the SAMLBinding.
func (SAMLBinding) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("绑定ID"),
		field.Int64("user_id").Comment("本地用户ID"),
		field.Int64("provider_id").Comment("SAML Provider ID"),
		field.Int64("tenant_id").Default(0).Comment("所属租户ID"),
		field.String("name_id").MaxLen(255).Comment("SAML NameID"),
		field.String("name_id_format").Optional().MaxLen(255).Comment("NameID格式"),
		field.Text("attributes").Optional().Comment("SAML属性(JSON)"),
		field.String("session_index").Optional().MaxLen(255).Comment("SessionIndex"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the SAMLBinding.
func (SAMLBinding) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id"),
		index.Fields("provider_id"),
		index.Fields("tenant_id"),
		index.Fields("provider_id", "name_id").Unique(),
	}
}