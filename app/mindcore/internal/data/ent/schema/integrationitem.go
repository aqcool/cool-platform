package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// IntegrationItem holds the schema definition for an integration child item.
type IntegrationItem struct {
	ent.Schema
}

func (IntegrationItem) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "integration_item"},
	}
}

func (IntegrationItem) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

func (IntegrationItem) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("集成子项ID"),
		field.Int64("integration_id").Comment("所属集成实例ID"),
		field.String("item_key").Comment("子项唯一键"),
		field.String("name").Comment("展示名称"),
		field.String("description").Default("").Optional().Comment("描述"),
		field.Int("status").Default(1).Comment("状态: 0未配置 1启用 2禁用 3错误"),
		field.Bool("is_default").Default(false).Comment("是否默认子项"),
		field.Int("priority").Default(0).Comment("排序优先级"),
		field.JSON("data", map[string]any{}).Optional().Comment("子项扩展数据 JSON"),
	}
}

func (IntegrationItem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("integration", Integration.Type).
			Ref("items").
			Field("integration_id").
			Required().
			Unique().
			Comment("所属集成实例"),
	}
}

func (IntegrationItem) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "integration_id"),
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "integration_id", "status"),
		index.Fields("tenant_id", "integration_id", "item_key").Unique(),
	}
}
