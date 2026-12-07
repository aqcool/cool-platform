package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// RoleInclusion holds the schema definition for the RoleInclusion entity.
// 表示复合角色对其他角色的显式直接包含关系（有向无环图，不允许自包含或循环）。
type RoleInclusion struct {
	ent.Schema
}

// Annotations of the RoleInclusion.
func (RoleInclusion) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "role_inclusion"},
		schema.Comment("复合角色包含关联表"),
	}
}

// Fields of the RoleInclusion.
func (RoleInclusion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("tenant_id").Default(0).Comment("租户ID"),
		field.Int64("role_id").Comment("复合角色ID"),
		field.Int64("included_role_id").Comment("被包含角色ID"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
	}
}

// Indexes of the RoleInclusion.
func (RoleInclusion) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("tenant_id", "role_id"),
		index.Fields("tenant_id", "included_role_id"),
		index.Fields("role_id", "included_role_id").Unique(),
	}
}
