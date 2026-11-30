package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"

	"github.com/aqcool/cool-platform/pkg/mixin"
)

// Plugin holds the schema definition for the Plugin entity.
type Plugin struct {
	ent.Schema
}

const TableNamePlugin = "plugin"

// Annotations of the Plugin.
func (Plugin) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "plugin"},
		schema.Comment("插件表"),
	}
}

// Fields of the Plugin.
func (Plugin) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("插件ID"),
		field.Int64("developer_id").Comment("开发者ID"),
		field.String("name").MaxLen(255).Comment("插件名称"),
		field.String("description").Optional().Comment("插件描述"),
		field.String("icon_uri").Optional().Comment("图标URI"),
		field.String("icon_url").Optional().Comment("图标URL"),
		field.String("server_url").Optional().Comment("服务器URL"),
		field.Int32("plugin_type").Default(1).Comment("插件类型: 1=OpenAPI 2=HTTP 3=Internal"),
		field.Int32("status").Default(1).Comment("状态: 1正常 2禁用 3删除"),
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
		field.JSON("common_params", map[string]any{}).Optional().Comment("公共参数"),
	}
}

// Edges of the Plugin.
func (Plugin) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("tools", Tool.Type),
	}
}

func (Plugin) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TenantMixin{},
		mixin.TimeMixin{},
		mixin.SoftDeleteMixin{},
	}
}
