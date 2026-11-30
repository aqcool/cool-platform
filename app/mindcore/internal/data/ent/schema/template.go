package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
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
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the Template.
func (Template) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("模板ID"),
		field.Int64("agent_id").Default(0).Immutable().Comment("Agent ID"),
		field.Int64("heat").Default(0).Comment("热度"),
		field.Int64("product_entity_type").Default(0).Comment("产品实体类型"),
		field.Text("meta_info").Default("").Optional().Comment("元信息(JSON)"),
		field.Text("plugin_extra").Default("").Optional().Comment("插件扩展信息(JSON)"),
		field.Text("agent_extra").Default("").Optional().Comment("Agent扩展信息(JSON)"),
		field.Text("workflow_extra").Default("").Optional().Comment("工作流扩展信息(JSON)"),
		field.Text("project_extra").Default("").Optional().Comment("项目扩展信息(JSON)"),
		field.String("name").Default("").Comment("模板名称"),
		field.String("description").Default("").Optional().Comment("模板描述"),
		field.String("category").Default("").Optional().Comment("分类"),
		field.Text("template_json").Default("").Optional().Comment("模板定义(JSON)"),
		field.String("preview_uri").Default("").Optional().Comment("预览URI"),
		field.Int("status").Default(1).Comment("状态: 1草稿 2已发布 3已下线"),
		field.Int64("owner_id").Default(0).Comment("所有者ID"),
	}
}

// Indexes of the Template.
func (Template) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "agent_id"),
		index.Fields("tenant_id", "owner_id"),
		index.Fields("product_entity_type"),
		index.Fields("category"),
		index.Fields("status"),
	}
}
