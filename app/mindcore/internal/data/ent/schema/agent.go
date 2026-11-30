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

// Agent holds the schema definition for the Agent entity.
type Agent struct {
	ent.Schema
}

// Annotations of the Agent.
func (Agent) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "agent"},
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
		field.Int64("folder_id").Optional().Nillable().Comment("所属文件夹ID"),
		field.Int64("app_id").Optional().Nillable().Comment("所属应用ID"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.String("name").Comment("Agent名称"),
		field.String("description").Default("").Optional().Comment("Agent描述"),
		field.Text("system_prompt").Default("").Optional().Comment("系统提示词"),
		field.String("model").Default("").Comment("模型名称"),
		field.Text("tools_config").Default("").Optional().Comment("工具配置(JSON)"),
		field.Text("plugin_config").Default("").Optional().Comment("插件配置(JSON)"),
		field.Text("database_config").Default("").Optional().Comment("数据库配置(JSON)"),
		field.Text("knowledge_config").Default("").Optional().Comment("知识库配置(JSON)"),
		field.Int64("workflow_id").Optional().Nillable().Comment("绑定工作流ID"),
		field.String("avatar_uri").Default("").Optional().Comment("头像URI"),
		field.Text("opening_message").Default("").Optional().Comment("开场白"),
		field.Text("suggested_questions_json").Default("").Optional().Comment("推荐问题(JSON数组)"),
		field.String("create_from").Default("scratch").Comment("创建来源: scratch|template|duplicate"),
		field.Int("status").Default(1).Comment("状态: 1草稿 2已发布 3已下线 4已删除"),
		field.Int32("published_version").Default(0).Comment("已发布的版本号"),
	}
}

// Indexes of the Agent.
func (Agent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "folder_id"),
		index.Fields("tenant_id", "app_id"),
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "creator_id"),
		index.Fields("workflow_id"),
	}
}

// Edges of the Agent.
func (Agent) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("versions", SingleAgentVersion.Type),
		edge.To("tool_drafts", AgentToolDraft.Type),
		edge.To("tool_versions", AgentToolVersion.Type),
		edge.To("databases", AgentToDatabase.Type),
		edge.To("shortcut_commands", ShortcutCommand.Type),
		edge.To("run_records", RunRecord.Type),
	}
}
