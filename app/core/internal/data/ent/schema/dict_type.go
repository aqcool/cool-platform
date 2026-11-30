package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// DictType holds the schema definition for the DictType entity.
type DictType struct {
	ent.Schema
}

// Annotations of the DictType.
func (DictType) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "dict_type"},
	}
}

// Fields of the DictType.
func (DictType) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("字典类型ID"),
		field.Int64("pid").Default(0).Comment("父类字典类型ID"),
		field.String("name").Comment("字典类型名称"),
		field.String("type").Comment("字典类型"),
		field.Int("sort").Default(0).Comment("排序"),
		field.String("remark").Default("").Comment("备注"),
		field.Int("status").Default(1).Comment("字典类型状态"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the DictType.
func (DictType) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("type").Unique(),
		// 复合索引：按父级查询 + 状态（树形结构查询）
		index.Fields("pid", "status"),
		index.Fields("pid"),
		index.Fields("status"),
	}
}
