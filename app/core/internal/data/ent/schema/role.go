package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/aqcool/cool-platform/pkg/authz"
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
		field.String("name").Comment("角色名称"),
		field.String("key").Comment("角色权限字符串"),
		field.Int("data_scope").Default(1).Comment("数据范围"),
		field.JSON("custom_dept", []int64{}).Optional().Comment("自定义部门权限"),
		field.Int64("pid").Default(0).Comment("上级角色ID"),
		field.Int("level").Default(0).Comment("关系树等级"),
		field.String("tree").Default("").Comment("关系树"),
		field.String("remark").Default("").Comment("备注"),
		field.Int("sort").Default(0).Comment("排序"),
		field.Int("status").Default(1).Comment("角色状态"),
		field.JSON("access_policy", &authz.AccessPolicy{}).Optional().Comment("访问策略（时间/IP/地域限制）"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the Role.
func (Role) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("tenant_id", "key").Unique(),
		index.Fields("status"),
	}
}
