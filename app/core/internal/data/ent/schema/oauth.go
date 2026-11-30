package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Oauth holds the schema definition for the Oauth entity.
type Oauth struct {
	ent.Schema
}

// Annotations of the Oauth.
func (Oauth) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "oauth"},
		schema.Comment("OAuth配置表"),
	}
}

// Fields of the Oauth.
func (Oauth) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("主键"),
		field.Int64("account_id").Default(0).Comment("用户ID"),
		field.String("unionid").Default("").Comment("唯一ID"),
		field.String("oauth_client").Default("").Comment("授权组别"),
		field.String("oauth_openid").Default("").Comment("授权开放ID"),
		field.Int("sex").Default(0).Comment("性别"),
		field.String("nickname").Default("").Comment("昵称"),
		field.Int("status").Default(1).Comment("状态"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("修改时间"),
	}
}

// Indexes of the Oauth.
func (Oauth) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("account_id"),
		index.Fields("unionid"),
		index.Fields("oauth_client", "oauth_openid").Unique(),
		index.Fields("account_id", "oauth_client").Unique(),
	}
}
