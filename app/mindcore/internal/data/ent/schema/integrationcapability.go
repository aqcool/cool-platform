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

// IntegrationCapability is a callable model, processor, or generation service.
type IntegrationCapability struct {
	ent.Schema
}

func (IntegrationCapability) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "integration_capability"},
		schema.Comment("集成能力"),
	}
}

func (IntegrationCapability) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TimeMixin{}, mixin.TenantMixin{}, mixin.SoftDeleteMixin{}}
}

func (IntegrationCapability) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("能力ID"),
		field.Int64("integration_id").Comment("所属集成ID"),
		field.Enum("category").Values("model", "processor", "generation").Comment("能力分类"),
		field.String("capability_type").NotEmpty().MaxLen(64).Comment("能力类型"),
		field.String("adapter_key").NotEmpty().MaxLen(128).Default("openai_compatible").Comment("服务调用适配器标识"),
		field.String("external_id").NotEmpty().MaxLen(255).Comment("上游模型或服务标识"),
		field.String("name").NotEmpty().MaxLen(255).Comment("能力名称"),
		field.String("description").Default("").Optional().Comment("能力描述"),
		field.Enum("execution_mode").Values("sync", "async", "streaming").Default("sync").Comment("执行方式"),
		field.Enum("status").Values("active", "disabled", "error").Default("active").Comment("能力状态"),
		field.Bool("is_default").Default(false).Comment("是否为同类型默认能力"),
		field.Int("priority").Default(0).Comment("排序优先级"),
		field.Int64("context_window").Optional().Nillable().Comment("上下文长度"),
		field.Int64("max_output_tokens").Optional().Nillable().Comment("最大输出Token"),
		field.Int64("dimensions").Optional().Nillable().Comment("向量维度"),
		field.JSON("features", []string{}).Default([]string{}).Comment("能力特性"),
		field.JSON("input_modalities", []string{}).Default([]string{}).Comment("输入模态"),
		field.JSON("output_modalities", []string{}).Default([]string{}).Comment("输出模态"),
		field.JSON("supported_formats", []string{}).Default([]string{}).Comment("支持格式"),
		field.JSON("billing_rates", []map[string]any{}).Default([]map[string]any{}).Comment("计费声明快照"),
		field.Bool("metadata_available").Default(false).Comment("是否存在可信元数据"),
	}
}

func (IntegrationCapability) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("integration", Integration.Type).Ref("capabilities").Field("integration_id").Required().Unique(),
		edge.To("usage", IntegrationUsage.Type),
	}
}

func (IntegrationCapability) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "integration_id"),
		index.Fields("tenant_id", "category", "capability_type", "status"),
		index.Fields("tenant_id", "integration_id", "category", "capability_type", "external_id").Unique().Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("tenant_id", "integration_id", "capability_type").Unique().Annotations(entsql.IndexWhere("is_default = true AND deleted_at IS NULL")),
	}
}
