package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Configuration holds the schema definition for the Configuration entity.
type Configuration struct {
	ent.Schema
}

// Annotations of the Configuration.
func (Configuration) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "configuration"},
		schema.Comment("系统配置表"),
	}
}

// Fields of the Configuration.
func (Configuration) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("配置ID"),
		field.Int64("tenant_id").Default(0).Comment("租户ID，0=全局配置"),
		field.String("group").Default("").Comment("配置分组"),
		field.String("name").Comment("参数名称"),
		field.String("type").Default("string").Comment("键值类型:string,int,uint,bool,TIMESTAMP,date"),
		field.String("key").Comment("参数键名"),
		field.String("config_value").Default("").Sensitive().Comment("参数键值"),
		field.String("default_value").Default("").Comment("默认值"),
		field.Int("sort").Default(0).Comment("排序"),
		field.String("tip").Default("").Comment("变量描述"),
		field.Int("is_default").Default(0).Comment("是否为系统默认"),
		field.Int("status").Default(1).Comment("状态"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the Configuration.
func (Configuration) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "key").Unique(),
		index.Fields("tenant_id"),
		index.Fields("group"),
		index.Fields("status"),
	}
}
