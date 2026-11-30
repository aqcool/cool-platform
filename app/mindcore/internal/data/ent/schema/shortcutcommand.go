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

// ShortcutCommand holds the schema definition for the ShortcutCommand entity.
type ShortcutCommand struct {
	ent.Schema
}

// Annotations of the ShortcutCommand.
func (ShortcutCommand) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "shortcut_command"},
	}
}

// Mixin of the ShortcutCommand.
func (ShortcutCommand) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the ShortcutCommand.
func (ShortcutCommand) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("快捷指令ID"),
		field.Int64("object_id").Default(0).Comment("实体ID，此命令可用于该实体"),
		field.Int64("command_id").Default(0).Comment("命令ID"),
		field.String("command_name").Default("").Comment("指令名称"),
		field.String("shortcut_command").Default("").Comment("快捷指令"),
		field.String("description").Default("").Comment("描述"),
		field.Int("send_type").Default(0).Comment("发送类型: 0-query 1-panel"),
		field.Int("tool_type").Default(1).Comment("工具类型: 1-WorkFlow 2-Plugin"),
		field.Int64("work_flow_id").Default(0).Comment("工作流ID"),
		field.Int64("plugin_id").Default(0).Comment("插件ID"),
		field.String("plugin_tool_name").Default("").Comment("插件工具名称"),
		field.String("template_query").Default("").Optional().Comment("模板查询"),
		field.Text("components").Default("").Optional().Comment("面板参数(JSON)"),
		field.String("card_schema").Default("").Optional().Comment("卡片Schema"),
		field.Text("tool_info").Default("").Optional().Comment("工具信息，包含名称+变量列表(JSON)"),
		field.Int("status").Default(1).Comment("状态: 0无效 1有效"),
		field.Int64("creator_id").Default(0).Optional().Comment("创建者ID"),
		field.Int("is_online").Default(0).Comment("是否在线: 0草稿 1在线"),
		field.Int64("agent_id").Default(0).Comment("Agent ID，执行多指令时执行该指令的节点"),
		field.Text("shortcut_icon").Default("").Optional().Comment("快捷指令图标(JSON)"),
		field.Int64("plugin_tool_id").Default(0).Comment("工具ID"),
		field.Int("source").Default(0).Comment("插件来源: 0默认 1-coze-saas"),
		field.Text("trigger_keywords").Default("").Optional().Comment("触发关键词"),
		field.Text("command_json").Default("").Optional().Comment("指令定义(JSON)"),
	}
}

// Edges of the ShortcutCommand.
func (ShortcutCommand) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).
			Ref("shortcut_commands").
			Field("agent_id").
			Required().
			Unique(),
	}
}

// Indexes of the ShortcutCommand.
func (ShortcutCommand) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "agent_id"),
		index.Fields("object_id"),
		index.Fields("command_id"),
		index.Fields("work_flow_id"),
		index.Fields("plugin_id"),
		index.Fields("command_name"),
		index.Fields("status"),
		index.Fields("is_online"),
	}
}
