package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// DictData holds the schema definition for the DictData entity.
type DictData struct {
	ent.Schema
}

// Annotations of the DictData.
func (DictData) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "dict_data"},
	}
}

// Fields of the DictData.
func (DictData) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("字典数据ID"),
		field.String("label").Comment("字典标签"),
		field.String("value").Comment("字典键值"),
		field.String("value_type").Default("string").Comment("键值数据类型：string,int,uint,bool,TIMESTAMP,date"),
		field.String("type").Comment("字典类型"),
		field.String("list_class").Default("").Comment("表格回显样式"),
		field.Int("is_default").Default(0).Comment("是否为系统默认"),
		field.Int("sort").Default(0).Comment("字典排序"),
		field.String("remark").Default("").Comment("备注"),
		field.Int("status").Default(1).Comment("状态"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the DictData.
func (DictData) Indexes() []ent.Index {
	return []ent.Index{
		// 复合索引：按类型查询 + 状态 + 排序（最常用的查询场景）
		index.Fields("type", "status", "sort"),
		// 单独索引
		index.Fields("type"),
		index.Fields("status"),
		index.Fields("value"),
	}
}
