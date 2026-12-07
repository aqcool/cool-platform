package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Tenant holds the schema definition for the Tenant entity.
type Tenant struct {
	ent.Schema
}

// Annotations of the Tenant.
func (Tenant) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tenant"},
		schema.Comment("租户表"),
	}
}

// Fields of the Tenant.
func (Tenant) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("租户ID"),
		field.String("name").Unique().MaxLen(100).Comment("租户名称"),
		field.String("slug").Unique().MaxLen(50).Comment("租户标识"),
		field.String("logo").Default("").Optional().Comment("租户Logo"),
		field.Int("type").Default(1).Comment("租户类型: 1企业 2个人"),
		field.Int("status").Default(1).Comment("状态: 1正常 2暂停 3删除"),
		field.Int("max_users").Default(100).Comment("最大用户数"),
		field.Time("expire_at").Optional().Nillable().Comment("过期时间"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the Tenant.
func (Tenant) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("slug").Unique(),
		index.Fields("status"),
	}
}
