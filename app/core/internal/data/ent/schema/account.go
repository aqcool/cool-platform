package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Account holds the schema definition for the Account entity.
type Account struct {
	ent.Schema
}

// Annotations of the Account.
func (Account) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "account"},
	}
}

// Fields of the Account.
func (Account) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("管理员ID"),
		field.Int64("tenant_id").Default(0).Comment("租户ID"),
		field.Int64("dept_id").Default(0).Comment("部门ID"),
		field.String("real_name").Default("").Comment("真实姓名"),
		field.String("username").Unique().Comment("帐号"),
		field.String("password_hash").Sensitive().Comment("密码"),
		field.String("salt").Default("").Comment("密码盐"),
		field.String("password_reset_token").Default("").Optional().Nillable().Sensitive().Comment("密码重置令牌"),
		// 新增字段：密码策略
		field.Time("password_changed_at").Optional().Nillable().Comment("密码最后修改时间"),
		field.JSON("password_history", []string{}).Optional().Sensitive().Comment("密码历史哈希列表"),
		field.String("avatar").Default("").Comment("头像"),
		field.Int("sex").Default(0).Comment("性别"),
		field.String("email").Default("").Comment("邮箱"),
		field.String("mobile").Default("").Comment("手机号码"),
		field.Time("last_active_at").Optional().Nillable().Comment("最后活跃时间"),
		// 新增字段：登录统计
		field.Int("failed_login_count").Default(0).Comment("连续登录失败次数"),
		field.Time("locked_until").Optional().Nillable().Comment("锁定到期时间"),
		field.Time("last_login_at").Optional().Nillable().Comment("最后登录时间"),
		field.String("last_login_ip").Default("").MaxLen(50).Comment("最后登录IP"),
		// 新增字段：安全信息
		field.Bool("mfa_enabled").Default(false).Comment("是否启用 MFA"),
		field.Bool("mfa_enforced").Default(false).Comment("是否强制 MFA"),
		field.String("remark").Default("").Comment("备注"),
		field.Int("status").Default(1).Comment("状态"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("修改时间"),
		// Admin fields
		field.String("name").Default("").Comment("名称"),
		field.Enum("access").
			Values("platform_admin", "tenant_admin", "user").
			Default("user").
			Comment("权限级别"),
	}
}

// Indexes of the Account.
func (Account) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("username"),
		index.Fields("email"),
		index.Fields("mobile"),
		index.Fields("status"),
		index.Fields("tenant_id", "status"),
	}
}
