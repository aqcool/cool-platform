package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/message/internal/data/ent/schema/mixin"
)

// VerificationCode holds the schema definition for the VerificationCode entity.
type VerificationCode struct {
	ent.Schema
}

// Annotations of the VerificationCode.
func (VerificationCode) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "verification_code"},
	}
}

// Mixin of the VerificationCode.
func (VerificationCode) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TenantMixin{},
	}
}

// Fields of the VerificationCode.
func (VerificationCode) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable().
			Comment("验证码ID"),
		field.Int("channel").
			Default(2).
			Comment("渠道: 1邮件 2短信"),
		field.String("target").
			MaxLen(100).
			Comment("目标(邮箱/手机号)"),
		field.String("code").
			MaxLen(10).
			Sensitive().
			Comment("验证码"),
		field.String("purpose").
			MaxLen(50).
			Comment("用途: register/login/reset_password等"),
		field.Bool("used").
			Default(false).
			Comment("是否已使用"),
		field.Time("expires_at").
			Comment("过期时间"),
		field.Time("created_at").
			Immutable().
			Comment("创建时间"),
	}
}

// Indexes of the VerificationCode.
func (VerificationCode) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "target", "purpose"),
		index.Fields("expires_at"),
	}
}
