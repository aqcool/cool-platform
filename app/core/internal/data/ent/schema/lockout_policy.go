package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	custommixin "github.com/aqcool/cool-platform/app/core/internal/data/ent/schema/mixin"
)

// LockoutPolicy 锁定策略配置
type LockoutPolicy struct {
	ent.Schema
}

func (LockoutPolicy) Mixin() []ent.Mixin {
	return []ent.Mixin{
		custommixin.TimeMixin{},
		custommixin.TenantMixin{},
	}
}

func (LockoutPolicy) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "lockout_policies"},
	}
}

func (LockoutPolicy) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("策略ID"),

		// 密码最大尝试次数（0=不限制）
		field.Int32("max_password_attempts").Default(5).Comment("密码最大尝试次数"),

		// OTP 最大尝试次数（0=不限制）
		field.Int32("max_otp_attempts").Default(3).Comment("OTP最大尝试次数"),

		// 锁定时长（分钟）
		field.Int32("lockout_duration").Default(15).Comment("锁定时长(分钟)"),

		// 是否显示锁定失败信息
		field.Bool("show_lockout_failures").Default(true).Comment("是否显示锁定失败信息"),

		// Tarpit 配置：开始延迟的最小失败次数
		field.Int32("tarpit_min_attempts").Default(3).Comment("Tarpit开始延迟的最小失败次数"),

		// Tarpit 配置：每步增加的延迟（毫秒）
		field.Int32("tarpit_step_duration_ms").Default(500).Comment("Tarpit每步延迟(毫秒)"),

		// Tarpit 配置：最大延迟（毫秒）
		field.Int32("tarpit_max_duration_ms").Default(5000).Comment("Tarpit最大延迟(毫秒)"),

		// 防用户名枚举
		field.Bool("ignore_unknown_usernames").Default(false).Comment("忽略未知用户名(防枚举)"),

		// 验证码发送冷却时间（秒）
		field.Int32("code_cooldown_seconds").Default(60).Comment("验证码发送冷却时间(秒)"),

		// 每小时最大验证码发送次数
		field.Int32("max_codes_per_hour").Default(5).Comment("每小时最大验证码发送次数"),

		// 状态：1=启用, 0=禁用
		field.Int32("status").Default(1).Comment("状态: 1=启用, 0=禁用"),
	}
}

func (LockoutPolicy) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "status").Unique(),
	}
}
