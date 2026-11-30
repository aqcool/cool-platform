package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// PluginOAuthAuth holds the schema definition for the PluginOAuthAuth entity.
type PluginOAuthAuth struct {
	ent.Schema
}

// Annotations of the PluginOAuthAuth.
func (PluginOAuthAuth) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "plugin_oauth_auth"},
	}
}

// Mixin of the PluginOAuthAuth.
func (PluginOAuthAuth) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the PluginOAuthAuth.
func (PluginOAuthAuth) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("认证ID"),
		field.String("user_id").Comment("用户ID"),
		field.Int64("plugin_id").Comment("插件ID"),
		field.Bool("is_draft").Default(false).Comment("是否为草稿插件"),
		field.JSON("oauth_config", map[string]any{}).Optional().Comment("OAuth配置"),
		field.String("access_token").Comment("访问令牌"),
		field.String("refresh_token").Comment("刷新令牌"),
		field.Int64("token_expired_at").Optional().Comment("令牌过期时间(毫秒)"),
		field.Int64("next_token_refresh_at").Optional().Comment("下次刷新令牌时间(毫秒)"),
		field.Int64("last_active_at").Optional().Comment("最后活跃时间(毫秒)"),
	}
}

// Indexes of the PluginOAuthAuth.
func (PluginOAuthAuth) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "plugin_id"),
		index.Fields("plugin_id", "user_id"),
	}
}
