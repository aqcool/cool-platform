package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Menu holds the schema definition for the Menu entity.
type Menu struct {
	ent.Schema
}

// Annotations of the Menu.
func (Menu) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "menu"},
	}
}

// Fields of the Menu.
func (Menu) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("菜单ID"),
		field.Int64("tenant_id").Default(0).Comment("租户ID"),
		field.Int64("pid").Default(0).Comment("父菜单ID"),
		field.String("title").Comment("菜单名称"),
		field.String("name").Comment("名称编码"),
		field.String("path").Default("").Comment("路由地址"),
		field.String("icon").Default("").Comment("菜单图标"),
		field.Int("type").Default(1).Comment("菜单类型（1目录 2菜单）"),
		field.String("redirect").Default("").Comment("重定向地址"),
		field.String("component").Default("").Comment("组件路径"),
		field.Int("always_show").Default(0).Comment("总是显示父级菜单"),
		field.Int("is_root").Default(0).Comment("是否跟路由"),
		field.Int("is_frame").Default(0).Comment("是否内嵌"),
		field.String("frame_src").Default("").Comment("内联外部地址"),
		field.Int("keep_alive").Default(0).Comment("缓存该路由"),
		field.Int("hidden").Default(0).Comment("是否隐藏"),
		field.Int("affix").Default(0).Comment("是否固定"),
		field.Int("sort").Default(0).Comment("排序"),
		field.String("remark").Default("").Comment("备注"),
		field.Int("status").Default(1).Comment("菜单状态"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
	}
}

// Indexes of the Menu.
func (Menu) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("pid"),
		index.Fields("status"),
	}
}
