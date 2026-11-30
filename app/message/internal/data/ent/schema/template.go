package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/message/internal/data/ent/schema/mixin"
)

// Template holds the schema definition for the Template entity.
type Template struct {
	ent.Schema
}

// Annotations of the Template.
func (Template) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "template"},
	}
}

// Mixin of the Template.
func (Template) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the Template.
func (Template) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable().
			Comment("模板ID"),
		field.String("code").
			MaxLen(50).
			Comment("模板编码"),
		field.String("name").
			MaxLen(100).
			Comment("模板名称"),
		field.Int("channel").
			Default(1).
			Comment("渠道: 1站内信 2邮件 3短信"),
		field.String("subject").
			Optional().
			Nillable().
			MaxLen(200).
			Comment("主题(邮件使用)"),
		field.String("content").
			MaxLen(5000).
			Comment("模板内容"),
		field.String("variables").
			Optional().
			Nillable().
			MaxLen(1000).
			Comment("变量定义(JSON)"),
		field.String("description").
			Optional().
			Nillable().
			MaxLen(500).
			Comment("模板描述"),
		field.Bool("is_builtin").
			Default(false).
			Comment("是否内置"),
		field.Int("status").
			Default(1).
			Comment("状态: 1启用 2禁用"),
	}
}

// Indexes of the Template.
func (Template) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "code").Unique(),
		index.Fields("channel"),
	}
}
