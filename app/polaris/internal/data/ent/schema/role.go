package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Role holds the schema definition for the Role entity.
type Role struct {
	ent.Schema
}

// Annotations of the Role.
func (Role) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "role"},
		schema.Comment("角色表"),
	}
}

// Fields of the Role.
func (Role) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("角色ID"),
		field.Int64("tenant_id").Default(0).Comment("租户ID"),
		field.Int64("app_id").Default(0).Comment("所属应用ID（0=租户全局角色）"),
		field.String("name").Comment("角色名称"),
		field.String("key").Comment("角色权限字符串"),
		field.String("remark").Default("").Comment("备注"),
		field.Int("sort").Default(0).Comment("排序"),
		field.Int("status").Default(1).Comment("角色状态"),
		field.Bool("is_builtin").Default(false).Comment("是否系统内置角色"),
		field.Time("valid_from").Optional().Nillable().Comment("生效开始时间"),
		field.Time("valid_until").Optional().Nillable().Comment("生效结束时间"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the Role.
func (Role) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("tenant_id", "app_id"),
		index.Fields("tenant_id", "app_id", "key").Unique(),
		index.Fields("status"),
	}
}
