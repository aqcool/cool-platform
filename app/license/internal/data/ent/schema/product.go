package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/aqcool/cool-platform/pkg/mixin"
)

// Product 应用/产品表，密钥对挂在应用上。
type Product struct {
	ent.Schema
}

func (Product) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "products"},
		schema.Comment("授权应用/产品表"),
	}
}

func (Product) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

func (Product) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable(),
		field.String("name").MaxLen(128).NotEmpty().Comment("应用名称"),
		field.String("slug").MaxLen(64).NotEmpty().Comment("应用标识(租户内唯一)"),
		field.Text("icon").Default("").Comment("应用图标 URL / Data URI"),
		field.String("signing_alg").MaxLen(32).Default("ed25519").Comment("签名算法"),
		field.Text("public_key").NotEmpty().Comment("公钥(Hex/PEM)"),
		field.Bytes("private_key_enc").Sensitive().Comment("私钥密文(MASTER_KEY AES-256-GCM 加密)"),
		field.String("legacy_account_id").MaxLen(64).Optional().Nillable().Comment("原 Keygen Account UUID"),
		field.String("legacy_product_id").MaxLen(64).Optional().Nillable().Comment("原 Keygen Product UUID"),
		field.Int16("status").Default(1).Comment("1=启用 2=停用"),
	}
}

func (Product) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("plans", Plan.Type),
		edge.To("licenses", License.Type),
		edge.To("releases", Release.Type),
	}
}

func (Product) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "slug").Unique(),
	}
}
