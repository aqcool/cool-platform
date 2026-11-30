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

// Integration holds the schema definition for the Integration entity.
type Integration struct {
	ent.Schema
}

func (Integration) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "integration"},
		schema.Comment("集成表"),
	}
}

func (Integration) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

func (Integration) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("集成连接ID"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.Int64("credential_id").Optional().Nillable().Comment("凭据ID"),
		field.String("template_key").NotEmpty().MaxLen(128).Comment("集成模板标识"),
		field.String("provider_key").NotEmpty().MaxLen(128).Comment("服务商标识"),
		field.Int("definition_version").Default(1).Comment("模板定义版本"),
		field.String("name").NotEmpty().MaxLen(128).Comment("集成名称"),
		field.String("description").Default("").Optional().Comment("集成描述"),
		field.String("endpoint").Default("").Optional().Comment("服务地址"),
		field.String("region").Default("").Optional().Comment("区域"),
		field.JSON("config", map[string]any{}).Default(map[string]any{}).Comment("受Schema约束的非敏感配置"),
		field.Enum("status").Values("draft", "active", "disabled", "error").Default("draft").Comment("集成状态"),
		field.Enum("health_status").Values("unknown", "healthy", "unhealthy").Default("unknown").Comment("连接健康状态"),
		field.Time("last_test_at").Optional().Nillable().Comment("最近连接测试时间"),
		field.String("last_error_code").Default("").Optional().Comment("最近错误码"),
		field.Text("last_error_message").Default("").Optional().Comment("最近错误信息"),
	}
}

func (Integration) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("credential", Credential.Type).Ref("integrations").Field("credential_id").Unique(),
		edge.To("capabilities", IntegrationCapability.Type).Comment("集成能力"),
		edge.To("usage", IntegrationUsage.Type).Comment("调用用量"),
	}
}

func (Integration) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "name").Unique().Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("tenant_id", "provider_key"),
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "health_status"),
		index.Fields("tenant_id", "credential_id"),
	}
}
