package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// UserGroupMember 定义用户组与账号的多对多成员关系表。
type UserGroupMember struct {
	ent.Schema
}

func (UserGroupMember) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "user_group_member"},
		schema.Comment("用户组成员关联表"),
	}
}

func (UserGroupMember) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("主键ID"),
		field.Int64("tenant_id").Default(0).Comment("租户ID"),
		field.Int64("group_id").Comment("用户组ID"),
		field.Int64("account_id").Comment("账号ID"),
		field.Bool("is_primary").Default(false).Comment("是否为主归属组织/部门"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("加入时间"),
	}
}

func (UserGroupMember) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("group_id", "account_id").Unique(),
		index.Fields("account_id"),
	}
}
