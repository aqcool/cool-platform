package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// MfaPolicy MFA 策略配置
// 支持条件式 MFA 触发（新设备、新IP、地理位置异常等）
type MfaPolicy struct {
	ent.Schema
}

func (MfaPolicy) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "mfa_policies"},
	}
}

func (MfaPolicy) Fields() []ent.Field {
	return []ent.Field{
		// 主键
		field.Int64("id").Unique().Immutable().Comment("策略ID"),

		// 租户关联（0 表示全局策略）
		field.Int64("tenant_id").Default(0).Comment("租户ID，0=全局策略"),

		// 策略名称
		field.String("name").MaxLen(128).Comment("策略名称"),

		// 策略描述
		field.String("description").MaxLen(512).Optional().Nillable().Comment("策略描述"),

		// 策略类型：global/tenant/user
		field.String("policy_type").MaxLen(32).Default("tenant").Comment("策略类型"),

		// 目标用户ID（仅当 policy_type=user 时有效）
		field.Int64("target_user_id").Optional().Nillable().Comment("目标用户ID"),

		// 目标角色（可选，按角色应用策略）
		field.JSON("target_roles", []string{}).Optional().Comment("目标角色列表"),

		// MFA 方式：totp/sms/email/webauthn
		field.JSON("mfa_methods", []string{}).Comment("允许的MFA方式"),

		// ============ 触发条件 ============

		// 新设备触发
		field.Bool("trigger_new_device").Default(true).Comment("新设备触发MFA"),

		// 新IP触发
		field.Bool("trigger_new_ip").Default(false).Comment("新IP触发MFA"),

		// IP 白名单（不触发MFA）
		field.JSON("ip_whitelist", []string{}).Optional().Comment("IP白名单"),

		// IP 黑名单（强制触发MFA）
		field.JSON("ip_blacklist", []string{}).Optional().Comment("IP黑名单"),

		// 地理位置异常触发
		field.Bool("trigger_geo_anomaly").Default(false).Comment("地理位置异常触发MFA"),

		// 允许的国家/地区列表
		field.JSON("allowed_countries", []string{}).Optional().Comment("允许的国家列表"),

		// 风险评分阈值（0-100，超过则触发）
		field.Int32("risk_score_threshold").Default(50).Comment("风险评分阈值"),

		// 敏感操作触发
		field.Bool("trigger_sensitive_action").Default(true).Comment("敏感操作触发MFA"),

		// 敏感操作列表
		field.JSON("sensitive_actions", []string{}).Optional().Comment("敏感操作列表"),

		// ============ 时间条件 ============

		// 时段限制（JSON格式：{"start": "09:00", "end": "18:00"}）
		field.String("time_window").MaxLen(64).Optional().Nillable().Comment("时段限制"),

		// 工作日限制（0-6，周日=0）
		field.JSON("allowed_weekdays", []int{}).Optional().Comment("允许的工作日"),

		// ============ 会话条件 ============

		// 会话超时触发（分钟）
		field.Int32("session_timeout_minutes").Default(1440).Comment("会话超时时间(分钟)"),

		// 设备信任天数
		field.Int32("device_trust_days").Default(30).Comment("设备信任天数"),

		// ============ 豁免条件 ============

		// 豁免用户列表
		field.JSON("exempt_users", []int64{}).Optional().Comment("豁免用户列表"),

		// 豁免角色列表
		field.JSON("exempt_roles", []string{}).Optional().Comment("豁免角色列表"),

		// ============ 策略优先级 ============

		// 优先级（数字越大优先级越高）
		field.Int32("priority").Default(100).Comment("优先级"),

		// 状态：1=启用, 0=禁用
		field.Int32("status").Default(1).Comment("状态: 1=启用, 0=禁用"),

		// 创建时间
		field.Time("created_at").Immutable().Default(nil).Comment("创建时间"),

		// 更新时间
		field.Time("updated_at").Default(nil).UpdateDefault(nil).Comment("更新时间"),

		// 创建者
		field.Int64("created_by").Optional().Nillable().Comment("创建者ID"),
	}
}

func (MfaPolicy) Indexes() []ent.Index {
	return []ent.Index{
		// 租户索引
		index.Fields("tenant_id"),
		// 策略类型索引
		index.Fields("policy_type"),
		// 目标用户索引
		index.Fields("target_user_id"),
		// 状态+优先级索引（用于策略匹配）
		index.Fields("status", "priority"),
	}
}