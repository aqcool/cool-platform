package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OAuthProvider holds the schema definition for the OAuthProvider entity.
type OAuthProvider struct {
	ent.Schema
}

// Annotations of the OAuthProvider.
func (OAuthProvider) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "oauth_provider"},
		schema.Comment("OAuth提供商表"),
	}
}

// Fields of the OAuthProvider.
func (OAuthProvider) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("提供商ID"),
		field.Int64("tenant_id").Default(0).Comment("所属租户ID"),
		field.String("name").MaxLen(100).Comment("提供商名称(如: dingtalk, wecom, feishu)"),
		field.String("display_name").MaxLen(100).Comment("显示名称(如: 钉钉, 企业微信)"),
		field.String("provider_type").MaxLen(50).Comment("提供商类型(如: dingtalk, wecom, feishu, wechat, qq)"),
		field.String("client_id").MaxLen(255).Comment("客户端ID/AppID/CorpID"),
		field.String("client_secret").Sensitive().MaxLen(255).Comment("客户端密钥"),
		field.Text("extra_config").Optional().Comment("额外配置(JSON格式,如agent_id)"),
		field.Int("status").Default(1).Comment("状态: 1启用 2禁用"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the OAuthProvider.
func (OAuthProvider) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("tenant_id", "name").Unique(),
		index.Fields("provider_type"),
		index.Fields("status"),
	}
}
