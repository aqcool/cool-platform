package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// PermissionGroup holds the schema definition for the PermissionGroup entity.
type PermissionGroup struct {
	ent.Schema
}

// Annotations of the PermissionGroup.
func (PermissionGroup) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "permission_group"},
		schema.Comment("权限组表"),
	}
}

// Fields of the PermissionGroup.
func (PermissionGroup) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("权限分组ID"),
		field.Int64("tenant_id").Default(0).Comment("所属租户ID（0=平台内置）"),
		field.Int64("app_id").Default(0).Comment("所属应用ID（0=平台全局）"),
		field.String("name").Comment("分组名称"),
		field.String("code").Comment("分组编码"),
		field.String("description").Default("").Comment("分组描述"),
		field.Int("sort").Default(0).Comment("排序"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the PermissionGroup.
func (PermissionGroup) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "app_id"),
		index.Fields("tenant_id", "app_id", "code").Unique(),
	}
}

// Edges of the PermissionGroup.
func (PermissionGroup) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("permissions", Permission.Type),
	}
}
