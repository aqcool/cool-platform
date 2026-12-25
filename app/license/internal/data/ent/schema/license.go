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

// License 核心许可证台账表。
type License struct {
	ent.Schema
}

func (License) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "licenses"},
		schema.Comment("许可证台账表"),
	}
}

func (License) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

func (License) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable(),
		field.Int64("product_id").Comment("所属应用 ID"),
		field.Int64("plan_id").Optional().Nillable().Comment("来源套餐 ID(可空)"),
		field.Int64("owner_user_id").Optional().Nillable().Comment("归属 IAM 用户 ID"),
		field.Int64("issued_by_user_id").Optional().Nillable().Comment("签发操作人 IAM 用户 ID"),
		field.Text("license_key").NotEmpty().Unique().Comment("激活码/证书 Key"),
		field.String("kind").MaxLen(32).NotEmpty().Comment("trial | subscription | usage | perpetual"),
		field.String("name").MaxLen(128).Default("").Comment("备注/客户名称"),
		field.String("customer_email").MaxLen(128).Default("").Comment("客户联系邮箱(线下客户兜底)"),
		field.Int16("status").Default(1).Comment("1=有效 2=暂停 3=吊销"),
		field.Int32("max_machines").Default(1).Comment("设备数上限"),
		field.Int32("max_uses").Default(0).Comment("按件/次数配额(0=不限)"),
		field.JSON("features", []string{}).Default([]string{}).Comment("最终生效的功能权益列表"),
		field.String("fingerprint").MaxLen(255).Default("").Comment("离线绑定的硬件指纹(可空)"),
		field.String("cert_alg").MaxLen(32).Default("base64+ed25519").Comment("离线证书封装算法"),
		field.String("legacy_license_id").MaxLen(64).Optional().Nillable().Comment("原 Keygen License UUID"),
		field.Time("expires_at").Optional().Nillable().Comment("到期时间(NULL=永久)"),
		field.JSON("metadata", map[string]any{}).Default(map[string]any{}).Comment("自定义扩展字段"),
	}
}

func (License) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("product", Product.Type).
			Ref("licenses").
			Field("product_id").
			Unique().
			Required(),
		edge.From("plan", Plan.Type).
			Ref("licenses").
			Field("plan_id").
			Unique(),
		edge.To("machines", Machine.Type),
		edge.To("audit_logs", AuditLog.Type),
	}
}

func (License) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "product_id", "status"),
		index.Fields("owner_user_id", "created_at"),
		index.Fields("expires_at"),
		index.Fields("legacy_license_id"),
	}
}
