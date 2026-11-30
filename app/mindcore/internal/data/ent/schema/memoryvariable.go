package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// MemoryVariable holds the schema definition for the MemoryVariable entity.
type MemoryVariable struct {
	ent.Schema
}

// Annotations of the MemoryVariable.
func (MemoryVariable) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "variable_instance"},
	}
}

// Mixin of the MemoryVariable.
func (MemoryVariable) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the MemoryVariable.
func (MemoryVariable) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("变量实例ID"),
		field.Int32("biz_type").Comment("业务类型: 1=agent 2=app"),
		field.String("biz_id").Comment("业务ID (agent_id 或 app_id 的字符串形式)"),
		field.String("version").Default("").Comment("版本号，空表示草稿"),
		field.String("keyword").Comment("变量键名"),
		field.Int("var_type").Default(1).Comment("变量类型: 1=KV 2=list"),
		field.Text("content").Default("").Optional().Comment("变量内容"),
		field.Int64("channel_id").Default(0).Comment("渠道ID (coze=10000010)"),
		field.String("channel_uid").Default("").Optional().Comment("渠道用户ID"),
	}
}

// Indexes of the MemoryVariable.
func (MemoryVariable) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "biz_type", "biz_id"),
		index.Fields("biz_type", "biz_id", "version", "channel_uid", "channel_id", "keyword"),
	}
}
