package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// TwoFactorConfig holds the schema definition for the TwoFactorConfig entity.
type TwoFactorConfig struct {
	ent.Schema
}

// Annotations of the TwoFactorConfig.
func (TwoFactorConfig) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "two_factor_config"},
		schema.Comment("双因素认证配置表"),
	}
}

// Fields of the TwoFactorConfig.
func (TwoFactorConfig) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("主键"),
		field.Int64("user_id").Unique().Comment("用户ID"),
		field.Enum("method").Values("totp", "sms", "email").Default("totp").Comment("2FA方法"),
		field.String("secret").Sensitive().Default("").Comment("TOTP密钥（加密存储）"),
		field.JSON("backup_codes", []string{}).Comment("备用码（加密存储）"),
		field.Bool("enabled").Default(false).Comment("是否启用"),
		field.Time("verified_at").Optional().Nillable().Comment("验证时间"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the TwoFactorConfig.
func (TwoFactorConfig) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id").Unique(),
	}
}
