package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Certificate 证书管理表 (参考 Zitadel)
// 支持密钥轮换、多密钥并存、生命周期管理
type Certificate struct {
	ent.Schema
}

func (Certificate) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "certificates"},
		schema.Comment("证书表"),
	}
}

func (Certificate) Fields() []ent.Field {
	return []ent.Field{
		// 主键
		field.Int64("id").Unique().Immutable().Comment("证书ID"),

		// 租户关联
		field.Int64("tenant_id").Default(0).Immutable().Comment("租户ID，0=全局证书"),

		// 证书类型
		field.String("type").MaxLen(32).Immutable().Comment("证书用途: jwt/oidc/oauth"),

		// 算法
		field.String("algorithm").MaxLen(32).Immutable().Comment("算法: RS256/RS384/RS512/ES256/ES384/ES512"),

		// 密钥ID (kid)
		field.String("key_id").MaxLen(64).Unique().Immutable().Comment("密钥标识符(kid)"),

		// 私钥 (PEM格式)
		field.Text("private_key").Immutable().Comment("私钥(PEM格式)"),

		// 公钥 (PEM格式)
		field.Text("public_key").Immutable().Comment("公钥(PEM格式)"),

		// 序列号 (用于轮换排序)
		field.Int32("sequence").Default(0).Immutable().Comment("序列号，用于轮换排序"),

		// 创建时间
		field.Time("created_at").Immutable().Comment("创建时间"),

		// 过期时间 (用于自动轮换)
		field.Time("expires_at").Optional().Nillable().Immutable().Comment("过期时间"),

		// 撤销时间 (标记证书不再使用)
		field.Time("revoked_at").Optional().Nillable().Comment("撤销时间"),

		// 状态: 1=活跃, 0=已撤销
		field.Int32("status").Default(1).Comment("状态: 1=活跃, 0=已撤销"),

		// 是否为当前活跃证书
		field.Bool("is_active").Default(true).Comment("是否为当前活跃证书"),

		// 更新时间
		field.Time("updated_at").Comment("更新时间"),
	}
}

func (Certificate) Indexes() []ent.Index {
	return []ent.Index{
		// 租户+类型索引
		index.Fields("tenant_id", "type"),
		// 类型+活跃状态索引
		index.Fields("type", "is_active"),
		// Key ID 索引
		index.Fields("key_id"),
		// 序列号索引
		index.Fields("type", "sequence"),
		// 过期时间索引
		index.Fields("expires_at"),
	}
}
