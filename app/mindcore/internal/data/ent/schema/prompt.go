package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// Prompt holds the schema definition for the Prompt entity.
type Prompt struct {
	ent.Schema
}

// Annotations of the Prompt.
func (Prompt) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "prompts"},
	}
}

// Fields of the Prompt.
func (Prompt) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("提示词ID"),
		field.String("name").MaxLen(255).Comment("提示词名称"),
		field.String("description").Default("").Comment("描述"),
		field.Text("prompt_text").Comment("提示词内容"),
		field.Int64("owner_id").Optional().Comment("所有者 ID"),
		field.Int("status").Default(1).Comment("状态: 1正常 2已禁用 3已删除"),
		field.Int("creator_id").Comment("创建人"),
	}
}

// Mixin of the Prompt.
func (Prompt) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TenantMixin{},
		mixin.TimeMixin{},
	}
}
