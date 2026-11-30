package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AccountPost holds the schema definition for the AccountPost entity.
// This is a junction table for many-to-many relationship between Account and Post.
type AccountPost struct {
	ent.Schema
}

// Annotations of the AccountPost.
func (AccountPost) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "account_post"},
		schema.Comment("账户岗位关联表"),
	}
}

// Fields of the AccountPost.
func (AccountPost) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("account_id").Comment("管理员ID"),
		field.Int64("post_id").Comment("岗位ID"),
	}
}

// Indexes of the AccountPost.
func (AccountPost) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("account_id", "post_id").Unique(),
	}
}
