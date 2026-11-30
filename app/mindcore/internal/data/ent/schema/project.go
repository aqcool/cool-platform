package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// Folder holds the schema definition for the Folder entity.
type Folder struct {
	ent.Schema
}

// Annotations of the Folder.
func (Folder) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "project_folder"},
	}
}

// Mixin of the Folder.
func (Folder) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the Folder.
func (Folder) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("文件夹ID"),
		field.Int64("parent_id").Default(0).Comment("父级ID，0表示根目录"),
		field.String("name").Comment("文件夹名称"),
		field.Int("status").Default(1).Comment("状态: 1草稿 2已发布 3已下线 4已删除"),
		field.String("icon_uri").Default("").Optional(),
		field.String("description").Default("").Optional(),
	}
}

// Indexes of the Folder.
func (Folder) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "parent_id"),
		index.Fields("tenant_id", "status"),
	}
}