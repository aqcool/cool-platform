package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/aqcool/cool-platform/pkg/mixin"
)

type Artifact struct{ ent.Schema }

func (Artifact) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "artifact"}, schema.Comment("运行制品索引，文件事实由 trpc Artifact service 管理")}
}
func (Artifact) Mixin() []ent.Mixin { return []ent.Mixin{mixin.TimeMixin{}, mixin.TenantMixin{}} }
func (Artifact) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable(),
		field.Int64("user_id"),
		field.String("app_name").Comment("trpc 存储应用作用域"),
		field.String("session_id").Comment("原始运行 session，用于返回来源对话"),
		field.String("scope").Comment("session:<id> 或 user，匹配 trpc 存储作用域"),
		field.String("name").MaxLen(512),
		field.Int("version"),
		field.String("mime_type").Default("application/octet-stream"),
		field.Int64("size_bytes"),
		field.Int64("agent_id").Default(0),
		field.Int64("run_id").Default(0),
		field.Enum("storage_status").Values("available", "missing", "deleted").Default("available"),
	}
}
func (Artifact) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "user_id", "app_name", "scope", "name", "version").Unique(),
		index.Fields("tenant_id", "user_id", "created_at"),
	}
}
