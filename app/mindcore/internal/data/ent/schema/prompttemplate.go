package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/pkg/mixin"
)

type PromptTemplate struct{ ent.Schema }

func (PromptTemplate) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "prompt_template"}, schema.Comment("提示词模板资源")}
}

func (PromptTemplate) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TimeMixin{}, mixin.TenantMixin{}, mixin.SoftDeleteMixin{}}
}

func (PromptTemplate) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("提示词模板ID"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.String("name").Comment("模板名称"),
		field.Text("content").Comment("模板内容"),
		field.Int32("status").Default(1).Comment("状态: 1正常 2禁用 3删除"),
	}
}

func (PromptTemplate) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "name").Unique(),
		index.Fields("tenant_id", "status"),
	}
}
