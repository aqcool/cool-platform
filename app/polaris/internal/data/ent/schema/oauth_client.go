package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OAuthClient holds the schema definition for the OAuthClient entity.
type OAuthClient struct {
	ent.Schema
}

// Annotations of the OAuthClient.
func (OAuthClient) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "oauth_client"},
		schema.Comment("OAuth客户端表"),
	}
}

// Fields of the OAuthClient.
func (OAuthClient) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("客户端ID"),
		field.Int64("tenant_id").Optional().Nillable().Comment("所属租户ID（平台内置应用为 NULL）"),
		field.Bool("is_builtin").Default(false).Comment("是否平台内置第一方应用"),
		field.String("client_id").Unique().MaxLen(100).Comment("客户端标识"),
		field.String("client_secret").Sensitive().MaxLen(255).Comment("客户端密钥"),
		field.String("name").MaxLen(100).Comment("应用名称"),
		field.Strings("redirect_uris").Optional().Comment("回调地址白名单"),
		field.Strings("grant_types").Optional().Comment("授权类型列表"),
		field.Strings("scopes").Optional().Comment("允许的权限范围"),
		field.Bool("is_confidential").Default(true).Comment("是否机密客户端"),
		field.Bool("is_third_party").Default(false).Comment("是否第三方应用"),
		field.Int("token_lifetime").Default(43200).Comment("Token有效期(秒)"),
		field.Int("refresh_token_lifetime").Default(604800).Comment("Refresh Token有效期(秒)"),
		// 新增字段：PKCE 支持
		field.Bool("require_pkce").Default(false).Comment("是否强制 PKCE"),
		// 新增字段：CORS 配置
		field.Strings("cors_origins").Optional().Comment("允许的 CORS 来源"),
		// 新增字段：令牌配置
		field.Int("id_token_lifetime").Default(3600).Comment("ID Token 有效期(秒)"),
		// 新增字段：安全配置
		field.Bool("require_mfa").Default(false).Comment("是否要求 MFA"),
		field.Strings("allowed_audiences").Optional().Comment("允许的受众列表"),
		field.Strings("post_logout_redirect_uris").Optional().Comment("登出后回调地址白名单"),
		field.String("backchannel_logout_uri").Default("").Optional().MaxLen(512).Comment("OIDC Back-Channel Logout 接收地址"),
		field.Bool("backchannel_logout_session_required").Default(false).Comment("Back-Channel Logout 令牌是否必须包含 sid"),
		field.Text("custom_data").Optional().Comment("应用自定义扩展数据(JSON)"),
		field.Text("access_policy").Optional().Comment("应用级访问授权策略(JSON)"),
		field.Text("claims_mapping").Optional().Comment("自定义 OIDC Claims 映射规则(JSON)"),
		field.Text("login_override").Optional().Comment("应用级登录方式与品牌主题覆写(JSON)"),
		field.Bool("require_dpop").Default(false).Comment("是否强制 DPoP 持有者证明（RFC 9449）"),
		field.Bool("require_par").Default(false).Comment("是否强制 PAR 推送授权请求（RFC 9126）"),
		field.Bool("allow_token_exchange").Default(false).Comment("是否允许 OAuth2 Token Exchange（RFC 8693）"),
		field.Strings("allowed_exchange_targets").Optional().Comment("允许 Token Exchange 的目标受众/客户端白名单"),
		field.String("description").Default("").Optional().MaxLen(500).Comment("应用描述"),
		field.String("logo_url").Default("").Optional().MaxLen(255).Comment("应用Logo"),
		field.String("homepage_url").Default("").Optional().MaxLen(255).Comment("应用主页"),
		field.Int("status").Default(1).Comment("状态: 1启用 2禁用"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the OAuthClient.
func (OAuthClient) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("client_id").Unique(),
		index.Fields("status"),
	}
}
