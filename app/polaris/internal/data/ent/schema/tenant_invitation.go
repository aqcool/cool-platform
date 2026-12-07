package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// TenantInvitation 租户邀请表（支持邮件/链接邀请入职与预设角色、用户组）。
type TenantInvitation struct {
	ent.Schema
}

func (TenantInvitation) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tenant_invitations"},
		schema.Comment("租户成员邀请表"),
	}
}

func (TenantInvitation) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("邀请ID"),
		field.Int64("tenant_id").Immutable().Comment("所属租户ID"),
		field.String("token_hash").MaxLen(64).Unique().Immutable().Comment("邀请令牌SHA-256哈希"),
		field.String("email").Default("").MaxLen(255).Comment("定向邀请邮箱（留空表示通用链接邀请）"),
		field.JSON("role_ids", []int64{}).Optional().Comment("接受邀请后自动分配的角色ID列表"),
		field.JSON("group_ids", []int64{}).Optional().Comment("接受邀请后自动加入的用户组ID列表"),
		field.Int64("invited_by").Immutable().Comment("邀请人账号ID"),
		field.Int("max_uses").Default(1).Comment("最大可使用次数（0表示不限制）"),
		field.Int("used_count").Default(0).Comment("已使用次数"),
		field.Time("expires_at").Comment("过期时间"),
		field.String("status").Default("pending").MaxLen(32).Comment("状态: pending/accepted/revoked/expired"),
		field.String("note").Default("").MaxLen(255).Comment("邀请备注"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

func (TenantInvitation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("token_hash").Unique(),
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "email"),
		index.Fields("expires_at"),
	}
}
