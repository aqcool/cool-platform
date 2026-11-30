package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/pkg/mixin"
)

type Skill struct{ ent.Schema }

func (Skill) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "skill"}, schema.Comment("Agent Skill 资源")}
}

func (Skill) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.TimeMixin{}, mixin.TenantMixin{}, mixin.SoftDeleteMixin{}}
}

func (Skill) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("Skill ID"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.String("name").Comment("Skill名称"),
		field.String("description").Default("").Optional().Comment("Skill描述"),
		field.Text("content").Comment("SKILL.md正文"),
		field.Text("docs_json").Default("[]").Optional().Comment("附加文档(JSON数组)"),
		field.Int32("status").Default(1).Comment("状态: 1正常 2禁用 3删除"),
	}
}

func (Skill) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "name").Unique(),
		index.Fields("tenant_id", "status"),
	}
}
