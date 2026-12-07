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
		schema.Comment("账户表"),
	}
}

// Fields of the Account.
func (Account) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("管理员ID"),
		field.Int64("tenant_id").Default(0).Comment("租户ID"),
		field.String("real_name").Default("").Comment("真实姓名"),
		field.String("username").Comment("帐号"),
		field.String("password_hash").Sensitive().Comment("密码"),
		// 新增字段：密码策略
		field.Time("password_changed_at").Optional().Nillable().Comment("密码最后修改时间"),
		field.JSON("password_history", []string{}).Optional().Sensitive().Comment("密码历史哈希列表"),
		field.String("avatar").Default("").Comment("头像"),
		field.String("email").Default("").Comment("邮箱"),
		field.Bool("email_verified").Default(false).Comment("邮箱是否已验证"),
		field.String("mobile").Default("").Comment("手机号码"),
		field.Bool("phone_verified").Default(false).Comment("手机号是否已验证"),
		field.Time("last_active_at").Optional().Nillable().Comment("最后活跃时间"),
		// 新增字段：登录统计
		field.Int("failed_login_count").Default(0).Comment("连续登录失败次数"),
		field.Time("locked_until").Optional().Nillable().Comment("锁定到期时间"),
		field.Time("last_login_at").Optional().Nillable().Comment("最后登录时间"),
		field.String("last_login_ip").Default("").MaxLen(50).Comment("最后登录IP"),
		// 新增字段：安全信息
		field.Bool("mfa_enabled").Default(false).Comment("是否启用 MFA"),
		field.Bool("mfa_enforced").Default(false).Comment("是否强制 MFA"),
		field.Bool("must_change_password").Default(false).Comment("首次登录或重置后强制修改密码"),
		field.JSON("custom_attributes", map[string]any{}).Optional().Comment("租户自定义用户扩展属性"),
		field.Time("deletion_scheduled_at").Optional().Nillable().Comment("账号自助注销冷静期到期时间"),
		field.String("external_id").Default("").MaxLen(128).Comment("SCIM 2.0 / 外部目录唯一标识"),
		field.String("remark").Default("").Comment("备注"),
		field.Int("status").Default(1).Comment("状态: 1=正常, 2=禁用, 3=未激活"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("修改时间"),
		// Admin fields
		field.String("name").Default("").Comment("名称"),
		field.Bool("is_super").Default(false).Comment("是否平台超级用户"),
	}
}

// Indexes of the Account.
func (Account) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("tenant_id", "username").Unique(),
		index.Fields("email"),
		index.Fields("mobile"),
		index.Fields("status"),
		index.Fields("tenant_id", "status"),
	}
}
