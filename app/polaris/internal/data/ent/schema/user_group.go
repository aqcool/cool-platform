package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/aqcool/cool-platform/pkg/mixin"
)

// UserGroup 定义 IAM 用户组实体（支持多对多成员与角色授权继承）。
type UserGroup struct {
	ent.Schema
}

func (UserGroup) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "user_group"},
		schema.Comment("用户组表"),
	}
}

func (UserGroup) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TenantMixin{},
		mixin.TimeMixin{},
	}
}

func (UserGroup) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("用户组ID"),
		field.Int64("parent_id").Default(0).Comment("父级用户组ID，0表示根节点"),
		field.String("type").Default("group").MaxLen(32).Comment("类型: org=组织/部门, group=虚拟用户组"),
		field.Int64("leader_id").Default(0).Comment("负责人成员ID（可选）"),
		field.String("code").Comment("用户组编码"),
		field.String("name").Comment("用户组名称"),
		field.String("description").Default("").Comment("描述"),
		field.Int("sort").Default(0).Comment("排序"),
		field.Int("status").Default(1).Comment("状态 1:启用 2:禁用"),
	}
}

func (UserGroup) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "code").Unique(),
		index.Fields("parent_id"),
		index.Fields("type"),
		index.Fields("leader_id"),
		index.Fields("status"),
	}
}
