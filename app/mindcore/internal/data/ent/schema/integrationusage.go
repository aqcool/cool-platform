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

// IntegrationUsage records one real upstream capability invocation attempt.
type IntegrationUsage struct {
	ent.Schema
}

func (IntegrationUsage) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "integration_usage"},
		schema.Comment("集成能力调用用量"),
	}
}

func (IntegrationUsage) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TimeMixin{}, mixin.TenantMixin{}}
}

func (IntegrationUsage) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("用量记录ID"),
		field.Int64("integration_id").Comment("集成ID"),
		field.Int64("capability_id").Comment("能力ID"),
		field.String("source_type").Default("api").MaxLen(32).Comment("调用来源"),
		field.Int64("source_id").Default(0).Comment("来源资源ID"),
		field.Int64("user_id").Default(0).Comment("调用用户ID"),
		field.String("operation_key").Default("").Optional().MaxLen(512).Comment("所属图任务中的逻辑调用键"),
		field.String("request_id").NotEmpty().MaxLen(128).Comment("逻辑请求ID"),
		field.Int("attempt").Default(1).Comment("上游尝试次数"),
		field.String("provider_request_id").Default("").Optional().MaxLen(255).Comment("供应商请求ID"),
		field.String("trace_id").Default("").Optional().MaxLen(64).Comment("Trace ID"),
		field.String("span_id").Default("").Optional().MaxLen(32).Comment("Span ID"),
		field.Enum("status").Values("accepted", "succeeded", "failed").Default("succeeded").Comment("调用状态"),
		field.Enum("usage_source").Values("provider", "estimated", "unavailable").Default("unavailable").Comment("用量来源"),
		field.Int64("duration_ms").Default(0).Comment("调用耗时毫秒"),
		field.Int64("input_tokens").Default(0).Comment("输入Token"),
		field.Int64("output_tokens").Default(0).Comment("输出Token"),
		field.Int64("cached_input_tokens").Default(0).Comment("缓存输入Token"),
		field.Int64("reasoning_tokens").Default(0).Comment("推理Token"),
		field.Int64("total_tokens").Default(0).Comment("总Token"),
		field.Int64("image_count").Default(0).Comment("生成图片数"),
		field.Int64("video_count").Default(0).Comment("生成视频数"),
		field.Int64("audio_duration_ms").Default(0).Comment("音频时长毫秒"),
		field.Int64("character_count").Default(0).Comment("字符数"),
		field.Int64("document_page_count").Default(0).Comment("文档页数"),
		field.Int64("cost_micros").Default(0).Comment("费用，货币微单位"),
		field.String("currency").Default("").Optional().MaxLen(8).Comment("货币代码"),
		field.String("error_code").Default("").Optional().MaxLen(128).Comment("错误码"),
		field.JSON("metadata", map[string]any{}).Default(map[string]any{}).Comment("供应商特有用量元数据"),
	}
}

func (IntegrationUsage) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("integration", Integration.Type).Ref("usage").Field("integration_id").Required().Unique(),
		edge.From("capability", IntegrationCapability.Type).Ref("usage").Field("capability_id").Required().Unique(),
	}
}

func (IntegrationUsage) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "capability_id", "created_at"),
		index.Fields("tenant_id", "integration_id", "created_at"),
		index.Fields("tenant_id", "created_at"),
		index.Fields("tenant_id", "operation_key"),
		index.Fields("tenant_id", "request_id", "attempt").Unique(),
		index.Fields("trace_id"),
	}
}
