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

// Permission holds the schema definition for the Permission entity.
type Permission struct {
	ent.Schema
}

// Annotations of the Permission.
func (Permission) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "permission"},
		schema.Comment("权限表"),
	}
}

// Fields of the Permission.
func (Permission) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("权限ID"),
		field.Int64("tenant_id").Default(0).Comment("所属租户ID（0=平台内置）"),
		field.Int64("app_id").Default(0).Comment("所属应用ID（0=平台全局）"),
		field.String("name").Comment("权限名称"),
		field.String("code").Comment("权限编码"),
		field.Int64("group_id").Comment("所属分组ID"),
		field.Int("type").Default(1).Comment("权限类型（1查看 2创建 3编辑 4删除 5其他）"),
		field.String("resource").Comment("资源类型"),
		field.String("action").Comment("操作类型"),
		field.String("path").Default("").Comment("API请求路径"),
		field.String("method").Default("").Comment("HTTP方法"),
		field.String("description").Default("").Comment("权限描述"),
		field.Int("sort").Default(0).Comment("排序"),
		field.Int("status").Default(1).Comment("状态（0禁用 1启用）"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Edges of the Permission.
func (Permission) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("group", PermissionGroup.Type).
			Ref("permissions").
			Field("group_id").
			Unique().
			Required(),
	}
}

// Indexes of the Permission.
func (Permission) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "app_id"),
		index.Fields("tenant_id", "app_id", "code").Unique(),
		index.Fields("group_id"),
		index.Fields("status"),
		index.Fields("path", "method"),
	}
}
