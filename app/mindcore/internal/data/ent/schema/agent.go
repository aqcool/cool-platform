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

// Agent holds the schema definition for the Agent entity.
type Agent struct {
	ent.Schema
}

// Annotations of the Agent.
func (Agent) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "agent"},
		schema.Comment("Agent表"),
	}
}

// Mixin of the Agent.
func (Agent) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the Agent.
func (Agent) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("Agent ID"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.String("name").Comment("Agent名称"),
		field.String("description").Default("").Optional().Comment("Agent描述"),
		field.Text("system_prompt").Default("").Optional().Comment("系统提示词"),
		field.String("model").Default("").Comment("模型名称或 integration_capability 引用"),
		field.Text("model_config").Default("").Optional().Comment("模型配置(JSON)"),
		field.String("avatar_uri").Default("").Optional().Comment("头像URI"),
		field.Text("opening_message").Default("").Optional().Comment("开场白"),
		field.Text("suggested_questions_json").Default("").Optional().Comment("推荐问题(JSON数组)"),
		field.Text("bot_ext_info").Default("").Optional().Comment("Agent扩展配置(JSON)"),
		field.JSON("knowledge_config", []map[string]any{}).Default([]map[string]any{}).Comment("知识库绑定与召回配置"),
		field.Int("status").Default(1).Comment("状态: 1正常 2禁用 3删除"),
		field.Bool("published").Default(false).Comment("是否已发布到应用中心"),
		field.Time("published_at").Optional().Nillable().Comment("发布时间"),
		field.Bool("is_default").Default(false).Comment("是否为租户默认Agent"),
	}
}

// Indexes of the Agent.
func (Agent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "published", "status"),
		index.Fields("tenant_id", "creator_id"),
		index.Fields("tenant_id").
			Unique().
			StorageKey("agent_one_default_per_tenant").
			Annotations(entsql.IndexWhere("is_default = true AND deleted_at IS NULL")),
	}
}

// Edges of the Agent.
func (Agent) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("tool_bindings", AgentTool.Type),
		edge.To("database_bindings", AgentDatabase.Type),
		edge.To("workflow_bindings", AgentWorkflow.Type),
		edge.To("runs", AgentRun.Type),
	}
}
