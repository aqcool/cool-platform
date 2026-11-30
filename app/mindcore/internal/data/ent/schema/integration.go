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

// Integration holds the schema definition for the Integration entity.
type Integration struct {
	ent.Schema
}

func (Integration) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "integration"},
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
		field.Int64("id").Unique().Immutable().Comment("集成实例ID"),
		field.Enum("category").Values("internal", "external", "git").Comment("分类"),
		field.Enum("integration_type").Values(
			"model", "image_gen", "speech", "web_search",
			"content_processing", "feishu", "wechat", "wecom",
			"email", "figma", "github", "gitlab",
		).Comment("集成类型"),
		field.Enum("provider_type").Values(
			"openai", "anthropic", "google", "azure_openai",
			"deepseek", "zhipu", "moonshot", "minimax",
			"baidu_qianfan", "aliyun_dashscope", "ollama",
			"openai_compatible", "stability", "midjourney",
			"elevenlabs", "tavily", "bing_search", "google_search",
			"exa", "searxng", "feishu", "wechat", "wecom",
			"email_smtp", "figma", "github", "gitlab", "custom",
		).Comment("后端硬编码 Provider 类型"),
		field.String("provider_key").Default("").Optional().Comment("同一 ProviderType 下的自定义区分键"),

		// 展示信息
		field.String("name").Comment("集成名称"),
		field.String("description").Default("").Optional().Comment("集成描述"),

		// 配置（拆分）
		field.String("config").Default("").Optional().Comment("连接配置（非敏感，明文存储）"),
		field.String("secret").Default("").Optional().Comment("密钥配置（敏感，加密存储）"),

		// 状态: 0未配置 1已配置 2已禁用 3连接错误
		field.Int("status").Default(0).Comment("状态: 0未配置 1已配置 2已禁用 3连接错误"),
		field.Int("last_test_status").Default(0).Comment("最近连接测试状态: 0未测试 1成功 2失败"),
		field.String("last_test_message").Default("").Optional().Comment("最近连接测试结果消息"),
		field.Time("last_test_at").Optional().Nillable().Comment("最近连接测试时间"),
		field.String("last_error_code").Default("").Optional().Comment("最近错误码"),
		field.String("metadata").Default("").Optional().Comment("扩展元数据 JSON"),
	}
}

func (Integration) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("items", IntegrationItem.Type).Comment("集成子项"),
	}
}

func (Integration) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "category"),
		index.Fields("tenant_id", "integration_type"),
		index.Fields("tenant_id", "provider_type"),
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "integration_type", "status"),
		index.Fields("tenant_id", "integration_type", "provider_type"),
		index.Fields("tenant_id", "integration_type", "provider_type", "provider_key").Unique(),
	}
}
