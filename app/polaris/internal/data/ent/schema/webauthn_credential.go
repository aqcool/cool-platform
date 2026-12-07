package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// WebauthnCredential WebAuthN 凭证存储
// 存储用户的 Passkey/FIDO2 凭证信息
type WebauthnCredential struct {
	ent.Schema
}

func (WebauthnCredential) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "webauthn_credentials"},
		schema.Comment("WebAuthn凭证表"),
	}
}

func (WebauthnCredential) Fields() []ent.Field {
	return []ent.Field{
		// 主键
		field.Int64("id").Unique().Immutable().Comment("凭证ID"),

		// 租户关联
		field.Int64("tenant_id").Default(0).Comment("租户ID"),

		// 用户关联
		field.Int64("user_id").Immutable().Comment("用户ID"),

		// 凭证标识（WebAuthN Credential ID，base64url 编码）
		field.String("credential_id").MaxLen(255).Unique().Immutable().Comment("WebAuthN凭证ID"),

		// 公钥（COSE 格式，base64url 编码）
		field.Text("public_key").Immutable().Comment("COSE格式公钥"),

		// 签名计数（用于检测克隆攻击）
		field.Int64("sign_count").Default(0).Comment("签名计数"),

		// AAGUID（认证器 GUID，标识认证器类型）
		field.String("aaguid").MaxLen(64).Default("").Comment("认证器GUID"),

		// 认证证明类型（none / basic / self / attca）
		field.String("attestation_type").MaxLen(32).Default("none").Comment("认证证明类型"),

		// 凭证类型
		field.String("credential_type").MaxLen(32).Default("public-key").Comment("凭证类型"),

		// 传输方式提示（internal, usb, nfc, ble 等）
		field.JSON("transports", []string{}).Optional().Comment("传输方式"),

		// 用户展示名称（用户给凭证起的名称）
		field.String("display_name").MaxLen(128).Optional().Nillable().Comment("展示名称"),

		// 认证器标志位
		field.Int32("flags").Default(0).Comment("认证器标志位 (UP/UV/BE/BS 等)"),

		// 凭证状态
		field.Int32("status").Default(1).Comment("状态: 1=启用, 0=禁用"),

		// 最后使用时间
		field.Time("last_used_at").Optional().Nillable().Comment("最后使用时间"),

		// 创建时间
		field.Time("created_at").Immutable().Default(nil).Comment("创建时间"),

		// 更新时间
		field.Time("updated_at").Default(nil).UpdateDefault(nil).Comment("更新时间"),
	}
}

func (WebauthnCredential) Indexes() []ent.Index {
	return []ent.Index{
		// 用户 + 凭证ID 组合索引
		index.Fields("user_id", "credential_id").Unique(),
		// 租户 + 用户索引
		index.Fields("tenant_id", "user_id"),
		// 用户索引（查询用户所有凭证）
		index.Fields("user_id"),
	}
}
