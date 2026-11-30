package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// Plugin holds the schema definition for the Plugin entity.
type Plugin struct {
	ent.Schema
}

const TableNamePlugin = "plugin"

// Fields of the Plugin.
func (Plugin) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("插件ID"),
		field.Int64("developer_id").Comment("开发者ID"),
		field.Int64("app_id").Optional().Nillable().Comment("应用ID"),
		field.String("name").MaxLen(255).Comment("插件名称"),
		field.String("description").Optional().Comment("插件描述"),
		field.String("icon_uri").Optional().Comment("图标URI"),
		field.String("icon_url").Optional().Comment("图标URL"),
		field.String("server_url").Optional().Comment("服务器URL"),
		// 类型与状态
		field.Int32("plugin_type").Default(1).Comment("插件类型: 1-PLUGIN, 2-APP, 3-FUNC, 4-WORKFLOW, 5-IMAGEFLOW, 6-LOCAL"),
		field.Int32("status").Default(0).Comment("状态: 0-Draft, 1-Submitted, 2-Reviewing, 3-Prepared, 4-Published, 5-Offline, 6-Banned"),
		// 版本信息
		field.String("version").Optional().Comment("版本"),
		field.String("version_ts").Optional().Comment("版本时间戳(毫秒)"),
		field.String("version_name").Optional().Comment("版本名称"),
		field.String("version_desc").Optional().Comment("版本描述"),
		// 授权信息
		field.Int32("auth_type").Default(0).Comment("授权类型: 0-None, 1-Service, 3-OAuth"),
		field.Int32("auth_sub_type").Default(0).Comment("授权子类型: 0-ApiKey, 4-OAuthAuthorizationCode"),
		field.Int32("auth_location").Default(1).Comment("授权参数位置: 1-Header, 2-Query"),
		field.String("auth_key").Optional().Comment("授权参数Key"),
		field.String("auth_token").Optional().Comment("授权Token"),
		field.String("oauth_info").Optional().Comment("OAuth信息JSON"),
		field.String("auth_config_json").Optional().Comment("认证配置JSON"),
		// 文档
		field.JSON("manifest", map[string]any{}).Optional().Comment("插件清单(Manifest)"),
		field.JSON("openapi_doc", map[string]any{}).Optional().Comment("OpenAPI文档"),
		// 创建信息
		field.Int32("creation_method").Default(0).Comment("创建方式: 0-COZE, 1-IDE"),
		field.Bool("is_official").Default(false).Comment("是否官方插件"),
		field.String("project_id").Optional().Comment("项目ID"),
		// 产品状态
		field.Int32("product_status").Default(0).Comment("产品状态: 0-NeverListed, 1-Listed, 2-Unlisted, 3-Banned"),
		// 公共参数
		field.JSON("common_params", map[string]any{}).Optional().Comment("公共参数"),
	}
}

// Edges of the Plugin.
func (Plugin) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("drafts", PluginDraft.Type),
		edge.To("versions", PluginVersion.Type),
	}
}

func (Plugin) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TenantMixin{},
		mixin.TimeMixin{},
		mixin.SoftDeleteMixin{},
	}
}
