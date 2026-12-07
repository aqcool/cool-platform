package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Apikey holds the schema definition for the Apikey entity.
type Apikey struct {
	ent.Schema
}

// Annotations of the Apikey.
func (Apikey) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "apikey"},
		schema.Comment("API密钥表"),
	}
}

// Fields of the Apikey.
func (Apikey) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("API密钥ID"),
		field.Int64("tenant_id").Comment("租户ID"),
		field.String("name").Comment("API密钥名称"),
		field.String("key").Unique().Comment("API Key（ak_xxx格式）"),
		field.String("secret").Comment("Secret哈希（bcrypt）"),
		field.JSON("scopes", []string{}).Optional().Comment("权限范围列表"),
		field.Int("rate_limit").Default(100).Comment("速率限制（次/分钟）"),
		field.JSON("allowed_ips", []string{}).Optional().Comment("IP白名单"),
		field.JSON("allowed_origins", []string{}).Optional().Comment("来源白名单"),
		field.Time("last_used_at").Optional().Nillable().Comment("最后使用时间"),
		field.Time("expires_at").Optional().Nillable().Comment("过期时间"),
		field.Int("status").Default(1).Comment("状态：1启用 2禁用"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
		field.Time("deleted_at").Optional().Nillable().Comment("删除时间"),
	}
}

// Indexes of the Apikey.
func (Apikey) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("key").Unique(),
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "expires_at"),
	}
}
