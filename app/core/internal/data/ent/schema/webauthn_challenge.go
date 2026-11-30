package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// WebauthnChallenge WebAuthN 挑战值存储
// 用于注册和认证流程中的临时挑战值
type WebauthnChallenge struct {
	ent.Schema
}

func (WebauthnChallenge) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "webauthn_challenges"},
		schema.Comment("WebAuthn挑战表"),
	}
}

func (WebauthnChallenge) Fields() []ent.Field {
	return []ent.Field{
		// 主键
		field.Int64("id").Unique().Immutable().Comment("挑战ID"),

		// 用户关联
		field.Int64("user_id").Immutable().Comment("用户ID（注册流程可能为0）"),

		// 会话关联（可选）
		field.Int64("session_id").Optional().Nillable().Comment("会话ID"),

		// 挑战类型：registration / authentication
		field.String("challenge_type").MaxLen(32).Immutable().Comment("挑战类型"),

		// 挑战值（base64url 编码）
		field.String("challenge").MaxLen(256).Immutable().Comment("挑战值"),

		// WebAuthN 会话数据（JSON 格式，包含 credentialCreationOptions 或 credentialRequestOptions）
		field.Text("session_data").Immutable().Comment("WebAuthN会话数据（JSON）"),

		// 用户验证要求
		field.String("user_verification").MaxLen(32).Default("preferred").Comment("用户验证要求"),

		// 认证器选择
		field.String("authenticator_selection").MaxLen(32).Optional().Nillable().Comment("认证器选择策略"),

		// 居住凭证要求
		field.Bool("resident_key").Default(false).Comment("是否要求居住凭证"),

		// 来源域名（防止跨站攻击）
		field.String("origin").MaxLen(256).Optional().Nillable().Comment("来源域名"),

		// 状态：pending / completed / expired / cancelled
		field.String("status").MaxLen(16).Default("pending").Comment("状态"),

		// 过期时间（通常为5-10分钟）
		field.Time("expires_at").Immutable().Comment("过期时间"),

		// 完成时间
		field.Time("completed_at").Optional().Nillable().Comment("完成时间"),

		// 创建时间
		field.Time("created_at").Immutable().Default(nil).Comment("创建时间"),
	}
}

func (WebauthnChallenge) Indexes() []ent.Index {
	return []ent.Index{
		// 挑战值索引（查询挑战）
		index.Fields("challenge").Unique(),
		// 用户 + 类型索引
		index.Fields("user_id", "challenge_type"),
		// 过期时间索引（清理过期数据）
		index.Fields("expires_at"),
	}
}
