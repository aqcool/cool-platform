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

// Credential stores encrypted authentication material used by integrations.
type Credential struct {
	ent.Schema
}

func (Credential) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "credential"},
		schema.Comment("集成凭据"),
	}
}

func (Credential) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TimeMixin{}, mixin.TenantMixin{}, mixin.SoftDeleteMixin{}}
}

func (Credential) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("凭据ID"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.String("name").NotEmpty().MaxLen(128).Comment("凭据名称"),
		field.String("credential_type").NotEmpty().MaxLen(64).Comment("凭据类型"),
		field.String("schema_key").NotEmpty().MaxLen(128).Comment("凭据Schema标识"),
		field.Int("schema_version").Default(1).Comment("凭据Schema版本"),
		field.Text("encrypted_payload").Sensitive().Comment("AES-GCM加密后的凭据"),
		field.String("display_hint").Default("").Optional().Comment("脱敏展示提示"),
		field.Enum("status").Values("unverified", "valid", "invalid", "expired", "disabled").Default("unverified").Comment("凭据状态"),
		field.Time("expires_at").Optional().Nillable().Comment("过期时间"),
		field.Time("last_validated_at").Optional().Nillable().Comment("最近验证时间"),
		field.Int("encryption_key_version").Default(1).Comment("加密密钥版本"),
	}
}

func (Credential) Edges() []ent.Edge {
	return []ent.Edge{edge.To("integrations", Integration.Type)}
}

func (Credential) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "name").Unique().Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("tenant_id", "status"),
	}
}
