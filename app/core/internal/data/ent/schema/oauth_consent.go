package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OAuthConsent holds the schema definition for the OAuthConsent entity.
type OAuthConsent struct {
	ent.Schema
}

// Annotations of the OAuthConsent.
func (OAuthConsent) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "oauth_consent"},
		schema.Comment("OAuth授权表"),
	}
}

// Fields of the OAuthConsent.
func (OAuthConsent) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("主键"),
		field.Int64("user_id").Comment("用户ID"),
		field.String("client_id").MaxLen(100).Comment("OAuth 客户端ID"),
		field.Strings("scopes").Optional().Comment("授权范围"),
		field.Bool("remember").Default(false).Comment("是否记住授权"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the OAuthConsent.
func (OAuthConsent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id"),
		index.Fields("client_id"),
		index.Fields("user_id", "client_id").Unique(),
	}
}
