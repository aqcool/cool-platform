package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// Tool holds the schema definition for the Tool entity.
type Tool struct {
	ent.Schema
}

// Fields of the Tool.
func (Tool) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("工具ID"),
		field.Int64("plugin_id").Comment("所属插件 ID"),
		field.String("name").MaxLen(255).Comment("工具名称"),
		field.String("description").Optional().Comment("工具描述"),
		field.String("version").Optional().Comment("工具版本, e.g. v1.0.0"),
		// HTTP 信息
		field.String("sub_url").Optional().Comment("HTTP子URL路径"),
		field.Int32("method").Default(1).Comment("HTTP方法: 1-GET, 2-POST, 3-PUT, 4-DELETE, 5-PATCH"),
		// 参数
		field.JSON("request_params", map[string]any{}).Optional().Comment("请求参数"),
		field.JSON("response_params", map[string]any{}).Optional().Comment("响应参数"),
		field.JSON("operation", map[string]any{}).Optional().Comment("OpenAPI Operation Schema"),
		field.Text("api_schema_json").Optional().Default("{}").Comment("OpenAPI Schema 定义"),
		// 状态
		field.Int32("online_status").Default(0).Comment("上线状态: 0-Offline, 1-Online"),
		field.Int32("debug_status").Default(0).Comment("调试状态: 0-DebugWaiting, 1-DebugPassed"),
		field.Int32("activated_status").Default(0).Comment("激活状态: 0-已激活, 1-已停用"),
		field.Int32("status").Default(1).Comment("状态: 1正常 2已停用 3已删除"),
		// 调试
		field.JSON("debug_example", map[string]any{}).Optional().Comment("调试示例"),
		// 扩展
		field.Int32("auth_mode").Default(0).Comment("授权模式: 0-Required, 1-Supported, 2-Disable"),
		field.Int32("run_mode").Default(0).Comment("运行模式: 0-DefaultToSync, 1-Sync, 2-Async, 3-Streaming"),
		field.String("function_name").Optional().Comment("函数名"),
	}
}

// Edges of the Tool.
func (Tool) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("drafts", ToolDraft.Type),
		edge.To("versions", ToolVersion.Type),
		edge.To("agent_drafts", AgentToolDraft.Type),
		edge.To("agent_versions", AgentToolVersion.Type),
	}
}

func (Tool) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TenantMixin{},
		mixin.TimeMixin{},
		mixin.SoftDeleteMixin{},
	}
}
